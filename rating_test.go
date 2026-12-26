package main

import (
	"fmt"
	"math"
	"testing"
)

func TestBoardAdd(t *testing.T) {
	show := func(id string, refs []AvatarRef, scores, winners []int) *Show {
		return &Show{ID: id, Avatars: refs, Scores: scores, Winners: winners, Faults: make([]int, len(refs))}
	}
	house := AvatarRef{ID: "reversi-search", Version: 1, House: true}
	mine, updated := AvatarRef{ID: "a", Version: 1}, AvatarRef{ID: "a", Version: 2}
	b := newBoard(islands[0])
	b.add(show("s1", []AvatarRef{mine, house}, []int{40, 24}, []int{1}))
	won := *b.tallies["a"]
	if fixed := b.tallies["reversi-search"]; fixed.rating != 1884 || fixed.doubt != 0 || fixed.matches != 1 {
		t.Error("our own script moved", fixed.strength)
	}
	// Worked out by hand: expected 1/(1+10^(384/400)), weight 0.6, start 1500 ± 250.
	expected := 1 / (1 + math.Pow(10, 384.0/400))
	q := math.Ln10 / 400
	variance := 1 / (1/250.0/250 + .6*q*q*expected*(1-expected))
	if want := 1500 + variance*.6*q*(1-expected); math.Abs(won.rating-want) > 1e-6 || math.Abs(won.doubt-math.Sqrt(variance)) > 1e-6 {
		t.Errorf("%.2f ± %.2f, not %.2f ± %.2f", won.rating, won.doubt, want, math.Sqrt(variance))
	}
	for i := range 100 {
		b.add(show(fmt.Sprintf("s%d", i+2), []AvatarRef{house, mine}, []int{32, 32}, nil))
	}
	if doubt := b.tallies["a"].doubt; doubt != islands[0].floor {
		t.Error("the doubt passed its floor", doubt)
	}
	b.add(show("s200", []AvatarRef{updated, house}, []int{20, 44}, []int{2}))
	after := b.tallies["a"]
	if after.doubt <= islands[0].floor+20 || after.versions[1].Matches != 101 || after.versions[1].Draws != 100 || after.versions[2].Losses != 1 {
		t.Error("an update", after.doubt, text(after.versions))
	}
	if o := after.opponents["reversi-search"]; o.Matches != 102 || o.Wins != 1 || o.Losses != 1 || o.LostMatch != "s200" {
		t.Error(text(o))
	}

	hearts := newBoard(islands[1])
	refs := []AvatarRef{{ID: "w", Version: 1}, {ID: "x", Version: 1}, {ID: "y", Version: 1}, {ID: "z", Version: 1}}
	// The rules follow the kind, whatever the game itself is called.
	low := show("s1", refs, []int{0, 5, 5, 16}, []int{1})
	low.Game = Release{ID: "hearts-night", Kind: "hearts"}
	hearts.add(low)
	r := func(id string) float64 { return hearts.tallies[id].rating }
	if r("w") <= r("x") || r("x") != r("y") || r("y") <= r("z") || math.Abs(r("w")+r("x")+r("y")+r("z")-4*startRating) > 1e-6 {
		t.Error("few points are good in hearts", r("w"), r("x"), r("y"), r("z"))
	}

	// Equal scores are a tie, unless only one of the two won.
	for _, c := range []struct {
		winners []int
		want    float64
	}{{[]int{1, 2}, .5}, {[]int{1}, 1}, {[]int{2}, 0}} {
		tied := show("s2", refs, []int{3, 3, 10, 10}, c.winners)
		if got := hearts.ahead(tied, 0, 1); got != c.want || hearts.ahead(tied, 1, 0) != 1-c.want {
			t.Error("with the winners", c.winners, "the first is ahead by", got)
		}
		if hearts.ahead(tied, 2, 3) != .5 || hearts.ahead(tied, 1, 2) != 1 {
			t.Error("the tie for the first place changed the others")
		}
	}
}

func TestPlace(t *testing.T) {
	entries := []Entry{
		{ID: "d", Rating: 1200, Uncertainty: 50, Matches: 10}, {ID: "new", Rating: 1500, Uncertainty: 400, Provisional: true}, {ID: "b", Rating: 1500, Uncertainty: 100, Matches: 10},
		{ID: "a", Rating: 1884, Matches: 10}, {ID: "c", Rating: 1450, Uncertainty: 100, Matches: 10}, {ID: "off", Rating: 1900, Uncertainty: 10, Matches: 10, Disabled: true}, {ID: "ours", Rating: 2000, Matches: 10, House: true},
		{ID: "once", Rating: 1520, Uncertainty: 300, Matches: 1, Provisional: true}, {ID: "twice", Rating: 1470, Uncertainty: 300, Matches: 2, Provisional: true},
	}
	place(entries)
	got := ""
	for _, e := range entries {
		got += e.ID + e.places()
		if e.SoFar > 0 {
			got += fmt.Sprintf("(%d)", e.SoFar)
		}
		got += " "
	}
	if got != "a1 b2–3 c2–3 d4 ours off once(2) new twice(4) " {
		t.Error(got)
	}
}
