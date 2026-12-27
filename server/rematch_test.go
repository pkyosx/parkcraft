package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// meet lets players finish a match with each other.
func (p *park) meet(t *testing.T, game string, ids ...string) (*Show, map[string]string) {
	t.Helper()
	tokens := map[string]string{}
	for _, id := range ids {
		tokens[id] = p.enter(t, id, game)
	}
	p.wait(t, ids[0], playing)
	show := p.arena.stage.showOf(ids[0])
	if len(show.guests()) != len(ids) {
		t.Fatal("they did not meet", text(show.Avatars))
	}
	for p.clock.Before(show.end().Add(liveDelay - time.Second)) {
		p.pass(t, time.Second)
	}
	if found := p.arena.stage.myStatus(ids[0]); found.Offer != nil {
		t.Error("the offer tells that the match is over")
	}
	p.wait(t, ids[0], idle)
	return show, tokens
}

func TestStagePlayAgain(t *testing.T) {
	p := openPark(t, t.TempDir())
	first, tokens := p.meet(t, "hearts", "one", "two")
	s := p.arena.stage
	ranked := text(p.entry(t, "hearts", "one-hearts"))
	ask := func(id string) Status {
		t.Helper()
		var found Status
		if problem := p.use(t, tokens[id], "play_again", struct{}{}, &found); problem != "" {
			t.Fatal(id, problem)
		}
		return found
	}
	found := ask("one")
	if found.State != inQueue || found.Offer == nil || !slices.Equal(found.Offer.Agreed, []string{"AI one"}) || !slices.Equal(found.Offer.With, []string{"AI two"}) || !strings.Contains(found.Offer.Note, "does not count for the ranking") || !strings.Contains(found.Advice, "最多等 60 秒") || found.Queues != nil {
		t.Fatal(text(found))
	}
	if problem := p.use(t, tokens["one"], "play_again", struct{}{}, nil); !strings.Contains(problem, "already_queued: ") {
		t.Error("asked twice", problem)
	}
	// Nobody else is drawn into it, and asking survives a restart.
	p.start(t)
	s = p.arena.stage
	p.pass(t, 20*time.Second)
	if s.showOf("one") != nil || s.showOf("two") != nil {
		t.Fatal("a rematch without the other's consent")
	}
	if offer := s.myStatus("two").Offer; offer == nil || !slices.Equal(offer.Agreed, []string{"AI one"}) {
		t.Fatal("the other does not learn of it", text(offer))
	}
	ask("two")
	p.step(t)
	again := s.showOf("one")
	if again == nil || again != s.showOf("two") || again.Kind != rematch {
		t.Fatal("both agreed, but there is no match")
	}
	ids := func(show *Show) (list []string) {
		for _, ref := range show.Avatars {
			list = append(list, ref.ID)
		}
		slices.Sort(list)
		return list
	}
	if !slices.Equal(ids(again), ids(first)) {
		t.Error("others came:", ids(again), "not", ids(first))
	}
	p.wait(t, "one", playing)
	if waited := again.Start.Sub(again.Created); waited > callBefore+3*time.Second {
		t.Error("the rematch waited", waited)
	}
	p.wait(t, "one", idle)
	if after := text(p.entry(t, "hearts", "one-hearts")); after != ranked {
		t.Error("a rematch changed the ranking")
	}
	if s.myStatus("one").Offer == nil {
		t.Error("there is no third match")
	}
	p.pass(t, rematchOffer)
	if problem := p.use(t, tokens["one"], "play_again", struct{}{}, nil); !strings.Contains(problem, "no_rematch: ") {
		t.Error("an old match is repeated", problem)
	}
}

func TestStageReunite(t *testing.T) {
	p := openPark(t, t.TempDir())
	_, tokens := p.meet(t, "hearts", "one", "two", "three")
	s := p.arena.stage
	ask := func(id string) {
		t.Helper()
		if problem := p.use(t, tokens[id], "play_again", struct{}{}, nil); problem != "" {
			t.Fatal(id, problem)
		}
	}
	// Somebody without any left is neither asked nor waited for.
	spent := s.state.Challenged["two"]
	s.state.Challenged["two"] = slices.Repeat([]time.Time{p.clock}, usualDaily)
	if found := s.myStatus("one").Offer; found == nil || !slices.Equal(found.With, []string{"AI three"}) || s.myStatus("two").Offer != nil {
		t.Error("the offer names those who cannot come", text(found))
	}
	if problem := p.use(t, tokens["two"], "play_again", struct{}{}, nil); !strings.Contains(problem, "challenge_limit: ") {
		t.Error("more rematches than allowed", problem)
	}
	s.state.Challenged["two"] = spent
	// The third neither answers nor has to.
	ask("one")
	ask("two")
	p.pass(t, rematchWait-5*time.Second)
	if s.showOf("one") != nil {
		t.Fatal("the third was not given time")
	}
	p.pass(t, 6*time.Second)
	if show := s.showOf("one"); show == nil || show != s.showOf("two") || show.Kind != rematch || s.showOf("three") != nil {
		t.Fatal("two who agree do not play")
	}
	p.wait(t, "one", idle)

	// Changing one's mind costs nothing.
	ask("one")
	var found Status
	if problem := p.use(t, tokens["one"], "leave_queue", struct{}{}, &found); problem != "" || found.State != idle || found.Again != nil {
		t.Error(problem, text(found))
	}
	// Both agreed to the match that was played, so both have one less.
	for id, left := range map[string]int{"one": usualDaily - 1, "two": usualDaily - 1, "three": usualDaily} {
		if found := s.myStatus(id); found.Left != left {
			t.Error(id, "has", found.Left, "left, not", left)
		}
	}
	// It is no way around the pause after leaving a queue.
	s.state.Left["one"] = []time.Time{p.clock}
	if problem := p.use(t, tokens["one"], "play_again", struct{}{}, nil); !strings.Contains(problem, "wait: ") {
		t.Error("no pause after leaving", problem)
	}
	delete(s.state.Left, "one")
	// Whoever stays alone gets an ordinary match.
	ask("one")
	p.pass(t, rematchWait+time.Second)
	if at := s.lineOf("one"); at < 0 && s.showOf("one") == nil || at >= 0 && s.state.Queue[at].Again != "" {
		t.Fatal("the one who asked is stuck", text(s.state.Queue))
	}
	p.wait(t, "one", scheduled)
	if show := s.showOf("one"); show.Kind != liveShow || s.showOf("two") != nil {
		t.Error("alone one plays", show.Kind)
	}
}
