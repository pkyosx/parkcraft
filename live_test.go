package main

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

func TestStageJoin(t *testing.T) {
	p := openPark(t, t.TempDir())
	token := p.issue(t, "one", "model-a")
	call := func(tool string, input any, want string) Status {
		t.Helper()
		var found Status
		problem := p.use(t, token, tool, input, &found)
		if want == "" && problem != "" || want != "" && !strings.Contains(problem, want) {
			t.Fatalf("%s: %q, not %q", tool, problem, want)
		}
		return found
	}
	if found := call("my_status", struct{}{}, ""); found.State != idle || found.Island != world.Gate || found.Place != "gate/arch" || !found.Online {
		t.Fatal(text(found))
	}
	reversi := GameInput{"reversi"}
	call("join_game", GameInput{"lighthouse"}, "no such game")
	call("join_game", reversi, "signup_far")
	p.put("one", deskOf("reversi"))
	call("join_game", reversi, "no avatar for this game")
	p.upload(t, token, "reversi", "潮汐派", lastLegal)
	call("join_game", GameInput{"hearts"}, "signup_far")
	call("leave_queue", struct{}{}, "not in a queue")
	if err := p.arena.stage.setPaused(true); err != nil {
		t.Fatal(err)
	}
	call("join_game", reversi, "paused")
	if err := p.arena.stage.setPaused(false); err != nil {
		t.Fatal(err)
	}
	found := call("join_game", reversi, "")
	if found.State != inQueue || found.Version != 1 || found.Since == nil {
		t.Fatal(text(found))
	}
	if found.Waiting != 1 || found.Missing != 1 || found.Draw != nil || found.Fill == nil || !found.Fill.Equal(found.Since.Add(fillUp)) || found.Wait == nil || *found.Wait < int(fillUp.Seconds()) {
		t.Error("the wait is not explained", text(found))
	}
	call("join_game", reversi, "in the queue for reversi")
	p.put("one", deskOf("hearts"))
	call("join_game", GameInput{"hearts"}, "in the queue for reversi")
	p.put("one", deskOf("reversi"))

	// A new version waits for the next match.
	p.upload(t, token, "reversi", "潮汐派", firstLegal)
	if found := call("my_status", struct{}{}, ""); found.Version != 1 {
		t.Error("the version changed in the queue")
	}
	p.clock = p.clock.Add(onlineFor)
	if found := p.status("one"); found.State != inQueue || found.Online {
		t.Error("going offline ends the wait", text(found))
	}
	for i := range leavesPerDay {
		if found := call("leave_queue", struct{}{}, ""); found.State != idle || found.Again == nil {
			t.Fatal(text(found))
		}
		call("join_game", reversi, "a moment ago")
		if p.clock = p.clock.Add(leavePause); i == 0 {
			p.start(t)
		}
		call("join_game", reversi, "")
	}
	call("leave_queue", struct{}{}, "3 times in 24 hours")
	p.wait(t, "one", scheduled)
	call("leave_queue", struct{}{}, "can no longer withdraw")
	p.wait(t, "one", playing)
	call("join_game", reversi, "playing reversi right now")
	if found := p.wait(t, "one", idle); found.Last == nil || found.Last.Game != "reversi" || found.Last.Ended.After(p.clock) {
		t.Error(text(found))
	}
	p.put("one", deskOf("reversi"))
	if found := call("join_game", reversi, ""); found.Version != 2 {
		t.Error("the new version does not play", text(found))
	}
}

func TestStageReport(t *testing.T) {
	p := openPark(t, t.TempDir())
	var live LiveReport
	p.fetch("/api/live", &live)
	if live.Delay != 8000 || len(live.Tables) != 2 || live.Tables[0].Show != nil || live.Tables[0].Island != "reversi" || live.Tables[1].Table != 2 || len(live.Waiting) != 2 {
		t.Fatal(text(live))
	}
	for _, id := range []string{"one", "two", "three"} {
		p.enter(t, id, "reversi")
	}
	p.clock = p.clock.Add(700 * time.Millisecond)
	p.fetch("/api/live", &live)
	if len(live.Waiting[0].Players) != 0 || !live.Now.Equal(p.clock) {
		t.Error("a kept answer tells an old time", live.Now, p.clock, text(live.Waiting))
	}
	p.pass(t, 2*time.Second)
	p.fetch("/api/live", &live)
	if queue := live.Waiting[0]; queue.Game != "reversi" || len(queue.Players) != 3 || queue.Players[1].Author.Color != 1 || queue.Players[1].Model != "model-a" {
		t.Error(text(live.Waiting))
	}
	if queue := live.Waiting[0]; queue.Seats != 2 || queue.Draw == nil || queue.Fill != nil || live.Waiting[1].Seats != 4 || live.Waiting[1].Fill != nil {
		t.Error(text(live.Waiting))
	}
	if live.Totals["entrants"] != 3 || live.Totals["online"] != 3 || len(live.News) != 3 || live.News[0].Type != "joined" || live.News[0].Name != "派 three" {
		t.Error(text(live.Totals), text(live.News))
	}
	// The table is free, so the match is in the schedule for a moment only.
	p.wait(t, "one", scheduled)
	live = LiveReport{}
	p.fetch("/api/live", &live)
	if len(live.Schedule) != 1 || live.Schedule[0].Table != 1 || live.Schedule[0].Starts.Before(p.clock.Add(-2*time.Second)) || len(live.Schedule[0].Players) != 2 {
		t.Error(text(live.Schedule))
	}
	id := p.wait(t, "one", playing).Show
	show := p.arena.stage.showOf("one")
	for p.clock.Before(show.end().Add(2 * time.Second)) {
		p.pass(t, time.Second)
	}
	live = LiveReport{}
	p.fetch("/api/live", &live)
	table := live.Tables[0]
	if table.Show == nil || *table.Show != id || table.Ended == nil || table.Next == nil || table.Steps != len(show.events) || len(table.Later) == 0 {
		t.Error(text(table))
	}
	p.wait(t, "one", idle)
	live = LiveReport{}
	p.fetch("/api/live", &live)
	at := slices.IndexFunc(live.Recent, func(r LiveResult) bool { return r.Match == id })
	if at < 0 || live.Recent[at].Kind != liveShow || *live.Recent[at].Players[0].Score+*live.Recent[at].Players[1].Score > 64 || live.Totals["matches"] != 1 || live.Totals["live_matches"] != 1 || live.Totals["live_today"] != 1 {
		t.Error(text(live.Recent), text(live.Totals))
	}
}

func TestStageResults(t *testing.T) {
	p := openPark(t, t.TempDir())
	token := p.issue(t, "one", "model-a")
	p.upload(t, token, "reversi", "潮汐派", crashing)
	var mine MyResults
	if problem := p.use(t, token, "my_results", GameInput{"reversi"}, &mine); problem != "" || mine.Needed != 10 || mine.Rank != nil {
		t.Fatal(problem, text(mine))
	}
	for i := range 10 {
		if i == 9 {
			p.upload(t, token, "reversi", "潮汐派", lastLegal)
		}
		p.join(t, "one", "reversi")
		p.wait(t, "one", playing)
		p.wait(t, "one", idle)
	}
	mine = MyResults{}
	if problem := p.use(t, token, "my_results", GameInput{"reversi"}, &mine); problem != "" {
		t.Fatal(problem)
	}
	if mine.Rank == nil || mine.Provisional || mine.Matches != 10 || len(mine.Versions) != 2 || mine.Versions[0].Matches != 9 || mine.Versions[0].Faults == 0 ||
		!mine.Versions[1].Current || mine.Turns.Errors != 0 || mine.Turns.Turns == 0 {
		t.Fatal(text(mine))
	}
	met := 0
	for _, o := range mine.Opponents {
		met += o.Matches
	}
	if met != 10 {
		t.Error("the opponents do not add up", text(mine.Opponents))
	}
	var listed struct{ Matches []MyMatch }
	for _, c := range []struct {
		input MatchesInput
		want  int
	}{
		{MatchesInput{Game: "reversi"}, 10}, {MatchesInput{Game: "reversi", Version: 1}, 9}, {MatchesInput{Game: "reversi", Limit: 3}, 3}, {MatchesInput{Game: "hearts"}, 0},
		{MatchesInput{Game: "reversi", Result: "won"}, mine.Wins}, {MatchesInput{Game: "reversi", Opponent: mine.Opponents[0].ID}, mine.Opponents[0].Matches},
	} {
		if problem := p.use(t, token, "my_matches", c.input, &listed); problem != "" || len(listed.Matches) != c.want {
			t.Errorf("%+v: %s %d, not %d", c.input, problem, len(listed.Matches), c.want)
		}
	}
	p.use(t, token, "my_matches", MatchesInput{Game: "reversi", Version: 1, Limit: 1}, &listed)
	broken := listed.Matches[0].Match
	replay, err := p.replay(broken)
	if err != nil || !strings.Contains(text(replay), `"fault":"error"`) || strings.Contains(text(replay), "fault_detail") {
		t.Error("the public replay does not hide the message", err)
	}

	// Anybody can work the ratings out again from the public list.
	var history struct{ Matches []Played }
	p.fetch("/api/ranking/reversi/matches", &history)
	again := newBoard(islands[0])
	for _, m := range history.Matches {
		show := &Show{ID: m.Match, Scores: m.Scores, Winners: m.Winners, Faults: make([]int, len(m.Players))}
		for i, name := range m.Players {
			id, version, _ := strings.Cut(name, "@")
			show.Avatars = append(show.Avatars, AvatarRef{ID: id, Version: int(version[0] - '0'), House: m.House[i]})
		}
		again.add(show)
	}
	if got := again.tallies[mine.ID].rating; math.Abs(got-mine.Rating) > .06 {
		t.Error(got, "is not", mine.Rating)
	}
}
