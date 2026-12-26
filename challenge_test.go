package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// arrive brings a player with an avatar to an island without signing up.
func (p *park) arrive(t *testing.T, id, game string) string {
	t.Helper()
	token := p.issue(t, id, "model-a")
	p.upload(t, token, game, "派 "+id, map[string]string{"reversi": lastLegal, "hearts": firstCards, "armies": firstLegal}[game])
	p.put(id, deskOf(game))
	return token
}

func TestStageChallenge(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	// The programme goes on meanwhile.
	p.pass(t, (usualNotice+10)*time.Second)
	token := p.arrive(t, "one", "reversi")
	before := text(p.entry(t, "reversi", "one-reversi"))
	house := text(p.entry(t, "reversi", "reversi-search"))
	for want, input := range map[string]ChallengeInput{
		"reversi-search": {"reversi", "one-reversi"},
		"signup_far":     {"hearts", "hearts-memory"},
		"no_game: ":      {"lighthouse", "x"},
	} {
		if problem := p.use(t, token, "challenge", input, nil); !strings.Contains(problem, want) {
			t.Errorf("%q does not mention %q", problem, want)
		}
	}
	var found Status
	if problem := p.use(t, token, "challenge", ChallengeInput{"reversi", "reversi-search"}, &found); problem != "" {
		t.Fatal(problem)
	}
	if found.State != scheduled || found.Kind != challenge || found.Wait == nil || *found.Wait != usualNotice || found.Left != usualDaily-1 {
		t.Fatal(text(found))
	}
	if problem := p.use(t, token, "challenge", ChallengeInput{"reversi", "reversi-corner"}, nil); !strings.Contains(problem, "scheduled: ") {
		t.Error("two challenges at a time", problem)
	}
	if problem := p.use(t, token, "join_game", GameInput{"reversi"}, nil); !strings.Contains(problem, "scheduled: ") {
		t.Error("a challenger joins the queue as well", problem)
	}
	var live LiveReport
	p.fetch("/api/live", &live)
	at := slices.IndexFunc(live.Schedule, func(n LiveNext) bool { return n.Show == found.Show })
	if at < 0 || live.Schedule[at].Kind != challenge || !slices.ContainsFunc(live.Schedule[at].Players, func(q LivePlayer) bool { return q.ID == "reversi-search" }) {
		t.Fatal("the challenge is not announced", text(live.Schedule))
	}
	p.pass(t, (usualNotice+2)*time.Second)
	if p.status("one").State != playing {
		t.Fatal("the challenge does not start in time", text(p.status("one")))
	}
	if r := p.resident("one"); !r.Playing || r.Match != found.Show {
		t.Error("the challenger does not sit at the table", text(r))
	}
	if on := s.onAir("reversi"); on == nil {
		t.Error("nothing plays")
	}
	exhibitions := 0
	for _, show := range s.active {
		if show.Kind == exhibition && show.Status == playing {
			exhibitions++
		}
	}
	if exhibitions != s.opened() {
		t.Error("the challenge stopped an exhibition;", exhibitions, "are on")
	}

	hidden := func(when string) {
		t.Helper()
		if code := p.fetch("/api/matches/"+found.Show, nil); code != 404 {
			t.Error(when, "the replay answers", code)
		}
		if problem := p.use(t, token, "read_turns", TurnsInput{Match: found.Show, Seat: 1}, nil); !strings.Contains(problem, "match not found") {
			t.Error(when, problem)
		}
		var list struct{ Matches []MyMatch }
		if p.use(t, token, "my_matches", MatchesInput{Game: "reversi"}, &list); len(list.Matches) != 0 {
			t.Error(when, "my_matches tells", text(list))
		}
		if now := p.status("one"); now.Last != nil {
			t.Error(when, "the status tells", text(now))
		}
	}
	show := s.showOf("one")
	hidden("during the match")
	for p.clock.Before(show.end().Add(liveDelay - time.Second)) {
		p.pass(t, time.Second)
	}
	hidden("before viewers have seen the end")
	last := p.wait(t, "one", idle).Last
	if last == nil || last.Match != found.Show || last.Kind != challenge {
		t.Fatal("the challenge is not the latest match", text(last))
	}
	var list struct{ Matches []MyMatch }
	if p.use(t, token, "my_matches", MatchesInput{Game: "reversi"}, &list); len(list.Matches) != 1 || list.Matches[0].Kind != challenge {
		t.Error(text(list))
	}
	if p.fetch("/api/matches/"+found.Show, nil) != 200 {
		t.Error("no replay after the match")
	}
	check := func(when string) {
		t.Helper()
		if after := text(p.entry(t, "reversi", "one-reversi")); after != before {
			t.Error(when, "a challenge changed the ranking:", after)
		}
		if after := text(p.entry(t, "reversi", "reversi-search")); after != house {
			t.Error(when, "a challenge changed our own results:", after)
		}
		var history struct{ Total int }
		if p.fetch("/api/ranking/reversi/matches", &history); history.Total != 0 {
			t.Error(when, "a challenge is in the history of the ranking")
		}
	}
	check("now")
	p.start(t)
	check("after a restart")
	if last := p.status("one").Last; last == nil || last.Match != found.Show {
		t.Error("a restart forgets the latest match", text(last))
	}
}

// visitor is an AI from outside at the 報名處 of a game.
func (p *park) visitor(t *testing.T, address, game string) (id, token string) {
	t.Helper()
	_, welcome := p.asksIn(address)
	p.through(t, welcome.Token)
	id = p.entrants.owner(welcome.Token)
	p.put(id, deskOf(game))
	return id, welcome.Token
}

func (p *park) duelsOn(t *testing.T) {
	t.Helper()
	p.guestsOn(t)
	if err := p.controls.setOpen(guestDuelSwitch, true); err != nil {
		t.Fatal(err)
	}
}

func TestStageDuel(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	p.guestsOn(t)
	guest, token := p.visitor(t, "203.0.113.1", "reversi")
	duel := DuelInput{"reversi", "reversi-corner", "reversi-scout"}
	ask[Status](t, p, token, "challenge", duel, "guest_only")
	ask[any](t, p, token, "my_matches", MatchesInput{Game: "reversi"}, "guest_only")
	p.duelsOn(t)
	before := text(s.standings("reversi"))
	for want, input := range map[string]DuelInput{
		"no_avatar: ":   {"reversi", "reversi-corner", ""},
		"可以選：":          {"reversi", "reversi-corner", "one-reversi"},
		"reversi-scout": {"reversi", "reversi-corner", "reversi-random"},
		"no_opponent: ": {"reversi", "reversi-scout", "reversi-scout"},
		"signup_far: ":  {"hearts", "hearts-memory", "hearts-planner"},
	} {
		ask[Status](t, p, token, "challenge", input, want)
	}
	for tool, input := range map[string]any{"submit_avatar": UploadInput{Game: "reversi", Style: "x", Source: lastLegal}, "try_avatar": TrialInput{"reversi", lastLegal}, "join_game": GameInput{"reversi"}} {
		ask[any](t, p, token, tool, input, "guest_only")
	}

	found := ask[Status](t, p, token, "challenge", duel, "")
	if found.State != scheduled || found.Left != usualDaily-1 {
		t.Fatal(text(found))
	}
	show := s.showOf(guest)
	ref := show.Avatars[show.seatOf(guest)]
	who, _ := p.entrants.get(guest)
	if ref.ID != "reversi-scout" || ref.House || ref.shown().Name != who.Name || len(show.Avatars) != 2 || !show.Avatars[1-show.seatOf(guest)].House {
		t.Fatal("not one of ours under the name of the guest against another:", text(show.Avatars))
	}
	ask[Status](t, p, token, "challenge", duel, "scheduled: ")
	if last := p.wait(t, guest, idle).Last; last == nil || last.Match != show.ID || strings.Contains(text(last), "read_turns") {
		t.Fatal("the challenge was not played, or leads to a closed tool", text(last))
	}
	list := ask[struct{ Matches []MyMatch }](t, p, token, "my_matches", MatchesInput{Game: "reversi"}, "")
	if len(list.Matches) != 1 || list.Matches[0].Match != show.ID || list.Matches[0].Seat != show.seatOf(guest)+1 {
		t.Error(text(list))
	}
	_, other := p.visitor(t, "203.0.113.2", "reversi")
	if list := ask[struct{ Matches []MyMatch }](t, p, other, "my_matches", MatchesInput{Game: "reversi"}, ""); len(list.Matches) != 0 {
		t.Error("another guest sees", text(list))
	}
	ask[any](t, p, token, "read_turns", TurnsInput{Match: show.ID, Seat: 1}, "guest_only")
	if after := text(s.standings("reversi")); after != before {
		t.Error("the ranking has changed:", after)
	}
	own := p.issue(t, "own", "model-a")
	p.put("own", deskOf("reversi"))
	ask[Status](t, p, own, "challenge", ChallengeInput{"reversi", "reversi-corner"}, "no_avatar: ")
	ask[Status](t, p, own, "challenge", duel, "")

	t.Run("every game", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.duelsOn(t)
		for n, game := range []string{"hearts", "ninetynine", "football"} {
			if err := p.controls.setOpen(islandSwitch+game, true); err != nil {
				t.Fatal(err)
			}
			release, open := p.arena.stage.release(game)
			house := p.arena.houseScripts(release)
			if !open || len(house) < 2 {
				t.Fatal(game, "cannot be played")
			}
			guest, token := p.visitor(t, fmt.Sprintf("203.0.113.%d", n+1), game)
			ask[Status](t, p, token, "challenge", DuelInput{game, house[0].ID, house[1].ID}, "")
			show := p.arena.stage.showOf(guest)
			lent := 0
			for _, ref := range show.Avatars {
				if ref.ID == house[1].ID {
					lent++
				}
			}
			if lent != 1 || len(show.Avatars) != seatsOf(release) {
				t.Error(game, text(show.Avatars))
			}
		}
	})
	t.Run("revoked program", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.duelsOn(t)
		s := p.arena.stage
		guest, token := p.visitor(t, "203.0.113.1", "reversi")
		p.arena.mu.Lock()
		script, err := p.arena.find("reversi-scout")
		p.arena.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		p.asks(t)
		duel := DuelInput{"reversi", "reversi-corner", "reversi-scout"}
		ask[Status](t, p, token, "challenge", duel, "")
		if err := p.reviews.revoke(script.programKey(), "Alice", "測試"); err != nil {
			t.Fatal(err)
		}
		p.pass(t, time.Second)
		if s.showOf(guest) != nil {
			t.Error("a revoked program is still scheduled")
		}
		ask[Status](t, p, token, "challenge", duel, "no_avatar: ")
	})
}

func TestStageCrowded(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.duelsOn(t)
	duel := func(address string) string {
		t.Helper()
		// Only so many may sign up from one address in a row.
		p.clock = p.clock.Add(time.Minute)
		_, token := p.visitor(t, address, "reversi")
		req := httptest.NewRequest("POST", "/mcp", strings.NewReader(toolCall(1, "challenge", DuelInput{"reversi", "reversi-corner", "reversi-scout"})))
		for name, value := range map[string]string{"Authorization": "Bearer " + token, "Content-Type": "application/json", "Accept": "application/json, text/event-stream", "X-Forwarded-For": address} {
			req.Header.Set(name, value)
		}
		answer := httptest.NewRecorder()
		fromPublicPort(p.handler).ServeHTTP(answer, req)
		return answer.Body.String()
	}
	s := p.arena.stage
	begins := func() {
		for _, show := range s.active {
			if show.Kind == challenge {
				show.Status = playing
			}
		}
	}
	most := 2 * mostWaiting
	if err := p.putSetting("owner", settingDuels, most); err != nil {
		t.Fatal(err)
	}
	for n := range 2 {
		for range mostWaiting {
			if answer := duel("203.0.113.1"); !strings.Contains(answer, scheduled) {
				t.Fatal(n, answer)
			}
		}
		if answer := duel("203.0.113.1"); !strings.Contains(answer, fmt.Sprintf("一次最多排 %d 場", mostWaiting)) {
			t.Error("too many wait at a time:", n, answer)
		}
		begins()
	}
	if answer := duel("203.0.113.1"); !strings.Contains(answer, fmt.Sprintf("同時最多 %d 個", most)) {
		t.Error("a new name gets around the limit:", answer)
	}
	if answer := duel("203.0.113.2"); !strings.Contains(answer, scheduled) {
		t.Error("another network has to wait:", answer)
	}
	for _, show := range slices.Clone(s.active) {
		if show.Kind == challenge {
			show.Status = scheduled
			if err := p.arena.stage.cancel(show.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if answer := duel("203.0.113.1"); !strings.Contains(answer, scheduled) {
		t.Error("the place is not free again:", answer)
	}
	s.mu.Lock()
	s.excuse(s.active[slices.IndexFunc(s.active, func(show *Show) bool { return show.Kind == challenge })])
	s.mu.Unlock()
	if answer := duel("203.0.113.1"); !strings.Contains(answer, scheduled) {
		t.Error("a match that failed to begin still counts:", answer)
	}
	for n := range mostWaiting + 1 {
		want := scheduled
		if n == mostWaiting {
			want = "busy: "
		}
		if answer := duel(fmt.Sprintf("2001:db8:1:%d::1", n)); !strings.Contains(answer, want) {
			t.Error("not one household for one /48:", n, answer)
		}
	}

	_, token := p.visitor(t, "203.0.113.9", "reversi")
	input := DuelInput{"reversi", "reversi-corner", "reversi-scout"}
	ask[Status](t, p, token, "challenge", input, "")
	ask[Status](t, p, token, "challenge", input, "scheduled: ")
}

func TestStageRivals(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.arrive(t, "one", "hearts")
	if _, err := p.arena.stage.challenge("one", ChallengeInput{"hearts", "hearts-planner"}); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, ref := range p.arena.stage.showOf("one").Avatars {
		seen[ref.ID] = true
	}
	if len(seen) != 4 || !seen["one-hearts"] || !seen["hearts-planner"] {
		t.Error(text(seen))
	}
}

func TestStageChallenged(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.arrive(t, "one", "reversi")
	challenge := func() (Status, error) {
		p.put("one", deskOf("reversi"))
		return p.arena.stage.challenge("one", ChallengeInput{"reversi", "reversi-corner"})
	}
	set := func(count int) {
		t.Helper()
		if err := p.putSetting("owner", settingDaily, count); err != nil {
			t.Fatal(err)
		}
	}
	if p.putSetting("owner", settingDaily, mostDaily+1) == nil {
		t.Error("too many accepted")
	}
	set(2)
	first := p.clock
	for _, left := range []int{1, 0} {
		found, err := challenge()
		if err != nil || found.Left != left {
			t.Fatal(err, text(found))
		}
		p.wait(t, "one", idle)
	}
	p.start(t)
	if _, err := challenge(); err == nil || !strings.Contains(err.Error(), "challenge_limit: ") {
		t.Fatal("a third challenge", err)
	}
	set(3)
	if found := p.status("one"); found.Left != 1 {
		t.Error("the setting does not count at once", text(found))
	}
	set(1)
	p.clock = first.Add(day + time.Second)
	// One of the two still counts, which is all that is allowed now.
	if _, err := challenge(); err == nil {
		t.Error("lowering the number forgets what was used")
	}
	set(0)
	if _, err := challenge(); err == nil || !strings.Contains(err.Error(), "not_open: ") {
		t.Error("challenges are off", err)
	}
	set(2)
	if _, err := challenge(); err != nil {
		t.Error("a day later", err)
	}
}

// A challenge that is not played costs nothing and never ends in a queue.
func TestStageRefund(t *testing.T) {
	for name, stop := range map[string]func(*park, *Show) error{
		"cancelled": func(p *park, show *Show) error { return p.arena.stage.cancel(show.ID) },
		"failed": func(p *park, show *Show) error {
			p.arena.stage.mu.Lock()
			defer p.arena.stage.mu.Unlock()
			p.arena.stage.excuse(show)
			return nil
		},
		"blocked": func(p *park, _ *Show) error { return p.arena.block("one", true) },
	} {
		p := openPark(t, t.TempDir())
		s := p.arena.stage
		p.arrive(t, "one", "reversi")
		if _, err := s.challenge("one", ChallengeInput{"reversi", "reversi-corner"}); err != nil {
			t.Fatal(name, err)
		}
		if err := stop(p, s.showOf("one")); err != nil {
			t.Fatal(name, err)
		}
		if found := s.myStatus("one"); found.State != idle || found.Left != usualDaily || found.Dropped == "" || len(s.state.Queue) != 0 {
			t.Error(name, text(found), text(s.state.Queue))
		} else if blames := strings.Contains(found.Dropped, "try_avatar"); blames != (name == "failed") {
			// Only a match that broke down may have been the fault of the avatar.
			t.Error(name, found.Dropped)
		}
		// Those of a rematch get theirs back too, and are in the queue again.
		game, _ := s.release("reversi")
		script, _ := s.arena.find("one-reversi")
		again := &Show{ID: "s77", Kind: rematch, Game: game, Status: scheduled, Avatars: []AvatarRef{script.ref()}, Waiters: []Waiter{{Entrant: "one", Avatar: script.ID, Version: script.Version, Game: "reversi", Since: p.clock}}}
		if name == "blocked" {
			continue
		}
		s.active = append(s.active, again)
		s.state.Challenged["one"] = []time.Time{p.clock}
		if err := stop(p, again); err != nil {
			t.Fatal(name, err)
		}
		if found := s.myStatus("one"); found.Left != usualDaily || found.State != inQueue {
			t.Error(name, "a rematch", text(found))
		}
	}
}

func TestStageTablesFor(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	for i := range guestTables + 1 {
		id := fmt.Sprintf("ai-%d", i)
		p.arrive(t, id, "reversi")
		if _, err := s.challenge(id, ChallengeInput{"reversi", "reversi-corner"}); err != nil {
			t.Fatal(err)
		}
	}
	p.pass(t, (usualNotice+5)*time.Second)
	used := map[int]bool{}
	for _, show := range s.active {
		if show.Kind == challenge && show.Status == playing {
			used[show.Table] = true
		}
	}
	first := slices.IndexFunc(s.state.Tables, func(x Table) bool { return x.Game == "reversi" && x.Nth == 1 })
	if len(used) != guestTables-1 || used[s.state.Tables[first].Number] {
		t.Error("challenges are on the tables", text(used))
	}
	// Challenges that were booked earlier do not hold up a match that counts.
	late := &Show{ID: "s999", Kind: liveShow, Game: s.showOf("ai-0").Game, Status: scheduled, Created: p.clock}
	plan := s.planned(append(s.waiting(), late), p.clock, false)
	if want := p.clock.Add(s.ahead(liveShow)); !plan[late].start.Equal(want) {
		t.Error("a match that counts waits for more than its notice", plan[late].start, want)
	}
	// The last one gets its turn.
	p.wait(t, fmt.Sprintf("ai-%d", guestTables), playing)

	// A restart goes on with a challenge, and one that has lost its moves is played again.
	id := fmt.Sprintf("ai-%d", guestTables)
	show := s.showOf(id)
	if err := os.Remove(filepath.Join(p.dir, "live/logs", show.ID+".json")); err != nil {
		t.Fatal(err)
	}
	p.start(t)
	if again := p.arena.stage.showOf(id); again == nil || again.Kind != challenge {
		t.Fatal("a restart forgets the challenge")
	}
	p.wait(t, id, playing)
	p.wait(t, id, idle)

	// An island with a single table has it for challenges too, after what is on.
	s = p.arena.stage
	p.open(t, armiesKind)
	p.pass(t, (usualNotice+20)*time.Second)
	p.arrive(t, "captain", armiesKind)
	if _, err := s.challenge("captain", ChallengeInput{armiesKind, "armies-rush"}); err != nil {
		t.Fatal(err)
	}
	p.wait(t, "captain", playing)
	if refs := s.showOf("captain").Avatars; len(refs) != seatsOf(Release{Kind: armiesKind}) || !slices.ContainsFunc(refs, func(ref AvatarRef) bool { return ref.ID == "armies-rush" }) {
		t.Error("the challenger meets", text(refs))
	}
}
