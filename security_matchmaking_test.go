package main

import (
	"fmt"
	"testing"
	"time"
)

// Challenges need no queue. However many are booked, whoever joined the ordinary
// queue plays as soon as a match of usual length is over.
func TestSecurityChallengesDoNotHoldUpTheQueue(t *testing.T) {
	waited := func(challengers int) time.Duration {
		p := openPark(t, t.TempDir())
		p.pass(t, (usualNotice+10)*time.Second)
		for n := range challengers {
			id := fmt.Sprintf("c%d", n)
			token := p.arrive(t, id, "reversi")
			if problem := p.use(t, token, "challenge", ChallengeInput{"reversi", "reversi-corner"}, nil); problem != "" {
				t.Fatal(problem)
			}
		}
		p.enter(t, "guest", "reversi")
		from := p.clock
		for p.status("guest").State != playing {
			if p.clock.Sub(from) > time.Hour {
				t.Fatal("the guest does not play within an hour")
			}
			p.pass(t, time.Second)
		}
		return p.clock.Sub(from)
	}
	alone, crowded := waited(0), waited(12)
	place, _ := islandOf("reversi")
	t.Log("alone", alone, "behind 12 challenges", crowded)
	if crowded > alone+place.usual+2*resultHold {
		t.Error("12 challenges hold the guest up:", crowded, "instead of", alone)
	}
}
