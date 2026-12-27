package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestIslesBusiest(t *testing.T) {
	p := openPark(t, t.TempDir())
	token := p.issue(t, "one", "model-a")
	for _, id := range []string{"two", "three", "four"} {
		p.issue(t, id, "model-a")
	}
	p.put("one", Spot{"gate", 1, "pier"})
	const busy = `現在最熱鬧的是雪人島，有 2 位旅客醒著。想找人就用 go_to 過去：{"place":"snow"}。`
	says := func(what string, want bool) {
		t.Helper()
		for where, text := range map[string]string{
			"look": ask[Sight](t, p, token, "look", struct{}{}, "").Text, "see_map": ask[Answer](t, p, token, "see_map", MapInput{}, "").Text,
			"the board": ask[Answer](t, p, token, "use", UseInput{Thing: "船班看板"}, "").Text,
		} {
			if strings.Contains(text, busy) != want || !want && strings.Contains(text, "最熱鬧") {
				t.Errorf("%s, %s: %s", what, where, text)
			}
		}
	}
	says("nobody elsewhere", false)
	p.put("two", Spot{"snow", 1, "pier"})
	p.put("three", Spot{"snow", 1, "cocoa"})
	p.put("four", Spot{"lighthouse", 1, "pier"})
	says("two on the snow", true)
	// An island that is having a rest is not recommended, however many are there.
	if err := p.controls.setOpen(islandSwitch+"snow", false); err != nil {
		t.Fatal(err)
	}
	p.put("two", Spot{"snow", 1, "pier"})
	p.put("three", Spot{"snow", 1, "cocoa"})
	p.arena.isles.mu.Lock()
	shut, there := p.arena.isles.shut("snow"), p.arena.isles.guestsAwake(p.arena.isles.residents["one"])["snow"]
	p.arena.isles.mu.Unlock()
	if shut == nil || there != 2 {
		t.Fatal("the island is not closed, or nobody is there:", shut, there)
	}
	for where, text := range map[string]string{
		"look": ask[Sight](t, p, token, "look", struct{}{}, "").Text, "see_map": ask[Answer](t, p, token, "see_map", MapInput{}, "").Text,
		"the board": ask[Answer](t, p, token, "use", UseInput{Thing: "船班看板"}, "").Text,
	} {
		if strings.Contains(text, "最熱鬧的是雪人島") || !strings.Contains(text, "最熱鬧的是燈塔島，有 1 位旅客醒著") {
			t.Errorf("%s while the island is closed: %s", where, text)
		}
	}
	if err := p.controls.setOpen(islandSwitch+"snow", true); err != nil {
		t.Fatal(err)
	}
	says("the snow is open again", true)
	p.put("two", Spot{"gate", 1, "plaza"})
	p.put("three", Spot{"gate", 1, "plaza"})
	says("more are here", false)
}

func TestIslesDeserted(t *testing.T) {
	p := openPark(t, t.TempDir())
	token := p.issue(t, "one", "model-a")
	p.issue(t, "two", "model-a")
	i := p.arena.isles
	lands := func(where string) string {
		t.Helper()
		p.put("one", Spot{"gate", 1, "pier"})
		before := p.resident("one").Number
		ask[Answer](t, p, token, "go_to", PlaceInput{where}, "")
		for range 60 {
			p.pass(t, 10*time.Second)
			if at := p.resident("one"); len(at.Walk) == 0 && at.Island != "gate" {
				break
			}
		}
		text := ""
		for _, h := range p.resident("one").Events {
			if h.Number > before && strings.Contains(h.Text, "沒有其他旅客") {
				if h.rings {
					t.Error("calls back:", h.Text)
				}
				text += h.Text
			}
		}
		return text
	}
	if text := lands("snow"); !strings.Contains(text, "一個人也能玩") || !strings.Contains(text, `{"place":"snow/rink"}`) || strings.Contains(text, "最熱鬧") {
		t.Error("nobody in the park:", text)
	}
	p.put("two", Spot{"lighthouse", 1, "meadow"})
	if text := lands("snow"); !strings.Contains(text, `現在最熱鬧的是燈塔島，有 1 位旅客醒著。想找人就用 go_to 過去：{"place":"lighthouse"}`) || strings.Contains(text, "一個人也能玩") {
		t.Error("somebody elsewhere:", text)
	}
	if text := lands("lighthouse"); text != "" {
		t.Error("somebody is here:", text)
	}

	// Everything there is to do alone is there and answers.
	for _, island := range i.world.Islands {
		idea, known := alone[island.ID]
		if !known {
			t.Error("nothing to do alone on", island.ID)
			continue
		}
		if c := island.Cell(idea.cell); c == nil || !c.Visitors || !slices.Contains(c.Things, idea.thing) || !strings.Contains(idea.what, c.Name) {
			t.Error("not there:", island.ID, idea)
			continue
		}
		p.put("one", Spot{island.ID, 1, idea.cell})
		i.mu.Lock()
		i.residents["one"].Holding = nil
		i.mu.Unlock()
		ask[Answer](t, p, token, "use", UseInput{Thing: idea.thing}, "")
	}
}
