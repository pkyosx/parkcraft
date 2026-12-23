package main

import (
	"slices"
	"testing"
	"time"
)

func TestMatchPlay(t *testing.T) {
	now := time.Unix(1000, 0)
	match := newMatch("m", "game", 1, starter())
	match.start(now)
	if err := match.play(1, 1, "A1", Cell{5, 5}, now); err == nil {
		t.Fatal("an unreachable cell should reject the move")
	}
	if err := match.play(1, 1, "A1", Cell{2, 2}, now.Add(30*time.Second)); err != nil {
		t.Fatal(err)
	}
	if got := match.Position; got.Scores != [2]int{1, 0} || got.Clocks != [2]int64{270000, 300000} || got.Seat != 2 {
		t.Fatalf("unexpected position after score: %+v", got)
	}
	if err := match.play(2, 1, "B1", Cell{4, 4}, now.Add(31*time.Second)); err == nil {
		t.Fatal("a stale turn should reject the move")
	}
	if err := match.play(2, 2, "B1", Cell{4, 4}, now.Add(330*time.Second)); err == nil {
		t.Fatal("deadline boundary should reject the move")
	}
	if got := match.Position; got.Reason != "" || got.Seat != 1 || got.Turn != 3 || got.Clocks != [2]int64{270000, 0} || !slices.Equal(got.Timeouts, []Timeout{{2, 2}}) {
		t.Fatalf("unexpected position after timeout: %+v", got)
	}
	if len(match.Events) != 3 || match.Events[1].Auto || !match.Events[2].Auto || match.Events[0].Position.Pieces[0].Cell != (Cell{1, 2}) {
		t.Fatalf("replay did not preserve the initial position and the automatic move: %+v", match.Events)
	}
	for at := now.Add(330 * time.Second); match.Position.Reason == ""; {
		at = at.Add(time.Second)
		if match.Position.Seat != 1 {
			t.Fatalf("the seat without time should be played for at once: %+v", match.Position)
		}
		move := match.legal()[0]
		if err := match.play(1, match.Position.Turn, move.Piece, move.To, at); err != nil {
			t.Fatal(err)
		}
	}
	if got := match.Position; got.Reason != "score" || !slices.Equal(got.Timeouts, []Timeout{{2, 2}}) {
		t.Fatalf("the board should decide the result: %+v", got)
	}
	for _, event := range match.Events[1:] {
		if event.Auto != (event.Seat == 2) {
			t.Fatalf("only the moves of seat 2 should be automatic: %+v", event)
		}
	}
}

func TestMatchExpire(t *testing.T) {
	for _, rules := range []Rules{starter(), reversiRules()} {
		t.Run(rules.Title, func(t *testing.T) {
			now := time.Unix(1000, 0)
			match := newMatch("m", "game", 1, rules)
			match.start(now)
			match.expire(now.Add(300*time.Second - time.Millisecond))
			if len(match.Events) != 1 {
				t.Fatal("the clock should still be running")
			}
			match.expire(now.Add(time.Hour))
			p := match.Position
			last := match.Events[len(match.Events)-1]
			if p.Reason != "score" || p.Clocks != [2]int64{} || !slices.Equal(p.Timeouts, []Timeout{{1, 1}, {2, 2}}) || last.At.Sub(now) != 600*time.Second {
				t.Fatalf("an abandoned match should finish in ten minutes: %+v at %v", p, last.At.Sub(now))
			}
			winner := 0
			if p.Scores[0] > p.Scores[1] {
				winner = 1
			} else if p.Scores[1] > p.Scores[0] {
				winner = 2
			}
			if p.Winner != winner {
				t.Fatalf("winner = %d with scores %v", p.Winner, p.Scores)
			}
			for _, event := range match.Events[1:] {
				if !event.Auto || event.Move == nil {
					t.Fatalf("event should be automatic: %+v", event)
				}
			}
		})
	}
}

func TestResortPublish(t *testing.T) {
	r := newResort()
	rules := starter()
	rules.Title = "First"
	if _, err := r.publish("one", "trial", rules, renamed(t, "trial")); err != nil {
		t.Fatal(err)
	}
	opened, err := r.open("one", "trial")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.publish("two", "trial", rules, renamed(t, "trial")); err == nil {
		t.Fatal("another author should not get to publish on this ID")
	}
	rules.Title = "Second"
	if _, err := r.publish("one", "trial", rules, renamed(t, "trial")); err != nil {
		t.Fatal(err)
	}
	reopened, err := r.open("two", "trial")
	if err != nil {
		t.Fatal(err)
	}
	seen, err := r.view("one", opened.(View).Match.ID)
	if err != nil {
		t.Fatal(err)
	}
	checked, fresh := seen.(View), reopened.(View)
	if checked.Match.Version != 1 || checked.Match.Rules.Title != "First" || fresh.Match.Version != 2 || fresh.Match.Rules.Title != "Second" {
		t.Fatalf("matches did not pin their rule versions: %+v %+v", checked.Match, fresh.Match)
	}
}

func TestResortSimulate(t *testing.T) {
	r := newResort()
	r.now = func() time.Time { return time.Unix(1000, 0) }
	a := Strategy{"Points", []string{"score", "nearest_point"}}
	b := Strategy{"Edge", []string{"edge", "score"}}
	first, err := r.simulate("lighthouse", a, b)
	if err != nil {
		t.Fatal(err)
	}
	second, err := r.simulate("lighthouse", a, b)
	if err != nil {
		t.Fatal(err)
	}
	if first.Match.Position.Reason != "score" || len(first.Match.Events) < 2 {
		t.Fatalf("simulation did not finish: %+v", first.Match.Position)
	}
	equalMoves := slices.EqualFunc(first.Match.Events, second.Match.Events, func(a, b Event) bool {
		if a.Move == nil || b.Move == nil {
			return a.Move == nil && b.Move == nil
		}
		return *a.Move == *b.Move
	})
	if !equalMoves || first.Match.Position.Scores != second.Match.Position.Scores {
		t.Fatal("identical scripts did not produce the same replay and scores")
	}
	if _, err := r.simulate("lighthouse", Strategy{"Bad", []string{"unknown"}}, b); err == nil {
		t.Fatal("unsupported strategy priority should be rejected")
	}
}
