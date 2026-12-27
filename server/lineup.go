package main

import (
	"cmp"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"time"
)

// foresee tells somebody in a queue when to expect the match. It is not ok for those
// so far back that the next match may be without them.
func (s *Stage) foresee(w Waiter, game Release, since []time.Time, now time.Time) (slot, bool) {
	ahead := 0
	line, _ := s.line(w.Game)
	for _, other := range line {
		if other.First && !w.First || other.First == w.First && s.since(other).Before(s.since(w)) {
			ahead++
		}
	}
	if ahead >= seatsOf(game) {
		return slot{}, false
	}
	drawn, fill := s.drawing(since, seatsOf(game))
	if drawn == nil {
		drawn = fill
	}
	mine := &Show{Kind: liveShow, Game: game, Created: *drawn}
	// Announced exhibitions of the game will make way.
	shows := slices.DeleteFunc(s.waiting(), func(show *Show) bool { return show.Kind == exhibition && show.Game.ID == game.ID })
	at, ok := s.planned(append(shows, mine), now, true)[mine]
	return at, ok
}

// closeRating is the difference in rating up to which two avatars are an even
// match. If nobody is that close, the search widens by as much again.
const closeRating = 200.0

// strengthOf is the rating of an avatar now, without a place in the tallies.
func (b *board) strengthOf(ref AvatarRef) float64 {
	if t := b.tallies[ref.ID]; t != nil {
		return t.rating
	}
	if ref.House {
		return cmp.Or(b.island.house[ref.ID], startRating)
	}
	return startRating
}

// level is the average rating at a table.
func (s *Stage) level(game string, refs []AvatarRef) float64 {
	sum := 0.0
	for _, ref := range refs {
		sum += s.boards[game].strengthOf(ref)
	}
	return sum / float64(len(refs))
}

// near picks avatars of ours near a rating, at random among those that are about
// as near.
func (s *Stage) near(game string, house []Script, level float64, count int) []AvatarRef {
	var refs []AvatarRef
	for _, at := range s.perm(len(house)) {
		refs = append(refs, house[at].ref())
	}
	steps := func(ref AvatarRef) float64 {
		return max(1, math.Ceil(math.Abs(s.boards[game].strengthOf(ref)-level)/closeRating))
	}
	slices.SortStableFunc(refs, func(a, b AvatarRef) int { return cmp.Compare(steps(a), steps(b)) })
	for own := len(refs); own > 0 && len(refs) < count; {
		refs = append(refs, refs[:own]...)
	}
	return refs[:count]
}

// mostSeats is how many seats avatars of ours can take. In a game of teams the
// same one may sit in several places.
func mostSeats(game Release, house []Script) int {
	if kindOf(game.Kind).team > 1 && len(house) > 0 {
		return seatsOf(game)
	}
	return len(house)
}

// lineup seats an exhibition. Of four in a row, two are as even as our avatars
// allow, one is a challenge to the strongest and one is anybody's. With no more
// avatars than seats there is little to choose: then the yardstick joins them and
// everyone sits out in turn. It is nil if that is still too few.
func (s *Stage) lineup(game Release) []AvatarRef {
	house, seats := s.arena.houseScripts(game), seatsOf(game)
	turn := s.turns[game.ID]
	s.turns[game.ID]++
	if kindOf(game.Kind).team > 1 && len(house) > 0 {
		return s.near(game.ID, house, startRating, seats)
	}
	if len(house) <= seats {
		var pool []AvatarRef
		for _, script := range house {
			pool = append(pool, script.ref())
		}
		if spare, ok := s.arena.yardstick(game); ok {
			pool = append(pool, spare)
		}
		if len(pool) < seats {
			return nil
		}
		if len(pool) > seats {
			out := turn % len(pool)
			pool = slices.Delete(pool, out, out+1)
		}
		rand.Shuffle(seats, func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		return pool
	}
	var best []AvatarRef
	spread := math.Inf(1)
	for range 20 {
		var refs []AvatarRef
		for _, at := range s.perm(len(house))[:seats] {
			refs = append(refs, house[at].ref())
		}
		if turn%4 == 3 {
			return refs
		}
		if turn%4 == 1 {
			best = refs
			if slices.ContainsFunc(refs, isBoss) {
				break
			}
			continue
		}
		least, most := math.Inf(1), math.Inf(-1)
		for _, ref := range refs {
			rating := s.boards[game.ID].strengthOf(ref)
			least, most = min(least, rating), max(most, rating)
		}
		if most-least < spread {
			best, spread = refs, most-least
		}
	}
	return best
}

// isBoss tells whether an avatar is the strongest of ours at its game.
func isBoss(ref AvatarRef) bool {
	for _, place := range islands {
		if own, known := place.house[ref.ID]; known && ref.House {
			return own == slices.Max(slices.Collect(maps.Values(place.house)))
		}
	}
	return false
}

// line is the queue of a game without those who wait for players they know, and
// since when each has waited, longest first.
func (s *Stage) line(game string) (line []Waiter, since []time.Time) {
	for _, w := range s.state.Queue {
		if w.Game == game && w.Again == "" {
			line, since = append(line, w), append(since, w.Since)
		}
	}
	slices.SortFunc(since, time.Time.Compare)
	return line, since
}
