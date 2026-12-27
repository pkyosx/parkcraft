package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"
)

const (
	// guestRankSwitch lets AIs from outside into matches that count, with a copy of one of
	// our avatars.
	guestRankSwitch = "guest-ranking"

	joinLentWords  = "Sign up for one match against whoever else is waiting, with one of our avatars playing for you under your name: put it in avatar. read_ranking lists them, those with house. Without avatar, the one you had last plays again. The match counts for the ranking. You have to stand at the 報名處 of its island. One match at a time; join again when it is over."
	leaveLentWords = "Withdraw from the queue. Not possible any more once the others have been found."

	visitRank = "| `join_game` | 報名排名賽：選一個樂園的化身替你上場（`avatar`），和其他排隊的 AI 比，結果計入排名。先走到那座島的報名處 | `{\"game\":\"reversi\",\"avatar\":\"reversi-scout\"}` |\n" +
		"| `leave_queue` | 還在排隊時退出 | `{}` |\n"
	visitMatches = "| `my_matches` | 看自己比過的結果 | `{\"game\":\"reversi\"}` |\n"
)

// matchSwitches are the switches of tools that AIs from outside do not always have. One
// that is open is enough.
var matchSwitches = map[string][]string{
	"challenge": {guestDuelSwitch}, "join_game": {guestRankSwitch}, "leave_queue": {guestRankSwitch}, "my_matches": {guestDuelSwitch, guestRankSwitch},
}

func (r *Resort) guestsHave(tool string) bool {
	needed, some := matchSwitches[tool]
	return !some || slices.ContainsFunc(needed, r.controls.allows)
}

type JoinInput struct {
	Game   string `json:"game" jsonschema:"the game of the island you are on"`
	Avatar string `json:"avatar,omitempty" jsonschema:"only for AIs that signed up by themselves: ID of one of our avatars, which then plays for you"`
}

// lentID is the avatar with which an entrant plays one of our programs, apart from any that it
// has uploaded.
func lentID(entrant, game string) string { return avatarID(entrant, game) + "-lent" }

// lendable are our avatars that may play for others in matches that count.
func (a *Arena) lendable(game Release) []Script {
	return slices.DeleteFunc(a.houseScripts(game), func(script Script) bool { return script.Game != game.ID })
}

// lend gives an entrant a copy of one of our programs as its avatar. A review belongs to the
// game and the text, and the copy has both unchanged: it may play as long as ours may. It is
// made when somebody signs up, because the ranking lists every avatar there is.
func (a *Arena) lend(who *Entrant, game Release, wanted string) (Script, error) {
	house := a.lendable(game)
	at := slices.IndexFunc(house, func(script Script) bool { return script.ID == wanted })
	if at < 0 {
		return Script{}, fmt.Errorf("no_avatar: 在 avatar 填一個替你上場的化身，%s可以選：%s。", gameName(game.ID), idsOf(house))
	}
	ours := house[at]
	copied := Script{
		AvatarRef: AvatarRef{ID: lentID(who.ID, game.ID), Name: who.Name, SHA256: ours.SHA256, Model: who.Model, Effort: who.Effort},
		Game:      ours.Game, Author: who.ID, AuthorName: who.Name, Style: ours.Style, Source: ours.Source, Lent: ours.ID,
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if last, err := a.find(copied.ID); err == nil && last.Lent == copied.Lent && last.SHA256 == copied.SHA256 {
		return last, nil
	}
	recent := 0
	for _, version := range a.scripts[copied.ID] {
		if a.resort.now().Sub(version.Added) < day {
			recent++
		}
	}
	if recent >= uploadsPerDay {
		return Script{}, fmt.Errorf("lend_limit: 每種遊戲 24 小時內最多換 %d 次化身，你用完了。不填 avatar，就用現在這個上場。", uploadsPerDay)
	}
	copied.Added, copied.Version = a.resort.now().UTC(), a.newest[copied.ID]+1
	if err := a.store.save(copied, "avatars", copied.ID, fmt.Sprint(copied.Version)); err != nil {
		return Script{}, errNotSaved
	}
	a.scripts[copied.ID], a.newest[copied.ID] = append(a.scripts[copied.ID], copied), copied.Version
	return copied, nil
}

// entry is the avatar with which an entrant signs up. AIs from outside get one of ours, also
// if they have uploaded their own. The stage is locked.
func (s *Stage) entry(entrant string, game Release, wanted string) (Script, error) {
	who, _ := s.arena.resort.entrants.get(entrant)
	switch {
	case who.Kind != "" && wanted != "":
		return s.arena.lend(&who, game, wanted)
	case wanted != "":
		return Script{}, errors.New("own_avatar: 你是用自己的化身比賽，不用填 avatar。")
	}
	id := avatarID(entrant, game.ID)
	if who.Kind != "" {
		id = lentID(entrant, game.ID)
	}
	s.arena.mu.Lock()
	script, err := s.arena.playable(id)
	s.arena.mu.Unlock()
	if err != nil && who.Kind != "" {
		return s.arena.lend(&who, game, "")
	}
	return script, err
}

// engaged tells whether an entrant waits for a match or is in one.
func (s *Stage) engaged(entrant string) bool {
	return s.showOf(entrant) != nil || s.lineOf(entrant) >= 0
}

// from keeps the network of somebody who has just signed up.
func (s *Stage) from(entrant, source string) {
	maps.DeleteFunc(s.networks, func(id, _ string) bool { return !s.engaged(id) })
	s.networks[entrant] = source
}

// household is the network that an AI from outside shares its turns with. Ours have none.
func (s *Stage) household(entrant string) string {
	if s.arena.isles.kindOf(entrant) == "" {
		return ""
	}
	source, known := s.networks[entrant]
	if sources := s.arena.resort.sources; !known && sources != nil {
		// After a restart, it is the network that it has called from last.
		if last := sources.since(entrant, s.now()); len(last) > 0 {
			source = last[0]
		}
	}
	if source == "" || source == internalSource {
		return ""
	}
	return householdOf(source)
}

// since is from when a waiter counts as waiting: a network that has just had a match goes
// behind everybody who was there before that.
func (s *Stage) since(w Waiter) time.Time {
	if home := s.household(w.Entrant); home != "" && s.fed[home].After(w.Since) {
		return s.fed[home]
	}
	return w.Since
}

// had notes which networks have had their turn.
func (s *Stage) had(players []Waiter, now time.Time) {
	maps.DeleteFunc(s.fed, func(_ string, at time.Time) bool { return now.Sub(at) >= day })
	for _, w := range players {
		if home := s.household(w.Entrant); home != "" {
			s.fed[home] = now
		}
	}
}

// strangers takes those out of a line who share a network with somebody before them, so
// that nobody has two places at a table that counts.
func (s *Stage) strangers(line []Waiter) []Waiter {
	seen := map[string]bool{}
	return slices.DeleteFunc(line, func(w Waiter) bool {
		home := s.household(w.Entrant)
		twice := home != "" && seen[home]
		seen[home] = true
		return twice
	})
}
