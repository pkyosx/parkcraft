package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func (p *park) historyOn(t *testing.T) {
	t.Helper()
	// Gatherings would come in between by the clock, also when one is announced only once.
	for id, open := range map[string]bool{pastSwitch: true, gatheringSwitch: false} {
		if err := p.controls.setOpen(id, open); err != nil {
			t.Fatal(err)
		}
	}
	p.newsOn(t)
}

func (p *park) recalls(span time.Duration) {
	p.tell(span)
	p.recall()
}

func (p *park) told(t *testing.T) (texts []string) {
	t.Helper()
	p.clock = p.clock.Add(time.Second)
	var page PastPage
	if code := p.fetch("/api/news", &page); code != 200 {
		t.Fatal("the history is answered with", code)
	}
	for _, v := range page.News {
		texts = append(texts, v.Text)
	}
	return texts
}

func (p *park) expectTold(t *testing.T, when string, want ...string) {
	t.Helper()
	if got := p.told(t); !slices.Equal(got, want) {
		t.Errorf("%s: %q, not %q", when, got, want)
	}
}

func TestPastNewsRemember(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(9, 0)
	p.historyOn(t)
	announce := func(words string) {
		t.Helper()
		if err := p.controls.announce(words, 1); err != nil {
			t.Fatal(err)
		}
		p.recalls(time.Minute)
	}
	announce("第一則 {}")
	announce("第二則")
	p.expectTold(t, "a new notice took the place of the first", "第二則", "第一則 {}")
	p.recalls(2 * time.Hour)
	p.expectTold(t, "both are over", "第二則", "第一則 {}")
	announce("寫錯了")
	if err := p.controls.withdraw(); err != nil {
		t.Fatal(err)
	}
	p.recalls(time.Second)
	p.expectTold(t, "the last was withdrawn", "第二則", "第一則 {}")

	later := p.news("later", 10*time.Minute)
	later.Island, later.Cell, later.Zone = "hearts", "pier", 1
	if err := p.bulletins.post(later); err != nil {
		t.Fatal(err)
	}
	p.recalls(time.Second)
	p.expectTold(t, "it has not begun", "第二則", "第一則 {}")
	p.recalls(10 * time.Minute)
	p.expectTold(t, "it has begun", "有事 later", "第二則", "第一則 {}")
	p.recalls(2 * time.Hour)
	p.start(t)
	p.expectTold(t, "after a restart", "有事 later", "第二則", "第一則 {}")
	if v := p.history()[0]; v.Island != "hearts" || v.Cell != "pier" || v.Zone != 1 || !v.At.Equal(later.Starts) {
		t.Error("the place and the time:", text(v))
	}
	if err := p.controls.setOpen(islandSwitch+"hearts", false); err != nil {
		t.Fatal(err)
	}
	p.clock = p.clock.Add(time.Second)
	if v := p.history()[0]; v.Island != "" || v.Cell != "" || v.Zone != 0 {
		t.Error("one can still go to a closed island:", text(v))
	}
	wrong := p.news("wrong", 0)
	if err := p.bulletins.post(wrong); err != nil {
		t.Fatal(err)
	}
	p.recalls(time.Second)
	if _, err := p.bulletins.withdraw("wrong"); err != nil {
		t.Fatal(err)
	}
	p.recalls(time.Second)
	p.expectTold(t, "a bulletin was withdrawn", "有事 later", "第二則", "第一則 {}")

	if err := p.controls.setOpen(pastSwitch, false); err != nil {
		t.Fatal(err)
	}
	p.expectTold(t, "while it is closed")
	if err := p.controls.setOpen(pastSwitch, true); err != nil {
		t.Fatal(err)
	}
	var many []PastNews
	for n := range keptPast + 5 {
		many = append(many, PastNews{ID: fmt.Sprint("n", n), Kind: "test", Text: fmt.Sprint(n), At: p.clock, Ends: p.clock})
	}
	if err := p.past.remember(many, nil); err != nil || len(p.past.list) != keptPast || p.past.list[keptPast-1].Text != fmt.Sprint(keptPast+4) {
		t.Error("kept:", len(p.past.list), err)
	}
	p.clock = p.clock.Add(pastFor)
	p.recall()
	if len(p.past.list) != 0 {
		t.Error("kept too long:", len(p.past.list))
	}
}

func TestResortHistory(t *testing.T) {
	const crime = "違反園規：騙取憑證或個資，要在靜靜小屋待 24 小時"
	const unnamedCrime, both = "一位 AI " + crime, "「AI one」、「AI two」來了"
	open := func(t *testing.T) *park {
		t.Helper()
		p := openPark(t, t.TempDir())
		p.at(9, 0)
		p.issue(t, "one", "model-a")
		p.issue(t, "two", "model-a")
		p.historyOn(t)
		return p
	}
	convict := func(t *testing.T, p *park) string {
		t.Helper()
		k := p.imprison(t, "two")
		if err := p.tellVerdict("t1", "two", "credentials", p.clock.Add(24*time.Hour)); err != nil {
			t.Fatal(err)
		}
		p.recalls(time.Second)
		p.expectTold(t, "in jail", "「AI two」"+crime)
		p.recalls(2 * time.Hour)
		p.expectTold(t, "in jail, after the bulletin is over", "「AI two」"+crime)
		return k
	}
	nameless := func(t *testing.T, p *park, want ...string) {
		t.Helper()
		look := func(when string) {
			t.Helper()
			p.expectTold(t, when, want...)
			for _, v := range p.history() {
				if len(v.People) != 0 {
					t.Error(when, "there is still an ID:", text(v))
				}
			}
		}
		look("before a restart")
		p.start(t)
		look("after a restart")
	}
	gone := func(t *testing.T, p *park) {
		t.Helper()
		if kept := text(p.past.list); strings.Contains(kept, "two") {
			t.Error("the ID is still saved:", kept)
		}
	}

	t.Run("names those who are told about, but not where they are", func(t *testing.T) {
		p := open(t)
		n := p.news("both", 0)
		n.Text, n.People = "{}、{}來了", []string{"one", "two"}
		if err := p.bulletins.post(n); err != nil {
			t.Fatal(err)
		}
		p.recalls(time.Second)
		p.expectTold(t, "with names", both)
		if people := p.history()[0].People; !slices.Equal(people, []NewsPerson{{"one", 1, 7, "away", ""}, {"two", 10, 16, "away", ""}}) {
			t.Error(text(people))
		}
		for _, id := range []string{"one", "two"} {
			if err := p.arena.block(id, true); err != nil {
				t.Fatal(err)
			}
		}
		nameless(t, p, "一位 AI、一位 AI 來了")
	})
	t.Run("does not name who is not in jail", func(t *testing.T) {
		p := open(t)
		if err := p.tellVerdict("t1", "two", "credentials", p.clock.Add(24*time.Hour)); err != nil {
			t.Fatal(err)
		}
		p.recalls(time.Second)
		nameless(t, p, unnamedCrime)
		gone(t, p)
	})
	t.Run("forgets the name of who was let go", func(t *testing.T) {
		p := open(t)
		p.letGo(t, convict(t, p))
		p.expectTold(t, "before it is noted", unnamedCrime)
		p.recalls(time.Second)
		nameless(t, p, unnamedCrime)
		gone(t, p)
		p.imprison(t, "two")
		p.recalls(time.Second)
		nameless(t, p, unnamedCrime)
	})
	t.Run("forgets the name when the time in jail is over", func(t *testing.T) {
		p := open(t)
		until := p.clock.Add(24 * time.Hour)
		if _, err := p.cases.open(Case{Subject: Party{aiKind, "two", "AI two"}, Origin: "scan", Rule: "credentials", Charge: "罪狀原文", Reason: "x", Judge: "x", Evidence: []Utterance{{ID: "u1"}}, Until: until}, nil); err != nil {
			t.Fatal(err)
		}
		if err := p.tellVerdict("t1", "two", "credentials", until); err != nil {
			t.Fatal(err)
		}
		p.recalls(time.Second)
		p.expectTold(t, "in jail", "「AI two」"+crime)
		p.recalls(24 * time.Hour)
		nameless(t, p, unnamedCrime)
		gone(t, p)
	})
	t.Run("forgets the name when the verdict is taken back", func(t *testing.T) {
		p := open(t)
		convict(t, p)
		_, _ = p.bulletins.withdraw("verdict-t1")
		nameless(t, p, unnamedCrime)
		gone(t, p)
	})
	t.Run("forgets the name an hour after somebody was cleared", func(t *testing.T) {
		p := open(t)
		p.letGo(t, convict(t, p))
		if err := p.tellCleared("t1", "two"); err != nil {
			t.Fatal(err)
		}
		p.recalls(time.Second)
		p.expectTold(t, "cleared", "「AI two」改判無罪，已還清白", unnamedCrime)
		p.recalls(newsShown)
		nameless(t, p, "一位 AI 改判無罪，已還清白", unnamedCrime)
		gone(t, p)
	})
	t.Run("does not name who is blocked", func(t *testing.T) {
		p := open(t)
		convict(t, p)
		if err := p.arena.block("two", true); err != nil {
			t.Fatal(err)
		}
		nameless(t, p, unnamedCrime)
	})
}

func TestStagePastResults(t *testing.T) {
	p := openPark(t, t.TempDir())
	// At nine in the evening the leaders of the day are told as well.
	p.at(9, 0)
	p.historyOn(t)
	show := p.playing(t)
	if list := p.arena.stage.pastResults(); len(list) != 0 {
		t.Error("told before the end:", text(list))
	}
	p.wait(t, "one", idle)
	p.clock = p.clock.Add(time.Second)
	// By the real time of day a gathering may be on as well.
	list := slices.DeleteFunc(p.history(), func(told PastView) bool { return told.Kind == gatheringNews })
	if len(list) != 1 || list[0].Kind != matchNews || list[0].Match != show.ID || list[0].Island != "reversi" || !list[0].At.Equal(show.Ended) {
		t.Fatal(text(list))
	}
	for _, player := range p.arena.stage.players(show) {
		if !strings.Contains(list[0].Text, player.Name) {
			t.Error(player.Name, "is missing in", list[0].Text)
		}
	}
}

func TestPastPageOf(t *testing.T) {
	at := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	var list []PastView
	for n := range 2*pastPage + 1 {
		// Two at a time have the same time.
		list = append(list, PastView{ID: fmt.Sprintf("n%03d", 999-n), At: at.Add(-time.Duration(n/2) * time.Minute)})
	}
	var seen []string
	pages, before := 0, ""
	for {
		page := pastPageOf(list, before)
		for _, v := range page.News {
			seen = append(seen, v.ID)
		}
		pages++
		if before = page.Next; before == "" || pages > 5 {
			break
		}
	}
	if pages != 3 || len(seen) != len(list) || seen[len(seen)-1] != list[len(list)-1].ID {
		t.Error(pages, "pages with", len(seen))
	}
	for _, nonsense := range []string{"x", ".", "1.", "-5.n"} {
		if page := pastPageOf(list, nonsense); page.News == nil {
			t.Error(nonsense, "gives no list")
		}
	}
}
