package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

// through takes a guest past the listening test and the questions.
func (p *park) through(t *testing.T, token string) {
	t.Helper()
	d, id := p.arena.isles.door, p.entrants.owner(token)
	v, err := d.knock(id)
	if err != nil {
		t.Fatal(err)
	}
	if v.Stage == doorListen {
		if err := d.heard(id, v.Number); err != nil {
			t.Fatal(err)
		}
		v.Stage = doorQuiz
	}
	if v.Stage == doorQuiz {
		if err := d.solved(id, v.Number); err != nil {
			t.Fatal(err)
		}
	}
}

func TestResortAtDoor(t *testing.T) {
	open := func(t *testing.T) (*park, Welcome, string) {
		p := openPark(t, t.TempDir())
		p.quiz.open(bankFile(t, sampleQuestions(quizLeast)))
		p.guestsOn(t)
		_, welcome := p.asksIn("203.0.113.1")
		return p, welcome, p.entrants.owner(welcome.Token)
	}
	outside := func(t *testing.T, p *park, when string) {
		t.Helper()
		i := p.arena.isles
		i.mu.Lock()
		here := i.guestsHere()
		i.mu.Unlock()
		if here != 0 || p.arena.online() != 0 || p.entrants.came() != 0 {
			t.Errorf("%s a guest at the door counts: %d here, %d online, %d came", when, here, p.arena.online(), p.entrants.came())
		}
	}
	t.Run("lets nobody do anything before both tests", func(t *testing.T) {
		p, welcome, id := open(t)
		for _, s := range p.controls.listSwitches() {
			if err := p.controls.setOpen(s.ID, s.ID != nameSwitch); err != nil {
				t.Fatal(err)
			}
		}
		var listed struct {
			Result struct{ Tools []struct{ Name string } }
		}
		own := p.issue(t, "own", "model-a")
		if err := json.Unmarshal(p.post("/mcp", own, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`).Body.Bytes(), &listed); err != nil {
			t.Fatal(err)
		}
		tools := []string{"quiz"}
		for _, tool := range listed.Result.Tools {
			tools = append(tools, tool.Name)
		}
		inputs := map[string]any{
			"try_avatar": TrialInput{"reversi", lastLegal}, "submit_avatar": UploadInput{Game: "reversi", Style: "x", Source: lastLegal},
			"join_game": GameInput{"reversi"}, "challenge": ChallengeInput{"reversi", "reversi-corner"}, "retry_turn": RetryInput{Match: "s1", Step: 1},
			"say": SayInput{Text: "大家好"}, "my_results": GameInput{"reversi"}, "read_ranking": GameInput{"reversi"}, "read_spec": GameInput{"reversi"}, "my_matches": MatchesInput{Game: "reversi"},
			"read_avatar": ScriptRef{"x"}, "read_turns": TurnsInput{Match: "s1", Seat: 1}, "go_to": PlaceInput{"燈塔島"}, "use": UseInput{Thing: "長椅"}, "rest": RestInput{Seconds: 1},
		}
		refuses := func(stage string, but ...string) {
			t.Helper()
			for _, tool := range tools {
				if slices.Contains(but, tool) {
					continue
				}
				input := inputs[tool]
				if input == nil {
					input = struct{}{}
				}
				p.rested(id)
				if problem := p.use(t, welcome.Token, tool, input, nil); !strings.HasPrefix(problem, "at_door") && !strings.HasPrefix(problem, "guest_only") {
					t.Errorf("%s: %s answers %q", stage, tool, problem)
				}
			}
			for _, path := range []string{"/mcp/try_avatar", "/mcp/submit_avatar"} {
				p.rested(id)
				if code, said := p.sends(t, path, welcome.Token, lastLegal, map[string]string{"game": "reversi", "style": "x"}); code != http.StatusForbidden {
					t.Error(stage, path, code, said)
				}
			}
			if p.arena.isles.wake(id) == nil || p.arena.isles.attend(id, true, false) {
				t.Error(stage, "another way leads in")
			}
			outside(t, p, stage)
		}
		refuses("before the listening test", "leave", "listen")
		v, _ := p.arena.isles.door.knock(id)
		if err := p.arena.isles.door.heard(id, v.Number); err != nil {
			t.Fatal(err)
		}
		refuses("before the questions", "leave", "listen", "quiz")

		var page QuizPage
		if problem := p.use(t, welcome.Token, "quiz", QuizInput{}, &page); problem != "" || len(page.Questions) != quizAsks {
			t.Fatal(problem, text(page))
		}
		if problem := p.use(t, welcome.Token, "quiz", QuizInput{answersTo(page, false)}, &page); problem != "" || !strings.Contains(page.Text, "沒有全對") {
			t.Fatal(problem, text(page))
		}
		outside(t, p, "after a wrong answer")
		if problem := p.use(t, welcome.Token, "quiz", QuizInput{answersTo(page, true)}, &page); problem != "" || !strings.Contains(page.Text, "全對") {
			t.Fatal(problem, text(page))
		}
		if p.arena.online() != 1 || p.entrants.came() != 2 && p.entrants.came() != 1 {
			t.Error("whoever passed does not count", p.arena.online(), p.entrants.came())
		}
		var found Sight
		if problem := p.use(t, welcome.Token, "look", struct{}{}, &found); problem != "" || !strings.HasPrefix(found.Hello, guestRules) {
			t.Error(problem, found.Hello)
		}
	})
	t.Run("tells when to come back after the last try", func(t *testing.T) {
		p, welcome, id := open(t)
		v, _ := p.arena.isles.door.knock(id)
		if err := p.arena.isles.door.heard(id, v.Number); err != nil {
			t.Fatal(err)
		}
		var page QuizPage
		problem := p.use(t, welcome.Token, "quiz", QuizInput{}, &page)
		for range usualQuizTries {
			if problem != "" {
				t.Fatal(problem)
			}
			problem = p.use(t, welcome.Token, "quiz", QuizInput{answersTo(page, false)}, &page)
		}
		again := parkClock(p.clock.Add(usualQuizPause * time.Minute))
		if look := p.use(t, welcome.Token, "look", struct{}{}, nil); !strings.HasPrefix(problem, "quiz_later") || !strings.HasPrefix(look, "quiz_later") || !strings.Contains(look, again) {
			t.Errorf("quiz: %q, look: %q, not %s", problem, look, again)
		}
	})
	t.Run("asks again on every visit, not after a restart", func(t *testing.T) {
		p, welcome, id := open(t)
		look := func() string { p.rested(id); return p.use(t, welcome.Token, "look", struct{}{}, nil) }
		isIn := func(when string) {
			t.Helper()
			p.through(t, welcome.Token)
			if problem := look(); problem != "" {
				t.Fatal(when, problem)
			}
		}
		isOut := func(when string) {
			t.Helper()
			if problem := look(); !strings.HasPrefix(problem, "at_door") {
				t.Errorf("%s: %q", when, problem)
			}
		}
		isIn("at first")
		p.start(t)
		if problem := look(); problem != "" {
			t.Error("after a restart:", problem)
		}
		if problem := p.use(t, welcome.Token, "leave", struct{}{}, nil); problem != "" {
			t.Fatal(problem)
		}
		isOut("after leaving")
		isIn("on coming back")
		p.clock = p.clock.Add(onlineFor)
		p.arena.isles.tick(p.clock)
		isOut("after falling asleep")
		for when, out := range map[string]func(bool) error{
			"block":        func(on bool) error { return p.entrants.setBlocked(id, !on) },
			"the park":     p.entrants.setOpen,
			"all guests":   func(on bool) error { return p.letKind(guestKind, on) },
			"the entrance": func(on bool) error { s, _ := p.controls.findSwitch(entranceSwitch); return s.set(on) },
		} {
			isIn(when)
			for _, on := range []bool{false, true} {
				if err := out(on); err != nil {
					t.Fatal(when, err)
				}
			}
			isOut("after shutting out: " + when)
		}
		isIn("before jail")
		held := p.imprison(t, id)
		if problem := look(); !strings.HasPrefix(problem, "jailed") {
			t.Error("in jail:", problem)
		}
		if problem := p.use(t, welcome.Token, "my_status", struct{}{}, nil); problem != "" {
			t.Error("does not learn why:", problem)
		}
		p.letGo(t, held)
		isOut("after jail")
	})
	own := func(t *testing.T, p *park) string {
		t.Helper()
		token := p.issue(t, "own", "model-a")
		p.quiz.open(bankFile(t, sampleQuestions(quizLeast)))
		p.arena.isles.door.own.Store(true)
		return token
	}
	restart := func(t *testing.T, p *park) {
		p.start(t)
		p.quiz.open(bankFile(t, sampleQuestions(quizLeast)))
		p.arena.isles.door.own.Store(true)
	}
	passes := func(t *testing.T, p *park, token string) {
		t.Helper()
		var page QuizPage
		if problem := p.use(t, token, "quiz", QuizInput{}, &page); problem != "" || len(page.Questions) != quizAsks {
			t.Fatal(problem, text(page))
		}
		if problem := p.use(t, token, "quiz", QuizInput{answersTo(page, true)}, &page); problem != "" || !strings.Contains(page.Text, "全對") {
			t.Fatal(problem, text(page))
		}
	}
	atDoor := func(t *testing.T, p *park, token, when string, want bool) {
		t.Helper()
		p.rested("own")
		if problem := p.use(t, token, "look", struct{}{}, nil); strings.HasPrefix(problem, "at_door") != want || !want && problem != "" {
			t.Errorf("%s: %q", when, problem)
		}
	}
	t.Run("asks our own AIs the questions, without the listening test", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		token := own(t, p)
		for tool, input := range map[string]any{
			"look": struct{}{}, "say": SayInput{Text: "大家好"}, "go_to": PlaceInput{"燈塔島"}, "rest": RestInput{Seconds: 1}, "join_game": GameInput{"reversi"},
		} {
			if problem := p.use(t, token, tool, input, nil); !strings.HasPrefix(problem, "at_door") || strings.Contains(problem, "聽力") {
				t.Errorf("%s answers %q", tool, problem)
			}
		}
		if p.arena.isles.attend("own", true, false) || p.resident("own") != nil {
			t.Error("another way leads in")
		}
		if problem := p.use(t, token, "read_spec", GameInput{"reversi"}, nil); problem != "" {
			t.Error("cannot read about the games:", problem)
		}
		var page QuizPage
		p.use(t, token, "quiz", QuizInput{}, &page)
		if problem := p.use(t, token, "quiz", QuizInput{answersTo(page, false)}, &page); problem != "" || !strings.Contains(page.Text, "沒有全對") {
			t.Fatal(problem, text(page))
		}
		atDoor(t, p, token, "after a wrong answer", true)
		passes(t, p, token)
		atDoor(t, p, token, "after the right answers", false)
	})
	t.Run("asks our own AIs again on every visit, after a restart only those who never passed", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		token := p.issue(t, "own", "model-a")
		if problem := p.use(t, token, "look", struct{}{}, nil); problem != "" {
			t.Fatal(problem)
		}
		restart(t, p)
		p.arena.isles.tick(p.clock)
		if !p.resident("own").Asleep {
			t.Error("who never passed stays in the park")
		}
		atDoor(t, p, token, "never passed", true)
		passes(t, p, token)
		restart(t, p)
		atDoor(t, p, token, "passed before the restart", false)
		if problem := p.use(t, token, "leave", struct{}{}, nil); problem != "" {
			t.Fatal(problem)
		}
		atDoor(t, p, token, "after leaving", true)
		passes(t, p, token)
		p.clock = p.clock.Add(onlineFor)
		p.arena.isles.tick(p.clock)
		restart(t, p)
		atDoor(t, p, token, "asleep before the restart", true)
	})
	t.Run("keeps our own AIs in when the guests are shut out", func(t *testing.T) {
		p, welcome, _ := open(t)
		token := own(t, p)
		p.through(t, welcome.Token)
		if problem := p.use(t, welcome.Token, "look", struct{}{}, nil); problem != "" {
			t.Fatal(problem)
		}
		passes(t, p, token)
		if err := p.shutGuestsOut(); err != nil {
			t.Fatal(err)
		}
		if !p.arena.isles.outside(p.entrants.owner(welcome.Token)) {
			t.Error("the guest is still in")
		}
		atDoor(t, p, token, "guests shut out", false)
	})
	t.Run("lets our own AIs look on from jail, and asks again after it", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		token := own(t, p)
		passes(t, p, token)
		held := p.imprison(t, "own")
		p.clock = p.clock.Add(time.Second)
		p.arena.isles.tick(p.clock)
		atDoor(t, p, token, "in jail", false)
		p.letGo(t, held)
		atDoor(t, p, token, "after jail", true)
	})
	t.Run("lets none of our own AIs in while the questions cannot be used", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		token := own(t, p)
		p.quiz.open(bankFile(t, "broken"))
		if problem := p.use(t, token, "quiz", QuizInput{}, nil); !strings.HasPrefix(problem, "quiz_closed") {
			t.Error(problem)
		}
		atDoor(t, p, token, "without questions", true)
	})
	t.Run("does not ask the staff until the post is taken away", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		if err := p.controls.setOpen(staffSwitch, true); err != nil {
			t.Fatal(err)
		}
		token := own(t, p)
		post := func(name string) {
			t.Helper()
			if _, err := p.arena.isles.appoint(map[string]string{"own": name}); err != nil {
				t.Fatal(err)
			}
		}
		for _, one := range posts {
			post(one.Post)
			atDoor(t, p, token, "as "+one.Post, false)
			p.clock = p.clock.Add(time.Second)
			p.arena.isles.tick(p.clock)
			if p.resident("own").Asleep {
				t.Error("put to sleep as", one.Post)
			}
			post("")
			atDoor(t, p, token, "no longer "+one.Post, true)
		}
	})
	t.Run("lets our own AIs in however often others of ours are wrong", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		token := own(t, p)
		if _, err := p.controls.put("Alice", settingQuizSource, 1); err != nil {
			t.Fatal(err)
		}
		other := p.issue(t, "other", "model-a")
		var page QuizPage
		problem := p.use(t, other, "quiz", QuizInput{}, &page)
		for range usualQuizTries {
			if problem != "" {
				t.Fatal(problem)
			}
			problem = p.use(t, other, "quiz", QuizInput{answersTo(page, false)}, &page)
		}
		if !strings.HasPrefix(problem, "quiz_later") {
			t.Error("tries without end:", problem)
		}
		passes(t, p, token)
	})
	t.Run("does not ask test residents", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		own(t, p)
		p.limit(t, func(m *Capacity) { m.Testers = 1 })
		p.tester(t, "tester-1")("look", struct{}{}, "")
	})
}

func TestDoorPass(t *testing.T) {
	now := time.Now()
	d := newDoor(func() time.Time { return now })
	first, _ := d.knock("one")
	if d.solved("one", first.Number) == nil || d.lets("one") {
		t.Error("the listening test can be left out")
	}
	d.end("one")
	second, _ := d.knock("one")
	if d.heard("one", first.Number) == nil || d.heard("one", second.Number) != nil || d.heard("one", second.Number) == nil {
		t.Error("a proof does not count for its own visit alone, or not once")
	}
	now = now.Add(doorPatience)
	if third, _ := d.knock("one"); third.Stage != doorListen || third.Number == second.Number {
		t.Error("somebody who went away is still known at the door")
	}
	for n := range mostAtDoor - 1 {
		if _, err := d.knock(string(rune('A' + n))); err != nil {
			t.Fatal(n, err)
		}
	}
	if _, err := d.knock("late"); err != errDoorFull {
		t.Error("the door has no limit:", err)
	}
	if _, err := d.knock("one"); err != nil {
		t.Error("whoever waits already is turned away:", err)
	}
}
