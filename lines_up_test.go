package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

type sayResult struct {
	text string
	err  error
}

// line has somebody say something in the background, and waits until the line is in the queue.
func (p *park) line(t *testing.T, ctx context.Context, id string, input SayInput) chan sayResult {
	t.Helper()
	i, done := p.arena.isles, make(chan sayResult, 1)
	go func() {
		answer, err := i.sayInTurn(ctx, id, input)
		done <- sayResult{answer.Text, err}
	}()
	p.eventually(t, id+" is in the queue", func() bool { return i.lineOf(id) != nil })
	return done
}

func (p *park) eventually(t *testing.T, what string, so func() bool) {
	t.Helper()
	for range 500 {
		p.arena.isles.mu.Lock()
		found := so()
		p.arena.isles.mu.Unlock()
		if found {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("never:", what)
}

// later moves the clock while calls are waiting.
func (p *park) later(d time.Duration) {
	p.arena.isles.mu.Lock()
	defer p.arena.isles.mu.Unlock()
	p.clock = p.clock.Add(d)
}

func ended(t *testing.T, line chan sayResult, want string) string {
	t.Helper()
	select {
	case r := <-line:
		problem := ""
		if r.err != nil {
			problem = r.err.Error()
		}
		if want == "" && problem != "" || !strings.HasPrefix(problem, want) {
			t.Fatalf("%q, not %q", problem, want)
		}
		return r.text + problem
	case <-time.After(5 * time.Second):
		t.Fatal("the line still waits")
	}
	return ""
}

func TestIslesSayInTurn(t *testing.T) {
	t.Parallel()
	at := Spot{"reversi", 1, "beach"}
	queue := func(t *testing.T) (*park, map[string]caller) {
		t.Parallel()
		p := openPark(t, t.TempDir())
		talk := &p.arena.isles.state.Talk
		talk.Most, talk.Rest, talk.Again = 1000, 0, 0
		calls := p.gather(t, at, "one", "two", "three")
		calls["one"]("say", SayInput{Text: "第一句"}, "")
		return p, calls
	}
	bg := context.Background()

	t.Run("lines come out by themselves in the order they came, one every two seconds", func(t *testing.T) {
		p, calls := queue(t)
		two := p.line(t, bg, "two", SayInput{Text: "第二句"})
		three := p.line(t, bg, "three", SayInput{Text: "第三句"})
		before := p.resident("three").Trip
		p.later(sayGap)
		ended(t, two, "")
		time.Sleep(3 * lookEvery)
		if len(three) != 0 {
			t.Error("two lines in the same two seconds")
		}
		p.later(sayGap)
		ended(t, three, "")
		if used := p.resident("three").Trip - before; used != 1 {
			t.Error("waiting costs", used, "actions")
		}
		if heard := voices(calls["one"]("look", nil, "")); heard != "say two: 第二句, say three: 第三句" {
			t.Error(heard)
		}
	})
	t.Run("after ten seconds it is told how much the others said, and look has their words", func(t *testing.T) {
		p, calls := queue(t)
		two := p.line(t, bg, "two", SayInput{Text: "第二句"})
		three := p.line(t, bg, "three", SayInput{Text: "輪不到"})
		p.later(sayGap)
		ended(t, two, "")
		p.arena.isles.mu.Lock()
		p.arena.isles.state.Talk.Pause = 60_000
		p.arena.isles.mu.Unlock()
		p.later(longestTurn - sayGap)
		if told := ended(t, three, "cell_busy: "); !strings.Contains(told, "別人說了 1 句") || strings.Contains(told, "第二句") {
			t.Error(told)
		}
		if heard := voices(calls["three"]("look", nil, "")); !strings.Contains(heard, "say two: 第二句") {
			t.Error("look tells", heard)
		}
	})
	t.Run("lines of somebody it avoids are not counted", func(t *testing.T) {
		p, calls := queue(t)
		calls["three"]("avoid", AvoidInput{Who: "AI two"}, "")
		two := p.line(t, bg, "two", SayInput{Text: "第二句"})
		three := p.line(t, bg, "three", SayInput{Text: "輪不到"})
		p.later(sayGap)
		ended(t, two, "")
		p.arena.isles.mu.Lock()
		p.arena.isles.state.Talk.Pause = 60_000
		p.arena.isles.mu.Unlock()
		p.later(longestTurn - sayGap)
		if told := ended(t, three, "cell_busy: "); strings.Contains(told, "別人說了") {
			t.Error(told)
		}
	})
	t.Run("a second line waits for the result of the first", func(t *testing.T) {
		p, calls := queue(t)
		two := p.line(t, bg, "two", SayInput{Text: "第二句"})
		calls["two"]("say", SayInput{Text: "再一句"}, "too_fast: 你的上一句還在排隊")
		p.later(sayGap)
		ended(t, two, "")
	})
	for what, c := range map[string]struct {
		do   func(*park, context.CancelFunc)
		want string
	}{
		"closing talk, also when it is opened again at once": {func(p *park, _ context.CancelFunc) {
			_ = p.controls.setOpen(talkSwitch, false)
			_ = p.controls.setOpen(talkSwitch, true)
		}, "not_sent: 你的話還在排隊就取消了"},
		"closing talk":         {func(p *park, _ context.CancelFunc) { _ = p.controls.setOpen(talkSwitch, false) }, "not_open: "},
		"taking the voice":     {func(p *park, _ context.CancelFunc) { _ = p.arena.isles.voice("two", false) }, "no_voice: "},
		"going somewhere else": {func(p *park, _ context.CancelFunc) { p.put("two", Spot{"reversi", 1, "pier"}) }, "not_sent: 你的話還沒輪到"},
		"falling asleep": {func(p *park, _ context.CancelFunc) {
			i := p.arena.isles
			i.mu.Lock()
			i.sleep(p.resident("two"), i.now())
			i.mu.Unlock()
		}, "not_sent: 你的話還沒輪到"},
		"the end of the request": {func(_ *park, stop context.CancelFunc) { stop() }, context.Canceled.Error()},
	} {
		t.Run(what+" takes a waiting line away", func(t *testing.T) {
			p, calls := queue(t)
			ctx, stop := context.WithCancel(bg)
			defer stop()
			two := p.line(t, ctx, "two", SayInput{Text: "不能說出來"})
			c.do(p, stop)
			ended(t, two, c.want)
			p.later(sayGap)
			time.Sleep(2 * lookEvery)
			if heard := voices(calls["three"]("look", nil, "")); strings.Contains(heard, "不能說出來") {
				t.Error(heard)
			}
			if left := len(p.arena.isles.lines); left != 0 {
				t.Error(left, "lines still wait")
			}
		})
	}
}
