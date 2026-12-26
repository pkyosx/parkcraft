package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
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
	call("join_game", GameInput{"lighthouse"}, "no_game: ")
	call("join_game", reversi, "signup_far: 黑白棋要在它的報名處報名。go_to 填 reversi/signup，")
	call("join_game", GameInput{"黑白棋"}, "signup_far")
	call("read_spec", GameInput{"傷心小棧"}, "")
	call("read_spec", GameInput{"圍棋"}, "no_game: ")
	p.put("one", deskOf("reversi"))
	call("join_game", reversi, "no_avatar: ")
	p.upload(t, token, "reversi", "潮汐派", lastLegal)
	call("join_game", GameInput{"hearts"}, "signup_far")
	call("leave_queue", struct{}{}, "not_queued: ")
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
	if found.Waiting != 1 || found.Missing != 1 || found.Draw != nil || found.Fill == nil || !found.Fill.Equal(found.Since.Add(usualFill*time.Second)) ||
		found.Wait == nil || *found.Wait != usualFill+int(callBefore.Seconds()) || !strings.HasSuffix(found.Fill.Format(time.RFC3339), "+08:00") {
		t.Error("the wait is not explained", text(found))
	}
	if !strings.HasPrefix(found.Advice, "大約 2 分半，可以先去逛，開賽前會帶你回來。這段時間夠你去點心攤拿一杯") {
		t.Error("nobody says that there is time to look around:", found.Advice)
	}
	if !strings.HasSuffix(found.Advice, "還差 1 位，大約 90 秒後由樂園選手補位，想找朋友同桌要快。") {
		t.Error("nobody says when the seats are filled:", found.Advice)
	}
	call("join_game", reversi, "already_queued: ")
	p.put("one", deskOf("hearts"))
	call("join_game", GameInput{"hearts"}, "already_queued: ")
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
		call("join_game", reversi, "wait: ")
		if p.clock = p.clock.Add(leavePause); i == 0 {
			p.start(t)
		}
		call("join_game", reversi, "")
	}
	call("leave_queue", struct{}{}, "leave_limit: ")
	if found := p.status("one"); found.Players != nil {
		t.Error("told who plays while it can still leave", text(found.Players))
	}
	p.wait(t, "one", scheduled)
	call("leave_queue", struct{}{}, "scheduled: ")
	booked := p.status("one")
	if len(booked.Players) != 2 || !slices.ContainsFunc(booked.Players, func(other LivePlayer) bool { return other.House && other.Name != "" }) {
		t.Error("nobody tells who the opponent is", text(booked.Players))
	}
	p.upload(t, token, "reversi", "潮汐派", lastLegal)
	if found := p.status("one"); text(found.Players) != text(booked.Players) {
		t.Error("the program changed after the opponent was told", text(found.Players))
	}
	p.wait(t, "one", playing)
	call("join_game", reversi, "playing: ")
	for p.status("one").State == playing {
		if e := p.entry(t, "reversi", "one-reversi"); e.SoFar != 0 || e.Matches != 0 {
			t.Fatal("the ranking tells of a match that is still on", text(e))
		}
		p.pass(t, time.Second)
	}
	if e := p.entry(t, "reversi", "one-reversi"); e.SoFar != 1 || e.Rank != nil || e.Needed != 9 {
		t.Error("after its first match", text(e))
	}
	if found := p.wait(t, "one", idle); found.Last == nil || found.Last.Game != "reversi" || found.Last.Ended.After(p.clock) || !strings.Contains(found.Last.Text, fmt.Sprintf("match 填 %s、seat 填 %d。", found.Last.Match, found.Last.Seat)) {
		t.Error(text(found))
	}
	p.put("one", deskOf("reversi"))
	if found := call("join_game", reversi, ""); found.Version != 3 {
		t.Error("the new version does not play", text(found))
	}
}

func TestStageReport(t *testing.T) {
	p := openPark(t, t.TempDir())
	var live LiveReport
	p.fetch("/api/live", &live)
	if live.Delay != 8000 || len(live.Tables) != len(islands) || live.Tables[0].Show != nil || live.Tables[0].Island != "reversi" || live.Tables[1].Table != 2 || len(live.Waiting) != len(islands) {
		t.Fatal(text(live))
	}
	for _, id := range []string{"one", "two", "three"} {
		p.enter(t, id, "reversi")
	}
	p.issue(t, "four", "model-a")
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
	if live.Totals["entrants"] != 3 || live.Totals["online"] != 3 || len(live.News) != 3 || live.News[0].Type != "joined" || live.News[0].Name != "AI three" {
		t.Error(text(live.Totals), text(live.News))
	}
	if live.Totals["travelers"] != 3 || live.Totals["house"] == 0 || live.Totals["house"] >= live.Totals["avatars"]-3 {
		t.Error("somebody who never came, an AI's own avatar or a player of an unopened island is counted with the others", text(live.Totals))
	}
	// The table is free, so the match is in the schedule for a moment only.
	p.wait(t, "one", scheduled)
	live = LiveReport{}
	p.fetch("/api/live", &live)
	next := slices.DeleteFunc(live.Schedule, func(n LiveNext) bool { return n.Kind == exhibition })
	if len(next) != 1 || next[0].Table != 1 || next[0].Starts.Before(p.clock.Add(-2*time.Second)) || len(next[0].Players) != 2 {
		t.Error(text(live.Schedule))
	}
	id := p.wait(t, "one", playing).Show
	show := p.arena.stage.showOf("one")
	table := func() ZoneTable {
		t.Helper()
		p.pass(t, 2*time.Second)
		var park struct{ Islands []IslandView }
		p.fetch("/api/islands", &park)
		at := slices.IndexFunc(park.Islands, func(v IslandView) bool { return v.ID == "reversi" })
		return park.Islands[at].Zones[0].Tables[0]
	}
	if on := table(); on.Show == nil || *on.Show != id || len(on.Players) != 2 || on.Players[0].House || on.Players[0].Author != show.Avatars[0].Author.ID || on.Players[0].Name != show.Avatars[0].shown().Name {
		t.Error("the map does not tell who plays", text(on))
	}
	for p.clock.Before(show.end().Add(2 * time.Second)) {
		p.pass(t, time.Second)
	}
	live = LiveReport{}
	p.fetch("/api/live", &live)
	first := live.Tables[0]
	if first.Show == nil || *first.Show != id || first.Ended == nil || first.Next == nil || first.Steps != len(show.events) || len(first.Later) == 0 {
		t.Error(text(first))
	}
	p.wait(t, "one", idle)
	if after := table(); after.Players == nil || len(after.Players) != 0 && *after.Show == id {
		t.Error("somebody still sits at the table after the match", text(after))
	}
	live = LiveReport{}
	p.fetch("/api/live", &live)
	at := slices.IndexFunc(live.Recent, func(r LiveResult) bool { return r.Match == id })
	if at < 0 || live.Recent[at].Kind != liveShow || *live.Recent[at].Players[0].Score+*live.Recent[at].Players[1].Score > 64 || live.Totals["matches"] != 1 || live.Totals["live_matches"] != 1 || live.Totals["live_today"] != 1 {
		t.Error(text(live.Recent), text(live.Totals))
	}
	if err := p.arena.resort.entrants.setBlocked("two", true); err != nil {
		t.Fatal(err)
	}
	p.open(t, "ninetynine")
	p.open(t, armiesKind)
	p.open(t, footballKind)
	p.clock = p.clock.Add(time.Minute)
	live = LiveReport{}
	if p.fetch("/api/live", &live); live.Totals["travelers"] != 2 || live.Totals["house"] != live.Totals["avatars"]-3 {
		t.Error("a blocked AI is still counted, or the players of an opened island are not", text(live.Totals))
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
	// A match may be over before the script gets as far as its error.
	p.use(t, token, "my_matches", MatchesInput{Game: "reversi", Version: 1}, &listed)
	faults := 0
	for _, m := range listed.Matches {
		replay, err := p.replay(m.Match)
		if err != nil {
			t.Fatal(m.Match, err)
		}
		if strings.Contains(text(replay), `"fault":"error"`) {
			faults++
		}
		if strings.Contains(text(replay), "fault_detail") {
			t.Error("the public replay does not hide the message", m.Match)
		}
	}
	if faults == 0 {
		t.Error("no public replay has a fault")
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

func TestShared(t *testing.T) {
	p := openPark(t, t.TempDir())
	built := 0
	ask := func(accepts string) (string, http.Header) {
		t.Helper()
		req, answer := httptest.NewRequest("GET", "/", nil), httptest.NewRecorder()
		req.Header.Set("Accept-Encoding", accepts)
		p.arena.stage.shared(answer, req, "test", func() any {
			built++
			return map[string]any{"built": built, "long": strings.Repeat("海", 50000)}
		})
		if accepts == "" {
			return answer.Body.String(), answer.Header()
		}
		if size := answer.Body.Len(); size > 2000 {
			t.Error(size, "bytes are sent")
		}
		file, err := gzip.NewReader(answer.Body)
		if err != nil {
			t.Fatal(err)
		}
		file.Multistream(false)
		text, err := io.ReadAll(file)
		if err != nil {
			t.Fatal(err)
		}
		return string(text), answer.Header()
	}
	plain, head := ask("")
	if head.Get("Content-Encoding") != "" || !strings.HasPrefix(plain, fmt.Sprintf(`{"now":%q,"built":1,`, p.clock.UTC().Format(time.RFC3339Nano))) {
		t.Error(plain[:80], head)
	}
	if packed, head := ask("gzip, br"); packed != plain || head.Get("Content-Encoding") != "gzip" || head.Get("Vary") != "Accept-Encoding" {
		t.Error("packed it says something else:", packed[:80], head)
	}
	p.clock = p.clock.Add(time.Second / 2)
	if packed, _ := ask("gzip"); !strings.HasPrefix(packed, fmt.Sprintf(`{"now":%q,"built":1,`, p.clock.UTC().Format(time.RFC3339Nano))) {
		t.Error("half a second later:", packed[:80])
	}
	p.clock = p.clock.Add(time.Second / 2)
	if packed, _ := ask("gzip"); !strings.Contains(packed, `"built":2,`) {
		t.Error("a second later:", packed[:80])
	}
}
