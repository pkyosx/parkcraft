package main

import (
	"slices"
	"time"
)

// foresee tells somebody in a queue when to expect the match. It is nil for those
// so far back that the next match may be without them.
func (s *Stage) foresee(w Waiter, game Release, since []time.Time, now time.Time) *time.Time {
	ahead := 0
	for _, other := range s.state.Queue {
		if other.Game == w.Game && (other.First && !w.First || other.First == w.First && other.Since.Before(w.Since)) {
			ahead++
		}
	}
	if ahead >= seatsOf(game) {
		return nil
	}
	drawn, fill := drawing(since, seatsOf(game))
	if drawn == nil {
		drawn = fill
	}
	mine := &Show{Kind: liveShow, Game: game, Created: *drawn}
	// Announced exhibitions of the game will make way.
	shows := slices.DeleteFunc(s.waiting(), func(show *Show) bool { return show.Kind == exhibition && show.Game.ID == game.ID })
	at, ok := s.planned(append(shows, mine), now, true)[mine]
	if !ok {
		return nil
	}
	start := at.start.UTC()
	return &start
}
