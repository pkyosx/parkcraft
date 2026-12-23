package main

import (
	"testing"
	"time"
)

func TestStageForesee(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	p.pass(t, 20*time.Second)
	if s.on[1] == nil || s.on[1].Status != playing {
		t.Fatal("no exhibition is on")
	}
	p.enter(t, "one", "reversi")
	told := *p.status("one").Starts
	p.wait(t, "one", playing)
	if late := s.showOf("one").Start.Sub(told); late.Abs() > 15*time.Second {
		t.Error("the match starts", late, "after the time that was told")
	}
	p.wait(t, "one", idle)

	// Two can play next; the third is not promised anything.
	for _, id := range []string{"two", "three", "four"} {
		p.enter(t, id, "reversi")
	}
	for id, want := range map[string]bool{"two": true, "three": true, "four": false} {
		if found := p.status(id); (found.Starts != nil) != want || (found.Wait != nil) != want {
			t.Error(id, text(found))
		}
	}
}
