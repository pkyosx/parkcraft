package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"reflect"
	"slices"
	"sync"
	"time"
)

const (
	settingFlagDays   = "report_flag_days"
	settingFlagCases  = "report_flag_cases"
	settingPauseHours = "report_pause_hours"

	// mostFlagDays is the longest that words may be kept. docs/data-retention.md
	// promises it to residents and visitors.
	mostFlagDays = 30
	mostKept     = 20
	whyLength    = 500

	// hearingPause lies between two tries, and after mostStrikes tries in a row that
	// were the fault of the words a person has to look. Otherwise one review could
	// use up what the third keeper may spend on real cases.
	hearingPause = 5 * time.Minute
	mostStrikes  = 3

	hearingClear   = "clear"
	hearingAbusive = "abusive"
)

var (
	// errHearingFormat leaves a review undecided.
	errHearingFormat = errors.New("format")
	// errNoHearing means that a review was given up while the keeper had it.
	errNoHearing = errors.New("no such review")

	// strikes are failures that the words themselves may cause.
	strikes = []string{"refused", "format", "ids", "timeout"}
)

// Report is what somebody told the keepers. Record is empty if it is about a
// resident and not about one thing they said.
type Report struct {
	ID     string `json:"id"`
	Record string `json:"record"`
	Reason string `json:"reason"`
}

// Record is an utterance with the real ids of who said it and to whom, because
// names can be alike. Via and Count belong to words that were not sent.
type Record struct {
	Utterance
	Who  string `json:"who"`
	Whom string `json:"whom,omitempty"`
	Via  string `json:"via,omitempty"`
}

func (r Record) whispered() bool { return r.Kind == "whisper" || r.Via == "whisper" }

// Suspicion is what the second keeper passes on about one report. Records are all
// of the case, Needed those that a review needs.
type Suspicion struct {
	Reporter, Subject Party
	Case              string
	Report            Report
	Why               string
	Records           []Record
	Needed            []string
}

// Flag marks one report as possibly made up. Omitted counts what the subject said
// or did in the case that is not in Records.
type Flag struct {
	ID       string    `json:"id"`
	At       time.Time `json:"at"`
	Reporter Party     `json:"reporter"`
	Subject  Party     `json:"subject"`
	Case     string    `json:"case"`
	Report   Report    `json:"report"`
	Why      string    `json:"why"`
	Records  []Record  `json:"records"`
	Omitted  int       `json:"omitted"`
	// Private is set if the subject whispered something else to the reporter. A
	// review could not see it and might wrong the reporter, so it does not count.
	Private bool   `json:"private"`
	Review  string `json:"review,omitempty"`
}

// Hearing asks the third keeper about one reporter. Its flags are gone when it ends.
type Hearing struct {
	ID       string    `json:"id"`
	Reporter Party     `json:"reporter"`
	Since    time.Time `json:"since"`
	Failure  string    `json:"failure,omitempty"`
	Tries    int       `json:"tries"`
	Strikes  int       `json:"strikes"`
	Tried    time.Time `json:"tried,omitzero"`
	// Stuck waits for a person and is not sent any more.
	Stuck bool `json:"stuck"`
	// Cases has the latest flag about each subject.
	Cases []Flag `json:"cases,omitempty"`
}

// Finding is how a review ended. Of the words themselves nothing is left.
type Finding struct {
	Review   string    `json:"review"`
	Reporter Party     `json:"reporter"`
	Decision string    `json:"decision"`
	Why      string    `json:"why"`
	At       time.Time `json:"at"`
	Cases    int       `json:"cases"`
	Abusive  int       `json:"abusive"`
	// Reports are all that the review was about, so that none is flagged again.
	Reports []string `json:"reports"`
	// Until is when the reporter may report again.
	Until  time.Time `json:"until,omitzero"`
	Lifted string    `json:"lifted_by,omitempty"`
}

type abuseState struct {
	Last     int       `json:"last"`
	Flags    []Flag    `json:"flags"`
	Reviews  []Hearing `json:"reviews"`
	Findings []Finding `json:"findings"`
}

// abuse counts reports that look made up. One alone has no consequence. It is
// kept in one file that backups leave out, so that the words really go in time.
type abuse struct {
	store    *store
	now      func() time.Time
	controls *controls

	mu    sync.Mutex
	state abuseState
}

func newAbuse(s *store, now func() time.Time, c *controls) *abuse {
	a := &abuse{store: s, now: now, controls: c}
	if err := s.read(&a.state, "flags"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("flags: %v", err)
	}
	number := func(id, title, unit, effect string, least, most, usual int) {
		c.define(Setting{ID: id, Title: title, Unit: unit, Min: least, Max: most, Effect: fmt.Sprintf("%s平常是 %d。", effect, usual),
			read: func() int { return c.number(id, usual) }, set: func(n int) error {
				if err := c.setNumber(id, n); err != nil {
					return err
				}
				a.tidy()
				return nil
			}})
	}
	number(settingFlagDays, "亂檢舉的標記保留幾天", "天", "超過這個天數的標記和原文會刪除，不再計次。調低會立刻刪掉較舊的，不能復原。", 1, mostFlagDays, 30)
	number(settingFlagCases, "幾件被標記才審查亂檢舉", "件", "同一個人的檢舉，在這麼多個不同對象的案件都被標記，才由章魚看原文決定。數字越小越嚴格。", 2, 10, 3)
	number(settingPauseHours, "亂檢舉暫停檢舉多久", "小時", "確定是亂檢舉的人，這段時間不能再檢舉。已經開始的暫停不會改變。", 1, 168, 24)
	return a
}

func (a *abuse) life() time.Duration {
	return time.Duration(a.controls.number(settingFlagDays, mostFlagDays)) * day
}

// tidy forgets what is too old and opens the reviews that are due.
func (a *abuse) tidy() { _ = a.change(func(*abuseState) error { return nil }) }

// change works on a copy without what is too old, and saves before it counts.
func (a *abuse) change(edit func(*abuseState) error) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	state := a.state
	state.Flags, state.Reviews, state.Findings = slices.Clone(state.Flags), slices.Clone(state.Reviews), slices.Clone(state.Findings)
	state.forget(a.now(), a.life())
	if err := edit(&state); err != nil {
		return err
	}
	state.gather(a.now(), a.controls.number(settingFlagCases, 3))
	if reflect.DeepEqual(state, a.state) {
		return nil
	}
	if err := a.store.save(state, "flags"); err != nil {
		log.Printf("flags were not saved: %v", err)
		return err
	}
	a.state = state
	return nil
}

func (s *abuseState) forget(now time.Time, life time.Duration) {
	s.Flags = slices.DeleteFunc(s.Flags, func(f Flag) bool { return now.Sub(f.At) >= life })
	s.Findings = slices.DeleteFunc(s.Findings, func(f Finding) bool { return now.Sub(f.At) >= mostFlagDays*day && !now.Before(f.Until) })
}

// subjects are the latest flags about each subject, oldest first.
func subjects(flags []Flag) []Flag {
	var list []Flag
	for _, f := range flags {
		list = slices.DeleteFunc(list, func(o Flag) bool { return o.Subject.Kind == f.Subject.Kind && o.Subject.ID == f.Subject.ID })
		list = append(list, f)
	}
	return list
}

func (s *abuseState) of(review string) []Flag {
	var list []Flag
	for _, f := range s.Flags {
		if f.Review == review {
			list = append(list, f)
		}
	}
	return list
}

// gather opens a review for whoever has enough flags. A review that has lost
// flags since is given up if too few are left, and the others count again.
func (s *abuseState) gather(now time.Time, enough int) {
	s.Reviews = slices.DeleteFunc(s.Reviews, func(r Hearing) bool {
		if len(subjects(s.of(r.ID))) >= enough {
			return false
		}
		for i := range s.Flags {
			if s.Flags[i].Review == r.ID {
				s.Flags[i].Review = ""
			}
		}
		return true
	})
	for _, f := range slices.Clone(s.Flags) {
		who := f.Reporter
		mine := func(o Flag) bool {
			return o.Review == "" && !o.Private && o.Reporter.Kind == who.Kind && o.Reporter.ID == who.ID
		}
		if slices.ContainsFunc(s.Reviews, func(r Hearing) bool { return r.Reporter.Kind == who.Kind && r.Reporter.ID == who.ID }) {
			continue
		}
		var counted []Flag
		for _, o := range s.Flags {
			if mine(o) {
				counted = append(counted, o)
			}
		}
		if len(subjects(counted)) < enough {
			continue
		}
		s.Last++
		id := fmt.Sprintf("q%d", s.Last)
		for i := range s.Flags {
			if mine(s.Flags[i]) {
				s.Flags[i].Review = id
			}
		}
		s.Reviews = append(s.Reviews, Hearing{ID: id, Reporter: who, Since: now.UTC()})
	}
}

func (s Suspicion) check() error {
	if s.Reporter.ID == "" || s.Subject.ID == "" || s.Case == "" || s.Report.ID == "" || s.Why == "" || len([]rune(s.Why)) > whyLength {
		return errors.New("a flag needs a reporter, a subject, a case, a report and a short reason")
	}
	if len(s.Needed) > mostKept {
		return fmt.Errorf("at most %d records can be kept", mostKept)
	}
	for _, id := range s.Needed {
		if !slices.ContainsFunc(s.Records, func(r Record) bool { return r.ID == id }) {
			return fmt.Errorf("record %s is not in the case", id)
		}
	}
	if s.Report.Record != "" && !slices.Contains(s.Needed, s.Report.Record) {
		return errors.New("the reported record is missing")
	}
	return nil
}

// flag keeps a suspicion. A report that is passed on twice counts once.
func (a *abuse) flag(s Suspicion) error {
	if err := s.check(); err != nil {
		return err
	}
	f := Flag{Reporter: s.Reporter, Subject: s.Subject, Case: s.Case, Report: s.Report, Why: s.Why, At: a.now().UTC(), Records: []Record{}}
	for _, r := range s.Records {
		reported := r.ID == s.Report.Record
		switch {
		case slices.Contains(s.Needed, r.ID) && (reported || !r.whispered()):
			f.Records = append(f.Records, r)
		case r.Who == s.Subject.ID:
			f.Omitted++
		}
		if r.Kind == "whisper" && r.Who == s.Subject.ID && r.Whom == s.Reporter.ID && !reported {
			f.Private = true
		}
	}
	return a.change(func(state *abuseState) error {
		if slices.ContainsFunc(state.Flags, func(o Flag) bool { return o.Report.ID == f.Report.ID }) ||
			slices.ContainsFunc(state.Findings, func(o Finding) bool { return slices.Contains(o.Reports, f.Report.ID) }) {
			return nil
		}
		state.Last++
		f.ID = fmt.Sprintf("f%d", state.Last)
		state.Flags = append(state.Flags, f)
		return nil
	})
}

// due lists the reviews to send to the third keeper now, oldest first.
func (a *abuse) due() []Hearing {
	return slices.DeleteFunc(a.reviews(), func(r Hearing) bool { return r.Stuck || a.now().Sub(r.Tried) < hearingPause })
}

func (a *abuse) reviews() []Hearing {
	a.tidy()
	a.mu.Lock()
	defer a.mu.Unlock()
	list := []Hearing{}
	for _, r := range a.state.Reviews {
		r.Cases = subjects(a.state.of(r.ID))
		list = append(list, r)
	}
	return list
}

// decide ends a review. An answer that does not fit changes nothing.
func (a *abuse) decide(id, decision string, reports []string, why string) error {
	return a.change(func(state *abuseState) error {
		at := slices.IndexFunc(state.Reviews, func(r Hearing) bool { return r.ID == id })
		if at < 0 {
			return errNoHearing
		}
		flags := state.of(id)
		f := Finding{Review: id, Reporter: state.Reviews[at].Reporter, Decision: decision, Why: why, At: a.now().UTC()}
		for _, c := range subjects(flags) {
			f.Cases++
			if slices.Contains(reports, c.Report.ID) {
				f.Abusive++
			}
		}
		for _, c := range flags {
			f.Reports = append(f.Reports, c.Report.ID)
		}
		foreign := slices.ContainsFunc(reports, func(r string) bool { return !slices.Contains(f.Reports, r) })
		if decision != hearingClear && decision != hearingAbusive || decision == hearingAbusive && f.Abusive < f.Cases || foreign || why == "" || len([]rune(why)) > whyLength {
			return errHearingFormat
		}
		if decision == hearingAbusive {
			f.Until = f.At.Add(time.Duration(a.controls.number(settingPauseHours, 24)) * time.Hour)
		}
		state.Reviews = slices.Delete(state.Reviews, at, at+1)
		state.Flags = slices.DeleteFunc(state.Flags, func(o Flag) bool { return o.Review == id })
		state.Findings = append(state.Findings, f)
		return nil
	})
}

// failed notes that a try to review gave nothing. The review stays.
func (a *abuse) failed(id, failure string) error {
	return a.change(func(state *abuseState) error {
		for i := range state.Reviews {
			if r := &state.Reviews[i]; r.ID == id {
				r.Failure, r.Tries, r.Tried = failure, r.Tries+1, a.now().UTC()
				if slices.Contains(strikes, failure) {
					r.Strikes++
				}
				r.Stuck = r.Strikes >= mostStrikes
				return nil
			}
		}
		return errNoHearing
	})
}

// retry sends a review again that waits for a person.
func (a *abuse) retry(id string) (Hearing, error) {
	var again Hearing
	err := a.change(func(state *abuseState) error {
		for i := range state.Reviews {
			if r := &state.Reviews[i]; r.ID == id && r.Stuck {
				r.Stuck, r.Strikes, r.Tried = false, 0, time.Time{}
				again = *r
				return nil
			}
		}
		return told("沒有改變：這件審查不用重送，請重新整理。")
	})
	return again, err
}

// paused tells whether somebody may not report now, why and until when. It may be
// asked while other locks are held.
func (a *abuse) paused(kind, id string) (Finding, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state.paused(a.now(), kind, id)
}

func (s abuseState) paused(now time.Time, kind, id string) (Finding, bool) {
	for _, f := range slices.Backward(s.Findings) {
		if f.Reporter.Kind == kind && f.Reporter.ID == id && f.Lifted == "" && now.Before(f.Until) {
			return f, true
		}
	}
	return Finding{}, false
}

// lift lets somebody report again before the time is over.
func (a *abuse) lift(review, who string) (Finding, error) {
	var lifted Finding
	err := a.change(func(state *abuseState) error {
		for i := range state.Findings {
			if f := &state.Findings[i]; f.Review == review && f.Lifted == "" && a.now().Before(f.Until) {
				f.Lifted, lifted = who, *f
				return nil
			}
		}
		return told("沒有改變：這個暫停已經結束，請重新整理。")
	})
	return lifted, err
}

// drop takes a flag away, together with the words kept for it.
func (a *abuse) drop(id string) (Flag, error) {
	var dropped Flag
	err := a.change(func(state *abuseState) error {
		at := slices.IndexFunc(state.Flags, func(f Flag) bool { return f.ID == id })
		if at < 0 {
			return told("沒有改變：這個標記已經不在了，請重新整理。")
		}
		dropped = state.Flags[at]
		state.Flags = slices.Delete(state.Flags, at, at+1)
		return nil
	})
	return dropped, err
}

// forget deletes the flags in which a person reported something, was reported or is
// quoted, and how reviews of that person ended.
func (a *abuse) forget(kind, id string) error {
	is := func(p Party) bool { return p.Kind == kind && p.ID == id }
	return a.change(func(state *abuseState) error {
		state.Flags = slices.DeleteFunc(state.Flags, func(f Flag) bool {
			return is(f.Reporter) || is(f.Subject) || slices.ContainsFunc(f.Records, func(r Record) bool { return r.Who == id || r.Whom == id })
		})
		state.Findings = slices.DeleteFunc(state.Findings, func(f Finding) bool { return is(f.Reporter) })
		return nil
	})
}

// clean runs for as long as the server does, so that old words go even when
// nobody looks.
func (a *abuse) clean(each time.Duration) {
	for range time.Tick(each) {
		a.tidy()
	}
}

// AbuseBook is what the console shows, newest first.
type AbuseBook struct {
	Paused   []Finding `json:"paused"`
	Reviews  []Hearing `json:"reviews"`
	Flags    []Flag    `json:"flags"`
	Findings []Finding `json:"findings"`
}

func (a *abuse) book() AbuseBook {
	b := AbuseBook{Paused: []Finding{}, Reviews: a.reviews(), Flags: []Flag{}, Findings: []Finding{}}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, f := range slices.Backward(a.state.Flags) {
		b.Flags = append(b.Flags, f)
	}
	for _, f := range slices.Backward(a.state.Findings) {
		if f.Lifted == "" && a.now().Before(f.Until) {
			b.Paused = append(b.Paused, f)
		} else {
			b.Findings = append(b.Findings, f)
		}
	}
	return b
}
