// Package cards has the standard 52-card deck that the card games share.
package cards

import (
	"slices"
	"strings"
)

// Card is a rank followed by a suit, such as "2C", "10H" or "QS".
type Card string

const (
	suits = "CDSH"
	ranks = "2 3 4 5 6 7 8 9 10 J Q K A"
)

func (c Card) Suit() byte { return c[len(c)-1] }

func (c Card) Rank() string { return string(c[:len(c)-1]) }

// Deck lists every card by suit and then by rank, aces high.
func Deck() []Card {
	var deck []Card
	for _, suit := range suits {
		for rank := range strings.FieldsSeq(ranks) {
			deck = append(deck, Card(rank+string(suit)))
		}
	}
	return deck
}

var order = func() map[Card]int {
	index := make(map[Card]int)
	for i, card := range Deck() {
		index[card] = i
	}
	return index
}()

// Compare follows the order of Deck.
func Compare(a, b Card) int { return order[a] - order[b] }

// Complete tells whether the cards are the whole deck, in any order.
func Complete(deck []Card) bool {
	return slices.Equal(slices.SortedFunc(slices.Values(deck), Compare), Deck())
}
