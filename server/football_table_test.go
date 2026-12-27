package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/avatar"
	"ai-resort/internal/football"
)

var footballRounds = flag.Int("football-rounds", 2, "rounds of the football tournament, each with both sides for every pair")

var footballTeams = []string{"rush", "wall", "passer", "random"}

func footballJob(t *testing.T, names ...string) (*Job, Release, []loaded) {
	t.Helper()
	var sources []string
	for _, name := range names {
		source, err := builtInAvatars.ReadFile("avatars/football/" + name + ".star")
		if err != nil {
			t.Fatal(err)
		}
		sources = append(sources, string(source))
	}
	return footballPrograms(t, sources...)
}

func footballPrograms(t *testing.T, sources ...string) (*Job, Release, []loaded) {
	t.Helper()
	job := jobFor(t, newResort().games["football"], sources...)
	game, err := job.release()
	if err != nil {
		t.Fatal(err)
	}
	var players []loaded
	for i, source := range sources {
		player := loadAvatar(job.Avatars[i], source, job.Limits)
		if player.failure != nil {
			t.Fatal(job.Avatars[i].ID, player.failure)
		}
		players = append(players, player)
	}
	return job, game, players
}

func footballMatch(t *testing.T, seed string, seats ...int) (*footballTable, Log) {
	t.Helper()
	job, game, players := footballJob(t, footballTeams...)
	log := job.duel(game, players, Pairing{Index: 1, Seats: seats, Seed: seed})
	if log.Error != "" {
		t.Fatal(log.Error)
	}
	table, err := job.rebuild("", log, len(log.Steps), time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	return table.(*footballTable), log
}

func TestFootballTable(t *testing.T) {
	table, log := footballMatch(t, "a", 0, 1)

	t.Run("scripts give the same match on every machine", func(t *testing.T) {
		const want = "c24900ca13b82b24"
		if log.Hash[:16] != want {
			t.Errorf("got %s, want %s", log.Hash[:16], want)
		}
	})

	t.Run("a match is played again with the limits of its day", func(t *testing.T) {
		job, game, players := footballJob(t, footballTeams...)
		job.Limits = avatar.DefaultLimits
		old := job.duel(game, players, Pairing{Index: 1, Seats: []int{0, 1}, Seed: "a"})
		if want := "061927a6ce93710b"; old.Hash[:16] != want {
			t.Errorf("got %s, want %s", old.Hash[:16], want)
		}
	})

	t.Run("only football has fewer steps a turn", func(t *testing.T) {
		for id, game := range newResort().games {
			want := avatar.DefaultLimits
			if id == "football" {
				want.Steps = 200_000
			}
			if got := limitsOf(game); got != want {
				t.Errorf("%s: %+v, want %+v", id, got, want)
			}
		}
		job, game, players := footballJob(t, "rush", "wall")
		script := "def play(view):\n    for i in range(100000):\n        pass\n    return view['legal_actions'][0]"
		for i := range players {
			players[i] = loadAvatar(job.Avatars[i], script, job.Limits)
		}
		for i, step := range job.duel(game, players, Pairing{Index: 1, Seats: []int{0, 1}, Seed: "a"}).Steps[:2] {
			if step.Fault != avatar.OverSteps {
				t.Errorf("step %d: %q", i, step.Fault)
			}
		}
	})

	t.Run("a team is not told that the other one has answered", func(t *testing.T) {
		job, game, _ := footballJob(t, "rush", "wall")
		fresh, err := job.table("", game, Pairing{Seats: []int{0, 1}, Seed: "a"}, time.Unix(0, 0))
		if err != nil {
			t.Fatal(err)
		}
		before, _ := json.Marshal(fresh.specView(2))
		if err := fresh.act(1, actionOf(fresh.(*footballTable).game.See(0).Plain()), Turn{}, time.Unix(0, 0)); err != nil {
			t.Fatal(err)
		}
		if after, _ := json.Marshal(fresh.specView(2)); string(after) != string(before) {
			t.Errorf("the view changed from\n%s\nto\n%s", before, after)
		}
		if len(fresh.(*footballTable).record.Events) != 1 {
			t.Error("an event appeared before both teams had answered")
		}
	})

	t.Run("goals, the break and a kick into the air stay longer, and nothing else does", func(t *testing.T) {
		place, _ := islandOf("football")
		total := time.Duration(0)
		for i, pause := range table.pauses(place) {
			event, want := table.record.Events[i], place.step
			had := func(kind string) bool {
				return slices.ContainsFunc(event.Incidents, func(i football.Incident) bool { return i.Type == kind })
			}
			switch {
			case i > 0 && event.Position.Scores != table.record.Events[i-1].Position.Scores:
				want += place.rest
			case had(football.HalfTime):
				want += place.rest / 2
			case had(football.Whiff):
				want += place.rest / 5
			}
			if pause != want {
				t.Errorf("event %d stays for %v, want %v", i, pause, want)
			}
			total += pause
		}
		if total += place.intro; total < 3*time.Minute || total > 5*time.Minute {
			t.Errorf("the show takes %v", total)
		}
	})

	t.Run("no event tells more than has happened", func(t *testing.T) {
		scores := perTeam{}
		events := table.broadcast()
		for i, one := range events {
			event := one.(FootballEvent)
			for _, incident := range event.Incidents {
				team := incident.Player / football.Players
				switch incident.Type {
				case football.Goal, football.EmptyGoal:
					scores[team]++
				case football.OwnGoal:
					scores[1-team]++
				}
			}
			if event.Position.Scores != scores {
				t.Fatalf("event %d shows %v after goals for %v", i, event.Position.Scores, scores)
			}
			if last := i == len(events)-1; (event.Position.Reason != "") != last || !last && event.Position.Winners != nil {
				t.Fatalf("event %d of %d has the result %+v", i, len(events), event.Position)
			}
		}
	})

	t.Run("a refused order says why", func(t *testing.T) {
		job, game, _ := footballJob(t, "rush", "wall")
		fresh, _ := job.table("", game, Pairing{Seats: []int{0, 1}, Seed: "a"}, time.Unix(0, 0))
		for action, want := range map[string]string{
			`{"type":"orders","orders":[["stay"]]}`:                                                           "各一個指令",
			`{"type":"orders","orders":[["pass",1],["stay"],["stay"],["stay"],["stay"]]}`:                     "另一位隊友",
			`{"type":"orders","orders":[["run",5000,0],["stay"],["stay"],["stay"],["stay"]]}`:                 "球場外",
			`{"type":"orders","orders":[["run",1.5,0],["stay"],["stay"],["stay"],["stay"]]}`:                  "格式錯誤",
			`{"type":"orders","orders":[["dance"],["stay"],["stay"],["stay"],["stay"]]}`:                      "指令不存在",
			`{"type":"orders","orders":[["run",1e300,0],["stay"],["stay"],["stay"],["stay"]]}`:                "格式錯誤",
			`{"type":"orders","orders":[["run",-9223372036854775808,0],["stay"],["stay"],["stay"],["stay"]]}`: "格式錯誤",
			`{"type":"play","card":"QS"}`: "格式錯誤",
		} {
			var decoded any
			if err := json.Unmarshal([]byte(action), &decoded); err != nil {
				t.Fatal(err)
			}
			if err := fresh.check(1, decoded); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: %v, want %q", action, err, want)
			}
		}
	})

	t.Run("numbers that are none are refused", func(t *testing.T) {
		_, game, _ := footballJob(t, "rush", "wall")
		fresh, err := opened("", game, strangers(game), nil, dealt(generator("a", "deal")), time.Unix(0, 0))
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 1e300, 1 << 63} {
			action := actionOf(slices.Repeat([]football.Order{{Do: football.Stay}}, football.Players))
			if err := fresh.check(1, action); err != nil {
				t.Fatal(err)
			}
			action["orders"].([]any)[0] = []any{football.Run, n, 0}
			if fresh.check(1, action) == nil {
				t.Errorf("%v was accepted", n)
			}
		}
	})

	t.Run("orders for a broken script are legal and repeat exactly", func(t *testing.T) {
		job, game, players := footballJob(t, "rush", "wall")
		players[1] = loadAvatar(job.Avatars[1], "def play(view):\n    return 1 // 0\n", job.Limits)
		play := func() Log { return job.duel(game, players, Pairing{Index: 1, Seats: []int{0, 1}, Seed: "b"}) }
		first, second := play(), play()
		if first.Error != "" || first.Hash != second.Hash {
			t.Fatal(first.Error, first.Hash, second.Hash)
		}
		for i, step := range first.Steps {
			if step.Auto != (step.Seat == 2) {
				t.Fatalf("step %d: %+v", i, step)
			}
		}
	})

	t.Run("the words tell every goal with its score", func(t *testing.T) {
		before := perTeam{}
		for i, event := range table.record.Events {
			now := event.Position.Scores
			if told := strings.Contains(event.Text, fmt.Sprintf("現在 %d 比 %d。", now[0], now[1])); told != (now != before) {
				t.Errorf("event %d, %v after %v: %q", i, now, before, event.Text)
			}
			before = now
		}
	})

	t.Run("somebody at the side of the pitch hears what is going on", func(t *testing.T) {
		name := func(seat int) string { return []string{"猛攻隊", "鐵桶陣"}[seat-1] }
		for want, e := range map[string]FootballEvent{
			"上半場還有 45 秒，猛攻隊 1 比 0 鐵桶陣。":          {Position: FootballPosition{Half: 1, Left: 445, Scores: perTeam{1, 0}}},
			"猛攻隊 5 號射門！下半場還有 3 秒，猛攻隊 0 比 2 鐵桶陣。": {Text: "猛攻隊 5 號射門！", Position: FootballPosition{Half: 2, Left: 30, Scores: perTeam{0, 2}}},
			"球進了！現在 1 比 0。上半場還有 20 秒。":           {Text: "球進了！現在 1 比 0。", Incidents: []football.Incident{{Type: football.Goal}}, Position: FootballPosition{Half: 1, Left: 200, Scores: perTeam{1, 0}}},
			"上半場結束，0 比 1。現在是中場休息。":               {Text: "上半場結束，0 比 1。", Incidents: []football.Incident{{Type: football.HalfTime}}, Position: FootballPosition{Half: 2, Left: 900, Scores: perTeam{0, 1}}},
			"比賽結束。鐵桶陣獲勝。":                        {Text: "比賽結束。", Position: FootballPosition{Half: 2, Reason: "score", Winners: []int{2}}},
			"比賽結束。平手，大家一起慶祝。":                    {Text: "比賽結束。", Position: FootballPosition{Half: 2, Reason: "score"}},
		} {
			data, _ := json.Marshal(e)
			if got := tellFootball(data, name); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		}
		for i, event := range table.broadcast() {
			data, _ := json.Marshal(event)
			if tellFootball(data, name) == "" {
				t.Errorf("event %d has no words", i)
			}
		}
	})

	t.Run("live players cannot open a table", func(t *testing.T) {
		if _, err := newResort().open("one", "football"); err == nil {
			t.Error("a table was opened")
		}
	})
}

// A guest beside the pitch hears of football, and of nothing the viewers have not seen.
func TestIslesFootballTable(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	p.enter(t, "one", "football")
	guest := p.visit(t, "guest")
	guest("look", nil, "")
	p.wait(t, "one", playing)
	show := s.showOf("one")
	name := func(seat int) string { return show.Avatars[seat-1].shown().Name }
	halves := map[int]bool{}
	for p.status("one").State == playing {
		p.arena.isles.setLimits(1000, 1000)
		p.put("guest", p.resident("one").Spot)
		found := guest("look", nil, "")
		if found.Table == nil {
			t.Fatal("no match at the table", text(found))
		}
		seen := show.aired(p.clock.Add(-liveDelay))
		if found.Table.Steps != seen {
			t.Fatal("sees", found.Table.Steps, "steps, viewers see", seen)
		}
		if seen > 0 {
			var event FootballEvent
			if err := json.Unmarshal(show.events[seen-1], &event); err != nil {
				t.Fatal(err)
			}
			if want := tellFootball(show.events[seen-1], name); want == "" || !strings.Contains(found.Text, want) || found.Table.Board != nil {
				t.Fatalf("step %d: %s\nnot: %s", seen, found.Text, want)
			}
			halves[event.Position.Half] = true
		}
		if strings.Contains(found.Text, "執黑") || strings.Contains(found.Text, "領先") {
			t.Fatal("the words of another game:", found.Text)
		}
		p.pass(t, time.Second)
	}
	if !halves[1] || !halves[2] {
		t.Error("the match was not to be seen", halves)
	}
}

// The starter is what AIs from outside begin with, so it has to work as it is and to be
// better than orders without a plan.
func TestFootballStarter(t *testing.T) {
	answer, err := newResort().taughtSpec("足球")
	if err != nil {
		t.Fatal(err)
	}
	starter := answer.Starter
	if other, err := newResort().taughtSpec("reversi"); err != nil || other.Starter != "" {
		t.Error("the starter of another game:", err)
	}
	sources := []string{starter}
	for _, name := range footballTeams {
		source, err := builtInAvatars.ReadFile("avatars/football/" + name + ".star")
		if err != nil {
			t.Fatal(err)
		}
		sources = append(sources, string(source))
	}
	job, game, players := footballPrograms(t, sources...)
	for other, name := range footballTeams {
		won, lost, scored, let := 0, 0, 0, 0
		for round := range *footballRounds {
			for side, seats := range [][]int{{0, other + 1}, {other + 1, 0}} {
				log := job.duel(game, players, Pairing{Index: 1, Seats: seats, Seed: fmt.Sprint("starter ", round)})
				if log.Error != "" {
					t.Fatal(log.Error)
				}
				for _, step := range log.Steps {
					if seats[step.Seat-1] == 0 && (step.Fault != "" || step.Refusals > 0) {
						t.Fatalf("against %s: %+v", name, step)
					}
				}
				us, them := log.Scores[side], log.Scores[1-side]
				scored, let = scored+us, let+them
				if us > them {
					won++
				} else if us < them {
					lost++
				}
			}
		}
		t.Logf("against %s: won %d, lost %d, %d:%d", name, won, lost, scored, let)
		if name == "random" && scored <= let {
			t.Errorf("no better than orders without a plan: %d:%d", scored, let)
		}
	}
}

// TestFootballTournament guards the balance of the game. With -football-rounds 16
// and -v it prints the table for the report.
func TestFootballTournament(t *testing.T) {
	type tally struct{ wins, draws, losses, scored, let int }
	type pair struct {
		a, b                             int
		result                           tally
		matches, goalless, first, second int
		steps, most, memory              int
		incidents                        map[string]int
	}
	var pairs []*pair
	t.Run("matches", func(t *testing.T) {
		for a := range footballTeams {
			for b := a + 1; b < len(footballTeams); b++ {
				p := &pair{a: a, b: b, incidents: map[string]int{}}
				pairs = append(pairs, p)
				t.Run(footballTeams[a]+" and "+footballTeams[b], func(t *testing.T) {
					t.Parallel()
					job, game, players := footballJob(t, footballTeams...)
					for round := range *footballRounds {
						for side, seats := range [][]int{{a, b}, {b, a}} {
							log := job.duel(game, players, Pairing{Index: 1, Seats: seats, Seed: fmt.Sprint("round ", round)})
							if log.Error != "" {
								t.Fatal(log.Error)
							}
							steps := 0
							for _, step := range log.Steps {
								if step.Fault != "" || step.Refusals > 0 {
									t.Fatalf("%s: %+v", footballTeams[seats[step.Seat-1]], step)
								}
								steps += step.Usage.Steps
								p.most, p.memory = max(p.most, step.Usage.Steps), max(p.memory, step.Usage.Memory)
							}
							p.steps = max(p.steps, steps)
							table, err := job.rebuild("", log, len(log.Steps), time.Unix(0, 0))
							if err != nil {
								t.Fatal(err)
							}
							for _, event := range table.(*footballTable).record.Events {
								for _, incident := range event.Incidents {
									p.incidents[incident.Type]++
								}
							}
							p.matches++
							p.first, p.second = p.first+log.Scores[0], p.second+log.Scores[1]
							mine, theirs := log.Scores[side], log.Scores[1-side]
							p.result.scored, p.result.let = p.result.scored+mine, p.result.let+theirs
							switch {
							case mine > theirs:
								p.result.wins++
							case mine < theirs:
								p.result.losses++
							default:
								p.result.draws++
							}
							if mine+theirs == 0 {
								p.goalless++
							}
						}
					}
				})
			}
		}
	})
	matches, goals, goalless, first, second := 0, 0, 0, 0, 0
	incidents := map[string]int{}
	for _, p := range pairs {
		t.Logf("%-7s %-7s %+v goalless %d, at most %d steps a match, %d steps and %d bytes a turn",
			footballTeams[p.a], footballTeams[p.b], p.result, p.goalless, p.steps, p.most, p.memory)
		matches, goalless, goals = matches+p.matches, goalless+p.goalless, goals+p.first+p.second
		first, second = first+p.first, second+p.second
		for kind, n := range p.incidents {
			incidents[kind] += n
		}
	}
	t.Logf("%d matches, %d goals, %d goalless, %d goals on the left and %d on the right, %v", matches, goals, goalless, first, second, incidents)
	if goals < 2*matches || goals > 5*matches {
		t.Errorf("%d goals in %d matches", goals, matches)
	}
	// The yardstick hardly attacks, so only matches as they are shown count here.
	shown, dull := 0, 0
	for _, p := range pairs {
		if footballTeams[p.b] != "random" {
			shown, dull = shown+p.matches, dull+p.goalless
		}
	}
	if dull*10 > shown {
		t.Errorf("%d of %d matches between our own avatars without a goal", dull, shown)
	}
}

var footballShow = flag.String("football-show", "", "write the events of a show to this file")

func TestWriteFootballShow(t *testing.T) {
	if *footballShow == "" {
		t.Skip("run with -football-show")
	}
	job, game, players := footballJob(t, "rush", "wall")
	job.Avatars[0].Name, job.Avatars[1].Name = "猛攻隊", "鐵桶陣"
	log := job.duel(game, players, Pairing{Index: 1, Seats: []int{0, 1}, Seed: "a"})
	match, err := job.rebuild("", log, len(log.Steps), time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	table := match.(*footballTable)
	place, _ := islandOf("football")
	pauses := []int64{}
	for _, pause := range table.pauses(place) {
		pauses = append(pauses, pause.Milliseconds())
	}
	data, err := json.Marshal(map[string]any{"rules": table.record.Rules, "players": table.record.Players, "events": table.broadcast(), "pauses": pauses, "match": table.replay()})
	if err == nil {
		err = os.WriteFile(*footballShow, data, 0o644)
	}
	if err != nil {
		t.Fatal(err)
	}
}
