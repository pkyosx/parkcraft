package football

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/rand/v2"
	"testing"
)

func playPlain(t *testing.T, g *Game, watch func()) {
	t.Helper()
	for !g.Done() {
		if err := g.Advance([Teams][]Order{g.See(0).Plain(), g.See(1).Plain()}); err != nil {
			t.Fatal(err)
		}
		watch()
	}
}

func wild(rng *rand.Rand) []Order {
	kinds := []string{Stay, Run, Sprint, Pass, Kick, Lob, Shoot, Tackle}
	orders := make([]Order, Players)
	for i := range orders {
		o := Order{Do: kinds[rng.IntN(len(kinds))]}
		switch o.Do {
		case Run, Sprint, Kick, Lob:
			o.X, o.Y = rng.IntN(2*HalfLength+1)-HalfLength, rng.IntN(2*HalfWidth+1)-HalfWidth
		case Pass:
			o.To = (i+1+rng.IntN(Players-1))%Players + 1
		case Shoot:
			o.Y = rng.IntN(2*GoalHalf+1) - GoalHalf
		}
		orders[i] = o
	}
	return orders
}

func swapped(f Frame) Frame {
	m := Frame{-f[0], -f[1], f[2], nobody}
	if f[3] != nobody {
		m[3] = (f[3] + Players) % len(new(Game).bodies)
	}
	for p := range Teams * Players {
		q := (p + Players) % (Teams * Players)
		m[4+3*q], m[5+3*q], m[6+3*q] = -f[4+3*p], -f[5+3*p], f[6+3*p]
	}
	return m
}

func TestAdvance(t *testing.T) {
	t.Run("changing sides mirrors the whole match", func(t *testing.T) {
		for n := range uint64(12) {
			a := New([2]uint64{n, 7})
			b := &Game{seed: a.seed, mirrored: true}
			b.kickoff(b.opener())
			rng := rand.New(rand.NewPCG(n, 1))
			for !a.Done() {
				one, two := a.See(0).Plain(), a.See(1).Plain()
				if n%2 == 1 {
					one, two = wild(rng), wild(rng)
				}
				if err := a.Advance([Teams][]Order{one, two}); err != nil {
					t.Fatal(err)
				}
				if err := b.Advance([Teams][]Order{two, one}); err != nil {
					t.Fatal(err)
				}
				for i, f := range a.Frames() {
					if b.Frames()[i] != swapped(f) {
						t.Fatalf("seed %d, turn %d, tick %d:\n%v\n%v", n, a.Turn(), i, swapped(f), b.Frames()[i])
					}
				}
			}
			if a.score[0] != b.score[1] || a.score[1] != b.score[0] {
				t.Fatalf("scores %v and %v", a.score, b.score)
			}
		}
	})

	t.Run("the same seed gives the same match on every machine", func(t *testing.T) {
		sum := sha256.New()
		for n := range uint64(3) {
			g := New([2]uint64{n, 42})
			playPlain(t, g, func() {
				_ = json.NewEncoder(sum).Encode(g.Frames())
				_ = json.NewEncoder(sum).Encode(g.Incidents())
			})
		}
		const want = "ac6c744ad37ded8e"
		if got := hex.EncodeToString(sum.Sum(nil)[:8]); got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	})

	t.Run("everybody stays on the pitch", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(5, 5))
		g := New([2]uint64{5, 5})
		for !g.Done() {
			if err := g.Advance([Teams][]Order{wild(rng), wild(rng)}); err != nil {
				t.Fatal(err)
			}
			for _, f := range g.Frames() {
				if abs(f[0]) > HalfLength+GoalDepth || abs(f[1]) > HalfWidth || f[2] < 0 {
					t.Fatalf("ball at %v", f[:3])
				}
				for p := range Teams * Players {
					if abs(f[4+3*p]) > HalfLength || abs(f[5+3*p]) > HalfWidth {
						t.Fatalf("player %d at %v", p, f[4+3*p:6+3*p])
					}
				}
			}
		}
		if err := g.Advance([Teams][]Order{wild(rng), wild(rng)}); err != ErrOver {
			t.Errorf("a finished match went on: %v", err)
		}
	})
}

// staged puts the players where a test needs them. The others wait far away.
func staged(seed uint64, set func(g *Game)) *Game {
	g := New([2]uint64{seed, 3})
	for p := range g.bodies {
		g.bodies[p] = body{x: -2700 + 150*(p%Players), y: side(teamOf(p)) * 1700, fx: 100, stamina: FullStamina}
	}
	g.ball = ball{holder: nobody, last: 0, prior: nobody}
	set(g)
	return g
}

// told counts how many of many tries had an incident of each type.
func told(t *testing.T, turns int, one, two []Order, set func(g *Game)) map[string]int {
	t.Helper()
	count := map[string]int{}
	for seed := range uint64(100) {
		g := staged(seed, set)
		seen := map[string]bool{}
		for range turns {
			if err := g.Advance([Teams][]Order{one, two}); err != nil {
				t.Fatal(err)
			}
			for _, i := range g.Incidents() {
				seen[i.Type] = true
			}
		}
		for kind := range seen {
			count[kind]++
		}
	}
	return count
}

func only(number int, o Order) []Order {
	orders := make([]Order, Players)
	for i := range orders {
		orders[i] = Order{Do: Stay}
	}
	if number > 0 {
		orders[number-1] = o
	}
	return orders
}

func TestIncidents(t *testing.T) {
	still := only(0, Order{})
	give := func(p, x, y int) func(*Game) {
		return func(g *Game) {
			g.bodies[p].x, g.bodies[p].y = x, y
			g.take(p)
			g.carry()
		}
	}
	for name, test := range map[string]struct {
		turns      int
		one, two   []Order
		set        func(*Game)
		kind       string
		from, till int
	}{
		"a pass reaches a free team mate": {4, only(3, Order{Do: Pass, To: 4}), still, func(g *Game) {
			g.bodies[3].x, g.bodies[3].y = 800, 0
			give(2, 0, 0)(g)
		}, Received, 90, 100},
		"a shot without a keeper goes in": {3, only(4, Order{Do: Shoot}), still, give(3, 1900, 0), EmptyGoal, 90, 100},
		"a keeper in the way saves most shots": {3, only(4, Order{Do: Shoot}), still, func(g *Game) {
			g.bodies[Players].x, g.bodies[Players].y = 2650, 0
			give(3, 1900, 0)(g)
		}, Saved, 70, 99},
		"a tackle fells the holder more often than not": {2, still, only(4, Order{Do: Tackle}), func(g *Game) {
			g.bodies[Players+3].x, g.bodies[Players+3].y = 300, 0
			give(3, 0, 0)(g)
		}, Tackled, 45, 80},
		"a tackle can miss": {4, still, only(4, Order{Do: Tackle}), func(g *Game) {
			g.bodies[Players+3].x, g.bodies[Players+3].y = 300, 0
			give(3, 0, 0)(g)
		}, Missed, 20, 55},
		"team mates at full speed can knock each other over": {4, []Order{{Do: Stay}, {Do: Stay}, {Do: Sprint, X: 900}, {Do: Sprint, X: -900}, {Do: Stay}}, still, func(g *Game) {
			g.bodies[2].x, g.bodies[2].y, g.bodies[3].x, g.bodies[3].y = -600, 0, 600, 0
			g.ball.x, g.ball.y = 0, 1700
		}, Bump, 15, 90},
		"a fast ball is often missed": {2, only(4, Order{Do: Shoot}), still, func(g *Game) {
			g.bodies[3].x, g.bodies[3].y = 0, 0
			g.ball.x, g.ball.y, g.ball.vx = -300, 20, 160
		}, Whiff, 15, 70},
		"standing next to the holder wins the ball in time": {8, still, only(4, Order{Do: Run, X: -50}), func(g *Game) {
			g.bodies[Players+3].x, g.bodies[Players+3].y = 140, 0
			give(3, 0, 0)(g)
		}, Stolen, 60, 100},
	} {
		t.Run(name, func(t *testing.T) {
			got := told(t, test.turns, test.one, test.two, test.set)
			if n := got[test.kind]; n < test.from || n > test.till {
				t.Errorf("%s in %d of 100, want %d to %d; all: %v", test.kind, n, test.from, test.till, got)
			}
		})
	}
	t.Run("a ball into the own net counts for the others", func(t *testing.T) {
		g := staged(1, func(g *Game) {
			g.ball.x, g.ball.y, g.ball.vx = 2600, 0, 150
			g.ball.last = Players + 2
		})
		if err := g.Advance([Teams][]Order{still, still}); err != nil {
			t.Fatal(err)
		}
		if g.Score() != [Teams]int{1, 0} || g.Incidents()[len(g.Incidents())-1].Type != OwnGoal {
			t.Errorf("score %v after %v", g.Score(), g.Incidents())
		}
	})
	t.Run("a keeper cannot keep the ball for ever", func(t *testing.T) {
		g := staged(1, give(0, -2600, 0))
		for range 8 {
			if err := g.Advance([Teams][]Order{still, still}); err != nil {
				t.Fatal(err)
			}
		}
		if g.ball.holder == 0 {
			t.Error("the keeper still has the ball after four seconds")
		}
	})
}

func TestCheck(t *testing.T) {
	good := only(2, Order{Do: Pass, To: 5})
	if err := Check(good); err != nil {
		t.Error(err)
	}
	for name, orders := range map[string][]Order{
		"four orders":         good[:4],
		"unknown order":       only(2, Order{Do: "fly"}),
		"pass to oneself":     only(2, Order{Do: Pass, To: 2}),
		"pass to number six":  only(2, Order{Do: Pass, To: 6}),
		"run off the pitch":   only(2, Order{Do: Run, X: HalfLength + 1}),
		"shoot past the post": only(2, Order{Do: Shoot, Y: GoalHalf + 1}),
	} {
		if Check(orders) == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
