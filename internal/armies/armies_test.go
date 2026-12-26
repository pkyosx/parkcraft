package armies

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

func mirrored(c Cell) Cell { return Cell{Width + 1 - c.X, c.Y} }

func opposite(seat int) int { return (seat+TeamSize-1)%Seats + 1 }

// arranged is a battle whose characters are all popped except the given ones.
func arranged(units ...Unit) *Battle {
	b := drafted(func(b *Battle, seat int) string { return "flyfish" })
	for i := range b.Units {
		b.Units[i].HP = 0
	}
	for _, u := range units {
		b.Units[(u.Seat-1)*Units+u.Number-1] = u
	}
	for _, u := range b.Units {
		if u.HP == 0 {
			b.Popped[Team(u.Seat)-1]++
		}
	}
	return b
}

func drafted(choose func(b *Battle, seat int) string) *Battle {
	b := New(13)
	for b.Drafting() {
		seat := b.Seat()
		if err := b.Pick(seat, choose(b, seat)); err != nil {
			panic(err)
		}
	}
	return b
}

func unit(seat, number int, kind string, x, y int) Unit {
	k, _ := KindOf(kind)
	return Unit{Seat: seat, Number: number, Kind: kind, Cell: Cell{x, y}, HP: k.HP}
}

func played(t *testing.T, b *Battle, orders map[int][]Order) *Round {
	t.Helper()
	for {
		seat := b.Seat()
		if r, err := b.Command(seat, orders[seat], 0); err != nil {
			t.Fatal(err)
		} else if r != nil {
			return r
		}
	}
}

func TestPick(t *testing.T) {
	t.Run("both teams pick at the same average time", func(t *testing.T) {
		var sum [2]int
		var count [Seats]int
		for i, seat := range Turns {
			sum[Team(seat)-1] += i
			count[seat-1]++
		}
		if sum[0] != sum[1] {
			t.Errorf("places add up to %v", sum)
		}
		for seat, n := range count {
			if n != Picks {
				t.Errorf("seat %d picks %d times", seat+1, n)
			}
		}
	})
	t.Run("a kind runs out", func(t *testing.T) {
		b := drafted(func(b *Battle, seat int) string { return b.Choices(seat)[0] })
		count := map[string]int{}
		for _, p := range b.Picked {
			count[p.Kind]++
		}
		if want := map[string]int{"shark": 4, "puffer": 4, "shrimp": 4, "star": 4, "flyfish": 4}; !reflect.DeepEqual(count, want) {
			t.Errorf("picked %v, want %v", count, want)
		}
	})
	t.Run("everybody can always buy two squads", func(t *testing.T) {
		for seed := range uint64(300) {
			rng := rand.New(rand.NewPCG(seed, 1))
			b := drafted(func(b *Battle, seat int) string {
				list := b.Choices(seat)
				return list[rng.IntN(len(list))]
			})
			cells := map[Cell]bool{}
			for _, u := range b.Units {
				if !u.inside() || cells[u.Cell] {
					t.Fatalf("seed %d: %+v stands on a taken or missing cell", seed, u)
				}
				cells[u.Cell] = true
			}
			for i, u := range b.Units[:TeamSize*Units] {
				if b.Units[i+TeamSize*Units].Cell != mirrored(u.Cell) {
					t.Fatalf("character %d does not face its counterpart", i+1)
				}
			}
		}
	})
	t.Run("refusals", func(t *testing.T) {
		b := New(13)
		for _, c := range []struct {
			seat int
			kind string
		}{{2, "shark"}, {1, "whale"}} {
			if b.Pick(c.seat, c.kind) == nil {
				t.Errorf("seat %d could pick %q", c.seat, c.kind)
			}
		}
		b.Picked = []Pick{{1, "shark"}}
		b.Picked = append(b.Picked, slices.Repeat([]Pick{{2, "flyfish"}}, len(Turns)-2)...)
		if b.Pick(1, "star") == nil {
			t.Error("seat 1 spent more than it has")
		}
	})
}

func TestMove(t *testing.T) {
	cases := map[string]struct {
		units   []Unit
		orders  map[int][]Order
		cells   []Cell
		bounced []int
	}{
		"two opponents want the same cell": {
			[]Unit{unit(1, 1, "flyfish", 5, 5), unit(6, 1, "flyfish", 9, 5)},
			map[int][]Order{1: {{1, Cell{7, 5}}}, 6: {{1, Cell{7, 5}}}},
			[]Cell{{5, 5}, {9, 5}}, []int{1, 51},
		},
		"two teammates want the same cell": {
			[]Unit{unit(1, 1, "flyfish", 5, 5), unit(2, 1, "flyfish", 5, 7), unit(6, 1, "flyfish", 20, 1)},
			map[int][]Order{1: {{1, Cell{5, 6}}}, 2: {{1, Cell{5, 6}}}},
			[]Cell{{5, 5}, {5, 7}, {20, 1}}, []int{1, 11},
		},
		"the cell is taken by somebody who stays": {
			[]Unit{unit(1, 1, "flyfish", 5, 5), unit(6, 1, "puffer", 6, 5)},
			map[int][]Order{1: {{1, Cell{6, 5}}}},
			[]Cell{{5, 5}, {6, 5}}, []int{1},
		},
		"a row moves up together": {
			[]Unit{unit(1, 1, "puffer", 5, 5), unit(1, 2, "puffer", 4, 5), unit(1, 3, "puffer", 3, 5), unit(6, 1, "flyfish", 20, 1)},
			map[int][]Order{1: {{1, Cell{6, 5}}, {2, Cell{5, 5}}, {3, Cell{4, 5}}}},
			[]Cell{{6, 5}, {5, 5}, {4, 5}, {20, 1}}, []int{},
		},
		"a blocked leader stops the row behind it": {
			[]Unit{unit(1, 1, "puffer", 5, 5), unit(1, 2, "puffer", 4, 5), unit(6, 1, "puffer", 7, 5)},
			map[int][]Order{1: {{1, Cell{6, 5}}, {2, Cell{5, 5}}}, 6: {{1, Cell{6, 5}}}},
			[]Cell{{5, 5}, {4, 5}, {7, 5}}, []int{1, 2, 51},
		},
		"opponents cannot change places": {
			[]Unit{unit(1, 1, "puffer", 5, 5), unit(6, 1, "puffer", 6, 5)},
			map[int][]Order{1: {{1, Cell{6, 5}}}, 6: {{1, Cell{5, 5}}}},
			[]Cell{{5, 5}, {6, 5}}, []int{1, 51},
		},
		"teammates change places": {
			[]Unit{unit(1, 1, "puffer", 5, 5), unit(2, 1, "star", 6, 5), unit(6, 1, "flyfish", 20, 1)},
			map[int][]Order{1: {{1, Cell{6, 5}}}, 2: {{1, Cell{5, 5}}}},
			[]Cell{{6, 5}, {5, 5}, {20, 1}}, []int{},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			b := arranged(c.units...)
			r := played(t, b, c.orders)
			if !slices.Equal(r.Bounced, c.bounced) {
				t.Errorf("bounced %v, want %v", r.Bounced, c.bounced)
			}
			for i, u := range c.units {
				if got := b.Units[(u.Seat-1)*Units+u.Number-1].Cell; got != c.cells[i] {
					t.Errorf("character %d of seat %d is at %v, want %v", u.Number, u.Seat, got, c.cells[i])
				}
			}
		})
	}
}

func TestFight(t *testing.T) {
	hp := func(b *Battle, seat, number int) int { return b.Units[(seat-1)*Units+number-1].HP }
	t.Run("both pop when they hit each other at once", func(t *testing.T) {
		a, c := unit(1, 1, "shark", 5, 5), unit(6, 1, "shark", 6, 5)
		a.HP, c.HP = 4, 3
		b := arranged(a, c)
		r := played(t, b, nil)
		if !slices.Equal(r.Popped, []int{1, 51}) || r.Gained != [2]int{1, 1} || !b.Over || b.Winner != 0 {
			t.Errorf("popped %v, gained %v, over %v, winner %d", r.Popped, r.Gained, b.Over, b.Winner)
		}
	})
	t.Run("the weakest opponent in range is hit", func(t *testing.T) {
		b := arranged(unit(1, 1, "shrimp", 5, 5), unit(6, 1, "puffer", 6, 5), unit(6, 2, "star", 8, 5), unit(6, 3, "flyfish", 9, 5))
		played(t, b, nil)
		if hp(b, 6, 1) != 14 || hp(b, 6, 2) != 3 || hp(b, 6, 3) != 7 {
			t.Errorf("HP left: %d %d %d", hp(b, 6, 1), hp(b, 6, 2), hp(b, 6, 3))
		}
	})
	t.Run("a star heals the most hurt teammate and never above the full HP", func(t *testing.T) {
		hurt, scratched := unit(2, 1, "puffer", 6, 5), unit(3, 1, "shark", 5, 6)
		hurt.HP, scratched.HP = 5, 10
		b := arranged(unit(1, 1, "star", 5, 5), hurt, scratched, unit(6, 1, "flyfish", 20, 1))
		played(t, b, nil)
		if hp(b, 2, 1) != 7 || hp(b, 3, 1) != 10 {
			t.Errorf("HP left: %d %d", hp(b, 2, 1), hp(b, 3, 1))
		}
	})
}

func TestLayout(t *testing.T) {
	seen := map[[3]Cell]bool{}
	for n := range Layouts {
		flags := Layout(n)
		seen[flags] = true
		for i, f := range flags {
			if mirrored(f) != f || f.Y <= FlagReach || f.Y > Height-FlagReach || i > 0 && f.Y-flags[i-1].Y <= 2*FlagReach {
				t.Errorf("layout %d puts a flag on %v", n, f)
			}
		}
	}
	if len(seen) != Layouts {
		t.Errorf("%d different layouts", len(seen))
	}
}

func TestHolders(t *testing.T) {
	b := arranged(unit(1, 1, "puffer", 11, 2), unit(1, 2, "puffer", 13, 4), unit(6, 1, "puffer", 12, 3), unit(6, 2, "puffer", 12, 9),
		unit(2, 1, "star", 11, 12), unit(7, 1, "star", 13, 14))
	if got := b.Holders(); got != [3]int{1, 2, 0} {
		t.Errorf("flags belong to %v", got)
	}
}

func TestFlagWorth(t *testing.T) {
	for round, want := range map[int][2]int{1: {2, 1}, Rounds - Finale: {2, 1}, Rounds - Finale + 1: {6, 3}, Rounds: {6, 3}} {
		b := arranged(unit(1, 1, "puffer", 12, 3), unit(1, 2, "puffer", 12, 8), unit(6, 1, "puffer", 12, 13))
		b.Round = round
		if r := played(t, b, nil); r.Gained != want {
			t.Errorf("round %d brings %v, want %v", round, r.Gained, want)
		}
	}
}

func TestCheckOrders(t *testing.T) {
	b := arranged(unit(1, 1, "puffer", 1, 5), unit(6, 1, "puffer", 20, 5))
	for name, c := range map[string]struct {
		seat, signal int
		orders       []Order
	}{
		"off the field":     {1, 0, []Order{{1, Cell{0, 5}}}},
		"too far":           {1, 0, []Order{{1, Cell{4, 5}}}},
		"popped":            {1, 0, []Order{{2, Cell{1, 5}}}},
		"twice":             {1, 0, []Order{{1, Cell{2, 5}}, {1, Cell{1, 4}}}},
		"no such character": {1, 0, []Order{{11, Cell{2, 5}}}},
		"signal too large":  {1, MaxSignal + 1, nil},
		"nobody left":       {2, 0, nil},
	} {
		if b.CheckOrders(c.seat, c.orders, c.signal) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := b.CheckOrders(1, []Order{{1, Cell{2, 5}}}, MaxSignal); err != nil {
		t.Error(err)
	}
}

func TestHeard(t *testing.T) {
	b := drafted(func(b *Battle, seat int) string { return "flyfish" })
	for seat := 1; seat <= Seats; seat++ {
		if _, err := b.Command(seat, nil, seat*10); err != nil {
			t.Fatal(err)
		}
		if seat < Seats && b.Heard(1) != [TeamSize]int{} {
			t.Fatal("a signal arrived before the round was over")
		}
	}
	if b.Heard(3) != [TeamSize]int{10, 20, 30, 40, 50} || b.Heard(8) != [TeamSize]int{60, 70, 80, 90, 100} {
		t.Errorf("heard %v and %v", b.Heard(3), b.Heard(8))
	}
}

// TestCommand plays whole battles twice, the second time with both sides
// exchanged, and expects the same battle seen in a mirror.
func TestCommand(t *testing.T) {
	for seed := range uint64(60) {
		rng := rand.New(rand.NewPCG(seed, 2))
		a := drafted(func(b *Battle, seat int) string {
			list := b.Choices(seat)
			return list[rng.IntN(len(list))]
		})
		m := a.Clone()
		for i, u := range a.Units {
			at := (opposite(u.Seat)-1)*Units + i%Units
			u.Seat, u.Cell = opposite(u.Seat), mirrored(u.Cell)
			m.Units[at] = u
		}
		for !a.Over {
			for seat := 1; seat <= Seats; seat++ {
				if !a.Awaits(seat) {
					continue
				}
				orders, reflected := wander(a, seat, rng), []Order(nil)
				for _, o := range orders {
					reflected = append(reflected, Order{o.Unit, mirrored(o.Cell)})
				}
				if _, err := a.Command(seat, orders, 0); err != nil {
					t.Fatal(err)
				}
				if _, err := m.Command(opposite(seat), reflected, 0); err != nil {
					t.Fatal(err)
				}
			}
			for i, u := range a.Units {
				other := m.Units[(opposite(u.Seat)-1)*Units+i%Units]
				if other.HP != u.HP || other.Cell != mirrored(u.Cell) {
					t.Fatalf("seed %d round %d: %+v and %+v differ", seed, a.Round, u, other)
				}
			}
			cells := map[Cell]bool{}
			for _, u := range a.Units {
				if u.HP > 0 && cells[u.Cell] {
					t.Fatalf("seed %d round %d: two characters on %v", seed, a.Round, u.Cell)
				}
				cells[u.Cell] = cells[u.Cell] || u.HP > 0
			}
		}
		if a.Points[0] != m.Points[1] || a.Points[1] != m.Points[0] || !m.Over || (a.Winner+m.Winner)%3 != 0 {
			t.Fatalf("seed %d: %v won by %d, mirrored %v won by %d", seed, a.Points, a.Winner, m.Points, m.Winner)
		}
	}
}

// wander sends characters towards the middle with some noise.
func wander(b *Battle, seat int, rng *rand.Rand) []Order {
	var list []Order
	for _, u := range b.Units[(seat-1)*Units : seat*Units] {
		if u.HP <= 0 || rng.IntN(5) == 0 {
			continue
		}
		reach := b.Reach(u)
		best := reach[rng.IntN(len(reach))]
		for range 3 {
			if c := reach[rng.IntN(len(reach))]; abs(c.X-12) < abs(best.X-12) {
				best = c
			}
		}
		list = append(list, Order{u.Number, best})
	}
	return list
}
