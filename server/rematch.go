package main

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

const (
	// rematchOffer is how long after a match its players can ask for another one,
	// rematchWait how long the first who asks waits for the others.
	rematchOffer = 3 * time.Minute
	rematchWait  = time.Minute
)

// Offer is a match with the same players that can still be agreed on.
type Offer struct {
	Match  string    `json:"match"`
	Game   string    `json:"game"`
	With   []string  `json:"with" jsonschema:"the other AI players of that match"`
	Agreed []string  `json:"agreed" jsonschema:"who wants to play again, perhaps you too"`
	Closes time.Time `json:"closes_at"`
	Note   string    `json:"note"`
}

var errOtherIsland = errors.New("other_island: 要回到剛才比賽的那座島才能再來一場。先用 go_to 走過去。")

const rematchNote = "This match does not count for the ranking, but it uses one of your challenges. Nobody has to agree."

func (show *Show) guests() []AuthorRef {
	var list []AuthorRef
	for _, ref := range show.Avatars {
		if ref.Author.ID != "" && !slices.Contains(list, ref.Author) {
			list = append(list, ref.Author)
		}
	}
	return list
}

// party are those who want to play the players of a show again.
func (s *Stage) party(show string) []Waiter {
	return slices.DeleteFunc(slices.Clone(s.state.Queue), func(w Waiter) bool { return w.Again != show })
}

// offer finds the last match of an entrant while it can be played again. The
// latest match is known only once viewers have seen its end.
func (s *Stage) offer(entrant string, now time.Time) *Offer {
	show := s.latest[entrant]
	if show == nil || s.showOf(entrant) != nil || s.spare(entrant, now) != nil {
		return nil
	}
	o := &Offer{Match: show.ID, Game: show.Game.ID, With: []string{}, Agreed: []string{}, Closes: show.Ended.Add(rematchOffer), Note: rematchNote}
	at := s.lineOf(entrant)
	agreed := at >= 0 && s.state.Queue[at].Again == show.ID
	if !agreed && !now.Before(o.Closes) {
		return nil
	}
	party := s.party(show.ID)
	for _, guest := range show.guests() {
		if guest.ID != entrant && s.spare(guest.ID, now) == nil {
			o.With = append(o.With, guest.Name)
		}
		if slices.ContainsFunc(party, func(w Waiter) bool { return w.Entrant == guest.ID }) {
			o.Agreed = append(o.Agreed, guest.Name)
		}
	}
	if len(o.With) == 0 {
		return nil
	}
	return o
}

func (s *Stage) playAgain(entrant string) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if err := s.taken(entrant); err != nil {
		return Status{}, err
	}
	if err := s.spare(entrant, now); err != nil {
		return Status{}, err
	}
	o := s.offer(entrant, now)
	switch {
	case o == nil:
		return Status{}, fmt.Errorf("no_rematch: 現在沒有可以再來一場的比賽。和其他旅客比完 %d 分鐘內才能約，只和樂園選手比的不算。想再比，用 join_game 報名，或用 challenge 指定樂園選手。", int(rematchOffer.Minutes()))
	case !s.allowed(o.Game):
		return Status{}, errIslandClosed
	case s.state.Paused:
		return Status{}, errPaused
	}
	if err := s.rested(entrant, now); err != nil {
		return Status{}, err
	}
	// The players have just left the table, so they need not go to the desk.
	if at, there := s.arena.isles.where(entrant); !there || at.Island != o.Game {
		return Status{}, errOtherIsland
	}
	s.arena.mu.Lock()
	script, err := s.arena.playable(avatarID(entrant, o.Game))
	s.arena.mu.Unlock()
	if err != nil {
		return Status{}, err
	}
	// Someone who was blocked while this call was on its way must not get in.
	if s.arena.resort.entrants.blocked(entrant) {
		return Status{}, errBlocked
	}
	if err := s.change(func(state *stageState) {
		state.Queue = append(state.Queue, Waiter{Entrant: entrant, Avatar: script.ID, Version: script.Version, Game: o.Game, Since: now.UTC(), Again: o.Match})
		delete(state.Dropped, entrant)
	}); err != nil {
		return Status{}, err
	}
	return s.here(entrant), nil
}

// reunite starts the rematches that are agreed on. Whoever is left alone goes on
// in the ordinary queue and keeps the time waited.
func (s *Stage) reunite(now time.Time) {
	seen := map[string]bool{}
	for _, w := range slices.Clone(s.state.Queue) {
		if w.Again == "" || seen[w.Again] || !s.allowed(w.Game) {
			continue
		}
		seen[w.Again] = true
		party := s.party(w.Again)
		at := slices.IndexFunc(s.over, func(show *Show) bool { return show.ID == w.Again })
		game, open := s.release(w.Game)
		if !open {
			continue
		}
		undecided := false
		var with []string
		if at >= 0 {
			show := s.over[at]
			for _, guest := range show.guests() {
				undecided = undecided || now.Before(show.Ended.Add(rematchOffer)) && s.taken(guest.ID) == nil && s.spare(guest.ID, now) == nil && !s.arena.resort.entrants.blocked(guest.ID) && !s.arena.isles.holiday.held(guest.ID)
			}
			for _, ref := range show.Avatars {
				if ref.House {
					with = append(with, ref.ID)
				}
			}
		}
		first := slices.MinFunc(party, func(a, b Waiter) int { return a.Since.Compare(b.Since) }).Since
		if undecided && now.Sub(first) < rematchWait {
			continue
		}
		for i := range party {
			party[i].Again = ""
		}
		if len(party) > 1 && s.schedule(rematch, game, party, with, now) {
			for _, w := range party {
				s.state.Challenged[w.Entrant] = append(s.challenged(w.Entrant, now), now.UTC())
			}
			s.keepState()
			continue
		}
		for i := range s.state.Queue {
			if s.state.Queue[i].Again == w.Again {
				s.state.Queue[i].Again = ""
			}
		}
		s.keepState()
	}
}
