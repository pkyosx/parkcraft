package life

import (
	"math/rand/v2"
	"testing"
)

func TestReel(t *testing.T) {
	const casts = 40000
	roll := rand.New(rand.NewPCG(3, 4))
	type sum struct{ sold, big, odd, bottles, away, longest int }
	try := func(do, sky string) sum {
		var s sum
		for range casts {
			haul, away := Reel(roll, SignOf(roll, sky), do, sky, true)
			if away {
				s.away++
				continue
			}
			thing := ThingOf(haul.Thing)
			if thing.CM[1] > 0 && (haul.CM < thing.CM[0] || haul.CM > thing.CM[1]) {
				t.Fatal(haul)
			}
			s.sold += thing.Sell
			switch {
			case thing.ID == Bottle:
				s.bottles++
				s.odd++
			case thing.Kind == Odd:
				s.odd++
			case thing.Size == Large:
				s.big++
			}
			if thing.ID == "tuna" {
				s.longest = max(s.longest, haul.CM)
			}
		}
		return s
	}
	for _, sky := range []string{"day", "dusk", "night"} {
		pull, wait, slack := try(Pull, sky), try(Wait, sky), try(Slack, sky)
		t.Logf("%s pull %+v wait %+v slack %+v", sky, pull, wait, slack)
		if pull.away > wait.away || pull.away > slack.away {
			t.Error("pull is not the safest")
		}
		if wait.big < 2*pull.big || wait.longest <= pull.longest {
			t.Error("wait does not bring larger ones")
		}
		if slack.odd < 3*pull.odd || slack.bottles < casts/6 || slack.bottles > casts/4 {
			t.Error("slack does not bring the odd things")
		}
		if low, high := min(pull.sold, wait.sold), max(pull.sold, wait.sold); high*100 > low*115 {
			t.Error("one choice is the right one:", pull.sold, wait.sold)
		}
	}
	for range 1000 {
		if haul, _ := Reel(roll, Sink, Slack, "day", false); haul.Thing == Bottle {
			t.Fatal("a bottle without a letter")
		}
	}
}
