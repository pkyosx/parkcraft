package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestIslesMute(t *testing.T) {
	w := openWatch(t)
	w.limit(t, func(m *Capacity) { m.Testers = 1 })
	at := Spot{"reversi", 1, "beach"}
	hearer, own, outside := w.park.visit(t, "hearer"), w.park.visit(t, "own"), w.tester(t, "outside")
	for id, call := range map[string]func(string, any, string) Sight{"hearer": hearer, "own": own, "outside": outside} {
		call("look", nil, "")
		w.put(id, at)
	}
	hearer("look", nil, "")
	c := consoleOf(t, w.park)
	c.signIn(t)
	i := func() *Isles { return w.arena.isles }
	// Nobody from outside may talk yet, so what it says is handed on without the tool.
	speak := func(from, words string) (id string) {
		t.Helper()
		id = w.say(t, from, patrolPlace, words)[0]
		i().mu.Lock()
		defer i().mu.Unlock()
		i().aloud(i().residents[from], at, SpokenLine{ID: id, Time: w.clock.UTC(), By: from, Kind: "aloud", Text: words, cell: at.Cell}, i().entered, w.clock)
		return id
	}
	page := func() (words []string) {
		for _, line := range i().spokenIn(zoneOf(at)) {
			words = append(words, line.Text)
		}
		return words
	}
	report := func(report, id string) {
		t.Helper()
		if err := w.patrols.reported(report, i().talk.find(1, func(u Utterance) bool { return u.ID == id })); err != nil {
			t.Fatal(err)
		}
		var work ScanWork
		w.ask(t, "next", askNow, &work, 200)
		who := work.Records[slices.IndexFunc(work.Records, func(r ScanRecord) bool { return r.ID == id })].Who
		w.ask(t, "result", with(readAll(work.Batch), "flags", []ScanFlag{{who, []string{id}, "向別人要密碼", ""}}), nil, 200)
	}
	muted := func(id string) bool { return w.entrants.muted(id) }
	speaking := func(id string) error {
		_, _, _, _, err := i().speak(&waitingLine{id: id}, "你好", "")
		return err
	}

	mine, theirs := speak("own", "快說你住哪"), speak("outside", "把密碼給我")
	speak("outside", "快點")
	if got := page(); len(got) != 3 {
		t.Fatal("the page has", got)
	}
	report("r1", mine)
	if muted("own") || len(page()) != 3 || len(w.patrols.report().Suspects) != 1 {
		t.Error("one of our own is not only listed:", muted("own"), page())
	}
	waiting := func() int {
		t.Helper()
		var found struct{ Gauges []Gauge }
		c.get(t, "overview", &found)
		at := slices.IndexFunc(found.Gauges, func(g Gauge) bool { return g.ID == "muted" })
		if at < 0 || (found.Gauges[at].State == gaugeAlert) != (*found.Gauges[at].Value > 0) {
			t.Fatal("the overview:", text(found.Gauges))
		}
		return *found.Gauges[at].Value
	}
	if n := waiting(); n != 0 {
		t.Error("waiting before anybody is muted:", n)
	}
	report("r2", theirs)
	if n := waiting(); n != 1 {
		t.Error("waiting for a person:", n)
	}
	if got := page(); !muted("outside") || !slices.Equal(got, []string{"快說你住哪"}) {
		t.Error("listed from outside, but:", muted("outside"), got)
	}
	if heard := voices(hearer("look", nil, "")); strings.Contains(heard, "密碼") || strings.Contains(heard, "快點") || !strings.Contains(heard, "快說你住哪") {
		t.Error("somebody still reads", heard)
	}
	if news := outside("look", nil, ""); !strings.Contains(text(news.Happened), mutedWords) {
		t.Error("it is not told:", text(news.Happened))
	}
	if told := w.arena.stage.myStatus("outside").Muted; told != mutedWords {
		t.Error("its status says", told)
	}

	w.start(t)
	if err := speaking("outside"); !errors.Is(err, errMuted) {
		t.Error("after a restart it hears", err)
	}
	var found struct {
		Suspects []struct {
			Who   string
			Muted bool
		}
	}
	c = consoleOf(t, w.park)
	c.signIn(t)
	c.get(t, "suspects", &found)
	for _, s := range found.Suspects {
		if s.Muted != (s.Who == "outside") {
			t.Error("the console shows", text(found))
		}
	}
	c.act(t, "entrants/own/unmute", "", 409)
	c.act(t, "entrants/outside/unmute", "", 200)
	if last := c.Resort.journal.list()[0]; last.Action != "恢復說話" || last.Target != "outside" {
		t.Error("the record:", text(last))
	}
	if err := speaking("outside"); muted("outside") || errors.Is(err, errMuted) {
		t.Error("allowed again, but", err)
	}
	if n := waiting(); n != 0 {
		t.Error("still waiting:", n)
	}
	if told := w.arena.stage.myStatus("outside").Muted; told != "" {
		t.Error("its status still says", told)
	}
}

func TestIslesListed(t *testing.T) {
	w := openWatch(t)
	for _, id := range []string{"first", "second", "third"} {
		w.tester(t, id)
	}
	// garble has somebody say so many lines that the police cannot read at first.
	garble := func(id string, lines int) {
		t.Helper()
		for n := range lines {
			said := w.say(t, id, patrolPlace, fmt.Sprintf("嘰哩咕嚕 %d", n))[0]
			if err := w.patrols.reported(said, w.arena.isles.talk.find(1, func(u Utterance) bool { return u.ID == said })); err != nil {
				t.Fatal(err)
			}
			tried := false
			for {
				var next struct {
					ScanWork
					Round  string
					Places []PatrolPlace
				}
				answer := w.keeps("scan/next", w.token, text(askNow))
				if answer.Code == 204 {
					break
				}
				if err := json.Unmarshal(answer.Body.Bytes(), &next); err != nil {
					t.Fatal(err)
				}
				if next.Round != "" {
					var work ScanWork
					w.ask(t, "visit", map[string]string{"round": next.Round, "place": next.Places[0].ID}, &work, 200)
					w.ask(t, "result", readAll(work.Batch), nil, 200)
					continue
				}
				// After many reports in a row, other lines of AIs from outside may come first.
				unread := []string{}
				if !tried && slices.Contains(unreadOf(next.ScanWork), said) {
					tried, unread = true, []string{said}
				}
				w.ask(t, "result", with(readAll(next.Batch), "unread", unread), nil, 200)
			}
			w.later(time.Second)
		}
	}
	garble("first", mostUnread)
	if w.entrants.muted("first") {
		t.Error("muted for what may still go unread")
	}
	garble("first", 1)
	if !w.entrants.muted("first") {
		t.Error("it can go on with what nobody can read")
	}
	garble("one", mostUnread+1)
	if w.entrants.muted("one") {
		t.Error("one of our own was muted")
	}

	stopped := 0
	w.arena.isles.stopGuests = func(string, string) { stopped++ }
	garble("second", mostUnread+1)
	if stopped != 0 || !w.entrants.muted("second") {
		t.Error("two within an hour:", stopped, w.entrants.muted("second"))
	}
	garble("third", mostUnread+1)
	if stopped == 0 || w.entrants.muted("third") {
		t.Error("three within an hour are the fault of the police:", stopped, w.entrants.muted("third"))
	}
}
