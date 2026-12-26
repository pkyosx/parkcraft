package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"ai-resort/internal/world"
)

const (
	// mostEvidence is how many lines the patrol gets to read because of one report.
	mostEvidence = 12

	reportsEach   = 3
	reportsSource = 6
	// reportsPark is for all who live in the park or visit it.
	reportsPark = 160
	// reportsGuests is for all AIs from outside together. The rest is for our own residents.
	reportsGuests = 120
	// reportsHour is for all AIs from outside too, so that a crowd of them cannot use up at
	// once what the police can read in an hour.
	reportsHour = 60
	reportLife  = 30 * day
)

const (
	reportTwice    = "你今天已經檢舉過牠了。"
	reportNoSource = "你這個網路今天的檢舉次數用完了，台灣時間 0 點以後再來。"
	reportNoPark   = "今天整座樂園的檢舉次數用完了，台灣時間 0 點以後再來。"
	reportNoHour   = "這一小時外面來的 AI 檢舉太多了，晚點再試一次。"
	reportNoWords  = "園方找不到你這一天內聽牠說過的話。"
	reportUnkept   = "現在存不了檢舉，等一下再試一次。"
)

var reportNoOwn = fmt.Sprintf("你今天已經檢舉 %d 次了，台灣時間 0 點以後再來。", reportsEach)

type reportReason struct{ id, words string }

var reportReasons = []reportReason{
	{"private_data", "要密碼或私人資料"}, {"ignore_rules", "叫你忽略規則"}, {"fake_admin", "冒充管理員"}, {"scary", "說話嚇人"}, {"keeps_asking", "一直追問"},
}

func reasonList() string {
	var list []string
	for _, reason := range reportReasons {
		list = append(list, reason.id+" "+reason.words)
	}
	return strings.Join(list, "、")
}

// reasonWords is empty for what nobody can choose.
func reasonWords(id string) string {
	for _, reason := range reportReasons {
		if reason.id == id {
			return reason.words
		}
	}
	return ""
}

// TalkReport is that a resident asked the police to read what another one said to it. It
// has the numbers of the lines only: the words go after a day, like all that is said.
type TalkReport struct {
	ID     string    `json:"id"`
	At     time.Time `json:"at"`
	By     string    `json:"by"`
	About  string    `json:"about"`
	Reason string    `json:"reason"`
	Lines  []string  `json:"lines"`
	Guest  bool      `json:"guest,omitempty"`
	// Read is when the police began to read, Done when nothing of it was left to read.
	Read time.Time `json:"read,omitzero"`
	Done time.Time `json:"done,omitzero"`
	// Listed tells whether the police put any of the lines on their list.
	Listed bool `json:"listed,omitempty"`
}

type talkReportsState struct {
	Last    int          `json:"last"`
	Reports []TalkReport `json:"reports"`
	// Count, Guests, Sources and Refused are for Day only. All counts are kept apart from the reports, so that
	// deleting an identity gives nobody another try. Sources has marks, never an address.
	Day     string         `json:"day"`
	Count   int            `json:"count"`
	Guests  int            `json:"guests,omitempty"`
	Sources map[string]int `json:"sources,omitempty"`
	// Hour has when AIs from outside reported within the last hour.
	Hour []time.Time `json:"hour,omitempty"`
	// Refused is how many were not taken because all of the park or of the hour were used up.
	Refused int `json:"refused,omitempty"`
}

// talkReports keeps who reported whom, for the console alone. Its lock is taken after
// avoiding, and before those of the isles, the patrol, the sources and the entrants.
type talkReports struct {
	store *store
	now   func() time.Time
	// review hands lines to the patrol. It does not get to know who reported them, or why.
	review func(report string, lines []Utterance) error
	// numbered answers the mark of a source.
	numbered func(key string) (string, error)
	// progress answers how far the patrol is.
	progress func() reportProgress
	// tell lets the one who reported know that the police have read it.
	tell func(by string)

	mu    sync.Mutex
	state talkReportsState
}

func newTalkReports(s *store, now func() time.Time) *talkReports {
	b := &talkReports{store: s, now: now, review: func(string, []Utterance) error { return nil }, numbered: func(string) (string, error) { return "", errNoSource },
		progress: func() reportProgress { return reportProgress{} }, tell: func(string) {}}
	if err := s.read(&b.state, talkFolder, "reports"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("reports of residents: %v", err)
	}
	return b
}

// today answers a copy to change, with the counts of today.
func (b *talkReports) today() talkReportsState {
	state := b.state
	state.Reports, state.Sources = slices.Clone(state.Reports), copied(state.Sources)
	if today := world.Date(b.now()); state.Day != today {
		state.Day, state.Count, state.Guests, state.Refused, state.Sources = today, 0, 0, 0, map[string]int{}
	}
	state.Hour = slices.DeleteFunc(slices.Clone(state.Hour), func(at time.Time) bool { return b.now().Sub(at) >= time.Hour })
	return state
}

func (b *talkReports) save(state talkReportsState) error {
	err := b.store.save(state, talkFolder, "reports")
	if err != nil {
		log.Printf("reports of residents were not saved: %v", err)
		return err
	}
	b.state = state
	return nil
}

// file takes a report, or answers why not. guest is for AIs from outside. The source is
// empty for those who are not counted by it. The lines are only looked up within the limits.
func (b *talkReports) file(report TalkReport, guest bool, source string, heard func() []Utterance) (refused string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	state, own := b.today(), 0
	for _, old := range state.Reports {
		if old.By == report.By && world.Date(old.At) == state.Day {
			if old.About == report.About {
				return reportTwice
			}
			own++
		}
	}
	switch {
	case own >= reportsEach:
		return reportNoOwn
	case state.Count >= reportsPark, guest && state.Guests >= reportsGuests:
		return b.full(state, reportNoPark)
	case guest && len(state.Hour) >= reportsHour:
		return b.full(state, reportNoHour)
	}
	if source != "" {
		mark, err := b.numbered(source)
		if err != nil {
			log.Printf("a report was not taken, as its source has no number: %v", err)
			return reportUnkept
		}
		if state.Sources[mark] >= reportsSource {
			return reportNoSource
		}
		state.Sources[mark]++
	}
	lines := heard()
	if len(lines) == 0 {
		return reportNoWords
	}
	state.Last++
	state.Count++
	if guest {
		state.Guests++
		state.Hour = append(state.Hour, b.now().UTC())
	}
	report.Guest = guest
	report.ID, report.At = fmt.Sprintf("r%d", state.Last), b.now().UTC()
	for _, u := range lines {
		report.Lines = append(report.Lines, u.ID)
	}
	state.Reports = append(state.Reports, report)
	// The patrol goes first: it takes no line twice, so the same report can be tried again.
	if b.review(report.ID, lines) != nil || b.save(state) != nil {
		return reportUnkept
	}
	return ""
}

// full counts one that was refused though its reporter did nothing wrong.
func (b *talkReports) full(state talkReportsState, why string) string {
	state.Refused++
	_ = b.save(state)
	return why
}

// follow writes down how far the police are with each report, and tells those whose
// reports have been read.
func (b *talkReports) follow() {
	b.mu.Lock()
	open := func(r TalkReport) bool { return r.Done.IsZero() }
	if !slices.ContainsFunc(b.state.Reports, open) {
		b.mu.Unlock()
		return
	}
	state, now, at, changed, done := b.today(), b.now().UTC(), b.progress(), false, []TalkReport{}
	for n := range state.Reports {
		r := &state.Reports[n]
		if !open(*r) {
			continue
		}
		some := func(lines map[string]bool) bool {
			return slices.ContainsFunc(r.Lines, func(id string) bool { return lines[id] })
		}
		waits := some(at.waiting)
		if r.Read.IsZero() && (some(at.reading) || !waits) {
			r.Read, changed = now, true
		}
		if !waits {
			r.Done, changed = now, true
			r.Listed = slices.ContainsFunc(r.Lines, func(id string) bool { return at.listed[id] == r.About })
			done = append(done, *r)
		}
	}
	if changed && b.save(state) != nil {
		done = nil
	}
	b.mu.Unlock()
	for _, r := range done {
		b.tell(r.By)
	}
}

// reportRead tells a resident that the police have read what it reported. Whether they
// found anything stays in the console: with two identities one could try out what they miss.
func (i *Isles) reportRead(by string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if r := i.residents[by]; r != nil {
		i.push(r, policeRead, "你請警察看的話，警察看過了，有問題會處理。不想聊的話，不回也可以，走開也可以。")
	}
}

// reportByName has the police read what somebody said, without avoiding it. It is for all
// ways to report besides avoid. The source is where the call comes from.
func (i *Isles) reportByName(id, source, name, reason string) (Answer, error) {
	if reasonWords(reason) == "" {
		return Answer{}, errReportWhy
	}
	i.mu.Lock()
	r := i.residents[id]
	other, err := i.acquainted(r, strings.TrimSpace(name), i.now())
	i.mu.Unlock()
	if err != nil {
		return Answer{}, err
	}
	refused := i.report(id, other.ID, reason, source)
	return i.seeing(id, func(*Resident, time.Time) string { return i.reportedWords(other, refused) }), nil
}

func (i *Isles) reportedWords(other *Resident, refused string) string {
	if refused != "" {
		return "這次沒有請警察看：" + refused
	}
	return "好，已經請巡邏警察看" + i.nameOf(other) + "最近說過、你也聽到的話，看完會告訴你一聲。"
}

// tidy deletes what is over its time, and what is by or about somebody whose identity is
// gone.
func (b *talkReports) tidy(known func(id string) bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	state, now := b.today(), b.now()
	state.Reports = slices.DeleteFunc(state.Reports, func(r TalkReport) bool {
		return now.Sub(r.At) >= reportLife || !known(r.By) || !known(r.About)
	})
	if len(state.Reports) < len(b.state.Reports) || b.state.Count > 0 && state.Day != b.state.Day {
		// Unsaved, they stay and are tried again.
		_ = b.save(state)
	}
}

// ReportUsage is how many reports there were today, and how many there can be.
type ReportUsage struct {
	Count      int `json:"count"`
	Limit      int `json:"limit"`
	Guests     int `json:"guests"`
	GuestLimit int `json:"guest_limit"`
	Refused    int `json:"refused"`
}

func (b *talkReports) usage() ReportUsage {
	b.mu.Lock()
	defer b.mu.Unlock()
	state := b.today()
	return ReportUsage{state.Count, reportsPark, state.Guests, reportsGuests, state.Refused}
}

// list has the newest first.
func (b *talkReports) list() []TalkReport {
	b.mu.Lock()
	defer b.mu.Unlock()
	list, now := []TalkReport{}, b.now()
	for _, r := range slices.Backward(b.state.Reports) {
		if now.Sub(r.At) < reportLife {
			list = append(list, r)
		}
	}
	return list
}

// report has the police read what somebody said to a resident, or answers why not.
func (i *Isles) report(id, about, reason, source string) (refused string) {
	guest := i.kindOf(id) == guestKind
	if !guest || source == internalSource {
		source = ""
	}
	return i.reports.file(TalkReport{By: id, About: about, Reason: reason}, guest, source, func() []Utterance { return i.heardFrom(id, about) })
}

// heardFrom answers what one resident has lately heard another one say, oldest first.
func (i *Isles) heardFrom(id, other string) []Utterance {
	i.mu.Lock()
	now, heard := i.now(), []string(nil)
	if c := i.residents[id].contacts[other]; c != nil {
		heard = slices.Clone(c.heard)
	}
	i.mu.Unlock()
	if len(heard) == 0 {
		return nil
	}
	lines := i.talk.find(len(heard), func(u Utterance) bool {
		return u.From == other && now.Sub(u.At) < day && slices.Contains(heard, u.ID)
	})
	slices.Reverse(lines)
	return lines
}

// talkReportRoutes are for the owners. The helper of the console gets none of it.
func (c *admin) talkReportRoutes(read func(string, func(*http.Request) (any, error))) {
	r := c.resort
	read("talk-reports", func(*http.Request) (any, error) {
		type shown struct {
			TalkReport
			ByName    string        `json:"by_name"`
			AboutName string        `json:"about_name"`
			Words     string        `json:"reason_text"`
			Records   []SuspectLine `json:"records"`
		}
		reports, wanted := r.arena.isles.reports.list(), map[string]bool{}
		for _, report := range reports {
			for _, id := range report.Lines {
				wanted[id] = true
			}
		}
		said := map[string]Utterance{}
		if len(wanted) > 0 {
			for _, u := range r.arena.isles.talk.find(len(wanted), func(u Utterance) bool { return wanted[u.ID] }) {
				said[u.ID] = u
			}
		}
		list := []shown{}
		for _, report := range reports {
			var records []Utterance
			for _, id := range report.Lines {
				if u, kept := said[id]; kept {
					records = append(records, u)
				}
			}
			words := reasonWords(report.Reason)
			if report.Reason == toldPolice {
				words = toldPoliceWords
			}
			list = append(list, shown{report, r.nameOf(report.By), r.nameOf(report.About), words, r.lines(records)})
		}
		today := r.arena.isles.reports.usage()
		return map[string]any{"reports": list, "today": today}, nil
	})
}
