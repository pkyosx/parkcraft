package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// doubt is a suspicion that a report of one about subject is made up.
func doubt(report, subject string) Suspicion {
	said := func(id, kind, who, whom string) Record {
		return Record{Utterance: Utterance{ID: report + id, Kind: kind, From: "AI " + who, Text: "原文 " + report + id}, Who: who, Whom: whom}
	}
	return Suspicion{
		Reporter: Party{aiKind, "one", "AI one"}, Subject: Party{aiKind, subject, "AI " + subject}, Case: "c" + report, Why: "原文裡沒有這件事。",
		Report:  Report{ID: report, Record: report + "-1", Reason: "他跟我要密碼"},
		Records: []Record{said("-1", "say", subject, ""), said("-2", "say", "bystander", ""), said("-3", "say", subject, ""), said("-4", "whisper", subject, "bystander")},
		Needed:  []string{report + "-1", report + "-2", report + "-4"},
	}
}

func suspect(t *testing.T, a *abuse, list ...Suspicion) {
	t.Helper()
	for _, s := range list {
		if err := a.flag(s); err != nil {
			t.Fatal(err)
		}
	}
}

func three(t *testing.T, a *abuse) Hearing {
	t.Helper()
	suspect(t, a, doubt("p1", "two"), doubt("p2", "three"), doubt("p3", "four"))
	due := a.due()
	if len(due) != 1 {
		t.Fatal(text(due))
	}
	return due[0]
}

func TestAbuseFlag(t *testing.T) {
	t.Run("keeps only what a review needs", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		suspect(t, p.abuse, doubt("p1", "two"))
		f := p.abuse.book().Flags[0]
		if len(f.Records) != 2 || f.Records[0].ID != "p1-1" || f.Records[1].ID != "p1-2" || f.Omitted != 2 || f.Private {
			t.Error(text(f))
		}
		data, err := os.ReadFile(filepath.Join(p.dir, "flags.json"))
		if err != nil || strings.Contains(string(data), "原文 p1-3") || strings.Contains(string(data), "原文 p1-4") {
			t.Errorf("%v %s", err, data)
		}
	})
	t.Run("keeps a whisper that was itself reported", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		s := doubt("p1", "two")
		s.Report.Record = "p1-4"
		s.Records[3].Whom = "one"
		suspect(t, p.abuse, s)
		if f := p.abuse.book().Flags[0]; len(f.Records) != 3 || f.Omitted != 1 || f.Private {
			t.Error(text(f))
		}
	})
	t.Run("takes a report about a resident without any record", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		s := doubt("p1", "two")
		s.Report.Record, s.Records, s.Needed = "", nil, nil
		suspect(t, p.abuse, s)
		if f := p.abuse.book().Flags[0]; f.Omitted != 0 || !strings.Contains(text(f), `"omitted":0`) {
			t.Error(text(f))
		}
	})
	t.Run("refuses what does not fit", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		for name, spoil := range map[string]func(*Suspicion){
			"reported record left out": func(s *Suspicion) { s.Needed = s.Needed[1:] },
			"record of another case":   func(s *Suspicion) { s.Needed = append(s.Needed, "p9-1") },
			"too many records":         func(s *Suspicion) { s.Needed = slices.Repeat([]string{"p1-1"}, mostKept+1) },
			"no reason":                func(s *Suspicion) { s.Why = "" },
			"no report":                func(s *Suspicion) { s.Report.ID = "" },
		} {
			s := doubt("p1", "two")
			if spoil(&s); p.abuse.flag(s) == nil {
				t.Error(name)
			}
		}
		if b := p.abuse.book(); len(b.Flags) != 0 {
			t.Error(text(b))
		}
	})
}

func TestAbuseDue(t *testing.T) {
	t.Run("needs three subjects", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		other := doubt("p5", "four")
		other.Reporter = Party{aiKind, "five", "AI five"}
		human := doubt("p6", "four")
		human.Reporter.Kind = humanKind
		suspect(t, p.abuse, doubt("p1", "two"), doubt("p1", "two"), doubt("p2", "two"), doubt("p3", "three"), other, human)
		if due := p.abuse.due(); len(due) != 0 {
			t.Fatal(text(due))
		}
		suspect(t, p.abuse, doubt("p4", "four"))
		p.start(t)
		due := p.abuse.due()
		if len(due) != 1 || due[0].Reporter.ID != "one" || len(due[0].Cases) != 3 || due[0].Cases[0].Report.ID != "p2" || due[0].Cases[0].Omitted != 2 {
			t.Fatal(text(due))
		}
		if _, paused := p.abuse.paused(aiKind, "one"); paused {
			t.Error("paused without a decision")
		}
	})
	t.Run("does not count what a review cannot see", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		private, unsent := doubt("p3", "four"), doubt("p4", "five")
		private.Records[3].Whom = "one"
		suspect(t, p.abuse, doubt("p1", "two"), doubt("p2", "three"), private)
		if b := p.abuse.book(); len(b.Reviews) != 0 || !b.Flags[0].Private {
			t.Fatal(text(b))
		}
		unsent.Records[3].Kind, unsent.Records[3].Via, unsent.Records[3].Whom = "blocked", "whisper", "one"
		suspect(t, p.abuse, unsent)
		if b := p.abuse.book(); len(b.Reviews) != 1 || b.Flags[0].Private || len(b.Flags[0].Records) != 2 {
			t.Error(text(b))
		}
	})
	t.Run("forgets words after 30 days", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		suspect(t, p.abuse, doubt("p1", "two"))
		p.clock = p.clock.Add(29 * day)
		suspect(t, p.abuse, doubt("p2", "three"), doubt("p3", "four"))
		if len(p.abuse.due()) != 1 {
			t.Fatal("no review")
		}
		p.clock = p.clock.Add(day)
		p.abuse.tidy()
		data, err := os.ReadFile(filepath.Join(p.dir, "flags.json"))
		if err != nil || strings.Contains(string(data), "p1-1") || len(p.abuse.due()) != 0 {
			t.Errorf("%v %s", err, data)
		}
		suspect(t, p.abuse, doubt("p4", "five"))
		if due := p.abuse.due(); len(due) != 1 || len(due[0].Cases) != 3 {
			t.Error("the other flags do not count any more", text(due))
		}
	})
	t.Run("follows the settings", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		suspect(t, p.abuse, doubt("p1", "two"), doubt("p2", "three"))
		if err := p.putSetting("Alice", settingFlagCases, 2); err != nil || len(p.abuse.due()) != 1 {
			t.Error(err, text(p.abuse.due()))
		}
		if p.putSetting("Alice", settingFlagDays, mostFlagDays+1) == nil {
			t.Error("words can be kept for longer than promised")
		}
		p.clock = p.clock.Add(2 * day)
		if err := p.putSetting("Alice", settingFlagDays, 1); err != nil {
			t.Fatal(err)
		}
		if data, err := os.ReadFile(filepath.Join(p.dir, "flags.json")); err != nil || strings.Contains(string(data), "原文") {
			t.Errorf("%v %s", err, data)
		}
	})
}

func TestAbuseDecide(t *testing.T) {
	all := []string{"p1", "p2", "p3"}
	t.Run("pauses after three false reports", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		r := three(t, p.abuse)
		suspect(t, p.abuse, doubt("p4", "five"))
		if err := p.abuse.decide(r.ID, hearingAbusive, all, "三件都沒有發生。"); err != nil {
			t.Fatal(err)
		}
		p.start(t)
		if f, paused := p.abuse.paused(aiKind, "one"); !paused || f.Why != "三件都沒有發生。" || !f.Until.Equal(p.clock.UTC().Add(day)) {
			t.Error(paused, text(f))
		}
		if _, paused := p.abuse.paused(humanKind, "one"); paused {
			t.Error("somebody else is paused")
		}
		suspect(t, p.abuse, doubt("p1", "two"), doubt("p5", "six"))
		if b := p.abuse.book(); len(b.Reviews) != 0 || len(b.Flags) != 2 || len(b.Paused) != 1 {
			t.Error("the count did not start again", text(b))
		}
		if data, err := os.ReadFile(filepath.Join(p.dir, "flags.json")); err != nil || strings.Contains(string(data), "原文 p1") {
			t.Errorf("%v %s", err, data)
		}
		p.clock = p.clock.Add(day)
		if _, paused := p.abuse.paused(aiKind, "one"); paused {
			t.Error("the pause does not end")
		}
	})
	t.Run("clears without a consequence", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		r := three(t, p.abuse)
		if err := p.abuse.decide(r.ID, hearingClear, all[:1], "有兩件不能確定。"); err != nil {
			t.Fatal(err)
		}
		b := p.abuse.book()
		if _, paused := p.abuse.paused(aiKind, "one"); paused || len(b.Flags)+len(b.Reviews) != 0 || len(b.Findings) != 1 || b.Findings[0].Abusive != 1 {
			t.Error(paused, text(b))
		}
	})
	t.Run("stays open without a proper answer", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		r := three(t, p.abuse)
		for name, try := range map[string]func() error{
			"one is missing":   func() error { return p.abuse.decide(r.ID, hearingAbusive, all[:2], "理由") },
			"a foreign report": func() error { return p.abuse.decide(r.ID, hearingClear, []string{"p9"}, "理由") },
			"another word":     func() error { return p.abuse.decide(r.ID, "guilty", all, "理由") },
			"no reason":        func() error { return p.abuse.decide(r.ID, hearingClear, nil, "") },
		} {
			if err := try(); !errors.Is(err, errHearingFormat) {
				t.Error(name, err)
			}
		}
		if err := p.abuse.decide("q99", hearingClear, nil, "理由"); !errors.Is(err, errNoHearing) {
			t.Error("an unknown review was decided", err)
		}
		if err := p.abuse.failed(r.ID, "quota"); err != nil {
			t.Fatal(err)
		}
		if due := p.abuse.due(); len(due) != 0 {
			t.Error("sent again at once", text(due))
		}
		p.clock = p.clock.Add(hearingPause)
		if due := p.abuse.due(); len(due) != 1 || due[0].Failure != "quota" || due[0].Tries != 1 || len(due[0].Cases) != 3 {
			t.Error(text(due))
		}
	})
}

func TestAbuseFailed(t *testing.T) {
	p := openPark(t, t.TempDir())
	r := three(t, p.abuse)
	try := func(failures ...string) {
		t.Helper()
		for _, failure := range failures {
			if err := p.abuse.failed(r.ID, failure); err != nil {
				t.Fatal(err)
			}
			p.clock = p.clock.Add(hearingPause)
		}
	}
	try("error", "quota", "error", "quota", "refused", "format")
	if len(p.abuse.due()) != 1 {
		t.Fatal("stopped too early", text(p.abuse.reviews()))
	}
	try("timeout")
	p.start(t)
	if list := p.abuse.reviews(); len(p.abuse.due()) != 0 || len(list) != 1 || !list[0].Stuck {
		t.Fatal("it goes on for ever", text(list))
	}
	if _, err := p.abuse.retry(r.ID); err != nil || len(p.abuse.due()) != 1 {
		t.Error(err, text(p.abuse.reviews()))
	}
	if _, err := p.abuse.retry(r.ID); err == nil {
		t.Error("a review that is not stuck was sent again")
	}
	if err := p.abuse.failed("q99", "refused"); !errors.Is(err, errNoHearing) {
		t.Error(err)
	}
}

func TestAdminAbuse(t *testing.T) {
	c := openDesk(t)
	r := three(t, c.abuse)
	var answer struct{ Abuse *AbuseBook }
	if c.get(t, "cases", &answer); answer.Abuse != nil {
		t.Error("shown before the keepers are there")
	}
	c.feeds.undecided = func() []Undecided { return nil }
	if c.get(t, "cases", &answer); len(answer.Abuse.Flags) != 3 || len(answer.Abuse.Reviews) != 1 {
		t.Fatal(text(answer))
	}

	for range mostStrikes {
		if err := c.abuse.failed(r.ID, "refused"); err != nil {
			t.Fatal(err)
		}
	}
	if _, list := gauges(t, c); list["undecided"].State != gaugeAlert || !strings.Contains(list["undecided"].Note, "需要人看") {
		t.Error(text(list["undecided"]))
	}
	c.act(t, "abuse/"+r.ID+"/retry", "", 200)
	c.act(t, "abuse/"+r.ID+"/retry", "", 409)

	c.act(t, "abuse/"+answer.Abuse.Flags[0].ID+"/drop", "", 200)
	c.act(t, "abuse/"+answer.Abuse.Flags[0].ID+"/drop", "", 409)
	if b := c.abuse.book(); len(b.Flags) != 2 || len(b.Reviews) != 0 {
		t.Error("the review goes on without its flag", text(b))
	}
	suspect(t, c.abuse, doubt("p4", "five"))
	r = c.abuse.due()[0]
	var reports []string
	for _, k := range r.Cases {
		reports = append(reports, k.Report.ID)
	}
	if err := c.abuse.decide(r.ID, hearingAbusive, reports, "理由"); err != nil {
		t.Fatal(err)
	}
	c.act(t, "abuse/"+r.ID+"/lift", "", 200)
	c.act(t, "abuse/"+r.ID+"/lift", "", 409)
	c.again(t)
	if f, paused := c.abuse.paused(aiKind, "one"); paused {
		t.Error(text(f))
	}
	want := []string{"解除暫停檢舉 " + r.ID + " true", "解除暫停檢舉 " + r.ID + " AI one true"}
	log := c.recorded(t, "target="+r.ID).Log
	var got []string
	for _, l := range log {
		got = append(got, fmt.Sprint(l.Action.Action, " ", l.Target, " ", true))
	}
	if !slices.Equal(got, want) || log[0].OK || !log[1].OK || log[1].Who != "Alice" {
		t.Error(got)
	}
	if b := c.abuse.book(); len(b.Findings) != 1 || b.Findings[0].Lifted != "Alice" || c.clock.Sub(b.Findings[0].At) > time.Hour {
		t.Error(text(b))
	}

	viewer := func(report, subject string) Suspicion {
		s := doubt(report, subject)
		s.Reporter = Party{humanKind, "v1", "小魚"}
		return s
	}
	suspect(t, c.abuse, viewer("p5", "two"), viewer("p6", "three"), viewer("p7", "four"))
	r = c.abuse.due()[0]
	for range mostStrikes {
		if err := c.abuse.failed(r.ID, "refused"); err != nil {
			t.Fatal(err)
		}
	}
	c.act(t, "abuse/"+r.ID+"/retry", "", 200)
	reports = nil
	for _, k := range r.Cases {
		reports = append(reports, k.Report.ID)
	}
	if err := c.abuse.decide(r.ID, hearingAbusive, reports, "理由"); err != nil {
		t.Fatal(err)
	}
	c.act(t, "abuse/"+r.ID+"/lift", "", 200)
	suspect(t, c.abuse, viewer("p8", "five"))
	flags := c.abuse.book().Flags
	flag := flags[len(flags)-1].ID
	c.act(t, "abuse/"+flag+"/drop", "", 200)
	if log := c.recorded(t, "").Log; log[0].Target != flag || log[1].Target != r.ID || log[2].Target != r.ID {
		t.Error("the record is kept for good, so no nickname belongs there", text(log[:3]))
	}
}

func TestResortBegin(t *testing.T) {
	p := openPark(t, t.TempDir())
	three(t, p.abuse)
	for range mostStrikes {
		if err := p.abuse.failed(p.abuse.reviews()[0].ID, "refused"); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(p.dir, "flags.json")
	if data, _ := os.ReadFile(file); !strings.Contains(string(data), "原文") {
		t.Fatal("the test itself does not work", string(data))
	}
	now := p.clock.Add(mostFlagDays * day)
	r := newResort()
	r.now = func() time.Time { return now }
	if err := r.begin(&store{dir: p.dir}, "", 5*time.Millisecond, day); err != nil {
		t.Fatal(err)
	}
	for wait := time.Now(); ; time.Sleep(5 * time.Millisecond) {
		if data, _ := os.ReadFile(file); !strings.Contains(string(data), "原文") {
			break
		}
		if time.Since(wait) > 5*time.Second {
			t.Fatal("old words are not deleted by themselves")
		}
	}
	if b := r.abuse.book(); len(b.Reviews)+len(b.Flags)+len(b.Paused)+len(b.Findings) != 0 {
		t.Error("nobody looked, and something is left:", text(b))
	}
}

func TestAbuseForget(t *testing.T) {
	p := openPark(t, t.TempDir())
	three(t, p.abuse)
	if err := p.abuse.forget(aiKind, "two"); err != nil {
		t.Fatal(err)
	}
	if b := p.abuse.book(); len(b.Flags) != 2 || len(b.Reviews) != 0 {
		t.Error("the reported one is still there", text(b))
	}
	if err := p.abuse.forget(humanKind, "one"); err != nil || len(p.abuse.book().Flags) != 2 {
		t.Error("somebody else is forgotten", err)
	}
	if err := p.abuse.forget(aiKind, "one"); err != nil || len(p.abuse.book().Flags) != 0 {
		t.Error("the reporter is still there", err)
	}
}
