package hearts

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func named(list string) []Card {
	var out []Card
	for _, name := range strings.Fields(list) {
		out = append(out, Card(name))
	}
	return out
}

func playing(seat int, hands ...string) *Hand {
	h := &Hand{phase: Playing, seat: seat, tricks: []Trick{{Number: 1, Winner: seat}}}
	for i, hand := range hands {
		h.cards[i] = named(hand)
	}
	return h
}

func play(t *testing.T, h *Hand, list string) {
	t.Helper()
	for _, card := range named(list) {
		if err := h.Play(h.Seat(), card); err != nil {
			t.Fatalf("%s by seat %d: %v", card, h.Seat(), err)
		}
	}
}

func suitHands(t *testing.T) *Hand {
	t.Helper()
	bySuit, deck := Deck(), []Card(nil)
	for rank := range HandSize {
		for suit := range Seats {
			deck = append(deck, bySuit[suit*HandSize+rank])
		}
	}
	h, err := Deal(deck)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestDeal(t *testing.T) {
	deck := Deck()
	h, err := Deal(deck)
	if err != nil {
		t.Fatal(err)
	}
	if h.Counts() != [Seats]int{13, 13, 13, 13} || h.Phase() != Passing || h.Seat() != 0 {
		t.Fatalf("unexpected opening state: %v %s %d", h.Counts(), h.Phase(), h.Seat())
	}
	if got := h.Cards(2)[:3]; !slices.Equal(got, named("3C 7C JC")) {
		t.Fatalf("cards were not dealt one at a time: %v", got)
	}
	deck[0] = deck[1]
	if _, err := Deal(deck); err == nil {
		t.Fatal("a repeated card should be rejected")
	}
	if _, err := Deal(Deck()[:51]); err == nil {
		t.Fatal("a short deck should be rejected")
	}
}

func TestPass(t *testing.T) {
	h := suitHands(t)
	for _, bad := range []string{"2C 3C", "2C 2C 3C", "2C 3C 4C 5C", "2C 3C 2D", "2C 3C ZZ"} {
		if err := h.Pass(1, named(bad)); err == nil {
			t.Fatalf("pass %q should be rejected", bad)
		}
	}
	for _, pass := range []struct {
		seat int
		list string
	}{{1, "4C 2C 3C"}, {2, "2D 3D 4D"}, {3, "2S 3S 4S"}} {
		if err := h.Pass(pass.seat, named(pass.list)); err != nil {
			t.Fatal(err)
		}
	}
	if h.Phase() != Passing || len(h.Received(2)) != 0 || h.Counts() != [Seats]int{13, 13, 13, 13} {
		t.Fatal("cards moved before every player had passed")
	}
	if err := h.Pass(1, named("5C 6C 7C")); err == nil {
		t.Fatal("a second pass should be rejected")
	}
	if err := h.Pass(4, named("2H 3H 4H")); err != nil {
		t.Fatal(err)
	}
	for seat, want := range []string{"2H 3H 4H", "2C 3C 4C", "2D 3D 4D", "2S 3S 4S"} {
		if got := h.Received(seat + 1); !slices.Equal(got, named(want)) {
			t.Fatalf("seat %d received %v, want %s", seat+1, got, want)
		}
	}
	if h.Phase() != Playing || h.Seat() != 2 || !slices.Equal(h.Legal(2), named("2C")) {
		t.Fatalf("the new holder of 2C should lead it: seat %d, %v", h.Seat(), h.Legal(2))
	}
}

func TestLegal(t *testing.T) {
	for _, test := range []struct {
		name  string
		hand  string
		trick *Trick
		open  bool
		want  string
	}{
		{"follows the suit led", "3D 9D AS 2H", &Trick{Number: 2, Plays: []Play{{4, "5D"}}}, false, "3D 9D"},
		{"discards anything when void", "3D QS 2H", &Trick{Number: 2, Plays: []Play{{4, "5C"}}}, false, "3D QS 2H"},
		{"keeps point cards off the first trick", "3D QS 2H", &Trick{Number: 1, Plays: []Play{{4, "2C"}}}, false, "3D"},
		{"allows points on the first trick with nothing else", "QS 2H", &Trick{Number: 1, Plays: []Play{{4, "2C"}}}, false, "QS 2H"},
		{"cannot lead unbroken hearts", "3D QS 2H", nil, false, "3D QS"},
		{"leads hearts once broken", "3D QS 2H", nil, true, "3D QS 2H"},
		{"leads unbroken hearts with nothing else", "2H 9H", nil, false, "2H 9H"},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := playing(1, test.hand)
			h.broken = test.open
			if test.trick != nil {
				h.tricks = []Trick{*test.trick}
			}
			if got := h.Legal(1); !slices.Equal(got, named(test.want)) {
				t.Fatalf("got %v, want %s", got, test.want)
			}
			if got := h.Legal(2); got != nil {
				t.Fatalf("a waiting seat got legal cards: %v", got)
			}
		})
	}
}

func TestPlay(t *testing.T) {
	h := playing(4, "KD 2C", "AS 3C", "QS 4C", "10D 5C")
	if err := h.Play(1, "KD"); err == nil {
		t.Fatal("playing out of turn should be rejected")
	}
	if err := h.Play(4, "KD"); err == nil {
		t.Fatal("a card from another hand should be rejected")
	}
	play(t, h, "10D KD AS QS")
	trick := h.Tricks()[1]
	if trick.Winner != 1 || trick.Points != 13 || h.Taken() != [Seats]int{13} || h.Seat() != 1 {
		t.Fatalf("highest card of the led suit should win: %+v %v", trick, h.Taken())
	}
	if !h.Broken() {
		t.Fatal("discarding the queen of spades should break hearts")
	}

	h = playing(1, "2S 2D", "QS 3D", "KS 4D", "4S 5D")
	play(t, h, "2S QS KS 4S")
	if h.Broken() || h.Seat() != 3 {
		t.Fatal("following with the queen of spades should not break hearts")
	}

	h = playing(1, "2C 2D", "3C 3D", "2H 4D", "4C 5D")
	play(t, h, "2C 3C 2H 4C")
	if !h.Broken() || h.Taken() != [Seats]int{0, 0, 0, 1} {
		t.Fatalf("a discarded heart should break hearts and cost the winner: %v", h.Taken())
	}
}

func TestHand(t *testing.T) {
	for seed := range uint64(500) {
		rng := rand.New(rand.NewPCG(seed, 0))
		deck := Deck()
		rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
		h, err := Deal(deck)
		if err != nil {
			t.Fatal(err)
		}
		for seat := 1; seat <= Seats; seat++ {
			if err := h.Pass(seat, h.Cards(seat)[:PassSize]); err != nil {
				t.Fatal(err)
			}
		}
		seen := map[Card]bool{}
		for h.Phase() == Playing {
			legal := h.Legal(h.Seat())
			card := legal[rng.IntN(len(legal))]
			if seen[card] {
				t.Fatalf("seed %d: %s played twice", seed, card)
			}
			seen[card] = true
			play(t, h, string(card))
		}
		total := 0
		for _, points := range h.Taken() {
			total += points
		}
		if len(seen) != 52 || len(h.Tricks()) != 13 || total != 26 || h.Counts() != [Seats]int{} {
			t.Fatalf("seed %d: %d cards, %d tricks, %d points", seed, len(seen), len(h.Tricks()), total)
		}
	}
}

func TestScore(t *testing.T) {
	for _, test := range []struct{ taken, want [Seats]int }{
		{[Seats]int{3, 0, 14, 9}, [Seats]int{3, 0, 14, 9}},
		{[Seats]int{0, 26, 0, 0}, [Seats]int{26, 0, 26, 26}},
	} {
		if got := Score(test.taken); got != test.want {
			t.Fatalf("Score(%v) = %v, want %v", test.taken, got, test.want)
		}
	}
}
