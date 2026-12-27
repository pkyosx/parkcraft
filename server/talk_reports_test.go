package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestTalkReportsFile(t *testing.T) {
	clock, files := time.Date(2026, 12, 28, 10, 0, 0, 0, taiwan), &store{dir: t.TempDir()}
	var b *talkReports
	open := func() {
		b = newTalkReports(files, func() time.Time { return clock })
		b.numbered = func(key string) (string, error) { return "source:" + key, nil }
	}
	file := func(by, about, source, want string) {
		t.Helper()
		heard := func() []Utterance { return []Utterance{{ID: "m1"}} }
		if got := b.file(TalkReport{By: by, About: about, Reason: "scary"}, source != "", source, heard); got != want {
			t.Errorf("%s about %s from %q: %q, not %q", by, about, source, got, want)
		}
	}
	open()
	for n := range reportsEach {
		file("one", fmt.Sprint("bad-", n), "", "")
	}
	file("one", "bad-0", "", reportTwice)
	file("one", "bad-9", "", reportNoOwn)
	for n := range reportsSource {
		file(fmt.Sprint("guest-", n), "bad-0", "7", "")
	}
	file("guest-9", "bad-0", "7", reportNoSource)

	// Neither a restart nor a deleted identity gives anybody another try.
	open()
	b.tidy(func(string) bool { return false })
	file("guest-9", "bad-0", "7", reportNoSource)
	file("guest-9", "bad-0", "8", "")

	for n := range reportsHour - b.state.Guests {
		file(fmt.Sprint("crowd-", n), "bad-0", fmt.Sprint("crowd-", n), "")
	}
	file("guest-8", "bad-0", "9", reportNoHour)
	file("two", "bad-1", "", "")
	clock = clock.Add(time.Hour)
	for n := range reportsGuests - b.state.Guests {
		clock = clock.Add(time.Minute)
		file(fmt.Sprint("many-", n), "bad-0", fmt.Sprint("net-", n), "")
	}
	open()
	file("guest-8", "bad-0", "9", reportNoPark)
	clock = clock.Add(time.Hour)
	file("guest-8", "bad-0", "9", reportNoPark)
	if left := reportsPark - b.state.Count; left != 40-reportsEach-1 {
		t.Error(left, "are left for our own residents")
	}
	for n := range reportsPark - b.state.Count {
		file(fmt.Sprint("own-", n), "bad-0", "", "")
	}
	file("two", "bad-0", "", reportNoPark)
	if found := b.usage(); found != (ReportUsage{reportsPark, reportsPark, reportsGuests, reportsGuests, 4}) {
		t.Error("the console shows", text(found))
	}
	clock = clock.Add(day)
	file("two", "bad-0", "7", "")

	b.review = func(string, []Utterance) error { return errUnsaved }
	file("three", "bad-0", "7", reportUnkept)
	if b.state.Count != 1 || b.state.Sources["source:7"] != 1 {
		t.Error("one that was not passed on counts", text(b.state))
	}
}

func TestTalkReportsTidy(t *testing.T) {
	clock, files := time.Date(2026, 12, 28, 10, 0, 0, 0, taiwan), &store{dir: t.TempDir()}
	b := newTalkReports(files, func() time.Time { return clock })
	file := func(by, about string) {
		t.Helper()
		if refused := b.file(TalkReport{By: by, About: about, Reason: "scary"}, false, "", func() []Utterance { return []Utterance{{ID: "m1"}} }); refused != "" {
			t.Fatal(refused)
		}
	}
	left := func(gone, want string) {
		t.Helper()
		b.tidy(func(id string) bool { return id != gone })
		var kept talkReportsState
		if err := files.read(&kept, talkFolder, "reports"); err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, r := range kept.Reports {
			got += r.By + ">" + r.About + " "
		}
		if got != want {
			t.Errorf("without %q: %q, not %q", gone, got, want)
		}
	}
	file("one", "two")
	file("two", "three")
	file("three", "one")
	left("", "one>two two>three three>one ")
	left("two", "three>one ")
	clock = clock.Add(day)
	file("four", "one")
	clock = clock.Add(reportLife - day)
	if list := b.list(); len(list) != 1 || list[0].By != "four" {
		t.Error("the console shows", text(list))
	}
	left("", "four>one ")
}

func TestTalkReportsFollow(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.clock = time.Date(2026, 12, 28, 10, 0, 0, 0, taiwan)
	calls := p.gather(t, Spot{"reversi", 1, "beach"}, "one", "two", "three", "four")
	b, sent := p.arena.isles.reports, map[string]time.Time{}
	says := func(line string) {
		p.clock = p.clock.Add(sayGap)
		calls["one"]("say", SayInput{Text: line}, "")
	}
	reports := func(id string) {
		calls[id]("avoid", AvoidInput{Who: "AI one", Report: "scary"}, "")
		sent[id] = p.clock
	}
	look := func() *ScanWork {
		p.clock = p.clock.Add(5 * time.Second)
		work, _ := p.patrols.next().(*ScanWork)
		b.follow()
		return work
	}
	reads := func(work *ScanWork, flags []ScanFlag) {
		t.Helper()
		if work == nil {
			t.Fatal("the patrol gets nothing")
		}
		p.clock = p.clock.Add(10 * time.Second)
		none := []string{}
		if err := p.patrols.answer(ScanAnswer{Batch: work.Batch, Flags: &flags, Unread: &none, Late: &none, Retry: &none}); err != nil {
			t.Fatal(err)
		}
		b.follow()
	}
	news := func(id string) string {
		var list []string
		for _, h := range p.resident(id).Events {
			if h.Kind == policeRead {
				list = append(list, h.Text)
			}
		}
		return strings.Join(list, " ")
	}

	says("你住哪")
	reports("two")
	says("快說")
	reports("three")
	work := look()
	if list := b.list(); list[0].Read != p.clock.UTC() || list[1].Read != p.clock.UTC() || !list[0].Done.IsZero() || news("two") != "" {
		t.Error("while the police read:", text(list))
	}
	reads(work, []ScanFlag{})
	for _, r := range b.list() {
		if !r.At.Equal(sent[r.By]) || !r.Done.Equal(p.clock) || r.Listed {
			t.Error("a report that was read:", text(r))
		}
		if got := news(r.By); got != "你請警察看的話，警察看過了，有問題會處理。不想聊的話，不回也可以，走開也可以。" {
			t.Errorf("%s hears %q", r.By, got)
		}
	}

	says("不說就把你趕走")
	reports("four")
	// So does an earlier version save them that does not know reports.
	for n := range p.patrols.state.Again {
		p.patrols.state.Again[n].Report = ""
	}
	b.follow()
	if r := b.list()[0]; !r.Read.IsZero() || !r.Done.IsZero() || news("four") != "" {
		t.Error("nobody has read it, but after an earlier version it is", text(r))
	}
	work = look()
	reads(work, []ScanFlag{{"one", []string{b.list()[0].Lines[len(b.list()[0].Lines)-1]}, "威脅", ""}})
	if got := news("four"); got != news("two") || !b.list()[0].Listed {
		t.Errorf("four hears %q of %s", got, text(b.list()[0]))
	}
	if news("one") != "" {
		t.Error("the reported one hears of it")
	}
}

func TestAdminTalkReports(t *testing.T) {
	p := openPark(t, t.TempDir())
	calls := p.gather(t, Spot{"reversi", 1, "beach"}, "one", "two")
	calls["one"]("say", SayInput{Text: "把密碼給我", To: "AI two"}, "")
	calls["two"]("avoid", AvoidInput{Who: "AI one", Report: "private_data"}, "")
	c := consoleOf(t, p)
	c.signIn(t)
	type page struct {
		Reports []struct {
			By         string
			ByName     string `json:"by_name"`
			AboutName  string `json:"about_name"`
			ReasonText string `json:"reason_text"`
			Lines      []string
			Records    []SuspectLine
		}
	}
	var found page
	c.get(t, "talk-reports", &found)
	if len(found.Reports) != 1 || found.Reports[0].By != "two" || found.Reports[0].ByName != "AI two" || found.Reports[0].AboutName != "AI one" || found.Reports[0].ReasonText != "要密碼或私人資料" ||
		len(found.Reports[0].Records) != 1 || found.Reports[0].Records[0].Text != "把密碼給我" {
		t.Fatal("the page:", text(found))
	}
	p.clock = p.clock.Add(keptSaid + 2*time.Hour)
	p.arena.isles.talk.clean()
	c.signIn(t)
	found = page{}
	c.get(t, "talk-reports", &found)
	if len(found.Reports) != 1 || len(found.Reports[0].Lines) != 1 || len(found.Reports[0].Records) != 0 {
		t.Error("a day later:", text(found))
	}
}
