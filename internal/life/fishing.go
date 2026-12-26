package life

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// What one can do when something is on the line. None of them is wrong: Pull is the
// safest, Wait brings larger ones and loses more, Slack brings the odd things.
const (
	Pull  = "pull"
	Wait  = "wait"
	Slack = "slack"
	// Help is Slack with somebody who pulls too.
	Help = "help"
)

const (
	Small = "small"
	Mid   = "mid"
	Large = "big"

	Nibble = "nibble"
	Sink   = "sink"
	Rush   = "rush"
	Glow   = "glow"
)

// odds are percent for a small, a middle and a big fish, for something odd, and for
// what gets away.
type odds [5]int

var sizes = [5]string{Small, Mid, Large, Odd, ""}

var chances = map[string]map[string]odds{
	Nibble: {Pull: {70, 18, 2, 5, 5}, Wait: {15, 35, 12, 8, 30}, Slack: {20, 15, 3, 42, 20}},
	Glow:   {Pull: {66, 18, 6, 5, 5}, Wait: {5, 30, 30, 8, 27}, Slack: {20, 15, 8, 37, 20}},
	Sink:   {Pull: {30, 30, 5, 25, 10}, Wait: {5, 33, 14, 13, 35}, Slack: {5, 10, 5, 65, 15}},
	Rush:   {Pull: {5, 40, 20, 0, 35}, Wait: {0, 20, 30, 5, 45}, Slack: {0, 15, 35, 10, 40}, Help: {0, 20, 70, 5, 5}},
}

// SignOf decides how the float moves, in percent.
func SignOf(roll *rand.Rand, sky string) string {
	switch at := roll.IntN(100); {
	case at < 18:
		return Rush
	case at < 50:
		return Sink
	case at < 58 && sky == "night":
		return Glow
	}
	return Nibble
}

func (t *Thing) size() string {
	if t.Kind == Odd {
		return Odd
	}
	return t.Size
}

// biting lists what may be on the line, once for each time it may come. What does not
// glow comes with that sign as often as with a nibble.
func biting(sign, size, sky string, bottles bool) []*Thing {
	var list []*Thing
	for _, t := range things {
		if t.size() == size && (len(t.Skies) == 0 || slices.Contains(t.Skies, sky)) && (bottles || t.ID != Bottle) {
			list = append(list, slices.Repeat([]*Thing{t}, t.Bite[sign])...)
		}
	}
	if len(list) == 0 && sign == Glow {
		return biting(Nibble, size, sky, bottles)
	}
	return list
}

// Reel decides what comes of a sign once somebody has chosen what to do. With away,
// the haul has got off; it is empty unless it was a big one that others may meet.
// Without bottles none is found.
func Reel(roll *rand.Rand, sign, do, sky string, bottles bool) (haul Haul, away bool) {
	size, at := "", roll.IntN(100)
	for n, chance := range chances[sign][do] {
		if at -= chance; at < 0 {
			size = sizes[n]
			break
		}
	}
	if size == "" {
		if sign != Rush {
			return Haul{}, true
		}
		size, away = Large, true
	}
	list := biting(sign, size, sky, bottles)
	t := list[roll.IntN(len(list))]
	haul.Thing = t.ID
	if span := t.CM[1] - t.CM[0]; span > 0 {
		low, high := 0, span
		switch do {
		case Pull:
			high = span * 6 / 10
		case Wait:
			low = span / 2
		}
		haul.CM = t.CM[0] + low + roll.IntN(high-low+1)
	}
	return haul, away
}

// checkFishing tells whether every choice leads somewhere under every sky.
func checkFishing() (problems []error) {
	for sign, rows := range chances {
		for do, row := range rows {
			sum := 0
			for n, chance := range row {
				sum += chance
				for _, sky := range []string{"day", "dusk", "night"} {
					if n < 4 && chance > 0 && len(biting(sign, sizes[n], sky, false)) == 0 && (sign != Glow || sky == "night") {
						problems = append(problems, fmt.Errorf("nothing %s comes with %s at %s", sizes[n], sign, sky))
					}
				}
			}
			if sum != 100 {
				problems = append(problems, fmt.Errorf("%s with %s adds up to %d", do, sign, sum))
			}
		}
	}
	return problems
}
