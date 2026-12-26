package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/armies"
	"ai-resort/internal/football"
	"ai-resort/internal/hearts"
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
	s.tendCrowd(p.clock)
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

var firstScripts = map[string]string{"reversi": lastLegal, "hearts": firstCards, "ninetynine": lastLegal, "armies": firstLegal, "football": firstLegal}

// enter signs a player up with a small script of its own.
func (p *park) enter(t *testing.T, id, game string) string {
	t.Helper()
	p.clock = p.clock.Add(time.Millisecond)
	token := p.issue(t, id, "model-a")
	p.open(t, game)
	p.upload(t, token, game, "派 "+id, firstScripts[game])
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

// open lets a game be played whose island is closed until its first day.
func (p *park) open(t *testing.T, game string) {
	t.Helper()
	if p.controls.allows(islandSwitch + game) {
		return
	}
	if err := p.controls.setOpen(islandSwitch+game, true); err != nil {
		t.Fatal(err)
	}
}

func (p *park) join(t *testing.T, id, game string) {
	t.Helper()
	s := p.arena.stage
	p.open(t, game)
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
	p.pass(t, (usualFill-2)*time.Second)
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

	// With enough players the draw waits until nobody new has come for a while, and the first in line
	// always plays.
	for i, id := range []string{"two", "three", "four"} {
		p.enter(t, id, "reversi")
		if i > 0 {
			p.pass(t, gather/3)
		}
	}
	p.pass(t, settled-gather/3-2*time.Second)
	if len(s.state.Queue) != 3 {
		t.Fatal("drawn too early")
	}
	p.pass(t, 3*time.Second)
	if show := s.showOf("two"); show == nil || len(s.state.Queue) != 1 || slices.ContainsFunc(show.Avatars, func(ref AvatarRef) bool { return ref.House }) {
		t.Fatal(text(s.state.Queue))
	}
}

// These games are ready to play, but their islands wait for somebody to open them.
func TestStageIslandOpens(t *testing.T) {
	for _, game := range []string{ninetynineKind, armiesKind, footballKind} {
		t.Run(game, func(t *testing.T) {
			p := openPark(t, t.TempDir())
			for _, place := range islands {
				if place.game != game {
					p.open(t, place.game)
				}
			}
			s := p.arena.stage
			token := p.issue(t, "one", "model-a")
			p.put("one", deskOf(game))
			if _, err := s.join("one", GameInput{game}); !errors.Is(err, errIslandClosed) {
				t.Fatal("joined on a closed island:", err)
			}
			p.pass(t, 2*usualNotice*time.Second)
			if slices.ContainsFunc(s.active, func(show *Show) bool { return show.Game.ID == game }) || s.next[game] != nil {
				t.Fatal("an exhibition on a closed island")
			}
			unopened := func() []string {
				t.Helper()
				var lobby struct{ Unopened []string }
				if code := p.fetch("/api/lobby", &lobby); code != 200 {
					t.Fatal(code)
				}
				return lobby.Unopened
			}
			if found := unopened(); !slices.Equal(found, []string{game}) {
				t.Error("before the island opens the lobby has as unopened:", found)
			}
			p.open(t, game)
			if found := unopened(); len(found) != 0 {
				t.Error("once the island is open the lobby has as unopened:", found)
			}
			p.upload(t, token, game, "派 one", firstScripts[game])
			p.join(t, "one", game)
			p.wait(t, "one", playing)
			show := s.showOf("one")
			if show == nil || show.Game.ID != game || len(show.Avatars) != seatsOf(show.Game) {
				t.Fatal(text(show))
			}
			p.wait(t, "one", idle)
			if last := p.status("one").Last; last == nil || last.Match != show.ID {
				t.Error("the match has no result", text(last))
			}
		})
	}
}

func TestStageDraw(t *testing.T) {
	_, a := testArena(t, t.TempDir())
	s := &Stage{arena: a}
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
	if len(s.on) != 0 || len(s.waiting()) != s.opened() || s.waiting()[0].Kind != exhibition {
		t.Fatal("no exhibition is announced in a quiet moment")
	}
	p.pass(t, usualNotice*time.Second)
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
		if busy > mostOnAir {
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
	started := slices.SortedFunc(slices.Values(s.over), func(a, b *Show) int { return cmp.Or(a.Start.Compare(b.Start), s.number(a)-s.number(b)) })
	for _, show := range started {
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
	for _, game := range []string{"hearts", "ninetynine", "armies", "football"} {
		t.Run(game, func(t *testing.T) { testSecrecy(t, game) })
	}
}

func testSecrecy(t *testing.T, game string) {
	p := openPark(t, t.TempDir())
	p.open(t, armiesKind)
	s := p.arena.stage
	token := p.enter(t, "one", game)
	// It was uploaded when avatars still had names of their own.
	p.arena.scripts["one-"+game][0].Name = "傷心章魚"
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
			"read_turns": TurnsInput{Match: show.ID, Seat: show.seatOf("one") + 1}, "retry_turn": RetryInput{Match: show.ID, Step: 20, Source: firstScripts[game]},
		} {
			if problem := p.use(t, token, tool, input, nil); !strings.Contains(problem, "match not found") {
				t.Error(when, tool, problem)
			}
		}
		for _, tool := range []string{"my_matches", "my_results", "read_ranking"} {
			var body any
			if problem := p.use(t, token, tool, GameInput{game}, &body); problem != "" || strings.Contains(text(body), show.ID) {
				t.Error(when, tool, problem)
			}
		}
		for _, tool := range []string{"read_run", "verify_match"} {
			if problem := p.use(t, "token-author", tool, map[string]string{map[string]string{"read_run": "run", "verify_match": "match"}[tool]: show.ID}, nil); problem == "" {
				t.Error(when, tool, "answers")
			}
		}
		var history struct{ Total int }
		if p.fetch("/api/ranking/"+game+"/matches", &history); history.Total != 0 {
			t.Error(when, "the history lists it")
		}
		if e := p.entry(t, game, "one-"+game); e.Matches != 0 || e.Rating != startRating {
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
	seen, halfway := 0, false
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
		if !halfway && seen >= 20 {
			halfway = true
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
	if p.fetch("/api/live/"+show.ID, &part); part.Match == nil || part.Ended == nil || len(part.Events) != len(show.events) {
		t.Error("the end is missing", len(part.Events))
	}
	var replay HeartsRecord
	if p.fetch("/api/matches/"+show.ID, &replay) != 200 {
		t.Error("no replay after the show")
	}
	if seat := show.seatOf("one"); replay.Participants[seat].Name != "AI one" || show.Avatars[seat].Name != "傷心章魚" {
		t.Error("the replay does not name the AI", text(replay.Participants))
	}
	if cast := replay.Cast; len(cast) != seatsOf(show.Game) || cast[show.seatOf("one")].Author == nil || cast[show.seatOf("one")].Winner != nil {
		t.Error(text(cast))
	}
	for at, event := range replay.Events {
		if !event.At.Equal(show.Start.Add(show.offsets[at])) {
			t.Fatal("the replay has other times than the show", at)
		}
	}
	var mine struct{ Matches []MyMatch }
	p.use(t, token, "my_matches", MatchesInput{Game: game}, &mine)
	if len(mine.Matches) != 1 || (mine.Matches[0].Ending != "") != (game == "ninetynine") {
		t.Error("how did it end?", text(mine.Matches))
	}
	if strings.Contains(strings.Join(show.Endings, ""), "傷心章魚") {
		t.Error("the endings do not use the names viewers see", show.Endings)
	}
	// An AI looks its own cards up by the numbers in the public record.
	if game == "ninetynine" {
		seat := show.seatOf("one") + 1
		for _, raw := range part.Events {
			var event NinetynineEvent
			if err := json.Unmarshal(raw, &event); err != nil {
				t.Fatal(err)
			}
			if event.Step == 0 {
				continue
			}
			p.clock = p.clock.Add(time.Second)
			var answer struct{ Turns []TurnReport }
			problem := p.use(t, token, "read_turns", TurnsInput{Match: show.ID, Seat: seat, Step: event.Step}, &answer)
			if event.Seat != seat {
				if !strings.Contains(problem, "not_yours: ") || len(answer.Turns) > 0 {
					t.Error("step", event.Step, "of seat", event.Seat, "is shown to seat", seat, problem)
				}
				continue
			}
			if problem != "" || len(answer.Turns) != 1 || !strings.Contains(text(answer.Turns[0].Action), string(event.Card)) || answer.Turns[0].View["you"] != float64(seat) {
				t.Error("step", event.Step, "is another card than", event.Card, problem, text(answer.Turns))
			}
		}
	}
	var turns struct{ Turns []TurnReport }
	if problem := p.use(t, token, "read_turns", TurnsInput{Match: show.ID, Seat: show.seatOf("one") + 1, Step: slices.IndexFunc(s.firstLog(t, show.ID).Steps, func(x Step) bool { return x.Seat == show.seatOf("one")+1 }) + 1}, &turns); problem != "" || turns.Turns[0].View == nil {
		t.Error(problem)
	}
	input := TurnsInput{Match: show.ID, Seat: show.seatOf("one") + 1}
	var all, want []TurnReport
	for i, step := range s.firstLog(t, show.ID).Steps {
		if step.Seat == input.Seat {
			want = append(want, TurnReport{Step: step, Number: i + 1})
		}
	}
	for range want {
		p.clock = p.clock.Add(time.Second)
		var raw json.RawMessage
		var part TurnsPart
		if problem := p.use(t, token, "read_turns", input, &raw); problem != "" || len(raw) > 25_000 || json.Unmarshal(raw, &part) != nil {
			t.Fatal("from", input.From, len(raw), "bytes", problem)
		}
		all = append(all, part.Turns...)
		if part.Next == "" {
			break
		}
		_, from, _ := strings.Cut(part.Next, "from 填 ")
		if _, err := fmt.Sscan(strings.TrimSuffix(from, "。"), &input.From); err != nil {
			t.Fatal(part.Next, err)
		}
	}
	if !sameJSON(all, want) {
		t.Error("the parts together have", len(all), "turns, not the", len(want), "of the match")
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
	clock, err := os.ReadFile(filepath.Join(p.dir, "live", "clock.json"))
	if err != nil {
		t.Fatal(err)
	}
	p.clock = p.clock.Add(time.Hour)
	p.start(t)
	// Stopped again before it has wound the clock.
	if err := os.WriteFile(filepath.Join(p.dir, "live", "clock.json"), clock, 0o600); err != nil {
		t.Fatal(err)
	}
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
	p.wait(t, "one", scheduled)
	on := s.showOf("one")
	later := slices.DeleteFunc(s.waiting(), func(show *Show) bool { return show == on || show.Kind != liveShow })
	if len(later) != 1 {
		t.Fatal(len(later), "other shows wait")
	}
	players := []string{later[0].Waiters[0].Entrant, later[0].Waiters[1].Entrant}
	if err := s.setPaused(true); err != nil {
		t.Fatal(err)
	}
	if told := p.status(players[0]).Players; len(told) != 2 {
		t.Error("before the show was called off its players were", text(told))
	}
	if err := s.cancel(later[0].ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range players {
		if found := p.status(id); found.State != inQueue || found.Players != nil {
			t.Error(id, "is", found.State, "with", text(found.Players))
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
	p.wait(t, "one", playing)
	if err := s.cancel(on.ID); err == nil {
		t.Error("a show that is on was called off")
	}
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

// Until somebody chooses a number, one exhibition plays for each open island.
func TestStageAtOnce(t *testing.T) {
	p := openPark(t, t.TempDir())
	turn := func(open bool) {
		t.Helper()
		if err := p.controls.setOpen(islandSwitch+"ninetynine", open); err != nil {
			t.Fatal(err)
		}
	}
	choose := func(id string, value int) {
		t.Helper()
		if err := p.putSetting("Alice", id, value); err != nil {
			t.Fatal(err)
		}
	}
	expect := func(when string, want int) {
		t.Helper()
		if got := p.arena.stage.overview().AtOnce; got != want {
			t.Errorf("%s: %d at once, not %d", when, got, want)
		}
	}
	// A table between two matches counts as well.
	onAir := func() int {
		count := 0
		for _, show := range p.arena.stage.on {
			if show.Kind == exhibition && (show.Status == playing || show.Status == over && p.clock.Sub(show.Ended) < time.Minute) {
				count++
			}
		}
		return count
	}
	expect("closed", 2)
	p.pass(t, 2*usualNotice*time.Second)
	if got := onAir(); got != 2 {
		t.Error(got, "exhibitions while the island is closed")
	}
	turn(true)
	expect("open", 3)
	p.pass(t, 2*usualNotice*time.Second)
	if got := onAir(); got != 3 {
		t.Error(got, "exhibitions once the island is open")
	}
	choose(settingPerGame, 2)
	p.start(t)
	expect("open, after a restart", 3)
	turn(false)
	expect("closed again", 2)
	turn(true)
	for _, chosen := range []int{2, 1} {
		choose(settingAtOnce, chosen)
		p.start(t)
		expect("chosen, open", chosen)
		turn(false)
		expect("chosen, closed", chosen)
		turn(true)
	}

	// A site where a number was chosen before the park kept the values it had.
	old := openPark(t, t.TempDir())
	if err := old.arena.stage.setTables(4, 1); err != nil {
		t.Fatal(err)
	}
	old.start(t)
	if got := old.arena.stage.overview().AtOnce; got != 4 {
		t.Error("an old choice became", got)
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
	want := map[string][]int{"reversi": {1, 6, 9}, "hearts": {2, 7, 10}, "ninetynine": {3, 8, 11}, "armies": {4}, "football": {5}}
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
	starts := func(pauses []time.Duration, passed time.Duration) time.Time {
		on := &Show{Status: playing, Game: Release{ID: place.game}, Start: now, offsets: place.offsets(pauses)}
		next := &Show{Status: scheduled, Game: Release{ID: place.game}}
		s := &Stage{on: map[int]*Show{1: on}, active: []*Show{on, next}, boards: map[string]*board{place.game: newBoard(place)}}
		s.state = stageState{AtOnce: 1, PerGame: 1, Tables: []Table{{1, place.game, 1}}}
		plan := s.plan(now.Add(passed), true)
		return plan[next].start
	}
	short, long, held := evenly(20, place.step), evenly(60, place.step), evenly(60, place.step)
	for at := 25; at < 60; at += 10 {
		held[at] += momentHold
	}
	for passed := time.Duration(0); passed < place.offsets(short)[19]+liveDelay; passed += time.Second {
		if a, b := starts(short, passed), starts(long, passed); !a.Equal(b) {
			t.Fatalf("%v after the start, the next match tells that this one is short: %v, not %v", passed, a, b)
		}
	}
	for passed := time.Duration(0); passed < place.offsets(long)[59]+liveDelay; passed += time.Second {
		if a, b := starts(held, passed), starts(long, passed); !a.Equal(b) {
			t.Fatalf("%v after the start, the next match tells that key moments follow: %v, not %v", passed, a, b)
		}
	}
}

func TestStageNotice(t *testing.T) {
	place := islands[0]
	now := time.Now()
	start := func(on *Show, created time.Time, notice int) time.Duration {
		next := &Show{Status: scheduled, Game: Release{ID: place.game}, Created: created}
		s := &Stage{on: map[int]*Show{}, active: []*Show{next}, boards: map[string]*board{place.game: newBoard(place)}}
		if on != nil {
			s.on[1] = on
		}
		s.state = stageState{AtOnce: 1, PerGame: 1, Notice: notice, Tables: []Table{{1, place.game, 1}}}
		plan := s.plan(now, false)
		return plan[next].start.Sub(now)
	}
	// This one leaves its table in 20 seconds.
	on := &Show{Status: over, Game: Release{ID: place.game}, Ended: now.Add(20*time.Second - resultHold)}
	for _, c := range []struct {
		on     *Show
		ago    time.Duration
		notice int
		want   time.Duration
	}{{nil, 0, 30, 30 * time.Second}, {nil, 0, 0, 0}, {nil, 40 * time.Second, 30, 0}, {on, 0, 30, 30 * time.Second}, {on, 25 * time.Second, 30, 20 * time.Second}} {
		if found := start(c.on, now.Add(-c.ago), c.notice); found != c.want {
			t.Error(c.ago, c.notice, "starts in", found, "not", c.want)
		}
	}
	p := openPark(t, t.TempDir())
	if s := p.arena.stage; s.setNotice(-1) == nil || s.setNotice(mostNotice+1) == nil || s.setNotice(45) != nil {
		t.Error("the limits do not hold")
	}
	p.start(t)
	if found := p.arena.stage.state.Notice; found != 45 {
		t.Error("the setting did not survive a restart", found)
	}
}

// announced waits for an exhibition that has not started yet.
func (p *park) announced(t *testing.T) *Show {
	t.Helper()
	for range 1200 {
		for _, show := range p.arena.stage.waiting() {
			if show.Kind == exhibition && show.ready {
				return show
			}
		}
		p.pass(t, time.Second)
	}
	t.Fatal("no exhibition is announced")
	return nil
}

func TestStageExhibitionCancelled(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	for range 3 {
		show := p.announced(t)
		if err := s.cancel(show.ID); err != nil {
			t.Fatal(err)
		}
		for _, kind := range []string{"shows", "logs"} {
			if _, err := os.Stat(filepath.Join(p.dir, "live", kind, show.ID+".json")); !os.IsNotExist(err) {
				t.Error("a cancelled exhibition is still in", kind, err)
			}
		}
		if slices.Contains(s.active, show) {
			t.Error("a cancelled exhibition is still in memory")
		}
	}
}

func TestStageExhibitionMakesWay(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	show := p.announced(t)
	for _, id := range []string{"one", "two"} {
		p.enter(t, id, show.Game.ID)
	}
	for i := range s.state.Queue {
		s.state.Queue[i].Since = p.clock.Add(-usualFill * time.Second)
	}
	p.step(t)
	if show.Status != calledOff || slices.Contains(s.active, show) {
		t.Fatal("the exhibition is", show.Status)
	}
	match := s.showOf("one")
	if match == nil {
		t.Fatal("no live match")
	}
	p.wait(t, "one", playing)
	if waited := match.Start.Sub(match.Created); waited > callBefore+3*time.Second {
		t.Error("the live match started only after", waited)
	}
}

func TestStageExhibitionResume(t *testing.T) {
	for _, spoiled := range []bool{false, true} {
		p := openPark(t, t.TempDir())
		show := p.announced(t)
		p.pass(t, 10*time.Second)
		if spoiled {
			if err := os.Remove(filepath.Join(p.dir, "live/logs", show.ID+".json")); err != nil {
				t.Fatal(err)
			}
		}
		stopped := p.clock
		p.clock = p.clock.Add(time.Hour)
		p.start(t)
		s := p.arena.stage
		at := slices.IndexFunc(s.active, func(other *Show) bool { return other.ID == show.ID })
		if at < 0 || s.active[at].Status != scheduled {
			t.Fatal("the exhibition is gone")
		}
		again, back := s.active[at], p.clock
		for again.Status == scheduled && p.clock.Sub(back) < 2*time.Minute {
			p.pass(t, time.Second)
		}
		waited := again.Start.Sub(back) + stopped.Sub(show.Created)
		if again.Status != playing || waited < (usualNotice-6)*time.Second || !spoiled && waited > (usualNotice+6)*time.Second {
			t.Error("after a restart the exhibition is", again.Status, "after", waited)
		}
	}
}

// A match of ordinary length has to take as long as the public is told. A new
// game needs a line here.
func TestStageUsual(t *testing.T) {
	// The start and a move on each of the 60 free squares, three of them key moments.
	board := &Match{Events: make([]Event, 61)}
	for at := range board.Events {
		board.Events[at].Opening = at > 0 && at <= 6
		board.Events[at].Position.Scores = [2]int{at, 4}
	}
	for _, at := range []int{20, 35, 55} {
		board.Events[at].Moment = newMoment(cornerTaken, 1, 1).approach()
	}
	ordinary := map[string]contested{
		"reversi":    board,
		"hearts":     ordinaryHearts(),
		"ninetynine": ordinaryNinetynine(),
		"armies":     ordinaryArmies(),
		// 360 turns with four goals.
		"football": ordinaryFootball(),
	}
	for _, place := range islands {
		table, ok := ordinary[place.game]
		if !ok {
			t.Errorf("how long is a usual match of %s?", place.game)
			continue
		}
		offsets := place.offsets(table.pauses(place))
		if length := offsets[len(offsets)-1]; (length - place.usual).Abs() > time.Second {
			t.Errorf("%s: a usual match takes %v, not %v", place.game, length, place.usual)
		}
	}
}

func ordinaryFootball() *footballTable {
	t := &footballTable{}
	t.record.Events = make([]FootballEvent, 361)
	for i := range 4 {
		t.record.Events[60+70*i].Incidents = []football.Incident{{Type: football.Goal}}
	}
	t.record.Events[180].Incidents = []football.Incident{{Type: football.HalfTime}}
	return t
}

// ordinaryNinetynine has the median of 192 matches: 69
// plays, about half of them at a high count, and three players out.
func ordinaryNinetynine() *ninetynineTable {
	t := &ninetynineTable{}
	for n := range 73 {
		event := NinetynineEvent{Action: "play"}
		switch {
		case n == 0:
			event.Action = "deal"
		case n == 45 || n == 62 || n == 72:
			event.Action = "out"
		case n%2 == 0 || n < 6:
			event.Position.Total = tense
		}
		t.record.Events = append(t.record.Events, event)
	}
	return t
}

// ordinaryHearts is the deal, four passes and thirteen tricks. The queen of spades
// falls in one of them.
func ordinaryHearts() *heartsTable {
	t := &heartsTable{}
	for n := range 57 {
		event := HeartsEvent{Action: "pass"}
		event.Position.Phase = "passing"
		if n >= 4 {
			event.Position.Phase = "playing"
		}
		if n > 4 {
			event.Action = "play"
			event.Position.Broken = n >= 20
			event.Position.Trick = &hearts.Trick{}
			if n%4 == 0 {
				event.Position.Trick.Winner = 1
			}
		}
		t.record.Events = append(t.record.Events, event)
	}
	t.record.Events[31].Moment = &Moment{Kind: queenOut, Hold: queenHold.Milliseconds()}
	t.record.Events[32].Moment = newMoment(queenTaken, 1, 13).approach()
	return t
}

// ordinaryArmies is the start, twenty picks and thirty rounds, two of them crowded.
func ordinaryArmies() *armiesTable {
	t := &armiesTable{}
	for n := range 1 + len(armies.Turns) + armies.Rounds {
		event := ArmiesEvent{Action: "pick"}
		if n > len(armies.Turns) {
			event = ArmiesEvent{Action: "round", Round: &armies.Round{}}
		}
		if n == 30 || n == 40 {
			event.Round.Popped = make([]int, crowdedRound)
		}
		t.record.Events = append(t.record.Events, event)
	}
	return t
}

func TestStageExhibitionsOnAir(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	for _, place := range islands {
		p.open(t, place.game)
	}
	p.pass(t, 10*time.Second)
	seen := map[string]map[string]bool{}
	for range 900 {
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
			t.Error("only", len(shows), "exhibitions of", game, "in fifteen minutes")
		}
	}
}

func TestShowOutcome(t *testing.T) {
	show := func(scores, winners []int, names ...string) *Show {
		s := &Show{Scores: scores, Winners: winners}
		for _, name := range names {
			s.Avatars = append(s.Avatars, AvatarRef{Name: name})
		}
		return s
	}
	board, draw := show([]int{11, 52}, []int{2}, "珊瑚", "推算派"), show([]int{32, 32}, nil, "珊瑚", "推算派")
	cards := show([]int{0, 3, 10, 13}, []int{1}, "甲", "乙", "丙", "丁")
	named := show([]int{40, 24}, []int{1}, "傷心章魚", "推算派")
	named.Avatars[0].Author = AuthorRef{"opus-1", "Opus 一號"}
	war := &Show{Game: Release{Kind: armiesKind}, Avatars: make([]AvatarRef, armies.Seats), Scores: []int{61, 61, 61, 61, 61, 70, 70, 70, 70, 70}, Winners: []int{6, 7, 8, 9, 10}}
	war.Avatars[1].Name, war.Avatars[8].Name = "甲", "乙"
	for want, got := range map[string]string{
		"「甲」的珊瑚隊以 61 比 70 落敗，對手是海浪隊。":      war.outcome(1),
		"「乙」的海浪隊以 70 比 61 獲勝，對手是珊瑚隊。":      war.outcome(8),
		"「Opus 一號」以 40 比 24 贏了「推算派」。":      named.outcome(0),
		"「推算派」以 24 比 40 輸給「Opus 一號」。":      named.outcome(1),
		"「珊瑚」以 11 比 52 輸給「推算派」。":           board.outcome(0),
		"「推算派」以 52 比 11 贏了「珊瑚」。":           board.outcome(1),
		"「珊瑚」以 32 比 32 和「推算派」打成平手。":        draw.outcome(0),
		"「甲」獲勝，得分 0。其他人：「乙」3、「丙」10、「丁」13。": cards.outcome(0),
		"「丙」落敗，得分 10。其他人：「甲」0、「乙」3、「丁」13。": cards.outcome(2),
	} {
		if got != want {
			t.Errorf("%s, not %s", got, want)
		}
	}
}

// An exhibition may start while somebody waits, but not if it would hold up the match.
func TestStageExhibitionKeepsNobodyWaiting(t *testing.T) {
	place := islands[0]
	now := time.Now()
	const fill = 5 * time.Minute
	// The match is announced longer than the exhibition.
	latest := fill + shortWait - place.usual - resultHold + callBefore - usualNotice*time.Second
	for waited, want := range map[time.Duration]bool{0: true, latest: true, latest + time.Second: false, fill: false} {
		p := openPark(t, t.TempDir())
		s := p.arena.stage
		s.state.Fill = int(fill.Seconds())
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
func TestStageExhibitionResumeOnAir(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.pass(t, (usualNotice+20)*time.Second)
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
	p.pass(t, again.end().Sub(p.clock)+resultHold+(usualNotice+20)*time.Second)
	if next := p.arena.stage.on[1]; next.ID == show.ID || next.Status != playing {
		t.Error("nothing follows the exhibition after a restart")
	}
}

// The final position stays for resultHold, also when the next match is ready. The
// result itself comes out as soon as viewers have seen the last move, never before.
func TestStageResultHold(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	p.pass(t, (usualNotice+20)*time.Second)
	show := s.on[1]
	if show == nil || show.Status != playing {
		t.Fatal("no exhibition is on")
	}
	game := show.Game.ID
	for range 20 {
		if next := s.next[game]; next != nil && next.ready {
			break
		}
		p.pass(t, time.Second)
	}
	next := s.next[game]
	if next == nil || !next.ready || !p.clock.Add(usualNotice*time.Second).Before(show.end()) {
		t.Fatal("the next match is not ready in time")
	}
	s.mu.Lock()
	s.announce(next, p.clock)
	s.mu.Unlock()
	nth := s.state.Tables[slices.IndexFunc(s.state.Tables, func(x Table) bool { return x.Number == 1 })].Nth
	looks := 0
	for s.on[1] == show {
		if p.clock.After(show.end().Add(time.Minute)) {
			t.Fatal("the next match does not start")
		}
		seen := !p.clock.Before(show.end().Add(liveDelay))
		if (show.Status == over) != seen {
			t.Fatal("the result is settled at another time:", p.clock.Sub(show.end()), "after the last move")
		}
		var live LiveReport
		p.fetch("/api/live", &live)
		if live.Hold != resultHold.Milliseconds() {
			t.Fatal("viewers keep the result for", live.Hold)
		}
		at := slices.IndexFunc(live.Recent, func(r LiveResult) bool { return r.Match == show.ID })
		if (at >= 0) != seen {
			t.Fatal("the result is public", p.clock.Sub(show.end()), "after the last move:", at >= 0)
		}
		if seen {
			// The introduction of the next match tells the result from here.
			for seat, player := range live.Recent[at].Players {
				if live.Recent[at].Table != 1 || player.Score == nil || *player.Score != show.Scores[seat] || player.Winner == nil || *player.Winner != slices.Contains(show.Winners, seat+1) {
					t.Fatal("the last result is not complete", text(live.Recent[at]))
				}
			}
			table := live.Tables[slices.IndexFunc(live.Tables, func(x LiveTable) bool { return x.Table == 1 })]
			free := show.end().Add(resultHold)
			if table.Next == nil || !table.Next.Equal(free) || len(live.Schedule) == 0 || !slices.ContainsFunc(live.Schedule, func(x LiveNext) bool { return x.Show == next.ID && x.Starts.Equal(free) }) {
				t.Fatal("the next start is not foretold", text(table.Next), text(live.Schedule))
			}
		}
		s.mu.Lock()
		sight := s.sightOf(game, nth)
		s.mu.Unlock()
		if last := sight.Steps == len(show.offsets); last != seen {
			t.Fatal("a look shows the final position", p.clock.Sub(show.end()), "after the last move:", last)
		} else if last {
			looks++
		}
		p.pass(t, time.Second)
	}
	if s.on[1] != next || next.Start.Before(show.end().Add(resultHold)) || next.Start.After(show.end().Add(resultHold+time.Second)) {
		t.Error("the next match started", next.Start.Sub(show.end()), "after the last move")
	}
	if looks < 12 {
		t.Error("the final position was to be seen for", looks, "seconds")
	}
}
