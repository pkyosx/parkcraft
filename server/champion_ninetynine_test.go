package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"ai-resort/internal/cards"
)

func TestNinetynineAdvice(t *testing.T) {
	event := func(action string, seat int, card cards.Card, total int) json.RawMessage {
		data, err := json.Marshal(NinetynineEvent{Action: action, Seat: seat, Card: card, Position: NinetyninePosition{Total: total}})
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	deal := event("deal", 0, "", 0)
	early := []json.RawMessage{deal, event("play", 1, "JS", 0), event("play", 1, "4H", 0), event("play", 1, "10S", 10)}
	for name, test := range map[string]struct {
		events []json.RawMessage
		want   string
	}{
		"used helpers early":    {slices.Concat(early, []json.RawMessage{event("play", 2, "KS", 99), event("out", 1, "", 50)}), "你有 3 張功能牌在桌上不到 60 點時就用掉了"},
		"used them when needed": {[]json.RawMessage{deal, event("play", 2, "KS", 99), event("play", 1, "JS", 99), event("play", 1, "4H", 99), event("play", 1, "5S", 99), event("out", 1, "", 50)}, "輪到你時桌上 99 點"},
		"played plain cards":    {[]json.RawMessage{deal, event("play", 1, "9S", 9), event("play", 1, "AH", 10), event("play", 1, "8H", 18), event("play", 2, "KS", 99), event("out", 1, "", 50)}, "輪到你時桌上 99 點"},
		"helpers of another":    {[]json.RawMessage{deal, event("play", 2, "JS", 0), event("play", 2, "4H", 0), event("play", 2, "KS", 99), event("out", 1, "", 50)}, "輪到你時桌上 99 點"},
		"still in":              {slices.Concat(early, []json.RawMessage{event("out", 2, "", 50)}), ""},
		"no events":             {nil, ""},
		"unreadable":            {[]json.RawMessage{json.RawMessage(`[`)}, ""},
	} {
		got := ninetynineAdvice(&Show{events: test.events}, 1)
		if !strings.HasPrefix(got, test.want) || test.want == "" && got != "" {
			t.Errorf("%s: %q, not %q", name, got, test.want)
		}
	}
}

// TestNinetynineChampionMatches plays whole matches: one player is left and has won, and
// each of the others gets advice.
func TestNinetynineChampionMatches(t *testing.T) {
	p := openPark(t, t.TempDir())
	release, _ := p.arena.stage.release(ninetynineKind)
	house := p.arena.houseScripts(release)
	if !slices.ContainsFunc(house, func(s Script) bool { return s.ID == ninetynineChampion.avatar }) {
		t.Fatal("no avatar", ninetynineChampion.avatar)
	}
	for seed := range 20 {
		_, _, table := seatedNinetynine(t)
		rng := generator(fmt.Sprint(seed), ninetynineKind)
		for table.turnOf() > 0 {
			var action map[string]any
			seat := table.turnOf()
			data, _ := json.Marshal(table.random(seat, rng))
			_ = json.Unmarshal(data, &action)
			if err := table.act(seat, action, Turn{}, table.record.StartedAt); err != nil {
				t.Fatal(err)
			}
		}
		events, err := aired(table)
		if err != nil {
			t.Fatal(err)
		}
		show := &Show{events: events, Winners: table.record.Position.Winners}
		if len(show.Winners) != 1 {
			t.Fatal("winners", show.Winners)
		}
		for seat := 1; seat <= 4; seat++ {
			got, won := ninetynineAdvice(show, seat), show.result(seat-1) == "won"
			if (got == "") != won || utf8.RuneCountInString(got) > 60 {
				t.Errorf("seat %d, won %t: %q", seat, won, got)
			}
		}
	}
}
