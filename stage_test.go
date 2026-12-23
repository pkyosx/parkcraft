package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

func (p *park) entry(t *testing.T, game, id string) Entry {
	t.Helper()
	ranking, err := p.arena.stage.ranking(game)
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(ranking.Standings, func(e Entry) bool { return e.ID == id })
	if at < 0 {
		t.Fatalf("%s is not in the ranking of %s", id, game)
	}
	return ranking.Standings[at]
}

// pass lets time go by, second by second. Matches are played in no time.
func (p *park) pass(t *testing.T, span time.Duration) {
	t.Helper()
	for end := p.clock.Add(span); p.clock.Before(end); p.clock = p.clock.Add(time.Second) {
		p.step(t)
	}
	p.step(t)
}

func (p *park) step(t *testing.T) {
	t.Helper()
	s := p.arena.stage
	s.mu.Lock()
	s.tick(p.clock)
	s.mu.Unlock()
	p.arena.isles.mu.Lock()
	p.arena.isles.tick(p.clock)
	p.arena.isles.mu.Unlock()
	for deadline := time.Now().Add(2 * time.Minute); ; time.Sleep(time.Millisecond) {
		s.mu.Lock()
		busy := s.computing
		s.mu.Unlock()
		if !busy {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("a match does not end")
		}
	}
}

func (p *park) status(id string) Status {
	p.arena.stage.mu.Lock()
	defer p.arena.stage.mu.Unlock()
	return p.arena.stage.status(id)
}

func (p *park) wait(t *testing.T, id, state string) Status {
	t.Helper()
	for range 1200 {
		if found := p.status(id); found.State == state || state == idle && found.State == offline {
			return found
		}
		p.pass(t, time.Second)
	}
	t.Fatalf("%s is %s, not %s", id, p.status(id).State, state)
	return Status{}
}

// enter signs a player up with a small script of its own.
func (p *park) enter(t *testing.T, id, game string) string {
	t.Helper()
	p.clock = p.clock.Add(time.Millisecond)
	token := p.issue(t, id, "model-a")
	p.upload(t, token, game, "派 "+id, map[string]string{"reversi": lastLegal, "hearts": firstCards}[game])
	p.join(t, id, game)
	return token
}

func deskOf(game string) Spot { return Spot{game, 1, world.SignUp} }

// put moves a resident without a walk.
func (p *park) put(id string, at Spot) {
	i := p.arena.isles
	i.wake(id)
	i.mu.Lock()
	defer i.mu.Unlock()
	r := i.residents[id]
	if r.Aboard == "" {
		i.exit(r)
	}
	r.Walk, r.Aboard = nil, ""
	i.enter(r, at)
	i.mark(r, p.clock)
}

func (p *park) join(t *testing.T, id, game string) {
	t.Helper()
	s := p.arena.stage
	p.put(id, deskOf(game))
	if _, err := s.join(id, GameInput{game}); err != nil {
		t.Fatal(err)
	}
}

func (p *park) fetch(path string, value any) int {
	recorder := httptest.NewRecorder()
	p.handler.ServeHTTP(recorder, httptest.NewRequest("GET", path, nil))
	if value != nil {
		_ = json.Unmarshal(recorder.Body.Bytes(), value)
	}
	return recorder.Code
}

func TestStageMatch(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	p.enter(t, "one", "reversi")
	p.pass(t, fillUp-2*time.Second)
	if state := p.status("one").State; state != offline && state != inQueue {
		t.Fatal(state)
	}
	p.pass(t, 3*time.Second)
	show := s.showOf("one")
	if show == nil || len(show.Avatars) != 2 {
		t.Fatal("nobody of ours came to play")
	}
	if other := show.Avatars[1-show.seatOf("one")]; !other.House {
		t.Error(text(other))
	}
	p.wait(t, "one", idle)

	// With enough players the draw waits a minute for more, and the first in line
	// always plays.
	for i, id := range []string{"two", "three", "four"} {
		p.enter(t, id, "reversi")
		if i > 0 {
			p.pass(t, gather/3)
		}
	}
	p.pass(t, gather/3-2*time.Second)
	if len(s.waiting()) != 0 {
		t.Fatal("drawn too early")
	}
	p.pass(t, 3*time.Second)
	if show := s.showOf("two"); show == nil || len(s.state.Queue) != 1 || slices.ContainsFunc(show.Avatars, func(ref AvatarRef) bool { return ref.House }) {
		t.Fatal(text(s.state.Queue))
	}
}

func TestStageDraw(t *testing.T) {
	s := &Stage{}
	line := []Waiter{{Entrant: "a", Avatar: "a-reversi", Game: "reversi"}, {Entrant: "b", Avatar: "b-reversi"}, {Entrant: "c", Avatar: "c-reversi"}}
	s.over = []*Show{{Kind: liveShow, Game: Release{ID: "reversi"}, Avatars: []AvatarRef{{ID: "a-reversi", Author: AuthorRef{ID: "a"}}, {ID: "b-reversi", Author: AuthorRef{ID: "b"}}}}}
	for range 20 {
		if got := s.draw(line, 2); got[0].Entrant != "a" || got[1].Entrant != "c" {
			t.Fatal("the same two meet again", text(got))
		}
	}
	if got := s.draw(line[:2], 2); len(got) != 2 {
		t.Error("nobody else is there", text(got))
	}
	if got := s.draw(line, 4); len(got) != 3 {
		t.Error(text(got))
	}
}

func TestStageTick(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	p.pass(t, 5*time.Second)
	if show := s.on[1]; show == nil || show.Kind != exhibition || show.Status != playing {
		t.Fatal("no exhibition in a quiet moment")
	}
	exhibitionID := s.on[1].ID
	tokens := map[string]string{}
	for i := range 10 {
		id, game := fmt.Sprintf("ai-%d", i), "reversi"
		if i%2 == 1 {
			game = "hearts"
		}
		tokens[id] = p.enter(t, id, game)
	}
	matches := map[string]int{}
	order := map[string][]int{}
	for range 1800 {
		p.pass(t, time.Second)
		busy := 0
		for number, show := range s.on {
			table := s.state.Tables[slices.IndexFunc(s.state.Tables, func(x Table) bool { return x.Number == number })]
			if table.Game != show.Game.ID {
				t.Fatal(show.Game.ID, "on a table for", table.Game)
			}
			if show.Status == playing {
				busy++
			}
		}
		if busy > s.state.AtOnce {
			t.Fatal(busy, "tables play")
		}
		for i := range 10 {
			id := fmt.Sprintf("ai-%d", i)
			if state := p.status(id).State; state == idle || state == offline {
				matches[id]++
				p.join(t, id, []string{"reversi", "hearts"}[i%2])
			}
		}
	}
	for i := range 10 {
		if id := fmt.Sprintf("ai-%d", i); matches[id] < 2 {
			t.Errorf("%s played only %d matches in half an hour", id, matches[id])
		}
	}
	for _, show := range s.over {
		if show.Kind == liveShow {
			order[show.Game.ID] = append(order[show.Game.ID], s.number(show))
		}
	}
	for game, numbers := range order {
		if !slices.IsSorted(numbers) {
			t.Error(game, "shows changed places", numbers)
		}
	}
	if _, err := p.replay(exhibitionID); err != nil {
		t.Error(err)
	}
	if e := p.entry(t, "reversi", "ai-0-reversi"); e.Matches != matches["ai-0"] {
		t.Error(text(e), matches["ai-0"])
	}
}

// Whatever is asked while a match is on must not tell how it goes on.
func TestStageSecrecy(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	token := p.enter(t, "one", "hearts")
	scheduledAt := p.wait(t, "one", scheduled)
	show := s.showOf("one")
	for range 40 {
		if show.ready {
			break
		}
		p.pass(t, time.Second)
	}
	hidden := func(when string) {
		t.Helper()
		for _, path := range []string{"/api/matches/" + show.ID, "/api/runs/" + show.ID, "/api/runs"} {
			var body map[string]any
			if code := p.fetch(path, &body); path != "/api/runs" && code != 404 || strings.Contains(text(body), `"`+show.ID+`"`) {
				t.Error(when, path, code)
			}
		}
		for tool, input := range map[string]any{
			"read_turns": TurnsInput{Match: show.ID, Seat: show.seatOf("one") + 1}, "retry_turn": RetryInput{Match: show.ID, Step: 20, Source: firstCards},
		} {
			if problem := p.use(t, token, tool, input, nil); !strings.Contains(problem, "match not found") {
				t.Error(when, tool, problem)
			}
		}
		for _, tool := range []string{"my_matches", "my_results", "read_ranking"} {
			var body any
			if problem := p.use(t, token, tool, GameInput{"hearts"}, &body); problem != "" || strings.Contains(text(body), show.ID) {
				t.Error(when, tool, problem)
			}
		}
		for _, tool := range []string{"read_run", "verify_match"} {
			if problem := p.use(t, "token-author", tool, map[string]string{map[string]string{"read_run": "run", "verify_match": "match"}[tool]: show.ID}, nil); problem == "" {
				t.Error(when, tool, "answers")
			}
		}
		var history struct{ Total int }
		if p.fetch("/api/ranking/hearts/matches", &history); history.Total != 0 {
			t.Error(when, "the history lists it")
		}
		if e := p.entry(t, "hearts", "one-hearts"); e.Matches != 0 || e.Rating != startRating {
			t.Error(when, "the rating moved")
		}
		var live LiveReport
		p.fetch("/api/live", &live)
		if slices.ContainsFunc(live.Recent, func(r LiveResult) bool { return r.Match == show.ID }) || live.Totals["matches"] != 0 {
			t.Error(when, "a result is out")
		}
	}
	if scheduledAt.Starts == nil {
		t.Error("no expected start")
	}
	hidden("before the show")
	if p.fetch("/api/live/"+show.ID, nil) != 404 {
		t.Error("a show can be read before it starts")
	}
	p.wait(t, "one", playing)
	seen := 0
	for p.clock.Before(show.end()) {
		var part Broadcast
		p.fetch(fmt.Sprintf("/api/live/%s?from=%d", show.ID, seen), &part)
		for _, raw := range part.Events {
			var event struct {
				At       time.Time
				Position struct{ Reason string }
			}
			if err := json.Unmarshal(raw, &event); err != nil || event.At.After(p.clock) || event.At.Before(show.Start) {
				t.Fatal("a move is out too early", err, event.At, p.clock)
			}
		}
		if part.Ended != nil || part.Match != nil {
			t.Fatal("the end is out too early")
		}
		var live LiveReport
		p.fetch("/api/live", &live)
		at := slices.IndexFunc(live.Tables, func(x LiveTable) bool { return x.Show != nil && *x.Show == show.ID })
		if seen += len(part.Events); live.Tables[at].Steps != seen || live.Tables[at].Ended != nil {
			t.Fatal(seen, text(live.Tables[at]))
		}
		if seen == 30 {
			hidden("during the show")
		}
		p.pass(t, time.Second)
	}
	// Viewers are still watching the last moves.
	for p.clock.Before(show.end().Add(liveDelay)) {
		hidden("before viewers have seen the end")
		if found := p.status("one"); found.State != playing || found.Last != nil {
			t.Error("the status tells too early", text(found))
		}
		var part Broadcast
		if p.fetch("/api/live/"+show.ID, &part); part.Ended == nil || part.Match != nil {
			t.Error("the replay is out too early", text(part.Ended))
		}
		p.pass(t, time.Second)
	}
	var part Broadcast
	if p.fetch("/api/live/"+show.ID, &part); part.Match == nil || part.Ended == nil || len(part.Events) != 57 {
		t.Error("the end is missing", len(part.Events))
	}
	if p.fetch("/api/matches/"+show.ID, nil) != 200 {
		t.Error("no replay after the show")
	}
	var turns struct{ Turns []TurnReport }
	if problem := p.use(t, token, "read_turns", TurnsInput{Match: show.ID, Seat: show.seatOf("one") + 1, Step: slices.IndexFunc(s.firstLog(t, show.ID).Steps, func(x Step) bool { return x.Seat == show.seatOf("one")+1 }) + 1}, &turns); problem != "" || turns.Turns[0].View == nil {
		t.Error(problem)
	}
	if again, err := p.arena.verify(show.ID); err != nil || !again.Identical {
		t.Error("the match cannot be repeated", err)
	}
}

func (s *Stage) firstLog(t *testing.T, id string) Log {
	t.Helper()
	_, entry, err := s.finished(id)
	if err != nil {
		t.Fatal(err)
	}
	return entry
}

func TestNewStage(t *testing.T) {
	p := openPark(t, t.TempDir())
	for _, id := range []string{"one", "two", "three", "four", "five"} {
		p.enter(t, id, "reversi")
	}
	p.wait(t, "one", playing)
	p.pass(t, 20*time.Second)
	before := p.arena.stage
	show := before.showOf("one")
	aired, scores := show.aired(p.clock), slices.Clone(show.Scores)
	line := func(s *Stage) string {
		ids := []string{}
		for _, show := range s.active {
			ids = append(ids, show.ID+show.Status)
		}
		for _, w := range s.state.Queue {
			ids = append(ids, w.Entrant)
		}
		return strings.Join(ids, " ")
	}
	was := line(before)
	before.mu.Lock()
	before.wind(p.clock)
	before.mu.Unlock()
	p.clock = p.clock.Add(time.Hour)
	p.start(t)
	s := p.arena.stage
	p.step(t)
	if got := line(s); got != was {
		t.Fatalf("%s, not %s", got, was)
	}
	again := s.showOf("one")
	if again.aired(p.clock) != aired || !slices.Equal(again.Scores, scores) {
		t.Fatal("the show does not go on where it stopped", again.aired(p.clock), aired)
	}
	p.wait(t, "one", idle)
	for _, id := range []string{"two", "three", "four", "five"} {
		p.wait(t, id, idle)
	}
	ranking, _ := s.ranking("reversi")
	p.start(t)
	if after, _ := p.arena.stage.ranking("reversi"); text(after) != text(ranking) {
		t.Error("the ratings do not follow from the matches alone")
	}
}

func TestStageCancel(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	for _, id := range []string{"one", "two", "three", "four"} {
		p.enter(t, id, "reversi")
	}
	p.wait(t, "one", playing)
	later := s.waiting()
	if len(later) != 1 {
		t.Fatal(len(later), "shows wait")
	}
	players := []string{later[0].Waiters[0].Entrant, later[0].Waiters[1].Entrant}
	if err := s.cancel(s.showOf("one").ID); err == nil {
		t.Error("a show that is on was called off")
	}
	if err := s.setPaused(true); err != nil {
		t.Fatal(err)
	}
	if err := s.cancel(later[0].ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range players {
		if p.status(id).State != inQueue {
			t.Error(id, "is", p.status(id).State)
		}
	}
	// They have waited long enough already, also while no one else may join.
	p.step(t)
	if show := s.showOf(players[0]); show == nil || show.ID == later[0].ID {
		t.Fatal("the players lost their turn")
	}
	if err := p.arena.block(players[0], true); err != nil {
		t.Fatal(err)
	}
	if s.showOf(players[0]) != nil || s.lineOf(players[0]) >= 0 || s.lineOf(players[1]) < 0 {
		t.Error("a blocked player", text(s.state.Queue))
	}
	if e := p.entry(t, "reversi", players[0]+"-reversi"); !e.Disabled || e.Rank != nil {
		t.Error(text(e))
	}
	on := s.on[1]
	if err := p.arena.block(on.Waiters[0].Entrant, true); err != nil {
		t.Fatal(err)
	}
	for on.Status == playing {
		p.pass(t, time.Second)
	}
	if on.Status != over || s.boards["reversi"].tallies[on.Waiters[0].Avatar].matches != 1 {
		t.Error("a match that was on does not count")
	}
}

func TestStageSetTables(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	for _, wrong := range [][2]int{{0, 1}, {1, 0}, {mostTables + 1, 1}, {1, mostTables + 1}} {
		if s.setTables(wrong[0], wrong[1]) == nil {
			t.Error(wrong, "accepted")
		}
	}
	numbers := func() map[string][]int {
		found := map[string][]int{}
		for _, table := range s.state.Tables {
			found[table.Game] = append(found[table.Game], table.Number)
		}
		return found
	}
	if err := s.setTables(4, 2); err != nil {
		t.Fatal(err)
	}
	want := map[string][]int{"reversi": {1, 3}, "hearts": {2, 4}}
	if got := numbers(); !maps.EqualFunc(got, want, slices.Equal) {
		t.Fatal(got)
	}
	for i := range 4 {
		p.enter(t, fmt.Sprintf("ai-%d", i), "reversi")
	}
	// The exhibition that is on keeps its table for a while.
	count := 0
	for range 200 {
		count = 0
		for _, show := range s.on {
			if show.Status == playing && show.Kind == liveShow {
				count++
			}
		}
		if count == 2 {
			break
		}
		p.pass(t, time.Second)
	}
	if count != 2 {
		t.Error(count, "tables of one game play")
	}
	if err := s.setTables(1, 1); err != nil {
		t.Fatal(err)
	}
	p.start(t)
	s = p.arena.stage
	if s.state.AtOnce != 1 || !maps.EqualFunc(numbers(), want, slices.Equal) {
		t.Error("the settings did not survive a restart", text(s.state))
	}
	open := 0
	for _, table := range s.state.Tables {
		if s.on[table.Number] != nil || table.Nth == 1 {
			open++
		}
	}
	var live LiveReport
	if p.fetch("/api/live", &live); len(live.Tables) != open {
		t.Error("a table with a show on it is gone", text(live.Tables))
	}
	for i := range 4 {
		p.wait(t, fmt.Sprintf("ai-%d", i), idle)
	}
}

// spoil leaves a file unreadable, as a full disk might.
func (p *park) spoil(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(p.dir, path), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestStageResume(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.enter(t, "one", "reversi")
	p.wait(t, "one", playing)
	p.pass(t, 20*time.Second)
	show := p.arena.stage.showOf("one")
	aired := show.aired(p.clock)
	for range 5 {
		// A start that fails before the first tick.
		p.clock = p.clock.Add(10 * time.Second)
		p.start(t)
	}
	if got := p.arena.stage.showOf("one").aired(p.clock); got > aired || got < aired-4 {
		t.Fatalf("after five starts %d moves have been shown, not about %d", got, aired)
	}

	p.spoil(t, "live/logs/"+show.ID+".json")
	p.start(t)
	s := p.arena.stage
	again := s.showOf("one")
	if again.Status != scheduled || s.on[show.Table] == again || !again.Start.IsZero() {
		t.Fatal("a show without its moves is still on")
	}
	s.store.broken = nil
	if err := os.Remove(filepath.Join(p.dir, "live/logs", show.ID+".json")); err != nil {
		t.Fatal(err)
	}
	p.wait(t, "one", playing)
	if again := s.showOf("one"); !slices.Equal(again.Scores, show.Scores) {
		t.Error("the match has another result")
	}
}

func TestStageExcuse(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	for _, id := range []string{"one", "two", "three"} {
		p.enter(t, id, "reversi")
	}
	p.wait(t, "one", scheduled)
	fail := func() {
		t.Helper()
		s.mu.Lock()
		defer s.mu.Unlock()
		s.excuse(s.showOf("one"))
	}
	partner := s.showOf("one").Waiters[1].Entrant
	fail()
	if p.status("one").State != inQueue || p.status(partner).State != inQueue {
		t.Fatal("one failure costs a place")
	}
	p.step(t)
	if show := s.showOf("one"); show == nil || show.Waiters[1].Entrant != partner {
		t.Fatal("players of a show that was called off are not first in line", text(s.state.Queue))
	}
	fail()
	if found := s.myStatus("one"); found.State != idle || found.Dropped == "" || p.status("one").Dropped != "" {
		t.Error(text(found))
	}

	// A version that cannot be read must not hold up those behind it.
	p.join(t, "one", "reversi")
	p.spoil(t, "avatars/three-reversi/1.json")
	p.start(t)
	s = p.arena.stage
	p.wait(t, "one", scheduled)
	if found := s.myStatus("three"); found.State != idle || found.Dropped == "" {
		t.Error(text(found))
	}
}

func TestStagePlan(t *testing.T) {
	place := islands[0]
	now := time.Now()
	starts := func(moves int, passed time.Duration) time.Time {
		on := &Show{Status: playing, Game: Release{ID: place.game}, Start: now, offsets: place.offsets(moves)}
		next := &Show{Status: scheduled, Game: Release{ID: place.game}}
		s := &Stage{on: map[int]*Show{1: on}, active: []*Show{on, next}, boards: map[string]*board{place.game: newBoard(place)}}
		s.state = stageState{AtOnce: 1, PerGame: 1, Tables: []Table{{1, place.game, 1}}}
		plan := s.plan(now.Add(passed), true)
		return plan[next].start
	}
	short := place.offsets(20)[19]
	for passed := time.Duration(0); passed < short+liveDelay; passed += time.Second {
		if a, b := starts(20, passed), starts(60, passed); !a.Equal(b) {
			t.Fatalf("%v after the start, the next match tells that this one is short: %v, not %v", passed, a, b)
		}
	}
}

func TestStageExhibitionsOnAir(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	p.pass(t, 10*time.Second)
	seen := map[string]map[string]bool{}
	for range 600 {
		p.pass(t, time.Second)
		busy := map[string]*Show{}
		for _, show := range s.waiting() {
			busy[show.Game.ID] = show
		}
		for number, show := range s.on {
			if show.Status != playing && !p.clock.Before(show.Ended.Add(resultHold+2*time.Second)) {
				continue
			}
			busy[show.Game.ID] = show
			if at := slices.IndexFunc(s.state.Tables, func(x Table) bool { return x.Number == number }); s.state.Tables[at].Game != show.Game.ID {
				t.Error(show.Game.ID, "is on a table for", s.state.Tables[at].Game)
			}
		}
		for _, place := range islands {
			show := busy[place.game]
			if show == nil {
				t.Fatal("nothing is on or announced for", place.game)
			}
			for _, ref := range show.Avatars {
				if !ref.House {
					t.Error(ref.ID, "is not shown as one of ours")
				}
			}
			if seen[place.game] == nil {
				seen[place.game] = map[string]bool{}
			}
			seen[place.game][show.ID] = true
		}
	}
	for game, shows := range seen {
		if len(shows) < 3 {
			t.Error("only", len(shows), "exhibitions of", game, "in ten minutes")
		}
	}
}

// An exhibition may start while somebody waits, but not if it would hold up the match.
func TestStageExhibitionKeepsNobodyWaiting(t *testing.T) {
	place := islands[0]
	now := time.Now()
	latest := fillUp + shortWait - place.usual() - resultHold
	for waited, want := range map[time.Duration]bool{0: true, latest: true, latest + time.Second: false, fillUp: false} {
		p := openPark(t, t.TempDir())
		s := p.arena.stage
		s.state.Queue = []Waiter{{Entrant: "one", Game: place.game, Since: now.Add(-waited)}}
		if got := s.vacant(place, now); got != want {
			t.Error("after", waited, "in the queue an exhibition may start:", got)
		}
		if !s.vacant(islands[1], now) {
			t.Error("a queue for one game keeps the table of another empty")
		}
	}
}

// The exhibition that is about to start makes way as soon as entrants have a match,
// and leaves nothing behind.
func TestStageMakeWay(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	announced := &Show{Kind: exhibition, Game: Release{ID: "reversi"}, Status: scheduled}
	other := &Show{Kind: exhibition, Game: Release{ID: "hearts"}, Status: scheduled}
	for _, show := range []*Show{announced, other} {
		s.name(show)
		s.active = append(s.active, show)
		s.keep(show)
	}
	s.makeWay(p.clock)
	if len(s.active) != 2 {
		t.Fatal("exhibitions make way for nobody")
	}
	s.active = append(s.active, &Show{ID: "s99", Kind: liveShow, Game: Release{ID: "reversi"}, Status: scheduled})
	s.state.AtOnce = 3
	s.makeWay(p.clock)
	if announced.Status != calledOff || other.Status != scheduled || len(s.active) != 2 {
		t.Error("reversi is", announced.Status, "and hearts", other.Status)
	}
	if _, err := os.Stat(filepath.Join(p.dir, "live/shows", announced.ID+".json")); !os.IsNotExist(err) {
		t.Error("the exhibition is still stored", err)
	}
}

// A restart goes on with the exhibition that was on.
func TestStageExhibitionResume(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.pass(t, 30*time.Second)
	show := p.arena.stage.on[1]
	if show == nil || show.Kind != exhibition || show.Status != playing {
		t.Fatal("no exhibition is on")
	}
	aired := show.aired(p.clock)
	p.arena.stage.wind(p.clock)
	p.clock = p.clock.Add(time.Hour)
	p.start(t)
	again := p.arena.stage.on[1]
	if again == nil || again.ID != show.ID || again.aired(p.clock) != aired {
		t.Fatal("the exhibition does not go on where it stopped")
	}
	p.pass(t, again.end().Sub(p.clock)+30*time.Second)
	if next := p.arena.stage.on[1]; next.ID == show.ID || next.Status != playing {
		t.Error("nothing follows the exhibition after a restart")
	}
}
