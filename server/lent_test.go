package main

import (
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// callsAt uses a tool from an address outside.
func (p *park) callsAt(address, token, tool string, input any) string {
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(toolCall(1, tool, input)))
	for name, value := range map[string]string{"Authorization": "Bearer " + token, "Content-Type": "application/json", "Accept": "application/json, text/event-stream", "X-Forwarded-For": address} {
		req.Header.Set(name, value)
	}
	answer := httptest.NewRecorder()
	fromPublicPort(p.handler).ServeHTTP(answer, req)
	return answer.Body.String()
}

func (p *park) ranksOn(t *testing.T) {
	t.Helper()
	p.guestsOn(t)
	if err := p.controls.setOpen(guestRankSwitch, true); err != nil {
		t.Fatal(err)
	}
}

func (p *park) script(t *testing.T, name string) Script {
	t.Helper()
	p.arena.mu.Lock()
	defer p.arena.mu.Unlock()
	script, err := p.arena.find(name)
	if err != nil {
		t.Fatal(err)
	}
	return script
}

var scout = JoinInput{"reversi", "reversi-scout"}

func TestStageLent(t *testing.T) {
	dir := t.TempDir()
	p := openPark(t, dir)
	s := p.arena.stage
	p.guestsOn(t)
	guest, token := p.visitor(t, "203.0.113.1", "reversi")
	own := lentID(guest, "reversi")
	ask[Status](t, p, token, "join_game", scout, "guest_only")
	ask[Status](t, p, token, "leave_queue", struct{}{}, "guest_only")
	p.ranksOn(t)
	ask[Status](t, p, token, "challenge", DuelInput{"reversi", "reversi-corner", "reversi-scout"}, "guest_only")
	for want, input := range map[string]JoinInput{
		"no_avatar: ":    {"reversi", ""},
		"可以選：":           {"reversi", "one-reversi"},
		"reversi-corner": {"reversi", "reversi-random"},
		"signup_far: ":   {"hearts", "hearts-memory"},
	} {
		ask[Status](t, p, token, "join_game", input, want)
	}
	ask[any](t, p, token, "submit_avatar", UploadInput{Game: "reversi", Style: "x", Source: lastLegal}, "guest_only")
	ask[any](t, p, token, "try_avatar", TrialInput{"reversi", lastLegal}, "guest_only")
	if ranks := text(s.standings("reversi")); strings.Contains(ranks, own) {
		t.Error("ranked before signing up")
	}

	if found := ask[Status](t, p, token, "join_game", scout, ""); found.State != inQueue {
		t.Fatal(text(found))
	}
	ours, copied := p.script(t, "reversi-scout"), p.script(t, own)
	who, _ := p.entrants.get(guest)
	if copied.programKey() != ours.programKey() || copied.Source != ours.Source || copied.Style != ours.Style || copied.Name != who.Name || copied.house() || copied.Author != guest {
		t.Error("not the same program under the name of the guest:", copied.AvatarRef, copied.Lent)
	}
	if _, err := p.arena.source(who.identity(), own); err == nil {
		t.Error("a guest reads our program")
	}
	if found := ask[Status](t, p, token, "leave_queue", struct{}{}, ""); found.State == inQueue {
		t.Error("still in the queue")
	}
	p.pass(t, leavePause+time.Second)
	p.through(t, token)
	p.put(guest, deskOf("reversi"))
	// Without an avatar the last one plays again.
	ask[Status](t, p, token, "join_game", JoinInput{Game: "reversi"}, "")
	if again := p.script(t, own); again.Version != 1 {
		t.Error("another copy of the same program:", again.Version)
	}
	last := p.wait(t, guest, idle).Last
	if last == nil || last.Kind != liveShow {
		t.Fatal("no match that counts:", text(last))
	}
	list := ask[struct{ Matches []MyMatch }](t, p, token, "my_matches", MatchesInput{Game: "reversi"}, "")
	if len(list.Matches) != 1 {
		t.Error(text(list))
	}
	s.mu.Lock()
	ranks := s.standings("reversi")
	s.mu.Unlock()
	if at := slices.IndexFunc(ranks, func(e Entry) bool { return e.ID == own }); at < 0 || ranks[at].Matches != 1 || ranks[at].House || ranks[at].Author.ID != guest {
		t.Error("the match does not count for the guest:", text(ranks))
	}

	one := p.issue(t, "one", "model-a")
	p.put("one", deskOf("reversi"))
	ask[Status](t, p, one, "join_game", scout, "own_avatar: ")
	ask[Status](t, p, one, "join_game", GameInput{"reversi"}, "no_avatar: ")

	if again := openPark(t, dir); again.script(t, own).Lent != "reversi-scout" {
		t.Error("the copy is not there after a restart")
	}
}

func TestStageLentLimit(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.ranksOn(t)
	guest, _ := p.visitor(t, "203.0.113.1", "reversi")
	who, _ := p.entrants.get(guest)
	game, _ := p.arena.stage.release("reversi")
	names := []string{"reversi-scout", "reversi-corner"}
	for n := range uploadsPerDay {
		if _, err := p.arena.lend(&who, game, names[n%2]); err != nil {
			t.Fatal(n, err)
		}
	}
	if _, err := p.arena.lend(&who, game, names[0]); err == nil || !strings.HasPrefix(err.Error(), "lend_limit: ") {
		t.Error("no limit:", err)
	}
	if _, err := p.arena.lend(&who, game, names[1]); err != nil {
		t.Error("the one it has is refused:", err)
	}

	other, _ := p.visitor(t, "203.0.113.2", "reversi")
	theirs, _ := p.entrants.get(other)
	uploaded := Script{AvatarRef: AvatarRef{ID: avatarID(other, "reversi"), Name: theirs.Name, Version: 1, SHA256: sumOf(lastLegal)}, Game: "reversi", Author: other, AuthorName: theirs.Name, Source: lastLegal}
	p.arena.mu.Lock()
	p.arena.scripts[uploaded.ID] = []Script{uploaded}
	p.arena.mu.Unlock()
	if script, err := p.arena.stage.entry(other, game, ""); err == nil {
		t.Error("a program from outside gets into matches that count:", script.ID)
	}
	if script, err := p.arena.stage.entry(other, game, names[0]); err != nil || script.ID != lentID(other, "reversi") || p.script(t, uploaded.ID).Source != lastLegal {
		t.Error("the copy takes the place of what was uploaded:", script.ID, err)
	}
}

func TestStageLentNetworks(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.ranksOn(t)
	s := p.arena.stage
	joins := func(address string) (id, answer string) {
		t.Helper()
		id, token := p.visitor(t, address, "reversi")
		p.clock = p.clock.Add(time.Millisecond)
		return id, p.callsAt(address, token, "join_game", scout)
	}
	a1, answer := joins("203.0.113.1")
	a2, second := joins("203.0.113.1")
	if !strings.Contains(answer, inQueue) || !strings.Contains(second, inQueue) {
		t.Fatal(answer, second)
	}
	if _, answer := joins("203.0.113.1"); !strings.Contains(answer, "busy: ") {
		t.Error("a new name gets around the limit:", answer)
	}
	// A restart forgets what is only in memory, and the queue is on file.
	s.mu.Lock()
	s.networks = map[string]string{}
	s.mu.Unlock()
	if _, answer := joins("203.0.113.1"); !strings.Contains(answer, "busy: ") {
		t.Error("a restart gets around the limit:", answer)
	}
	b, answer := joins("203.0.113.2")
	if !strings.Contains(answer, inQueue) {
		t.Fatal("another network has to wait:", answer)
	}
	s.mu.Lock()
	line, _ := s.line("reversi")
	drawn := s.draw(line, 2)
	if len(drawn) != 2 || drawn[0].Entrant != a1 || drawn[1].Entrant != b {
		t.Error("two of one network at a table:", text(drawn))
	}
	if alone := s.draw(line[:2], 2); len(alone) != 1 {
		t.Error("two of one network at a table:", text(alone))
	}
	if !s.since(line[1]).Equal(line[1].Since) {
		t.Error("goes behind others without a match")
	}
	s.had(line[:1], p.clock.Add(time.Second))
	if line[1].Entrant != a2 || !s.since(line[1]).After(s.since(line[2])) {
		t.Error("a network that has just played stays ahead of", b)
	}
	s.mu.Unlock()
	for range 1200 {
		s.mu.Lock()
		for _, show := range s.active {
			if show.seatOf(a1) >= 0 && show.seatOf(a2) >= 0 {
				t.Fatal("two of one network at a table")
			}
		}
		left := s.engaged(a1) || s.engaged(a2) || s.engaged(b)
		s.mu.Unlock()
		if !left {
			return
		}
		p.pass(t, time.Second)
	}
	t.Error("somebody never had a match")
}

func TestStageLentRevoked(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.ranksOn(t)
	s := p.arena.stage
	p.asks(t)
	var guests, tokens []string
	for n := range 3 {
		guest, token := p.visitor(t, fmt.Sprintf("203.0.113.%d", n+1), "reversi")
		ask[Status](t, p, token, "join_game", scout, "")
		guests, tokens = append(guests, guest), append(tokens, token)
	}
	report := p.arena.reviewReport()
	at := slices.IndexFunc(report.Reviews, func(item AdminReview) bool { return item.Avatar == "reversi-scout" })
	if at < 0 || report.Reviews[at].Lent != 3 || strings.Contains(text(report), lentID(guests[0], "reversi")) {
		t.Error("the console does not tell who else has the program:", text(report))
	}
	if err := p.reviews.revoke(p.script(t, "reversi-scout").programKey(), "Alice", "測試"); err != nil {
		t.Fatal(err)
	}
	p.pass(t, time.Second)
	for n, guest := range guests {
		if s.engaged(guest) {
			t.Error("a revoked program is still in line for", guest)
		}
		if found := ask[Status](t, p, tokens[n], "my_status", struct{}{}, ""); !strings.Contains(found.Dropped, "another one") || len(found.Reviews) > 0 {
			t.Error("not told why:", text(found))
		}
		ask[Status](t, p, tokens[n], "join_game", JoinInput{Game: "reversi"}, "no_avatar: ")
		ask[Status](t, p, tokens[n], "join_game", scout, "no_avatar: ")
	}
	ask[Status](t, p, tokens[0], "join_game", JoinInput{"reversi", "reversi-corner"}, "")
	if err := p.arena.block(guests[0], true); err != nil {
		t.Fatal(err)
	}
	if s.engaged(guests[0]) {
		t.Error("blocked and still in line")
	}
	ask[Status](t, p, tokens[1], "join_game", JoinInput{"reversi", "reversi-corner"}, "")
}

// Whoever is at the table when its program is revoked, or when it is blocked itself, plays on.
func TestStageLentPlaysOn(t *testing.T) {
	for _, why := range []string{"revoked", "blocked"} {
		t.Run(why, func(t *testing.T) {
			p := openPark(t, t.TempDir())
			p.ranksOn(t)
			s := p.arena.stage
			p.asks(t)
			guest, token := p.visitor(t, "203.0.113.1", "reversi")
			ask[Status](t, p, token, "join_game", scout, "")
			p.wait(t, guest, playing)
			show := s.showOf(guest)
			var err error
			if why == "revoked" {
				err = p.reviews.revoke(p.script(t, "reversi-scout").programKey(), "Alice", "測試")
			} else {
				err = p.arena.block(guest, true)
			}
			if err != nil {
				t.Fatal(err)
			}
			p.pass(t, time.Second)
			if show.Status != playing || s.showOf(guest) != show {
				t.Fatal("the match is broken off:", show.Status)
			}
			for range 1200 {
				if show.Status == over {
					break
				}
				p.pass(t, time.Second)
			}
			if show.Status != over || !slices.Contains(s.played["reversi"], show) {
				t.Error("the match does not count:", show.Status)
			}
		})
	}
}
