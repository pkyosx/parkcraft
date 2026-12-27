package main

import (
	"slices"
	"time"
)

// How long the end of a review stays on the page.
const (
	summonedShown = 10 * time.Minute
	fizzledShown  = time.Minute
)

// Summons is what everybody may know of a program under review. The words do not tell
// that there is a review: that one was rejected is for its author alone.
type Summons struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color int    `json:"color"`
	// Look is left out for the staff, as it is for residents.
	Look any `json:"look,omitempty"`
	// Status is waiting, casting, summoned or fizzled.
	Status string    `json:"status"`
	Since  time.Time `json:"since"`
}

// summons lists the newest programs for a game that are under review, those that the
// reviewer has first. There are none while programs play without a review.
func (a *Arena) summons(game string) []Summons {
	if _, on := a.resort.reviews.asked(); !on || !slices.Contains(entryGames, game) {
		return nil
	}
	var list []Summons
	for _, script := range a.newestScripts() {
		if script.Game != game || script.Author == platform {
			continue
		}
		if status, since := a.resort.reviews.progress(script); status != "" {
			if who, known := a.resort.entrants.get(script.Author); known {
				one := Summons{ID: script.Author, Name: who.shown(), Color: who.color(), Status: status, Since: since.UTC()}
				if who.duty() == nil {
					one.Look = a.isles.looks.shown(script.Author).Differences()
				}
				list = append(list, one)
			}
		}
	}
	a.isles.mu.Lock()
	defer a.isles.mu.Unlock()
	list = slices.DeleteFunc(list, func(one Summons) bool { return a.isles.unseen(one.ID) })
	slices.SortStableFunc(list, func(a, b Summons) int {
		if first := a.Status == "casting"; first != (b.Status == "casting") {
			if first {
				return -1
			}
			return 1
		}
		return a.Since.Compare(b.Since)
	})
	return list
}

// progress is empty for a program that nobody waits for any longer.
func (r *reviews) progress(script Script) (status string, since time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key, now := script.programKey(), r.now()
	item := r.known(key)
	switch item.Status {
	case pendingReview:
		for _, work := range r.leases {
			if work.key == key && !now.After(work.until) {
				return "casting", work.until.Add(-reviewLease)
			}
		}
		return "waiting", script.Added
	case approvedReview:
		if now.Sub(item.Time) < summonedShown {
			return "summoned", item.Time
		}
	case rejectedReview:
		if now.Sub(item.Time) < fizzledShown {
			return "fizzled", item.Time
		}
	}
	return "", time.Time{}
}
