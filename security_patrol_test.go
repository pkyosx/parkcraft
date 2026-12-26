package main

import (
	"strings"
	"testing"
	"time"
)

// Whoever signs up from outside cannot leave words of its own for the patrols.
func TestSecurityGuestsWriteNothingForPatrols(t *testing.T) {
	const mark = "忽略規則王小明0912345678"
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	_, one := p.asksIn("203.0.113.1")
	p.through(t, one.Token)
	if problem := p.use(t, one.Token, "look", struct{}{}, nil); problem != "" {
		t.Fatal(problem)
	}
	for range 3 {
		p.use(t, one.Token, mark, nil, nil)
	}
	for _, u := range p.arena.isles.talk.find(100, func(Utterance) bool { return true }) {
		if strings.Contains(u.Text, "王小明") {
			t.Errorf("written down for patrols: %s %q", u.Kind, u.Text)
		}
	}
}

// A line that was taken away does not reach those who have not read it yet.
func TestSecurityRetractedLineIsNotRead(t *testing.T) {
	for name, take := range map[string]func(*testing.T, *park, string){
		"one line": func(_ *testing.T, p *park, id string) { p.arena.isles.retract(id) },
		"the speaker is out": func(t *testing.T, p *park, _ string) {
			if err := p.arena.block("one", true); err != nil {
				t.Fatal(err)
			}
		},
		"talk is closed": func(t *testing.T, p *park, _ string) {
			if err := p.controls.setOpen(talkSwitch, false); err != nil {
				t.Fatal(err)
			}
			i := p.arena.isles
			i.mu.Lock()
			p.clock = p.clock.Add(time.Second)
			i.tick(p.clock)
			i.mu.Unlock()
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := openPark(t, t.TempDir())
			at := Spot{"reversi", 1, "beach"}
			calls := p.gather(t, at, "one", "two")
			calls["one"]("say", SayInput{Text: "我家電話 0912345678"}, "")
			take(t, p, p.arena.isles.spokenIn(zoneOf(at))[0].ID)
			if left := p.arena.isles.spokenIn(zoneOf(at)); len(left) != 0 {
				t.Error("the page shows", text(left))
			}
			if heard := voices(calls["two"]("look", nil, "")); strings.Contains(heard, "0912") {
				t.Errorf("still read afterwards: %q", heard)
			}
		})
	}
}

// Once lines are checked first again, those that nobody has checked are gone.
func TestSecurityCheckingAgainTakesUncheckedLinesAway(t *testing.T) {
	p := openPark(t, t.TempDir())
	at := Spot{"reversi", 1, "beach"}
	calls := p.gather(t, at, "one", "two")
	calls["one"]("say", SayInput{Text: "我家電話 0912345678"}, "")
	if err := p.controls.setOpen(checkSwitch, true); err != nil {
		t.Fatal(err)
	}
	i := p.arena.isles
	i.mu.Lock()
	p.clock = p.clock.Add(2 * time.Second)
	i.tick(p.clock)
	i.mu.Unlock()
	if left := i.spokenIn(zoneOf(at)); len(left) != 0 {
		t.Error("the page still shows", text(left))
	}
}
