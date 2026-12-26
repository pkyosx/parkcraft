// Package ninetynine implements one game of four-player Ninety-Nine: the count on
// the table may never pass 99, and whoever cannot play is out.
package ninetynine

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"

	"ai-resort/internal/cards"
)

const (
	Seats    = 4
	HandSize = 5
	Limit    = 99
	// Restart is the count from which the others go on when somebody is out.
	Restart = 50
	// Helpers is how many cards help whoever holds them. Each works only once.
	Helpers = 25

	reset cards.Card = "AS"
)

// Play is one card with the choice some cards ask for. Change is the points a 10
// or a queen adds, and Target the seat a 5 names.
type Play struct {
	Card   cards.Card `json:"card"`
	Change int        `json:"change,omitempty"`
	Target int        `json:"target,omitempty"`
}

// Played is a card on the table. Total is the count after it.
type Played struct {
	Seat int `json:"seat"`
	Play
	Total int `json:"total"`
}

// Out is a player who had no card to play. Their hand is laid open, and the count
// goes back from Total to Restart.
type Out struct {
	Seat  int          `json:"seat"`
	Total int          `json:"total"`
	Cards []cards.Card `json:"cards"`
	// After is how many cards had been played by then.
	After int `json:"after"`
}

// Game holds every hand. Seats are numbered 1–4 clockwise.
type Game struct {
	hands [Seats][]cards.Card
	draw  []cards.Card
	// used holds the plain cards that will be shuffled into the next draw pile.
	used      []cards.Card
	burnt     int
	shuffles  int
	seed      [32]byte
	played    []Played
	outs      []Out
	total     int
	seat      int
	direction int
}

// Deal gives out five cards each, one at a time, and leaves the rest to draw from.
// The first player is random.
func Deal(deck []cards.Card) (*Game, error) {
	if !cards.Complete(deck) {
		return nil, errors.New("a game needs the standard 52-card deck")
	}
	g := &Game{direction: 1, draw: slices.Clone(deck[Seats*HandSize:]), seed: sha256.Sum256(fmt.Append(nil, deck))}
	g.seat = 1 + g.random("first").IntN(Seats)
	for i, card := range deck[:Seats*HandSize] {
		g.hands[i%Seats] = append(g.hands[i%Seats], card)
	}
	for seat := range g.hands {
		slices.SortFunc(g.hands[seat], cards.Compare)
	}
	return g, nil
}

// random follows from the deal, which nobody at the table can know, so a recorded
// game can be played again.
func (g *Game) random(what string) *rand.Rand {
	return rand.New(rand.NewChaCha8(sha256.Sum256(append(g.seed[:], what...))))
}

func (g *Game) Clone() *Game {
	other := *g
	for seat := range g.hands {
		other.hands[seat] = slices.Clone(g.hands[seat])
	}
	other.draw, other.used, other.played, other.outs = slices.Clone(g.draw), slices.Clone(g.used), g.Played(), g.Outs()
	return &other
}

// Seat is the player to act, and 0 once the game is over.
func (g *Game) Seat() int { return g.seat }

func (g *Game) Total() int { return g.total }

// Direction is 1 when the turn passes to the next higher seat, and -1 otherwise.
func (g *Game) Direction() int { return g.direction }

func (g *Game) Left() int { return len(g.draw) }

// Power is how many helping cards are still in hands or to be drawn.
func (g *Game) Power() int { return Helpers - g.burnt }

// Shuffles is how often the draw pile has been made up again.
func (g *Game) Shuffles() int { return g.shuffles }

func (g *Game) Cards(seat int) []cards.Card { return slices.Clone(g.hands[seat-1]) }

func (g *Game) Played() []Played { return slices.Clone(g.played) }

func (g *Game) Outs() []Out { return slices.Clone(g.outs) }

func (g *Game) Counts() [Seats]int {
	var counts [Seats]int
	for seat := range g.hands {
		counts[seat] = len(g.hands[seat])
	}
	return counts
}

func (g *Game) out(seat int) bool {
	return slices.ContainsFunc(g.outs, func(o Out) bool { return o.Seat == seat })
}

// Alive lists the players still in. Once the game is over that is the winner.
func (g *Game) Alive() []int {
	var seats []int
	for seat := 1; seat <= Seats; seat++ {
		if !g.out(seat) {
			seats = append(seats, seat)
		}
	}
	return seats
}

// Scores counts the players each seat outlasted, so the winner has 3.
func (g *Game) Scores() [Seats]int {
	var scores [Seats]int
	for seat := range scores {
		scores[seat] = len(g.outs)
	}
	for i, o := range g.outs {
		scores[o.Seat-1] = i
	}
	return scores
}

// after counts the total once the card is down. It passes Limit for a card that
// may not be played.
func after(total int, p Play) int {
	switch rank := p.Card.Rank(); rank {
	case "A":
		if p.Card == reset {
			return 0
		}
		return total + 1
	case "4", "5", "J":
		return total
	case "10", "Q":
		return max(total+p.Change, 0)
	case "K":
		return Limit
	default:
		points, _ := strconv.Atoi(rank)
		return total + points
	}
}

// choices lists the ways to play a card, whatever the count.
func (g *Game) choices(seat int, card cards.Card) []Play {
	switch card.Rank() {
	case "10":
		return []Play{{Card: card, Change: 10}, {Card: card, Change: -10}}
	case "Q":
		return []Play{{Card: card, Change: 20}, {Card: card, Change: -20}}
	case "5":
		var list []Play
		for _, target := range g.Alive() {
			if target != seat {
				list = append(list, Play{Card: card, Target: target})
			}
		}
		return list
	}
	return []Play{{Card: card}}
}

// Legal lists the plays the seat may make now, and nothing out of turn.
func (g *Game) Legal(seat int) []Play {
	if seat == 0 || seat != g.seat {
		return nil
	}
	var legal []Play
	for _, card := range g.hands[seat-1] {
		for _, play := range g.choices(seat, card) {
			if after(g.total, play) <= Limit {
				legal = append(legal, play)
			}
		}
	}
	return legal
}

// next is the nearest seat still in, in the current direction.
func (g *Game) next(from int) int {
	for step := 1; step < Seats; step++ {
		seat := (from-1+step*g.direction+Seats*Seats)%Seats + 1
		if !g.out(seat) {
			return seat
		}
	}
	return from
}

// plain cards only add their points. All others help whoever holds them.
func plain(card cards.Card) bool {
	switch card.Rank() {
	case "4", "5", "10", "J", "Q", "K":
		return false
	}
	return card != reset
}

// Helps tells whether a card does more than add its points.
func Helps(card cards.Card) bool { return !plain(card) }

func (g *Game) discard(list ...cards.Card) {
	for _, card := range list {
		if plain(card) {
			g.used = append(g.used, card)
		} else {
			g.burnt++
		}
	}
}

// refill makes a new draw pile out of the plain cards that were used. The others
// never come back, so sooner or later somebody cannot play and one player is left.
// At most 20 cards are in hands and 27 are plain, so there is always one to draw.
func (g *Game) refill() {
	g.shuffles++
	slices.SortFunc(g.used, cards.Compare)
	g.random(fmt.Sprint("shuffle ", g.shuffles)).Shuffle(len(g.used), func(i, j int) { g.used[i], g.used[j] = g.used[j], g.used[i] })
	g.draw, g.used = g.used, nil
}

// Play lays the card down, draws a new one, and then puts the next player out if
// they cannot play. After that every card fits again, so one play never costs more
// than one player.
func (g *Game) Play(seat int, play Play) error {
	if seat == 0 || seat != g.seat {
		return errors.New("it is not your turn")
	}
	if !slices.Contains(g.Legal(seat), play) {
		return errors.New("play one of legal_plays, with its change or target")
	}
	hand := &g.hands[seat-1]
	*hand = slices.DeleteFunc(*hand, func(held cards.Card) bool { return held == play.Card })
	g.total = after(g.total, play)
	g.played = append(g.played, Played{Seat: seat, Play: play, Total: g.total})
	g.discard(play.Card)
	if len(g.draw) == 0 {
		g.refill()
	}
	*hand = append(*hand, g.draw[0])
	g.draw = g.draw[1:]
	slices.SortFunc(*hand, cards.Compare)
	if play.Card.Rank() == "4" {
		g.direction = -g.direction
	}
	g.seat = g.next(seat)
	if play.Target > 0 {
		g.seat = play.Target
	}
	if len(g.Legal(g.seat)) > 0 {
		return nil
	}
	loser := g.seat
	g.outs = append(g.outs, Out{Seat: loser, Total: g.total, Cards: g.hands[loser-1], After: len(g.played)})
	g.discard(g.hands[loser-1]...)
	g.hands[loser-1], g.total = nil, Restart
	g.seat = g.next(loser)
	if len(g.outs) == Seats-1 {
		g.seat = 0
	}
	return nil
}
