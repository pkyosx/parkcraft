package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/avatar"
	"ai-resort/internal/hearts"
	"ai-resort/internal/spec"
)

func TestMain(m *testing.M) {
	if os.Getenv(workerEnv) != "" {
		workerMain()
		return
	}
	if os.Getenv(probeEnv) != "" {
		_ = json.NewEncoder(os.Stdout).Encode(probe())
		return
	}
	os.Exit(m.Run())
}

var operator = Identity{Name: "author", Role: "author"}

func testArena(t *testing.T, dir string) (*Resort, *Arena) {
	t.Helper()
	r := newResort()
	files := &store{dir: dir}
	r.load(files)
	var err error
	if r.sources, err = loadSources(files, r.now); err != nil {
		t.Fatal(err)
	}
	r.arena = newArena(r, files, "")
	// The authors here never signed up.
	r.reviews.listed = func(string) bool { return true }
	stopAfter(t, r.arena)
	return r, r.arena
}

// stopAfter ends the arena's loop with the test. The loop would keep the whole park
// in memory, and all parks of a test run together do not fit.
func stopAfter(t *testing.T, a *Arena) {
	t.Cleanup(func() { go func() { a.quick <- runtime.Goexit }() })
}

func finished(t *testing.T, a *Arena, id string) Run {
	t.Helper()
	for deadline := time.Now().Add(2 * time.Minute); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		run, _, err := a.run(id)
		if err != nil {
			t.Fatal(err)
		}
		switch run.Status {
		case complete:
			return run
		case failed:
			t.Fatal(run.Error)
		}
	}
	t.Fatal("the run did not finish")
	return Run{}
}

func TestJobDuel(t *testing.T) {
	r := newResort()
	exhaustingLoad := map[string]string{
		avatar.OverSteps:  "n = 0\nwhile True:\n    n += 1\n" + firstLegal,
		avatar.OverMemory: "table = [0] * 20000000\n" + firstLegal,
	}
	for id, seats := range map[string]int{"reversi": 2, "hearts": 4, "ninetynine": 4, "lighthouse": 2, "football": 2} {
		game := r.games[id]
		sources := slices.Repeat([]string{firstLegal}, seats)
		order := []int{0, 1, 2, 3}[:seats]
		play := func(sources []string) Log {
			job := jobFor(t, game, sources...)
			players := make([]loaded, len(sources))
			for i, source := range sources {
				players[i] = loadAvatar(job.Avatars[i], source, job.Limits)
			}
			log := job.duel(game, players, Pairing{Index: 1, Seats: order, Seed: "11", Opening: 2})
			if log.Error != "" || len(log.Scores) != seats {
				t.Fatalf("%s: %+v", id, log)
			}
			return log
		}
		t.Run(id+" repeats exactly", func(t *testing.T) {
			first, second := play(sources), play(sources)
			if first.Hash != second.Hash || !reflect.DeepEqual(first, second) {
				t.Fatal("two runs differ")
			}
		})
		for fault, source := range exhaustingLoad {
			t.Run(id+" finishes when loading exceeds "+fault, func(t *testing.T) {
				log := play(append([]string{source}, sources[1:]...))
				for i, step := range log.Steps {
					if i >= 2 && step.Seat == 1 && (step.Fault != fault || !step.Auto) {
						t.Fatalf("step %d: %+v", i, step)
					}
					if step.Seat != 1 && step.Fault != "" {
						t.Fatalf("another seat was affected at step %d: %+v", i, step)
					}
				}
			})
		}
	}
	for id, seats := range map[string]int{"reversi": 2, "hearts": 4, "ninetynine": 4} {
		t.Run(id+" finishes when a program spends all it may on every turn", func(t *testing.T) {
			job := jobFor(t, r.games[id], slices.Repeat([]string{firstLegal}, seats)...)
			players := []loaded{loadAvatar(job.Avatars[0], "def play(view):\n    submit(view['legal_actions'][0])\n    while True:\n        pass\n", job.Limits)}
			for i := 1; i < seats; i++ {
				players = append(players, loadAvatar(job.Avatars[i], firstLegal, job.Limits))
			}
			log := job.duel(r.games[id], players, Pairing{Index: 1, Seats: []int{0, 1, 2, 3}[:seats], Seed: "11", Opening: 2})
			if log.Error != "" || len(log.Scores) != seats {
				t.Fatalf("%+v", log)
			}
			spent := 0
			for i, step := range log.Steps {
				if step.Seat == 1 && step.Fault == avatar.OverSteps {
					spent++
				}
				if step.Seat != 1 && step.Fault != "" {
					t.Fatalf("another seat was affected at step %d: %+v", i, step)
				}
			}
			if spent == 0 {
				t.Error("the program never reached its limit")
			}
		})
	}
	t.Run("ninetynine views hold no other hand", func(t *testing.T) {
		game := r.games["ninetynine"]
		job := jobFor(t, game, firstLegal, firstLegal, firstLegal, firstLegal)
		player := loadAvatar(job.Avatars[0], firstLegal, job.Limits)
		log := job.duel(game, []loaded{player, player, player, player}, Pairing{Index: 1, Seats: []int{0, 1, 2, 3}, Seed: "3"})
		if len(log.Steps) == 0 {
			t.Fatal(log.Error)
		}
		for number, step := range log.Steps {
			view, err := job.viewAt(log, number)
			if err != nil {
				t.Fatal(err)
			}
			table, err := job.rebuild("", log, number, time.Unix(0, 0))
			if err != nil {
				t.Fatal(err)
			}
			hands := table.(*ninetynineTable).game
			allowed := slices.Concat(hands.Cards(step.Seat), openCards(hands))
			for _, card := range shownCards(t, view) {
				if !slices.Contains(allowed, card) {
					t.Fatalf("step %d: seat %d can see %s", number, step.Seat, card)
				}
			}
		}
	})
	t.Run("hearts views hold no other hand", func(t *testing.T) {
		game := r.games["hearts"]
		job := jobFor(t, game, firstLegal, firstLegal, firstLegal, firstLegal)
		player := loadAvatar(job.Avatars[0], firstLegal, job.Limits)
		pairing := Pairing{Index: 1, Seats: []int{0, 1, 2, 3}, Seed: "3"}
		log := job.duel(game, []loaded{player, player, player, player}, pairing)
		for number, step := range log.Steps {
			view, err := job.viewAt(log, number)
			if err != nil {
				t.Fatal(err)
			}
			table, err := job.rebuild("", log, number, time.Unix(0, 0))
			if err != nil {
				t.Fatal(err)
			}
			hand := table.(*heartsTable).hand
			allowed := slices.Concat(hand.Cards(step.Seat), hand.Sent(step.Seat), hand.Received(step.Seat))
			for _, trick := range hand.Tricks() {
				for _, play := range trick.Plays {
					allowed = append(allowed, play.Card)
				}
			}
			for _, card := range shownCards(t, view) {
				if !slices.Contains(allowed, card) {
					t.Fatalf("seat %d sees %s at step %d", step.Seat, card, number)
				}
			}
		}
	})
}

func TestArenaStart(t *testing.T) {
	dir := t.TempDir()
	_, a := testArena(t, dir)
	for name, in := range map[string]RunInput{
		"reversi":    {Avatars: []string{"reversi-random", "reversi-corner", "reversi-mobility"}, Rounds: 2, Seed: "1"},
		"hearts":     {Avatars: []string{"hearts-random", "hearts-moon", "hearts-memory", "hearts-random"}, Rounds: 2, Seed: "1"},
		"ninetynine": {Avatars: []string{"ninetynine-random", "ninetynine-saver", "ninetynine-pusher", "ninetynine-counter"}, Rounds: 2, Seed: "1"},
	} {
		started, err := a.start(operator, in)
		if err != nil {
			t.Fatal(err)
		}
		run := finished(t, a, started.ID)
		_, logs, err := a.run(run.ID)
		if err != nil || len(logs) != run.Total || run.Result.Abandoned != 0 {
			t.Fatalf("%s: %d of %d matches, %v, %+v", name, len(logs), run.Total, err, run.Result)
		}
		seated := map[[2]int]int{}
		for _, log := range logs {
			for seat, index := range log.Seats {
				seated[[2]int{index, seat}]++
			}
		}
		for place, times := range seated {
			if times != run.Total*seatsOf(run.Game)/len(run.Avatars)/seatsOf(run.Game) {
				t.Errorf("%s: script %d sat in seat %d %d times", name, place[0], place[1]+1, times)
			}
		}
		for _, s := range run.Result.Standings {
			if s.Wins+s.Draws+s.Losses != s.Matches || s.OverSteps+s.OverMemory+s.Errors+s.Refusals+s.Random != 0 {
				t.Errorf("%s: %+v", name, s)
			}
		}
		last := matchID(run.ID, run.Total)
		if got, err := a.verify(last); err != nil || !got.Identical {
			t.Errorf("%s: %+v %v", name, got, err)
		}
		before, err := a.replay(last)
		if err != nil {
			t.Fatal(err)
		}
		_, restarted := testArena(t, dir)
		after, err := restarted.replay(last)
		if err != nil || !sameJSON(before, after) {
			t.Errorf("%s: the replay changed after a restart: %v", name, err)
		}
	}
	for name, in := range map[string]RunInput{
		"unknown script":     {Avatars: []string{"reversi-corner", "nobody"}, Rounds: 1},
		"unknown version":    {Avatars: []string{"reversi-corner", "reversi-random@9"}, Rounds: 1},
		"mixed games":        {Avatars: []string{"reversi-corner", "hearts-random"}, Rounds: 1},
		"three hearts seats": {Avatars: []string{"hearts-random", "hearts-random", "hearts-random"}, Rounds: 1},
		"no rounds":          {Avatars: []string{"reversi-corner", "reversi-random"}},
		"too many":           {Avatars: []string{"reversi-corner", "reversi-random"}, Rounds: 1 << 40},
		"endless list":       {Avatars: slices.Repeat([]string{"reversi-corner"}, maxScripts+1), Rounds: 1},
	} {
		if _, err := a.start(operator, in); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	t.Run("no isolation, no match", func(t *testing.T) {
		reason := breakIsolation(t)
		started, err := a.start(operator, RunInput{Avatars: []string{"reversi-corner", "reversi-random"}, Rounds: 1})
		if err != nil {
			t.Fatal(err)
		}
		for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			run, logs, err := a.run(started.ID)
			if err != nil {
				t.Fatal(err)
			}
			if run.Status == failed {
				if run.Done != 0 || logs != nil || !strings.Contains(run.Error, reason) {
					t.Fatalf("%d matches, %q", run.Done, run.Error)
				}
				return
			}
		}
		t.Fatal("the run did not fail")
	})
	t.Run("a new run replaces an old one", func(t *testing.T) {
		input := RunInput{Avatars: []string{"reversi-corner", "reversi-random"}, Rounds: 1}
		old, err := a.start(operator, input)
		if err != nil {
			t.Fatal(err)
		}
		input.Supersedes = old.ID
		finished(t, a, old.ID)
		if _, err := a.start(Identity{Name: "ann", Role: "author"}, input); err == nil {
			t.Error("someone else replaced a run")
		}
		next, err := a.start(operator, input)
		if err != nil {
			t.Fatal(err)
		}
		finished(t, a, next.ID)
		_, restarted := testArena(t, dir)
		for _, arena := range []*Arena{a, restarted} {
			for id, by := range map[string]string{old.ID: next.ID, next.ID: ""} {
				if report, err := arena.report(id, Identity{}); err != nil || report.SupersededBy != by || report.Result == nil {
					t.Errorf("%s is superseded by %q, %v", id, report.SupersededBy, err)
				}
			}
		}
	})
	t.Run("rounds of a board game differ", func(t *testing.T) {
		for i, body := range []string{firstLegal, lastLegal} {
			script := strings.Replace(ownScript("board-"+strconv.Itoa(i), "author", body), "reversi", "lighthouse", 1)
			if err := a.adopt(script); err != nil {
				t.Fatal(err)
			}
		}
		started, err := a.start(operator, RunInput{Avatars: []string{"board-0", "board-1"}, Rounds: 4, Seed: "1"})
		if err != nil {
			t.Fatal(err)
		}
		finished(t, a, started.ID)
		_, logs, _ := a.run(started.ID)
		games := map[string]bool{}
		for _, log := range logs {
			data, _ := json.Marshal([]any{log.Seats, log.Steps})
			games[string(data)] = true
		}
		if len(games) < 6 {
			t.Fatalf("%d matches hold %d different games", len(logs), len(games))
		}
	})
}

func TestRunPairings(t *testing.T) {
	run := &Run{Game: newResort().games["hearts"], Rounds: 6, Seed: "1", Avatars: make([]AvatarRef, 4)}
	pairings, err := run.pairings()
	if err != nil {
		t.Fatal(err)
	}
	passes, seats := map[[2]int]int{}, map[[2]int]int{}
	for _, p := range pairings {
		for seat, index := range p.Seats {
			passes[[2]int{index, p.Seats[(seat+1)%4]}]++
			seats[[2]int{index, seat}]++
		}
	}
	for pair, times := range passes {
		if len(passes) != 12 || times != 8 {
			t.Fatalf("script %d passes to %d in %d of 24 matches; %d pairs occur", pair[0], pair[1], times, len(passes))
		}
	}
	for place, times := range seats {
		if times != 6 {
			t.Fatalf("script %d sits in seat %d %d times", place[0], place[1]+1, times)
		}
	}
}

func TestNewArena(t *testing.T) {
	dir := t.TempDir()
	_, a := testArena(t, dir)
	started, err := a.start(operator, RunInput{Avatars: []string{"reversi-corner", "reversi-random"}, Rounds: 1, Seed: "4"})
	if err != nil {
		t.Fatal(err)
	}
	want := finished(t, a, started.ID)
	interrupted := want
	interrupted.Status, interrupted.Result, interrupted.Done = running, nil, 1
	if err := a.store.save(interrupted, "runs", want.ID); err != nil {
		t.Fatal(err)
	}
	_, restarted := testArena(t, dir)
	if got := finished(t, restarted, want.ID); !sameJSON(got.Result, want.Result) {
		t.Fatalf("an interrupted run ended differently: %+v, want %+v", got.Result, want.Result)
	}
	if a.scripts["reversi-corner"][0].Added != restarted.scripts["reversi-corner"][0].Added || len(restarted.scripts["reversi-corner"]) != 1 {
		t.Fatal("an unchanged script became a new version")
	}
	if view, err := restarted.turns(operator, TurnsInput{Match: matchID(want.ID, 1), Seat: 1, Step: 7}); err != nil || view[0].View["you"] != 1.0 {
		t.Fatalf("a view from before the restart: %+v %v", view, err)
	}

	for i := range 3 {
		if err := a.adopt(ownScript("mine", "ann", "# v"+strconv.Itoa(i+1)+"\n"+firstLegal)); err != nil {
			t.Fatal(err)
		}
	}
	broken := []string{"avatars/mine/1", "avatars/mine/3", "runs/r7", "matches/X", "games/x"}
	for _, name := range broken {
		path := filepath.Join(dir, name+".json")
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o700), os.WriteFile(path, []byte(`{"id":"r7","sta`), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	r, damaged := testArena(t, dir)
	if got, err := damaged.source(Identity{Name: "ann"}, "mine@2"); err != nil || got.Version != 2 {
		t.Errorf("mine@2 is version %d, %v", got.Version, err)
	}
	if err := damaged.adopt(ownScript("mine", "ann", "# new\n"+firstLegal)); err != nil || len(damaged.scripts["mine"]) != 2 || damaged.scripts["mine"][1].Version != 4 {
		t.Errorf("the next version after a broken one: %+v %v", damaged.scripts["mine"], err)
	}
	next, err := damaged.start(operator, RunInput{Avatars: []string{"reversi-corner", "reversi-random"}, Rounds: 1})
	if err != nil || next.ID != "r8" {
		t.Fatalf("the run after a broken r7 is %q, %v", next.ID, err)
	}
	finished(t, damaged, next.ID)
	if _, err := r.publish("ann", "x", starter(), renamed(t, "x")); err == nil {
		t.Error("a new game overwrote a file that needs repair")
	}
}

func TestArenaScan(t *testing.T) {
	folder := t.TempDir()
	write := func(name, source string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(folder, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	builtin, err := builtInAvatars.ReadFile("avatars/reversi/corner.star")
	if err != nil {
		t.Fatal(err)
	}
	write("corner.star", string(builtin)+"\n# tweak\n")
	write("mine-1.star", ownScript("mine", "ann", firstLegal))
	write("mine-2.star", ownScript("mine", "ann", lastLegal))
	write("half.star", "# id: half\n")
	write("stolen.star", ownScript("reversi-search", "ann", firstLegal))
	r := newResort()
	r.sources = &sources{now: r.now}
	a := newArena(r, nil, folder)
	// ann never signed up.
	a.resort.reviews.listed = func(string) bool { return true }
	for range 3 {
		if problems := a.scan(); len(problems) != 3 {
			t.Fatalf("problems: %q", problems)
		}
	}
	for id, versions := range map[string]int{"reversi-corner": 2, "mine": 1, "reversi-search": 1} {
		if got := len(a.scripts[id]); got != versions {
			t.Errorf("%s has %d versions, want %d", id, got, versions)
		}
	}
	started, err := a.started(a.start(operator, RunInput{Avatars: []string{"reversi-corner", "reversi-random"}, Rounds: 1}))
	if err != nil || started.Avatars[0].Version != 2 || len(started.Problems) != 3 {
		t.Fatalf("%+v %v", started, err)
	}
	finished(t, a, started.ID)
	if _, err := a.start(operator, RunInput{Avatars: []string{"half", "reversi-random"}, Rounds: 1}); err == nil || !strings.Contains(err.Error(), "half.star") {
		t.Errorf("the reason a script is missing: %v", err)
	}
	write("late.star", ownScript("latecomer", "ann", firstLegal))
	a.resort.arena = a
	answer := rpc(t, a.resort.router([]Identity{{"boss", "author", "token-author"}}), "token-author", "list_avatars", "{}")
	if !strings.Contains(answer, "latecomer") || !strings.Contains(answer, "half.star") {
		t.Errorf("list_avatars: %s", answer)
	}
}

func TestArenaReport(t *testing.T) {
	_, a := testArena(t, t.TempDir())
	if err := a.adopt(ownScript("mine", "ann", firstLegal)); err != nil {
		t.Fatal(err)
	}
	ann, bob := Identity{Name: "ann", Role: "author"}, Identity{Name: "bob", Role: "author"}
	input := RunInput{Avatars: []string{"mine", "reversi-random"}, Rounds: 1}
	theirs, err := a.start(bob, input)
	if err != nil || theirs.Seed != "" {
		t.Fatalf("seed %q for a run with another author's script, %v", theirs.Seed, err)
	}
	own, err := a.start(ann, input)
	if err != nil || own.Seed == "" {
		t.Fatalf("no seed for the author of every script, %v", err)
	}
	for _, id := range []string{theirs.ID, own.ID} {
		finished(t, a, id)
		for reader, visible := range map[Identity]bool{ann: true, bob: false, {}: false} {
			if report, err := a.report(id, reader); err != nil || (report.Seed != "") != visible {
				t.Errorf("%s reads %s with seed %q, %v", reader.Name, id, report.Seed, err)
			}
		}
	}
	t.Run("a player cannot rebuild another author's hand", func(t *testing.T) {
		if err := a.adopt(strings.Replace(ownScript("cards", "ann", firstLegal), "reversi", "hearts", 1)); err != nil {
			t.Fatal(err)
		}
		if err := a.adopt(strings.Replace(ownScript("rival", "bob", firstLegal), "reversi", "hearts", 1)); err != nil {
			t.Fatal(err)
		}
		run, err := a.start(bob, RunInput{Avatars: []string{"cards", "rival", "hearts-random", "hearts-cautious"}, Rounds: 1})
		if err != nil {
			t.Fatal(err)
		}
		finished(t, a, run.ID)
		stored, logs, err := a.run(run.ID)
		if err != nil {
			t.Fatal(err)
		}
		match := matchID(run.ID, 1)
		seat := slices.Index(logs[0].Seats, 1) + 1
		report, err1 := a.report(run.ID, bob)
		turns, err2 := a.turns(bob, TurnsInput{Match: match, Seat: seat, Step: slices.IndexFunc(logs[0].Steps, func(s Step) bool { return s.Seat == seat }) + 1})
		verified, err3 := a.verify(match)
		replay, err4 := a.replay(match)
		if err := errors.Join(err1, err2, err3, err4); err != nil {
			t.Fatal(err)
		}
		data, _ := json.Marshal([]any{run, report, turns, verified, replay, a.listRuns()[0].Avatars})
		for _, secret := range []string{stored.Seed, logs[0].Seed} {
			if strings.Contains(string(data), secret) {
				t.Error("a seed is readable")
			}
		}
		for _, event := range replay.(HeartsRecord).Events {
			if event.Action == "pass" && event.Card != "" {
				t.Error("the replay shows passed cards")
			}
		}
		if _, err := a.turns(bob, TurnsInput{Match: match, Seat: slices.Index(logs[0].Seats, 0) + 1}); err == nil {
			t.Error("bob read ann's turns")
		}
	})
	input.Seed = "1"
	if _, err := a.start(bob, input); err == nil {
		t.Error("a chosen seed exposes what another author's script saw")
	}
}

func TestArenaVerify(t *testing.T) {
	_, a := testArena(t, t.TempDir())
	started, err := a.start(operator, RunInput{Avatars: []string{"reversi-corner", "reversi-random"}, Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	finished(t, a, started.ID)
	_, logs, err := a.run(started.ID)
	if err != nil {
		t.Fatal(err)
	}
	logs[0].Scores = []int{64, 0}
	if err := a.store.save(logs, "logs", started.ID); err != nil {
		t.Fatal(err)
	}
	for index, identical := range []bool{false, true} {
		if got, err := a.verify(matchID(started.ID, index+1)); err != nil || got.Identical != identical {
			t.Errorf("match %d: %+v %v", index+1, got, err)
		}
	}
}

func TestRunTally(t *testing.T) {
	run := &Run{Compare: true, Game: Release{Kind: reversiKind}, Avatars: []AvatarRef{{ID: "mine", Version: 1}, {ID: "mine", Version: 2}, {ID: "mine", Version: 1}}}
	entry := func(seed string, index, own int) Log {
		winners := []int{1}
		if own < 32 {
			winners = []int{2}
		}
		return Log{Pairing: Pairing{Seed: seed, Seats: []int{index, 2}}, Scores: []int{own, 64 - own}, Winners: winners}
	}
	result := run.tally([]Log{entry("a", 0, 20), entry("a", 0, 20), entry("b", 0, 40), entry("b", 0, 40), entry("a", 1, 30), entry("a", 1, 30), entry("b", 1, 60), entry("b", 1, 60)})
	// Every deal is won or lost as a whole: rates 0 and 1 over two deals.
	if s := result.Standings[0]; s.WinRate != 0.5 || s.WinMargin < 0.97 || s.WinMargin > 0.99 {
		t.Errorf("win rate %v ± %v", s.WinRate, s.WinMargin)
	}
	if s := result.Standings; len(s) != 3 || s[0].Matches != 4 || s[0].Average != 30 || s[1].Average != 45 || s[2].Matches != 8 {
		t.Fatalf("%+v", s)
	}
	// Two independent deals with means 20 and 40: 1.96 * sqrt(200/2).
	if got := result.Standings[0].Margin; got < 19.59 || got > 19.61 {
		t.Errorf("margin %v counts matches on one deal as independent", got)
	}
	if d := result.Difference; d.Matches != 4 || d.Average != 15 || d.Margin < 9.79 || d.Margin > 9.81 {
		t.Errorf("%+v", d)
	}
}

func ownScript(id, author, body string) string {
	return "# id: " + id + "\n# name: 測試\n# game: reversi\n# author: " + author + "\n" + body
}

func TestArenaCompare(t *testing.T) {
	_, a := testArena(t, t.TempDir())
	versions := []string{firstLegal, lastLegal, "\n" + firstLegal}
	for _, body := range versions {
		if err := a.adopt(ownScript("mine", "ann", body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.adopt(ownScript("mine", "bob", firstLegal)); err == nil {
		t.Fatal("another author took over a script")
	}
	ann, bob := Identity{Name: "ann", Role: "player"}, Identity{Name: "bob", Role: "player"}
	result := func(candidate string) Run {
		run, err := a.compare(ann, CompareInput{Base: "mine@1", Candidate: candidate, Opponents: []string{"reversi-corner", "reversi-random"}, Rounds: 2})
		if err != nil {
			t.Fatal(err)
		}
		return finished(t, a, run.ID)
	}
	same, changed := result("mine@3"), result("mine@2")
	if d := same.Result.Difference; d.Matches != 8 || d.Changed != 0 || d.Average != 0 || d.WinRate != 0 {
		t.Errorf("equal scripts differ: %+v", d)
	}
	if d := changed.Result.Difference; d.Matches != 8 || d.Changed == 0 {
		t.Errorf("different scripts look equal: %+v", d)
	}
	if _, err := a.compare(bob, CompareInput{Base: "mine@1", Candidate: "mine@2", Opponents: []string{"reversi-corner"}, Rounds: 1}); err == nil {
		t.Error("someone else compared the scripts")
	}

	match := matchID(changed.ID, 1)
	_, log, err := a.match(match)
	if err != nil {
		t.Fatal(err)
	}
	seat := slices.Index(log.Seats, 0) + 1
	turns, err := a.turns(ann, TurnsInput{Match: match, Seat: seat})
	if err != nil || len(turns) == 0 {
		t.Fatalf("%d turns, %v", len(turns), err)
	}
	differs := false
	for _, turn := range turns {
		if turn.Opening {
			continue
		}
		detail, err := a.turns(ann, TurnsInput{Match: match, Seat: seat, Step: turn.Number})
		if err != nil || detail[0].View["you"] != float64(seat) || turn.Usage == nil {
			t.Fatalf("step %d: %+v %v", turn.Number, detail, err)
		}
		again, err := a.retry(ann, RetryInput{Match: match, Step: turn.Number, Avatar: "mine@1"})
		if err != nil || again.Changed || !sameJSON(again.Original, again.Retry) {
			t.Fatalf("step %d changed on the same version: %+v %v", turn.Number, again, err)
		}
		other, err := a.retry(ann, RetryInput{Match: match, Step: turn.Number, Avatar: "mine@2"})
		if err != nil {
			t.Fatal(err)
		}
		if differs = differs || other.Changed; differs {
			break
		}
	}
	if !differs {
		t.Error("no turn shows the changed decision")
	}
	if _, err := a.turns(bob, TurnsInput{Match: match, Seat: seat}); err == nil {
		t.Error("someone else read the turns")
	}
	if _, err := a.turns(ann, TurnsInput{Match: match, Seat: 3 - seat}); err == nil {
		t.Error("an author read the opponent's turns")
	}
	if _, err := a.source(bob, "mine"); err == nil {
		t.Error("someone else read the source")
	}
	for _, script := range a.listScripts(bob) {
		if script.Source != "" {
			t.Fatal("the public list includes source")
		}
	}
}

func TestScoutScript(t *testing.T) {
	source, err := builtInAvatars.ReadFile("avatars/reversi/scout.star")
	if err != nil {
		t.Fatal(err)
	}
	scout := loadAvatar(AvatarRef{ID: "reversi-scout"}, string(source), avatar.DefaultLimits)
	game := newResort().games["reversi"]
	differs := 0
	for seed := range 10 {
		rng := generator(strconv.Itoa(seed), "position")
		table, err := opened("", game, strangers(game), nil, nil, time.Unix(0, 0))
		if err != nil {
			t.Fatal(err)
		}
		for range 20 {
			if err := table.act(table.turnOf(), table.random(table.turnOf(), rng), Turn{}, time.Unix(0, 0)); err != nil {
				t.Fatal(err)
			}
		}
		against := func(rival string) any {
			seat := table.turnOf()
			table.participants()[2-seat].ID = rival
			view, err := scriptView(game, table, seat, 1, avatar.DefaultLimits.Steps)
			if err != nil {
				t.Fatal(err)
			}
			outcome := scout.play(view, judge(game, table, seat))
			if outcome.Fault != "" {
				t.Fatalf("%+v", outcome)
			}
			return outcome.Action
		}
		if !sameJSON(against("reversi-corner"), against("reversi-mobility")) {
			differs++
		}
	}
	if differs == 0 {
		t.Fatal("the scout plays every opponent alike")
	}
	t.Logf("%d of 10 positions are played differently", differs)
}

func TestMoonScript(t *testing.T) {
	game := newResort().games["hearts"]
	var players []loaded
	for _, name := range []string{"moon", "cautious", "cautious", "cautious"} {
		source, err := builtInAvatars.ReadFile("avatars/hearts/" + name + ".star")
		if err != nil {
			t.Fatal(err)
		}
		players = append(players, loadAvatar(AvatarRef{ID: "hearts-" + name}, string(source), avatar.DefaultLimits))
	}
	for name, test := range map[string]struct {
		hand  string
		sweep bool
	}{
		"takes every point with a strong hand": {"AC KC QC AS KS QS JS AH KH QH JH 10H 9H", true},
		"passes the queen with a weak hand":    {"2C 5C 9C 3D 6D 10D JD 2S QS 3H 6H 8H 10H", false},
	} {
		t.Run(name, func(t *testing.T) {
			var own, rest, deck []hearts.Card
			for card := range strings.FieldsSeq(test.hand) {
				own = append(own, hearts.Card(card))
			}
			for _, card := range hearts.Deck() {
				if !slices.Contains(own, card) {
					rest = append(rest, card)
				}
			}
			for i, card := range own {
				deck = append(append(deck, card), rest[3*i:3*i+3]...)
			}
			table, err := opened("", game, strangers(game), nil, deck, time.Unix(0, 0))
			if err != nil {
				t.Fatal(err)
			}
			for number := 0; table.turnOf() > 0; number++ {
				seat := table.turnOf()
				view, err := scriptView(game, table, seat, number, avatar.DefaultLimits.Steps)
				if err != nil {
					t.Fatal(err)
				}
				step, err := decide(game, table, players[seat-1], view, Pairing{Seed: "1"}, number)
				if err != nil || step.Fault != "" || step.Refusals > 0 {
					t.Fatalf("step %d: %+v %v", number, step, err)
				}
				if err := table.act(seat, step.Action, step.Turn, time.Unix(0, 0)); err != nil {
					t.Fatal(err)
				}
			}
			scores, _ := table.standing()
			if swept := slices.Equal(scores, []int{0, 26, 26, 26}); swept != test.sweep {
				t.Errorf("scores %v", scores)
			}
			if sent := table.(*heartsTable).hand.Sent(1); slices.Contains(sent, "QS") == test.sweep {
				t.Errorf("passed %v", sent)
			}
		})
	}
}

func TestResortLiveAct(t *testing.T) {
	r, now, id := seatedHearts(t)
	for _, guest := range guests {
		view, err := r.liveView(guest, id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.liveAct(guest, ActInput{Match: id, Turn: 0, Action: map[string]any{"type": "pass", "cards": []any{"2C"}}}); err == nil {
			t.Fatal("one card was passed")
		}
		if view, err = r.liveView(guest, id); err != nil || len(view["rejected"].([]any)) != 1 {
			t.Fatalf("%v %v", view["rejected"], err)
		}
		from := view["legal_actions"].([]any)[0].(map[string]any)["from"].([]any)
		if _, err := r.liveAct(guest, ActInput{Match: id, Turn: 0, Action: map[string]any{"type": "pass", "cards": from[:3]}}); err != nil {
			t.Fatal(err)
		}
		events := r.matches[id].(*heartsTable).record.Events
		if last := events[len(events)-1]; last.Refusals != 1 || len(last.Rejected) != 1 {
			t.Fatalf("the refused pass is missing from the record: %+v", last)
		}
	}
	for turn := 1; turn <= 52; turn++ {
		*now = now.Add(time.Second)
		seat := heartsView(t, r, "", id).Match.Position.Seat
		view, err := r.liveView(guests[seat-1], id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.liveView(guests[seat%4], id); err == nil {
			t.Fatal("a player read a view out of turn")
		}
		if _, err := r.liveAct(guests[seat-1], ActInput{Match: id, Turn: turn, Action: view["legal_actions"].([]any)[0].(map[string]any)}); err != nil {
			t.Fatal(err)
		}
		checkVisibility(t, r, id)
	}
	if p := heartsView(t, r, "", id).Match.Position; p.Reason != "score" {
		t.Fatalf("%+v", p)
	}

	if _, err := r.publish("ann", "trial", starter(), renamed(t, "trial")); err != nil {
		t.Fatal(err)
	}
	opened, err := r.open("one", "trial")
	if err != nil {
		t.Fatal(err)
	}
	board := opened.(View).Match.ID
	if _, err := r.join("two", board); err != nil {
		t.Fatal(err)
	}
	if game, err := r.publish("ann", "trial", starter(), renamed(t, "trial")); err != nil || game.Version != 2 {
		t.Fatalf("%+v %v", game, err)
	}
	if _, game, _, err := r.contest("one", board); err != nil || game.Version != 1 {
		t.Fatalf("an open table moved to version %d, %v", game.Version, err)
	}
	view, err := r.liveView("one", board)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.liveAct("one", ActInput{Match: board, Turn: 1, Action: map[string]any{"type": "pass"}}); err == nil {
		t.Fatal("a needless pass was accepted")
	}
	if _, err := r.liveAct("one", ActInput{Match: board, Turn: 1, Action: view["legal_actions"].([]any)[0].(map[string]any)}); err != nil {
		t.Fatal(err)
	}
	if events := r.matches[board].(*Match).Events; events[1].Refusals != 1 {
		t.Fatalf("the refused move is missing from the record: %+v", events[1])
	}
}

func TestResortOpen(t *testing.T) {
	r := newResort()
	now := time.Unix(1000, 0)
	r.now = func() time.Time { return now }
	opened, err := r.open("one", "reversi")
	if err != nil {
		t.Fatal(err)
	}
	playing := opened.(View).Match.ID
	if _, err := r.join("two", playing); err != nil {
		t.Fatal(err)
	}
	for r.active() < 40 {
		if _, err := r.open("one", "reversi"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.open("two", "hearts"); err == nil {
		t.Fatal("the table limit was passed")
	}
	now = now.Add(patience)
	if _, err := r.open("two", "hearts"); err != nil {
		t.Fatalf("tables nobody joined still block others: %v", err)
	}
	if len(r.matches) != 2 || r.matches[playing] == nil {
		t.Fatalf("%d tables are left", len(r.matches))
	}
}

func TestResortLoad(t *testing.T) {
	dir := t.TempDir()
	r, _ := testArena(t, dir)
	now := time.Unix(1000, 0)
	r.now = func() time.Time { return now }
	if _, err := r.publish("ann", "trial", starter(), renamed(t, "trial")); err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for game, players := range map[string]int{"trial": 2, "reversi": 2, "hearts": 4, "ninetynine": 4} {
		opened, err := r.open("one", game)
		if err != nil {
			t.Fatal(err)
		}
		view, _ := spec.Decoded(opened)
		ids[game] = view["match"].(map[string]any)["id"].(string)
		for _, guest := range guests[1:players] {
			if _, err := r.join(guest, ids[game]); err != nil {
				t.Fatal(err)
			}
		}
	}
	unfinished, err := r.open("one", "reversi")
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)
	want := map[string]any{}
	for game, id := range ids {
		if want[game], err = r.replay(id); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.persist(); err != nil {
		t.Fatal(err)
	}
	snapshot := Listing{Games: r.listing().Games, Matches: []any{want["trial"], want["hearts"], want["ninetynine"]}}
	data, _ := json.Marshal(snapshot)
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	elsewhere := t.TempDir()
	imported, _ := testArena(t, elsewhere)
	if err := errors.Join(imported.restore(path), imported.persist()); err != nil {
		t.Fatal(err)
	}
	reopened, _ := testArena(t, elsewhere)
	if got, err := reopened.replay(ids["trial"]); err != nil || !sameJSON(got, want["trial"]) {
		t.Errorf("a restored match was not kept: %v", err)
	}
	if _, err := reopened.open("two", "trial"); err == nil {
		t.Error("a game without a spec opened a new table")
	}

	restarted, _ := testArena(t, dir)
	for game, id := range ids {
		if got, err := restarted.replay(id); err != nil || !sameJSON(got, want[game]) {
			t.Errorf("%s: the replay changed after a restart: %v", game, err)
		}
		if game == "hearts" && !sameJSON(heartsView(t, restarted, "one", id).Tricks, heartsView(t, r, "one", id).Tricks) {
			t.Error("the tricks changed after a restart")
		}
	}
	if _, err := restarted.replay(unfinished.(View).Match.ID); err == nil {
		t.Error("an unfinished table came back")
	}
	if _, err := restarted.open("two", "trial"); err != nil {
		t.Errorf("the published game is not playable: %v", err)
	}
}

func TestTurnSeed(t *testing.T) {
	if first, second := freshSeed(), freshSeed(); len(first) != 64 || first == second {
		t.Fatalf("weak seeds: %s %s", first, second)
	}
	r := newResort()
	game := r.games["hearts"]
	job := jobFor(t, game, firstLegal, firstLegal, firstLegal, firstLegal)
	pairing := Pairing{Index: 1, Seats: []int{0, 1, 2, 3}, Seed: freshSeed()}
	table, err := job.table("", game, pairing, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	view, err := job.view(game, table, pairing, 0)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(view)
	if strings.Contains(string(data), pairing.Seed) {
		t.Fatal("the view carries the match seed")
	}
	// Dealing from what a script knows must not give the real deal.
	hand := table.(*heartsTable).hand.Cards(1)
	known := strconv.Itoa(int(view["seed"].(float64)))
	for _, label := range []string{"deal", "turn", "round", "fallback"} {
		guess, err := hearts.Deal(dealt(generator(known, label)))
		if err != nil {
			t.Fatal(err)
		}
		if slices.Equal(guess.Cards(1), hand) {
			t.Fatalf("the deal follows from the turn seed through %q", label)
		}
	}
	seen := map[int]bool{}
	for seat := 1; seat <= 4; seat++ {
		for number := range 56 {
			seen[turnSeed(pairing.Seed, seat, number)] = true
		}
	}
	if len(seen) != 4*56 {
		t.Fatalf("turn seeds repeat: %d different", len(seen))
	}
}
