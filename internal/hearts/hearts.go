// Package hearts implements one hand of four-player Hearts.
package hearts

import (
	"errors"
	"slices"

	"ai-resort/internal/cards"
)

const (
	Seats    = 4
	HandSize = 13
	PassSize = 3

	opening  Card = "2C"
	queen    Card = "QS"
	allTaken      = 26
)

type Card = cards.Card

func Deck() []Card { return cards.Deck() }

func points(c Card) int {
	switch {
	case c == queen:
		return 13
	case c.Suit() == 'H':
		return 1
	}
	return 0
}

type Play struct {
	Seat int  `json:"seat"`
	Card Card `json:"card"`
}

// Trick has a Winner once all four cards are down.
type Trick struct {
	Number int    `json:"number"`
	Plays  []Play `json:"plays"`
	Winner int    `json:"winner,omitempty"`
	Points int    `json:"points"`
}

type Phase string

const (
	Passing  Phase = "passing"
	Playing  Phase = "playing"
	Complete Phase = "complete"
)

// Hand holds every seat's cards. Seats are numbered 1–4 clockwise.
type Hand struct {
	cards    [Seats][]Card
	sent     [Seats][]Card
	received [Seats][]Card
	tricks   []Trick
	taken    [Seats]int
	phase    Phase
	seat     int
	broken   bool
}

// Deal gives out the shuffled deck one card at a time, starting with seat 1.
func Deal(deck []Card) (*Hand, error) {
	if !cards.Complete(deck) {
		return nil, errors.New("a hand needs the standard 52-card deck")
	}
	h := &Hand{phase: Passing}
	for i, card := range deck {
		h.cards[i%Seats] = append(h.cards[i%Seats], card)
	}
	for seat := range h.cards {
		slices.SortFunc(h.cards[seat], cards.Compare)
	}
	return h, nil
}

func (h *Hand) Phase() Phase { return h.phase }

// Seat is the player to act during play, and 0 otherwise.
func (h *Hand) Seat() int { return h.seat }

func (h *Hand) Broken() bool { return h.broken }

func (h *Hand) Cards(seat int) []Card { return slices.Clone(h.cards[seat-1]) }

func (h *Hand) Sent(seat int) []Card { return slices.Clone(h.sent[seat-1]) }

// Received is empty until all four players have passed.
func (h *Hand) Received(seat int) []Card { return slices.Clone(h.received[seat-1]) }

func (h *Hand) Clone() *Hand {
	other := *h
	for seat := range h.cards {
		other.cards[seat] = slices.Clone(h.cards[seat])
	}
	other.tricks = h.Tricks()
	return &other
}

func (h *Hand) Passed(seat int) bool { return h.sent[seat-1] != nil }

func (h *Hand) Taken() [Seats]int { return h.taken }

// Tricks lists finished tricks and the one in progress, oldest first.
func (h *Hand) Tricks() []Trick {
	tricks := slices.Clone(h.tricks)
	for i := range tricks {
		tricks[i].Plays = slices.Clone(tricks[i].Plays)
	}
	return tricks
}

// Counts reports hand sizes. Passed cards stay counted until the exchange.
func (h *Hand) Counts() [Seats]int {
	var counts [Seats]int
	for seat := range h.cards {
		counts[seat] = len(h.cards[seat])
		if h.phase == Passing {
			counts[seat] += len(h.sent[seat])
		}
	}
	return counts
}

// Pass commits three cards for the player on the left. The fourth commitment
// exchanges the cards and gives the lead to the holder of the 2 of clubs.
func (h *Hand) Pass(seat int, passed []Card) error {
	if h.phase != Passing {
		return errors.New("passing is over")
	}
	if h.Passed(seat) {
		return errors.New("you have already passed")
	}
	chosen := slices.SortedFunc(slices.Values(passed), cards.Compare)
	if len(chosen) != PassSize || len(slices.Compact(slices.Clone(chosen))) != PassSize {
		return errors.New("pass exactly three different cards")
	}
	for _, card := range chosen {
		if !slices.Contains(h.cards[seat-1], card) {
			return errors.New("you can only pass cards from your own hand")
		}
	}
	h.cards[seat-1] = slices.DeleteFunc(h.cards[seat-1], func(card Card) bool { return slices.Contains(chosen, card) })
	h.sent[seat-1] = chosen
	for other := 1; other <= Seats; other++ {
		if !h.Passed(other) {
			return nil
		}
	}
	for from := range Seats {
		to := (from + 1) % Seats
		h.received[to] = slices.Clone(h.sent[from])
		h.cards[to] = append(h.cards[to], h.sent[from]...)
		slices.SortFunc(h.cards[to], cards.Compare)
	}
	h.phase = Playing
	for seat := range h.cards {
		if slices.Contains(h.cards[seat], opening) {
			h.seat = seat + 1
		}
	}
	return nil
}

func (h *Hand) current() *Trick {
	if len(h.tricks) == 0 || h.tricks[len(h.tricks)-1].Winner != 0 {
		return nil
	}
	return &h.tricks[len(h.tricks)-1]
}

// Legal lists the cards the seat may play now, and nothing out of turn.
func (h *Hand) Legal(seat int) []Card {
	if h.phase != Playing || seat != h.seat {
		return nil
	}
	hand := h.cards[seat-1]
	only := func(keep func(Card) bool) []Card {
		return slices.DeleteFunc(slices.Clone(hand), func(card Card) bool { return !keep(card) })
	}
	var legal []Card
	trick := h.current()
	switch {
	case len(h.tricks) == 0:
		return []Card{opening}
	case trick == nil:
		if !h.broken {
			legal = only(func(card Card) bool { return card.Suit() != 'H' })
		}
	default:
		led := trick.Plays[0].Card.Suit()
		legal = only(func(card Card) bool { return card.Suit() == led })
		if len(legal) == 0 && trick.Number == 1 {
			legal = only(func(card Card) bool { return points(card) == 0 })
		}
	}
	if len(legal) == 0 {
		return slices.Clone(hand)
	}
	return legal
}

func (h *Hand) Play(seat int, card Card) error {
	if h.phase != Playing || seat != h.seat {
		return errors.New("it is not your turn")
	}
	if !slices.Contains(h.Legal(seat), card) {
		return errors.New("card not playable; choose from legal_cards")
	}
	trick := h.current()
	if trick == nil {
		h.tricks = append(h.tricks, Trick{Number: len(h.tricks) + 1})
		trick = h.current()
	}
	h.cards[seat-1] = slices.DeleteFunc(h.cards[seat-1], func(held Card) bool { return held == card })
	trick.Plays = append(trick.Plays, Play{Seat: seat, Card: card})
	trick.Points += points(card)
	led := trick.Plays[0].Card.Suit()
	if card.Suit() == 'H' || card == queen && led != 'S' {
		h.broken = true
	}
	if len(trick.Plays) < Seats {
		h.seat = seat%Seats + 1
		return nil
	}
	best := trick.Plays[0]
	for _, play := range trick.Plays[1:] {
		if play.Card.Suit() == led && cards.Compare(play.Card, best.Card) > 0 {
			best = play
		}
	}
	trick.Winner = best.Seat
	h.taken[best.Seat-1] += trick.Points
	h.seat = best.Seat
	if trick.Number == HandSize {
		h.phase, h.seat = Complete, 0
	}
	return nil
}

// Score turns the points taken in a finished hand into penalty scores. Taking
// all 26 costs that player nothing and each opponent 26.
func Score(taken [Seats]int) [Seats]int {
	moon := slices.Index(taken[:], allTaken)
	if moon < 0 {
		return taken
	}
	scores := [Seats]int{allTaken, allTaken, allTaken, allTaken}
	scores[moon] = 0
	return scores
}
