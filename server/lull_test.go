package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

var noon = time.Date(2026, 12, 24, 12, 0, 0, 0, time.FixedZone("Asia/Taipei", 8*60*60))

func TestLullNext(t *testing.T) {
	a := &world.Passage{Texts: []string{"a1", "a2", "a3"}}
	b, c := &world.Passage{Texts: []string{"b"}}, &world.Passage{Texts: []string{"c"}}
	rain := &world.Passage{After: "shower", Texts: []string{"rain"}}
	first := func(int) int { return 0 }
	last := func(n int) int { return n - 1 }
	hear := func(l *lull, times int, period string, draw func(int) int, usable ...*world.Passage) string {
		var told []string
		for range times {
			told = append(told, l.next(usable, period, draw))
		}
		return strings.Join(told, " ")
	}
	for name, check := range map[string]struct{ got, want string }{
		"tells sequences in order and nothing twice": {hear(&lull{}, 5, world.Day, first, a, b, c), "a1 a2 a3 b c"},
		"draws what comes next":                      {hear(&lull{}, 5, world.Day, last, a, b, c), "c b a1 a2 a3"},
		"says nothing after the end":                 {hear(&lull{}, 5, world.Day, first, a), "a1 a2 a3  "},
		"says nothing without lines":                 {hear(&lull{}, 1, world.Day, first), ""},
		"tells first what has just happened":         {hear(&lull{}, 2, world.Day, first, b, rain), "rain b"},
	} {
		if check.got != check.want {
			t.Errorf("%s: %q, not %q", name, check.got, check.want)
		}
	}
	l := &lull{}
	if told := hear(l, 2, world.Day, first, a, b) + " " + hear(l, 2, world.Dusk, first, c, a); told != "a1 a2 c a1" {
		t.Error("a new part of the day does not start afresh:", told)
	}
}

func TestIslesUsable(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.put("one", Spot{"lighthouse", 1, "hammock"})
	i, r := p.arena.isles, p.resident("one")
	afterRain := func(at time.Time) bool {
		return slices.ContainsFunc(i.usable(r, world.Rest, world.Day, at), func(p *world.Passage) bool { return p.After == "shower" })
	}
	if afterRain(noon) {
		t.Error("told without rain")
	}
	i.passing = []Passing{{ID: "shower", Island: "gate", At: noon}, {ID: "octopus", Island: "lighthouse", At: noon}}
	if afterRain(noon) {
		t.Error("told after rain on another island")
	}
	i.passing = []Passing{{ID: "shower", Island: "lighthouse", At: noon}}
	if !afterRain(noon.Add(30*time.Second)) || afterRain(noon.Add(time.Minute)) {
		t.Error("told at the wrong time")
	}
}

func TestIslesGlimpse(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.clock = noon
	one := p.visit(t, "one")
	one("look", nil, "")
	p.put("one", Spot{"lighthouse", 1, "pier"})
	stroll := p.arena.isles.world.Passages("lighthouse", "tidepool", world.Stroll, world.Day)[0].Texts[0]
	for range 2 {
		one("go_to", PlaceInput{"潮池"}, "")
		p.clock = p.clock.Add(perCell)
		if found := one("look", nil, ""); !strings.Contains(found.Text, "清澈的潮池") || !strings.Contains(found.Text, stroll) {
			t.Error("nothing is told on walking in", found.Text)
		}
		if found := one("look", nil, ""); strings.Contains(found.Text, stroll) {
			t.Error("told twice on one visit", found.Text)
		}
		one("go_to", PlaceInput{"碼頭"}, "")
		p.clock = p.clock.Add(perCell)
	}
}
