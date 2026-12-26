package main

import (
	"slices"

	"ai-resort/internal/cards"
	"ai-resort/internal/hearts"
)

type hands = [hearts.Seats][]hearts.Card

// ShownEvent is a move as the audience sees it. Hands are kept out of HeartsEvent,
// which players read too, so that no view of a table can hold them by mistake.
type ShownEvent struct {
	HeartsEvent
	// Hands holds the cards of every seat, as dealt and once more after passing.
	// What a seat still holds later follows from the cards it has played.
	Hands *hands `json:"hands,omitempty"`
}

// shown adds the hands to the moves of a finished table. An unfinished one gets
// none: somebody may still have to decide there.
func (t *heartsTable) shown(events []HeartsEvent) []ShownEvent {
	list := make([]ShownEvent, len(events))
	for i, event := range events {
		list[i].HeartsEvent = event
	}
	if t.hand == nil || t.hand.Phase() != hearts.Complete {
		return list
	}
	var dealt, passed hands
	for _, event := range events {
		if event.Action == "play" {
			passed[event.Seat-1] = append(passed[event.Seat-1], event.Card)
		}
	}
	for at := range passed {
		slices.SortFunc(passed[at], cards.Compare)
		received := t.hand.Received(at + 1)
		dealt[at] = append(slices.DeleteFunc(slices.Clone(passed[at]), func(card hearts.Card) bool { return slices.Contains(received, card) }), t.hand.Sent(at+1)...)
		slices.SortFunc(dealt[at], cards.Compare)
	}
	for i, event := range events {
		switch {
		case event.Action == "deal":
			list[i].Hands = &dealt
		case event.Action == "pass" && event.Position.Phase == string(hearts.Playing):
			list[i].Hands = &passed
		}
	}
	return list
}
