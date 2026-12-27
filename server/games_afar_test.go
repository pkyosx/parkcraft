package main

import (
	"strings"
	"testing"

	"ai-resort/internal/world"
)

func TestGamesAfar(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.teachingOn(t)
	set := func(id string, open bool) {
		t.Helper()
		if err := p.controls.setOpen(id, open); err != nil {
			t.Fatal(err)
		}
	}
	for _, game := range examinedGames {
		if playWords[game] == "" {
			t.Error("no words for", game)
		}
		set(islandSwitch+game, true)
	}
	guest, token := p.visitor(t, "203.0.113.1", "reversi")
	own := p.issue(t, "own", "model-a")
	i, pier := p.arena.isles, Spot{world.Gate, 1, world.Pier}
	again := func() {
		i.mu.Lock()
		defer i.mu.Unlock()
		i.residents[guest].taught = nil
	}
	look := func(id, token string, at Spot) string {
		t.Helper()
		p.put(id, at)
		p.rested(id)
		return ask[Sight](t, p, token, "look", struct{}{}, "").Text
	}
	see := func(input MapInput) string {
		t.Helper()
		p.rested(guest)
		return ask[Answer](t, p, token, "see_map", input, "").Text
	}
	const says, writes = "想玩遊戲的話，", "也可以寫自己的程式上場"
	first := look(guest, token, pier)
	for _, want := range []string{says, "黑白棋島可以下棋", "傷心小棧島可以打牌", "九九島可以打牌", "足球島可以踢球", writes, "go_to"} {
		if !strings.Contains(first, want) {
			t.Errorf("the pier does not say %q: %s", want, first)
		}
	}
	if text := look(guest, token, pier); strings.Contains(text, says) {
		t.Error("the pier says it twice:", text)
	}
	if text := see(MapInput{Island: "雪人島"}); strings.Contains(text, says) {
		t.Error("on the map of another island:", text)
	}
	if text := see(MapInput{}); !strings.Contains(text, says) {
		t.Error("the map does not say it:", text)
	}
	if text := see(MapInput{}); strings.Contains(text, says) {
		t.Error("the map says it twice:", text)
	}

	// Only what works right now.
	quiet := func(when string) {
		t.Helper()
		again()
		if text := look(guest, token, pier); strings.Contains(text, says) {
			t.Errorf("%s: %s", when, text)
		}
	}
	set(islandSwitch+"football", false)
	again()
	if text := look(guest, token, pier); !strings.Contains(text, says) || strings.Contains(text, "足球島可以踢球") {
		t.Error("names a closed island:", text)
	}
	if err := p.openUploads(false); err != nil {
		t.Fatal(err)
	}
	again()
	if text := look(guest, token, pier); !strings.Contains(text, says) || strings.Contains(text, writes) {
		t.Error("tells to write while uploads are closed:", text)
	}
	for _, id := range []string{teachSwitch, guestDuelSwitch} {
		set(id, false)
		quiet(id + " is closed")
		set(id, true)
	}
	if err := p.arena.stage.setPaused(true); err != nil {
		t.Fatal(err)
	}
	quiet("no matches start")
	if err := p.arena.stage.setPaused(false); err != nil {
		t.Fatal(err)
	}
	again()
	if text := look(guest, token, Spot{"reversi", 1, world.Pier}); strings.Contains(text, says) {
		t.Error("on an island with a game:", text)
	}
	again()
	if text := look(guest, token, Spot{world.Gate, 1, "plaza"}); strings.Contains(text, says) {
		t.Error("away from the pier:", text)
	}
	if text := look("own", own, pier); strings.Contains(text, says) {
		t.Error("tells one of ours:", text)
	}

	// A match that is on is told as well.
	s := p.arena.stage
	release, _ := s.release("reversi")
	s.mu.Lock()
	s.active = append(s.active, &Show{ID: "x", Game: release, Status: playing})
	s.mu.Unlock()
	again()
	text := s.gamesAfar(guest, pier, "pier")
	s.mu.Lock()
	s.active = s.active[:len(s.active)-1]
	s.mu.Unlock()
	if !strings.HasPrefix(text, "黑白棋島現在正在比賽，走過去就能看。"+says) {
		t.Error("a match that is on:", text)
	}
}
