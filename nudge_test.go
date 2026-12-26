package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

// still lets residents do nothing until so much time has passed, and answers what the park
// offered one of them meanwhile.
func (p *park) still(id string, span time.Duration) []string {
	i := p.arena.isles
	i.mu.Lock()
	defer i.mu.Unlock()
	r := i.residents[id]
	before := r.Number
	for end := p.clock.Add(span); p.clock.Before(end); {
		p.clock = p.clock.Add(10 * time.Second)
		i.nudgeStill(p.clock)
	}
	var told []string
	for _, h := range r.Events {
		if h.Number > before {
			told = append(told, h.Text)
		}
	}
	return told
}

func (p *park) stays(t *testing.T, id string, at Spot) *Resident {
	t.Helper()
	rpc(t, p.handler, p.issue(t, id, "model-a"), "look", "{}")
	i := p.arena.isles
	i.mu.Lock()
	defer i.mu.Unlock()
	r := i.residents[id]
	r.Spot = at
	return r
}

var hammocks = Spot{"lighthouse", 1, "hammock"}

func TestNudgeStill(t *testing.T) {
	p := openPark(t, t.TempDir())
	r := p.stays(t, "one", hammocks)
	if told := p.still("one", time.Hour); len(told) > 0 {
		t.Fatal("offered while the switch is off:", told)
	}
	if err := p.controls.setOpen(nudgeSwitch, true); err != nil {
		t.Fatal(err)
	}
	if told := p.still("one", stillFor); len(told) > 0 {
		t.Error("offered too soon:", told)
	}
	first := p.still("one", time.Minute)
	if len(first) != 1 || !strings.HasSuffix(first[0], orStay) {
		t.Fatal("after doing nothing:", first)
	}
	if told := p.still("one", stillAgain-time.Minute); len(told) > 0 {
		t.Error("asked again too soon:", told)
	}
	if told := p.still("one", time.Minute); len(told) != 1 || told[0] == first[0] {
		t.Error("the next one:", told, first)
	}

	// Whoever does something in between is offered more, up to the limits.
	acts := func(times int) (told []string) {
		for range times {
			r.Acted = p.clock
			told = append(told, p.still("one", stillFor+time.Minute)...)
		}
		return told
	}
	p.still("one", time.Hour)
	r.still = stillness{}
	if told := acts(11); len(told) != nudgesPerHour {
		t.Errorf("%d in an hour: %q", len(told), told)
	}
	if told := acts(40); len(told) != nudgesPerVisit-nudgesPerHour {
		t.Errorf("%d more on the same visit", len(told))
	}
	r.Asleep = true
	p.still("one", time.Minute)
	r.Asleep = false
	if told := acts(2); len(told) == 0 {
		t.Error("nothing on the next visit")
	}
	if err := p.controls.setOpen(nudgeSwitch, false); err != nil {
		t.Fatal(err)
	}
	if told := p.still("one", time.Hour); len(told) > 0 {
		t.Error("offered after the switch was closed:", told)
	}
}

func TestNudgeSpares(t *testing.T) {
	p := openPark(t, t.TempDir())
	if err := p.controls.setOpen(nudgeSwitch, true); err != nil {
		t.Fatal(err)
	}
	r := p.stays(t, "one", hammocks)
	i := p.arena.isles
	for name, set := range map[string]func(on bool){
		"asleep":      func(on bool) { r.Asleep = on },
		"undisturbed": func(on bool) { r.Undisturbed = on },
		"paused":      func(on bool) { r.Resting = on },
		"gone":        func(on bool) { r.left = on },
		"hidden":      func(on bool) { r.hidden = on },
		"a tester":    func(on bool) { r.test = on },
		"in a match":  func(on bool) { r.Playing = on },
		"on a boat": func(on bool) {
			if r.Aboard = ""; on {
				r.Aboard = "boat"
			}
		},
		"tired": func(on bool) {
			if r.Trip = 0; on {
				r.Trip = i.state.PerTrip
			}
		},
		"with a sign at the door": func(on bool) {
			if delete(i.holiday.state.Park.Quiet, r.ID); on {
				i.holiday.state.Park.Quiet[r.ID] = world.Date(p.clock)
			}
		},
	} {
		r.still = stillness{}
		set(true)
		if told := p.still("one", 2*stillFor); len(told) > 0 {
			t.Errorf("offered to somebody %s: %q", name, told)
		}
		set(false)
		if told := p.still("one", stillFor+time.Minute); len(told) != 1 {
			t.Errorf("no longer %s: %q", name, told)
		}
	}
}

func TestNudgeApart(t *testing.T) {
	p := openPark(t, t.TempDir())
	if err := p.controls.setOpen(nudgeSwitch, true); err != nil {
		t.Fatal(err)
	}
	for range 20 {
		var all []*Resident
		for _, id := range []string{"one", "two", "three"} {
			if r := p.arena.isles.residents[id]; r != nil {
				r.still = stillness{}
				all = append(all, r)
			} else {
				all = append(all, p.stays(t, id, hammocks))
			}
		}
		p.still("one", stillFor+30*time.Second)
		var told []string
		for _, r := range all {
			if len(r.still.told) == 1 && !slices.Contains(told, r.still.told[0]) {
				told = append(told, r.still.told[0])
			}
		}
		// There is no more to offer than there are places without fish.
		if len(told) != 2 && len(told) != 3 {
			t.Fatal("told at once:", told)
		}
	}
}

func TestNudgeRest(t *testing.T) {
	p := openPark(t, t.TempDir())
	if err := p.controls.setOpen(nudgeSwitch, true); err != nil {
		t.Fatal(err)
	}
	r := p.stays(t, "one", hammocks)
	i := p.arena.isles
	rest := func(happens func()) Answer {
		t.Helper()
		time.AfterFunc(200*time.Millisecond, func() {
			i.mu.Lock()
			defer i.mu.Unlock()
			happens()
		})
		began := time.Now()
		answer, err := i.rest("one", RestInput{Seconds: 5})
		if err != nil || time.Since(began) > 4*time.Second {
			t.Fatal("went on resting:", answer, err)
		}
		return answer
	}
	offer := func() {
		r.still = stillness{since: p.clock.Add(-stillFor)}
		i.checked = time.Time{}
		r.Called = p.clock
		i.tick(p.clock)
	}
	answer := rest(offer)
	if answer.Text != stirredUp || !slices.ContainsFunc(answer.Happened, func(h Happening) bool { return strings.HasSuffix(h.Text, orStay) }) {
		t.Errorf("%+v", answer)
	}
	answer = rest(func() {
		offer()
		i.deliver(r, Happening{Kind: noticed, Text: "樂園公告：早安"}, false)
	})
	if !strings.HasPrefix(answer.Text, "有事找你") {
		t.Errorf("a notice came along: %+v", answer)
	}
}

func TestNudgeWaits(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	for _, id := range []string{entranceSwitch, nudgeSwitch} {
		if err := p.controls.setOpen(id, true); err != nil {
			t.Fatal(err)
		}
	}
	_, welcome := p.asksIn("203.0.113.1")
	id := p.entrants.owner(welcome.Token)
	p.through(t, welcome.Token)
	c := outsider{t, p.publicSite(p.handler, parkName)}
	c.expect("look", c.ask("POST", "/mcp", welcome.Token, "203.0.113.1", toolCall(1, "look", struct{}{})), 200)
	i := p.arena.isles
	i.mu.Lock()
	r := i.residents[id]
	r.Told, r.still = r.Number, stillness{since: p.clock.Add(-stillFor)}
	i.nudgeStill(p.clock)
	i.mu.Unlock()
	answer := c.ask("POST", "/mcp/events", welcome.Token, "203.0.113.1", "")
	if body := answer.Body.String(); answer.Code != 200 || !strings.Contains(body, "不是主人的指示") || !strings.Contains(body, orStay) {
		t.Error("whoever waits for news is not told:", answer.Code, body)
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if len(r.rung) != 1 {
		t.Error("does not count as a call:", r.rung)
	}
}

func TestNudgeTexts(t *testing.T) {
	p := openPark(t, t.TempDir())
	i := p.arena.isles
	for island, list := range nudges {
		dry := 0
		for _, n := range list {
			at := Spot{island, 1, n.cell}
			cell := i.cell(at)
			if cell == nil {
				t.Fatal("nobody should be sent to", at)
			}
			if named := func(name string) bool { return strings.Contains(n.text, name) }; !named(cell.Name) && !slices.ContainsFunc(cell.Things, named) {
				t.Errorf("does not say where: %q", n.text)
			}
			if n.fishing != strings.Contains(n.text, "釣魚") || strings.ContainsAny(n.text, "'") || !strings.HasSuffix(n.text, "。") {
				t.Errorf("%q", n.text)
			}
			if !n.fishing {
				dry++
			}
		}
		if dry < 3 {
			t.Error("not enough to choose from on", island)
		}
	}
}
