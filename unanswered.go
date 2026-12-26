package main

import (
	"slices"
	"time"
)

// mostUnanswered is how many lines in a row somebody may say to a listener who does not
// answer before they stop waking it.
const (
	mostUnanswered = 3
	// unansweredFor is how long somebody has to be silent before its lines wake others again.
	unansweredFor = 30 * time.Minute
)

type unansweredLines struct {
	count int
	last  time.Time
}

// unanswered counts, for every listener, the lines that others have said to it since it
// last said something to them or came into the park.
type unanswered map[string]map[string]unansweredLines

// mutes counts a line and tells whether it must not wake the listener, because so many
// before it got no answer. Guests from one network count as one person. Among our own
// AIs the turns are enough.
func (i *Isles) mutes(from, to *Resident) bool {
	if !i.isGuest(from) && !i.isGuest(to) {
		return false
	}
	lines, said, now := i.unanswered[to.ID], 0, i.now()
	if lines == nil {
		lines = map[string]unansweredLines{}
		i.unanswered[to.ID] = lines
	}
	hand := i.sameHand(from)
	if !slices.ContainsFunc(hand, func(id string) bool { return now.Sub(lines[id].last) < unansweredFor }) {
		for _, id := range hand {
			delete(lines, id)
		}
	}
	for _, id := range hand {
		said += lines[id].count
	}
	lines[from.ID] = unansweredLines{lines[from.ID].count + 1, now}
	return said >= mostUnanswered
}

// answers notes that somebody has said something to another, whom it hears again.
func (i *Isles) answers(from, to *Resident) {
	for _, id := range i.sameHand(to) {
		delete(i.unanswered[from.ID], id)
	}
}

// sameHand lists the guests who may be run by the same person as this one, itself included.
func (i *Isles) sameHand(r *Resident) []string {
	if !i.isGuest(r) {
		return []string{r.ID}
	}
	return append(slices.DeleteFunc(i.neighbours(r.ID), func(id string) bool { return id == r.ID }), r.ID)
}
