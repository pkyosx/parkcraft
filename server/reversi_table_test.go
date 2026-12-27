package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/reversi"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func reversiMatch(t *testing.T, now time.Time, seat int, rows ...string) *Match {
	t.Helper()
	match := newMatch("m", "reversi", 1, reversiRules())
	if len(rows) > 0 {
		game, err := reversi.Parse(rows, reversi.Side(seat))
		if err != nil {
			t.Fatal(err)
		}
		*match.reversi = game
		match.projectReversi()
	}
	match.start(now)
	return match
}

func TestMatchPlayReversi(t *testing.T) {
	now := time.Unix(1000, 0)

	t.Run("a placement flips discs, updates the count and charges the mover's clock", func(t *testing.T) {
		match := reversiMatch(t, now, 1)
		if err := match.play(1, 1, "black", Cell{1, 1}, now); err == nil {
			t.Fatal("a placement that flips nothing should be rejected")
		}
		if err := match.play(1, 1, "", Cell{}, now); err == nil {
			t.Fatal("passing with legal placements should be rejected")
		}
		if err := match.play(1, 1, "B", Cell{4, 3}, now); err == nil {
			t.Fatal("a legal cell with the wrong piece should be rejected")
		}
		if err := match.play(1, 1, "black", Cell{4, 3}, now.Add(30*time.Second)); err != nil {
			t.Fatal(err)
		}
		p := match.Position
		if p.Scores != [2]int{4, 1} || p.Seat != 2 || p.Turn != 2 || p.Clocks != [2]int64{270000, 300000} {
			t.Fatalf("unexpected position: %+v", p)
		}
		if p.Board[2] != "...B...." || p.Board[3] != "...BB..." {
			t.Fatalf("board = %v", p.Board)
		}
		if match.Events[1].Refusals != 3 {
			t.Fatalf("refusals = %+v", match.Events[1].Turn)
		}
		if !slices.Equal(match.Events[1].Flipped, []Cell{{4, 4}}) || match.Events[0].Position.Board[3] != "...WB..." {
			t.Fatalf("replay = %+v", match.Events)
		}
	})

	t.Run("a blocked player can only pass and the game ends by disc count", func(t *testing.T) {
		match := reversiMatch(t, now, 1,
			"BW......", "........", "........", "........", "........", "........", "........", "......WB")
		if err := match.play(1, 1, "black", Cell{3, 1}, now); err != nil {
			t.Fatal(err)
		}
		if legal := match.legal(); !slices.Equal(legal, []Move{{}}) {
			t.Fatalf("legal = %+v, want only a pass", legal)
		}
		if err := match.play(2, 2, "white", Cell{4, 1}, now); err == nil {
			t.Fatal("a blocked player should not place a disc")
		}
		if err := match.play(2, 2, "", Cell{}, now.Add(5*time.Second)); err != nil {
			t.Fatal(err)
		}
		if match.Position.Seat != 1 || match.Position.Clocks[1] != 295000 {
			t.Fatalf("position after pass: %+v", match.Position)
		}
		if err := match.play(1, 3, "black", Cell{6, 8}, now.Add(6*time.Second)); err != nil {
			t.Fatal(err)
		}
		if p := match.Position; p.Reason != "score" || p.Winner != 1 || p.Scores != [2]int{6, 0} || match.legal() != nil {
			t.Fatalf("result = %+v", p)
		}
	})

	t.Run("a player whose clock reaches zero is played for until the board decides", func(t *testing.T) {
		match := reversiMatch(t, now, 1)
		if err := match.play(1, 1, "black", Cell{4, 3}, now); err != nil {
			t.Fatal(err)
		}
		if err := match.play(2, 2, "white", Cell{3, 3}, now); err != nil {
			t.Fatal(err)
		}
		if err := match.play(1, 3, "black", Cell{3, 4}, now.Add(299*time.Second)); err != nil {
			t.Fatal(err)
		}
		if err := match.play(2, 4, "white", match.legal()[0].To, now.Add(299*time.Second)); err != nil {
			t.Fatal(err)
		}
		match.expire(now.Add(300*time.Second - time.Millisecond))
		if match.Position.Reason != "" {
			t.Fatal("the clock should still be running")
		}
		if err := match.play(1, 5, "black", match.legal()[0].To, now.Add(300*time.Second)); err == nil {
			t.Fatal("a move at the deadline should be rejected")
		}
		p := match.Position
		if p.Reason != "" || p.Seat != 2 || p.Turn != 6 || p.Clocks != [2]int64{0, 300000} || !slices.Equal(p.Timeouts, []Timeout{{1, 5}}) {
			t.Fatalf("position = %+v", p)
		}
		if last := match.Events[len(match.Events)-1]; last.Seat != 1 || !last.Auto || len(last.Flipped) == 0 || !last.At.Equal(now.Add(300*time.Second)) {
			t.Fatalf("automatic move = %+v", last)
		}
		for match.Position.Reason == "" {
			move := match.legal()[0]
			if err := match.play(2, match.Position.Turn, move.Piece, move.To, now.Add(301*time.Second)); err != nil {
				t.Fatal(err)
			}
		}
		p = match.Position
		if p.Reason != "score" || p.Winner != int(match.reversi.Leader()) || !slices.Equal(p.Timeouts, []Timeout{{1, 5}}) {
			t.Fatalf("result = %+v", p)
		}
		for i, event := range match.Events[1:] {
			if event.Auto != (event.Seat == 1 && i+1 >= 5) {
				t.Fatalf("event %d: %+v", i+1, event)
			}
		}
	})
}

func TestResortRestoreReversi(t *testing.T) {
	write := func(value any) string {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "snapshot.json")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	r := newResort()
	if err := r.restore(write(Listing{Games: []Release{{ID: "lighthouse", Version: 1, Author: "platform", Rules: starter()}}})); err != nil {
		t.Fatal(err)
	}
	if _, err := r.open("one", "reversi"); err != nil {
		t.Fatalf("an older snapshot should still offer reversi: %v", err)
	}
	greedy := Strategy{"Greedy", []string{"score"}}
	played, err := r.simulate("reversi", greedy, greedy)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.restore(write(Listing{Games: r.listing().Games, Matches: []any{played.Match}})); err != nil {
		t.Fatal(err)
	}
	seen, err := r.view("", played.Match.ID)
	if err != nil {
		t.Fatal(err)
	}
	restored := seen.(View)
	if len(restored.Match.Events) != len(played.Match.Events) || restored.Match.Position.Scores != played.Match.Position.Scores {
		t.Fatalf("restored replay differs: %+v", restored.Match.Position)
	}
}

type bearer string

func (b bearer) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(req)
}

func TestReversiOverMCP(t *testing.T) {
	r := newResort()
	server := httptest.NewServer(r.router([]Identity{{"one", "player", "token-one"}, {"two", "player", "token-two"}}))
	defer server.Close()
	ctx := context.Background()
	connect := func(token string) *mcp.ClientSession {
		client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
		session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
			Endpoint: server.URL + "/mcp", HTTPClient: &http.Client{Transport: bearer(token)},
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { session.Close() })
		return session
	}
	call := func(session *mcp.ClientSession, tool string, input any) View {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: input})
		if err != nil || result.IsError {
			t.Fatalf("%s: %v %+v", tool, err, result)
		}
		data, err := json.Marshal(result.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		var view View
		if err := json.Unmarshal(data, &view); err != nil {
			t.Fatal(err)
		}
		return view
	}
	players := []*mcp.ClientSession{connect("token-one"), connect("token-two")}
	id := call(players[0], "open_match", GameInput{"reversi"}).Match.ID
	call(players[1], "join_match", MatchInput{id})
	view := call(players[0], "read_match", ReadInput{Match: id})
	turns := 0
	for ; view.Match.Position.Reason == ""; turns++ {
		player := players[view.Match.Position.Seat-1]
		view = call(player, "read_match", ReadInput{Match: id})
		if len(view.Match.Events) != 1 || len(view.Legal) == 0 {
			t.Fatalf("turn view has %d events and %d legal moves", len(view.Match.Events), len(view.Legal))
		}
		move := view.Legal[0]
		view = call(player, "play_move", MoveInput{id, view.Match.Position.Turn, move.Piece, move.To})
	}
	replay := call(players[0], "read_match", ReadInput{Match: id, Replay: true}).Match
	if len(replay.Events) != turns+1 {
		t.Fatalf("replay has %d events after %d turns", len(replay.Events), turns)
	}
	board := strings.Join(replay.Position.Board, "")
	black, white := strings.Count(board, "B"), strings.Count(board, "W")
	winner := 0
	if black > white {
		winner = 1
	} else if white > black {
		winner = 2
	}
	if replay.Position.Reason != "score" || replay.Position.Scores != [2]int{black, white} || replay.Position.Winner != winner {
		t.Fatalf("result = %+v", replay.Position)
	}
}
