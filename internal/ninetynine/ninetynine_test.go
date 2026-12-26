package ninetynine

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"ai-resort/internal/cards"
)

func list(names string) []cards.Card {
	var out []cards.Card
	for name := range strings.FieldsSeq(names) {
		out = append(out, cards.Card(name))
	}
	return out
}

func table(total int, draw string, hands ...string) *Game {
	g := &Game{seat: 1, direction: 1, total: total, draw: list(draw)}
	for i, hand := range hands {
		g.hands[i] = list(hand)
	}
	return g
}

func play(t *testing.T, g *Game, seat int, p Play) {
	t.Helper()
	if err := g.Play(seat, p); err != nil {
		t.Fatalf("seat %d, %v: %v", seat, p, err)
	}
}

func TestDeal(t *testing.T) {
	g, err := Deal(cards.Deck())
	if err != nil {
		t.Fatal(err)
	}
	if g.Counts() != [Seats]int{5, 5, 5, 5} || g.Left() != 32 || g.Power() != Helpers || g.Seat() < 1 || g.Seat() > Seats || g.Total() != 0 || g.Direction() != 1 {
		t.Fatal("unexpected opening", g)
	}
	if got := g.Cards(2); !slices.Equal(got, list("3C 7C JC 2D 6D")) {
		t.Fatal("cards were not dealt one at a time", got)
	}
	twice := cards.Deck()
	twice[0] = twice[1]
	for _, deck := range [][]cards.Card{twice, cards.Deck()[:51]} {
		if _, err := Deal(deck); err == nil {
			t.Error("accepted a wrong deck")
		}
	}
}

func TestCards(t *testing.T) {
	for _, c := range []struct {
		total int
		play  Play
		want  int
		next  int
	}{
		{50, Play{Card: "AS"}, 0, 2},
		{50, Play{Card: "AH"}, 51, 2},
		{50, Play{Card: "2C"}, 52, 2},
		{50, Play{Card: "9D"}, 59, 2},
		{50, Play{Card: "4C"}, 50, 4},
		{50, Play{Card: "5C", Target: 3}, 50, 3},
		{50, Play{Card: "10C", Change: 10}, 60, 2},
		{50, Play{Card: "10C", Change: -10}, 40, 2},
		{5, Play{Card: "10C", Change: -10}, 0, 2},
		{50, Play{Card: "JC"}, 50, 2},
		{50, Play{Card: "QC", Change: 20}, 70, 2},
		{50, Play{Card: "QC", Change: -20}, 30, 2},
		{0, Play{Card: "KC"}, 99, 2},
		{99, Play{Card: "KC"}, 99, 2},
		{90, Play{Card: "9D"}, 99, 2},
	} {
		g := table(c.total, "3S", string(c.play.Card)+" 8S", "JD", "JH", "JS")
		play(t, g, 1, c.play)
		if g.Total() != c.want || g.Seat() != c.next {
			t.Errorf("%d and %v: total %d, seat %d", c.total, c.play, g.Total(), g.Seat())
		}
		if !slices.Equal(g.Cards(1), list("3S 8S")) || g.Left() != 0 {
			t.Error("no new card was drawn", g.Cards(1))
		}
	}
}

func TestRefused(t *testing.T) {
	for _, c := range []struct {
		total, seat int
		play        Play
	}{
		{0, 2, Play{Card: "JD"}},
		{0, 0, Play{Card: "JD"}},
		{0, 1, Play{Card: "JD"}},
		{91, 1, Play{Card: "9C"}},
		{0, 1, Play{Card: "9C", Change: 1}},
		{0, 1, Play{Card: "9C", Target: 2}},
		{90, 1, Play{Card: "10C", Change: 10}},
		{0, 1, Play{Card: "10C"}},
		{0, 1, Play{Card: "10C", Change: 20}},
		{0, 1, Play{Card: "5C"}},
		{0, 1, Play{Card: "5C", Target: 1}},
		{0, 1, Play{Card: "5C", Target: 3}},
		{0, 1, Play{Card: "5C", Target: 5}},
		{0, 1, Play{Card: ""}},
	} {
		g := table(c.total, "2S", "5C 9C 10C", "JD", "", "JS")
		g.outs = []Out{{Seat: 3}}
		if err := g.Play(c.seat, c.play); err == nil {
			t.Errorf("%d: accepted %v by seat %d", c.total, c.play, c.seat)
		}
		if g.Total() != c.total || g.Seat() != 1 || g.Left() != 1 || len(g.Cards(1)) != 3 {
			t.Error("a refused play changed the game")
		}
	}
}

func TestOut(t *testing.T) {
	g := table(80, "2S 3S 4S", "KC 2C", "2D 3D", "3H 6H", "JS 7S")
	play(t, g, 1, Play{Card: "KC"})
	if want := (Out{Seat: 2, Total: 99, Cards: list("2D 3D"), After: 1}); len(g.Outs()) != 1 || g.Outs()[0].Seat != want.Seat ||
		g.Outs()[0].Total != want.Total || g.Outs()[0].After != want.After || !slices.Equal(g.Outs()[0].Cards, want.Cards) {
		t.Fatal(g.Outs())
	}
	if g.Total() != Restart || g.Seat() != 3 || g.Counts() != [Seats]int{2, 0, 2, 2} || !slices.Equal(g.Alive(), []int{1, 3, 4}) {
		t.Fatal(g.Total(), g.Seat(), g.Counts(), g.Alive())
	}
	play(t, g, 3, Play{Card: "3H"})
	play(t, g, 4, Play{Card: "JS"})
	play(t, g, 1, Play{Card: "2C"})
	if g.Seat() != 3 {
		t.Fatal("a player who is out was not passed over")
	}
}

func TestLastOneWins(t *testing.T) {
	g := table(99, "2S 4S 6S", "JC", "9D", "3S JD", "JS 9S")
	play(t, g, 1, Play{Card: "JC"})
	if g.Seat() != 3 || g.Scores() != [Seats]int{1, 0, 1, 1} {
		t.Fatal(g.Seat(), g.Scores())
	}
	g.total = 95
	play(t, g, 3, Play{Card: "3S"})
	g.total = 99
	play(t, g, 4, Play{Card: "JS"})
	if g.Seat() != 3 || len(g.Outs()) != 2 {
		t.Fatal(g.Seat(), g.Outs())
	}
	g.total, g.hands[2] = 99, list("JH")
	play(t, g, 3, Play{Card: "JH"})
	if g.Seat() != 0 || !slices.Equal(g.Alive(), []int{3}) || g.Legal(3) != nil || g.Scores() != [Seats]int{1, 0, 3, 2} {
		t.Fatal(g.Seat(), g.Alive(), g.Outs(), g.Scores())
	}
}

func TestRefill(t *testing.T) {
	g := table(0, "2S", "2C 6C", "KD 3D", "2H 4H", "3S 9S")
	play(t, g, 1, Play{Card: "2C"})
	if g.Left() != 0 || g.Shuffles() != 0 {
		t.Fatal("refilled too early")
	}
	play(t, g, 2, Play{Card: "3D"})
	if g.Left() != 1 || g.Shuffles() != 1 || g.Counts() != [Seats]int{2, 2, 2, 2} {
		t.Fatal(g.Left(), g.Shuffles(), g.Counts())
	}
	// The plain cards of a player who is out come back, the king does not.
	g = table(90, "7S 7D", "KC 6C", "8D 9D", "JH 2H", "JS 9S")
	play(t, g, 1, Play{Card: "KC"})
	if len(g.Outs()) != 1 || !slices.Equal(g.used, list("8D 9D")) || g.Power() != Helpers-1 {
		t.Fatal(g.Outs(), g.used)
	}
	for _, card := range list("AS AH 4C 5C 9C 10C JC QC KC") {
		if want := card == "AH" || card == "9C"; plain(card) != want {
			t.Error(card, "plain", !want)
		}
	}
}

func TestClone(t *testing.T) {
	g := table(99, "2S 3S", "JC 2C", "9D", "9H 2H", "9S")
	copied := g.Clone()
	play(t, g, 1, Play{Card: "JC"})
	if copied.Seat() != 1 || copied.Counts() != [Seats]int{2, 1, 2, 1} || copied.Left() != 2 || len(copied.Outs()) != 0 {
		t.Error("the copy changed with the original")
	}
}

// Whatever is played, no card is lost or doubled, everybody holds five, one player
// is left, and the same deal gives the same game.
func TestRandomGames(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	var lengths []int
	var first [Seats]int
	for range 2000 {
		deck := cards.Deck()
		rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
		g, _ := Deal(deck)
		again, _ := Deal(deck)
		gone := 0
		first[g.Seat()-1]++
		for g.Seat() > 0 {
			legal := g.Legal(g.Seat())
			p := legal[rng.IntN(len(legal))]
			play(t, again, again.Seat(), p)
			outs := len(g.Outs())
			play(t, g, g.Seat(), p)
			if !plain(p.Card) {
				gone++
			}
			if now := g.Outs(); len(now) > outs {
				for _, card := range now[outs].Cards {
					if !plain(card) {
						gone++
					}
				}
			}
			held := slices.Concat(g.draw, g.used)
			for seat := 1; seat <= Seats; seat++ {
				if n := len(g.Cards(seat)); n != HandSize && !g.out(seat) {
					t.Fatal("seat", seat, "holds", n)
				}
				held = append(held, g.Cards(seat)...)
			}
			slices.SortFunc(held, cards.Compare)
			if len(slices.Compact(slices.Clone(held)))+gone != 52 || len(held)+gone != 52 || g.Total() < 0 || g.Total() > Limit || g.Power() != Helpers-gone {
				t.Fatal("cards", len(held), "gone", gone, "total", g.Total())
			}
		}
		if len(g.Alive()) != 1 || !slices.Equal(g.Played(), again.Played()) {
			t.Fatal(g.Alive(), "or another game from the same deal")
		}
		lengths = append(lengths, len(g.Played()))
	}
	if slices.Min(first[:]) < 400 {
		t.Error("the first player is not random", first)
	}
	slices.Sort(lengths)
	t.Logf("plays: median %d, 95%% %d, most %d", lengths[1000], lengths[1900], lengths[1999])
}
