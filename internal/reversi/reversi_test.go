package reversi

import (
	"slices"
	"testing"
)

func parse(t *testing.T, turn Side, rows ...string) Game {
	t.Helper()
	g, err := Parse(rows, turn)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func square(name string) Square {
	return Square{int(name[0]-'a') + 1, int(name[1] - '0')}
}

func TestGamePlace(t *testing.T) {
	empty := "........"
	directions := map[string]struct {
		anchor Square
		flips  []Square
	}{
		"north":      {Square{4, 1}, []Square{{4, 3}, {4, 2}}},
		"north-east": {Square{7, 1}, []Square{{5, 3}, {6, 2}}},
		"east":       {Square{7, 4}, []Square{{5, 4}, {6, 4}}},
		"south-east": {Square{7, 7}, []Square{{5, 5}, {6, 6}}},
		"south":      {Square{4, 7}, []Square{{4, 5}, {4, 6}}},
		"south-west": {Square{1, 7}, []Square{{3, 5}, {2, 6}}},
		"west":       {Square{1, 4}, []Square{{3, 4}, {2, 4}}},
		"north-west": {Square{1, 1}, []Square{{3, 3}, {2, 2}}},
	}
	for name, direction := range directions {
		for _, side := range []Side{Black, White} {
			t.Run(name+"/"+side.String(), func(t *testing.T) {
				g := Game{turn: side}
				g.set(direction.anchor, side)
				for _, s := range direction.flips {
					g.set(s, side.Other())
				}
				flips, err := g.Place(Square{4, 4})
				if err != nil || !slices.Equal(flips, direction.flips) {
					t.Fatalf("flips = %v, %v; want %v", flips, err, direction.flips)
				}
				for _, s := range append(flips, direction.anchor, Square{4, 4}) {
					if g.at(s) != side {
						t.Fatalf("%s is %s, want %s", s, g.at(s), side)
					}
				}
			})
		}
	}

	t.Run("all eight directions at once", func(t *testing.T) {
		g := parse(t, Black,
			"B..B..B.",
			".W.W.W..",
			"..WWW...",
			"BWW.WWB.",
			"..WWW...",
			".W.W.W..",
			"B..B..B.",
			empty)
		flips, err := g.Place(Square{4, 4})
		if err != nil || len(flips) != 16 {
			t.Fatalf("flips = %v, %v; want 16 discs", flips, err)
		}
		if black, white := g.Count(); black != 25 || white != 0 || !g.Over() {
			t.Fatalf("got %d:%d, over %v", black, white, g.Over())
		}
	})

	t.Run("only discs outflanked by the placed disc flip", func(t *testing.T) {
		g := parse(t, Black,
			".WBWB...",
			"........",
			"W.......",
			"........", "........", "........", "........", "........")
		flips, err := g.Place(Square{1, 1})
		if err != nil || !slices.Equal(flips, []Square{{2, 1}}) {
			t.Fatalf("flips = %v, %v", flips, err)
		}
		if got := g.Rows()[0]; got != "BBBWB..." {
			t.Fatalf("row = %s", got)
		}
		if got := g.Rows()[2]; got != "W......." {
			t.Fatalf("line without a closing disc changed: %s", got)
		}
	})

	t.Run("illegal squares leave the position unchanged", func(t *testing.T) {
		g := New()
		for _, s := range []Square{{4, 4}, {1, 1}, {5, 3}, {0, 0}, {9, 4}, {-1, 3}} {
			if _, err := g.Place(s); err == nil {
				t.Fatalf("%v should be rejected", s)
			}
		}
		if g != New() {
			t.Fatal("a rejected placement changed the position")
		}
	})

	t.Run("early wipeout ends with only the discs on the board counted", func(t *testing.T) {
		g := New()
		for _, name := range []string{"e6", "f4", "e3", "f6", "g5", "d6", "e7", "f5", "c5"} {
			if _, err := g.Place(square(name)); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if black, white := g.Count(); black != 13 || white != 0 || !g.Over() || g.Leader() != Black {
			t.Fatalf("got %d:%d, over %v, leader %s", black, white, g.Over(), g.Leader())
		}
	})

	t.Run("full board with equal discs has no leader", func(t *testing.T) {
		g := parse(t, Black,
			".WBBBBBB", "BBBBBBBB", "BBBBBBBB", "BBBBBBBB",
			"WWWWWWWW", "WWWWWWWW", "WWWWWWWW", "WWWWWWWW")
		if _, err := g.Place(Square{1, 1}); err != nil {
			t.Fatal(err)
		}
		if black, white := g.Count(); black != 32 || white != 32 || !g.Over() || g.Leader() != None {
			t.Fatalf("got %d:%d, over %v, leader %s", black, white, g.Over(), g.Leader())
		}
	})
}

func TestGamePass(t *testing.T) {
	opening := New()
	if err := opening.Pass(); err == nil || opening != New() {
		t.Fatal("a side with a legal placement must not pass")
	}

	g := parse(t, Black,
		"BW......",
		"........", "........", "........", "........", "........", "........",
		"......WB")
	if _, err := g.Place(Square{3, 1}); err != nil {
		t.Fatal(err)
	}
	if g.Turn() != White || !g.MustPass() || len(g.Legal()) != 0 {
		t.Fatalf("white should be forced to pass, turn %s, legal %v", g.Turn(), g.Legal())
	}
	if err := g.Pass(); err != nil || g.Turn() != Black {
		t.Fatalf("pass = %v, turn %s", err, g.Turn())
	}
	if _, err := g.Place(Square{6, 8}); err != nil || !g.Over() {
		t.Fatalf("place = %v, over %v", err, g.Over())
	}
	if err := g.Pass(); err == nil {
		t.Fatal("a finished game must not accept a pass")
	}
}

// The expected totals are the published Othello perft values.
func TestGameLegal(t *testing.T) {
	var count func(g Game, depth int) int
	count = func(g Game, depth int) int {
		if depth == 0 || g.Over() {
			return 1
		}
		if g.MustPass() {
			_ = g.Pass()
			return count(g, depth-1)
		}
		total := 0
		for _, placement := range g.Legal() {
			next := g
			if _, err := next.Place(placement.Square); err != nil {
				t.Fatal(err)
			}
			total += count(next, depth-1)
		}
		return total
	}
	for depth, want := range []int{1, 4, 12, 56, 244, 1396, 8200, 55092} {
		if got := count(New(), depth); got != want {
			t.Fatalf("depth %d: %d sequences, want %d", depth, got, want)
		}
	}
}

func TestParse(t *testing.T) {
	start := New()
	if got := parse(t, Black, start.Rows()...); got != start {
		t.Fatalf("round trip changed the position: %v", got.Rows())
	}
	for _, rows := range [][]string{nil, make([]string, 8), {"X.......", "", "", "", "", "", "", ""}} {
		if _, err := Parse(rows, Black); err == nil {
			t.Fatalf("%v should be rejected", rows)
		}
	}
	if _, err := Parse(start.Rows(), None); err == nil {
		t.Fatal("a position needs a side to move")
	}
}
