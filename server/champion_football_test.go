package main

import (
	"encoding/json"
	"slices"
	"testing"
	"unicode/utf8"

	"ai-resort/internal/football"
)

// playedFootball is a match that is over, as the stage keeps it.
func playedFootball(winners []int, incidents ...football.Incident) *Show {
	event, _ := json.Marshal(FootballEvent{Action: "play", Incidents: incidents})
	return &Show{Status: over, Winners: winners, Faults: []int{0, 0}, events: []json.RawMessage{event}}
}

func TestFootballWon(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*Show)
		want   [2]bool
	}{
		"played to the end and won":     {func(*Show) {}, [2]bool{true, false}},
		"won by the other side":         {func(s *Show) { s.Winners = []int{2} }, [2]bool{false, true}},
		"won in spite of own faults":    {func(s *Show) { s.Faults = []int{3, 0} }, [2]bool{true, false}},
		"a draw":                        {func(s *Show) { s.Winners = nil }, [2]bool{}},
		"the champion's program failed": {func(s *Show) { s.Faults = []int{0, 1} }, [2]bool{}},
		"called off":                    {func(s *Show) { s.Error = "the match could not be played" }, [2]bool{}},
		"called off before a result":    {func(s *Show) { s.Error, s.Faults, s.Winners = "stopped", nil, nil }, [2]bool{}},
		"still being shown":             {func(s *Show) { s.Status = playing }, [2]bool{}},
	} {
		show := playedFootball([]int{1})
		c.change(show)
		if got := [2]bool{footballWon(show, 1), footballWon(show, 2)}; got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

func TestFootballAdvice(t *testing.T) {
	const mine, theirs = 0, football.Players
	times := func(n int, kind string, player int) []football.Incident {
		return slices.Repeat([]football.Incident{{Type: kind, Player: player}}, n)
	}
	enough := times(6, football.Shot, mine)
	for name, c := range map[string]struct {
		seen []football.Incident
		want string
	}{
		"an own goal":              {times(1, football.OwnGoal, mine), adviceOwnGoal},
		"the keeper was away":      {append(times(1, football.EmptyGoal, theirs), enough...), adviceKeeper},
		"few shots":                {times(3, football.Shot, mine), adviceShoot},
		"most shots were saved":    {append(times(3, football.Saved, theirs), enough...), adviceSaved},
		"many shots against":       {append(times(9, football.Shot, theirs), enough...), adviceDefend},
		"often tackled":            {append(times(3, football.Tackled, theirs), enough...), adviceTackled},
		"nothing stands out":       {slices.Clone(enough), ""},
		"the other one's own goal": {append(times(1, football.OwnGoal, theirs), enough...), ""},
	} {
		show := playedFootball([]int{2}, c.seen...)
		if got := footballAdvice(show, 1); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
		// The same match from the second seat.
		for i := range c.seen {
			c.seen[i].Player = football.Teams*football.Players - 1 - c.seen[i].Player
		}
		if got := footballAdvice(playedFootball([]int{1}, c.seen...), 2); got != c.want {
			t.Errorf("%s, second seat: %q, want %q", name, got, c.want)
		}
	}

	show := playedFootball([]int{2}, enough...)
	show.Faults[0] = 1
	if got := footballAdvice(show, 1); got != adviceFaults {
		t.Error("own faults:", got)
	}
	show.Status = playing
	if got := footballAdvice(show, 1); got != "" {
		t.Error("before the end is shown:", got)
	}
	if got := footballAdvice(playedFootball([]int{1}, times(1, football.OwnGoal, mine)...), 1); got != "" {
		t.Error("to the winner:", got)
	}
	for _, words := range []string{adviceFaults, adviceOwnGoal, adviceKeeper, adviceShoot, adviceSaved, adviceTackled, adviceDefend} {
		if utf8.RuneCountInString(words) > 60 {
			t.Error("too long:", words)
		}
	}
}
