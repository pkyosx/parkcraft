package main

import (
	"slices"
	"time"

	"ai-resort/internal/hearts"
	"ai-resort/internal/reversi"
)

const (
	cornerTaken = "corner"
	manyFlips   = "flips"
	leadChange  = "lead"
	queenOut    = "queen_out"
	queenTaken  = "queen"
	moonNear    = "moon"
	moonBroken  = "moon_broken"
	moonDone    = "moon_done"

	// momentHold is the extra time of a moment that viewers see slowly and from
	// close by, queenHold the one in which the table looks at the queen of spades.
	momentHold  = 2500 * time.Millisecond
	queenHold   = 1200 * time.Millisecond
	flipsToTell = 7
	// The lead in discs swaps almost every move, so only the end of a steady one
	// counts, and none while the board is still nearly empty.
	steadyLead = 6
	leadFrom   = 20
	// moonFrom is how many points one player holds alone before viewers are told
	// that all 26 may follow.
	moonFrom  = 20
	allPoints = 26

	// A match has few close moments, or they stop being special. One is kept for
	// the second half, and until lateFrom the last one is only spent on a great one.
	closeMoments = 3
	halfway      = 30
	lateFrom     = 50
)

// Moment marks a move that somebody who does not know the rules should notice.
type Moment struct {
	Kind string `json:"kind"`
	Seat int    `json:"seat"`
	// Count is the discs turned or the points taken.
	Count int `json:"count,omitempty"`
	// Lead is set when the move also ended a steady lead of the other side.
	Lead bool `json:"lead,omitempty"`
	// Close moments are shown slowly and from close by; the others are only told.
	Close bool  `json:"close,omitempty"`
	Hold  int64 `json:"hold_ms,omitempty"`
}

// momentous is a game with key moments. Each game keeps its kinds and its rules in a
// file of its own, and gives them the pause of approach or a Hold of its own.
type momentous interface{ markMoments() }

// mark finds the key moments of a match. Each one is worked out from its own move
// and the moves before it, never from later ones, because it goes on air together
// with its move.
func mark(t contested) {
	if t, ok := t.(momentous); ok {
		t.markMoments()
	}
}

func (m *Match) markMoments() {
	if m.reversi == nil {
		return
	}
	used := 0
	for at := range m.Events {
		moment := reversiMoment(m.Events[:at+1])
		if moment != nil && moment.deserves(at, used) {
			moment.approach()
			used++
		}
		m.Events[at].Moment = moment
	}
}

func (t *heartsTable) markMoments() {
	near := 0
	for at := range t.record.Events {
		t.record.Events[at].Moment, near = heartsMoment(t.record.Events[at], near)
	}
}

func reversiMoment(events []Event) *Moment {
	event := events[len(events)-1]
	if event.Opening || event.Move == nil || event.Move.Piece == "" {
		return nil
	}
	lead := leadTaken(events)
	to, flips := event.Move.To, len(event.Flipped)
	var found *Moment
	switch {
	case (to.X == 1 || to.X == reversi.Size) && (to.Y == 1 || to.Y == reversi.Size):
		found = newMoment(cornerTaken, event.Seat, flips)
	case flips >= flipsToTell:
		found = newMoment(manyFlips, event.Seat, flips)
	case lead:
		found = newMoment(leadChange, event.Seat, flips)
	default:
		return nil
	}
	found.Lead = lead
	return found
}

// leadTaken tells whether the last move ended a steady lead of the other side.
func leadTaken(events []Event) bool {
	at := len(events) - 1
	if at <= leadFrom {
		return false
	}
	ahead := func(at, seat int) bool {
		scores := events[at].Position.Scores
		return scores[seat-1] > scores[2-seat]
	}
	seat := events[at].Seat
	for back := 1; back <= steadyLead; back++ {
		if !ahead(at-back, 3-seat) {
			return false
		}
	}
	return ahead(at, seat)
}

// heartsMoment also passes on who is about to take everything.
func heartsMoment(event HeartsEvent, near int) (*Moment, int) {
	trick := event.Position.Trick
	if trick != nil && trick.Winner == 0 && event.Card == "QS" {
		return &Moment{Kind: queenOut, Seat: event.Seat, Hold: queenHold.Milliseconds()}, near
	}
	if trick == nil || trick.Winner == 0 || trick.Points == 0 {
		return nil, near
	}
	total := 0
	for _, points := range event.Position.Taken {
		total += points
	}
	if event.Position.Taken[trick.Winner-1] == allPoints {
		return newMoment(moonDone, trick.Winner, allPoints).approach(), 0
	}
	broken := near != 0 && near != trick.Winner
	first := near == 0 && total >= moonFrom && event.Position.Taken[trick.Winner-1] == total
	if broken {
		near = 0
	} else if first {
		near = trick.Winner
	}
	switch {
	case slices.ContainsFunc(trick.Plays, func(p hearts.Play) bool { return p.Card == "QS" }):
		return newMoment(queenTaken, trick.Winner, trick.Points).approach(), near
	case broken:
		return newMoment(moonBroken, trick.Winner, trick.Points).approach(), near
	case first:
		return newMoment(moonNear, trick.Winner, total).approach(), near
	}
	return nil, near
}

func newMoment(kind string, seat, count int) *Moment {
	return &Moment{Kind: kind, Seat: seat, Count: count}
}

func (m *Moment) approach() *Moment {
	m.Close, m.Hold = true, momentHold.Milliseconds()
	return m
}

// deserves tells whether a move is worth one of the close moments that are left,
// without knowing what is still to come.
func (m *Moment) deserves(at, used int) bool {
	weight := 1
	if m.Kind == cornerTaken {
		weight++
	}
	if m.Lead {
		weight++
	}
	switch {
	case used >= closeMoments, used == closeMoments-1 && at <= halfway:
		return false
	case used == closeMoments-1 && at < lateFrom:
		return weight > 2
	case used > 0:
		return weight > 1
	}
	return true
}

func (m *Moment) hold() time.Duration {
	if m == nil {
		return 0
	}
	return time.Duration(m.Hold) * time.Millisecond
}
