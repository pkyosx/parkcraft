package main

import (
	"slices"
	"testing"
	"time"
)

func TestChangesSince(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	c := newChanges(now)
	people, ground, summons := []ResidentView{{ID: "a"}, {ID: "b"}, {ID: "c"}}, []Laid{{ID: "duck"}}, []Summons{{ID: "a", Status: "waiting"}}
	ask := func(rev string) ZoneNews {
		return c.since("gate", 1, rev, now, func() ([]ResidentView, []Laid, []Summons) { return slices.Clone(people), ground, summons })
	}
	check := func(what string, news ZoneNews, full bool, residents int, gone ...string) {
		t.Helper()
		if news.Full != full || len(news.Residents) != residents || !slices.Equal(news.Gone, gone) {
			t.Errorf("%s: full %v, %d residents, gone %v", what, news.Full, len(news.Residents), news.Gone)
		}
	}
	first := ask("")
	check("the first answer", first, true, 3)
	now = now.Add(5 * time.Second)
	same := ask(first.Rev)
	check("nothing changed", same, false, 0)
	if same.Rev != first.Rev {
		t.Error("a new revision without a change")
	}
	if len(same.Ground) != 1 {
		t.Error("the page is not told again of what lies on the ground", same.Ground)
	}
	if len(same.Summons) != 1 {
		t.Error("the page is not told again of what is under review", same.Summons)
	}
	people[1].Asleep = true
	now = now.Add(5 * time.Second)
	second := ask(first.Rev)
	check("one fell asleep", second, false, 1)
	people = people[1:]
	now = now.Add(5 * time.Second)
	third := ask(second.Rev)
	check("one left", third, false, 0, "a")
	check("a page two answers behind", ask(first.Rev), false, 1, "a")
	people = append(people, ResidentView{ID: "a"})
	now = now.Add(5 * time.Second)
	check("the one who left is back", ask(third.Rev), false, 1)
	check("a revision of an earlier run", ask("0-1"), true, 3)
	check("a revision that makes no sense", ask("-"), true, 3)
	people = people[:2]
	now = now.Add(time.Second)
	ask("")
	now = now.Add(keptGone + time.Second)
	check("a page that was away too long", ask(third.Rev), true, 2)

	looks := 0
	for range 200 {
		c.since("hearts", 1, "", now, func() ([]ResidentView, []Laid, []Summons) { looks++; return nil, nil, nil })
		now = now.Add(10 * time.Millisecond)
	}
	if looks != 2 {
		t.Error(looks, "looks in two seconds")
	}
}
