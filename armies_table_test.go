package main

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/armies"
	"ai-resort/internal/avatar"
	"ai-resort/internal/spec"
)

func captain(seat int) string { return fmt.Sprintf("captain-%d", seat) }

func seatedArmies(t *testing.T) (*Resort, *time.Time, *armiesTable) {
	t.Helper()
	r, now := newResort(), time.Unix(1000, 0)
	r.now = func() time.Time { return now }
	opened, err := r.open(captain(1), armiesKind)
	if err != nil {
		t.Fatal(err)
	}
	id := opened.(ArmiesView).Match.ID
	for seat := 2; seat <= armies.Seats; seat++ {
		if _, err := r.join(captain(seat), id); err != nil {
			t.Fatal(err)
		}
	}
	return r, &now, r.matches[id].(*armiesTable)
}

func armiesHouse(t *testing.T) (refs []AvatarRef, sources []string) {
	t.Helper()
	for _, name := range []string{"guard", "rush", "sniper"} {
		source, err := builtInAvatars.ReadFile("avatars/armies/" + name + ".star")
		if err != nil {
			t.Fatal(err)
		}
		refs, sources = append(refs, AvatarRef{ID: "armies-" + name, Name: name, Version: 1}), append(sources, string(source))
	}
	return refs, sources
}

func (t *armiesTable) enlist(test *testing.T) {
	test.Helper()
	rng := generator("enlist", "picks")
	for t.battle.Drafting() {
		seat := t.turnOf()
		if err := t.act(seat, t.random(seat, rng), Turn{}, time.Unix(1000, 0)); err != nil {
			test.Fatal(err)
		}
	}
}

func TestArmiesAct(t *testing.T) {
	_, now, table := seatedArmies(t)
	table.enlist(t)
	before := text(table.record)
	views := make([]string, armies.Seats+1)
	for seat := 1; seat <= armies.Seats; seat++ {
		views[seat] = text(table.specView(seat))
	}
	for seat := 1; seat <= armies.Seats; seat++ {
		if table.turnOf() != seat {
			t.Fatalf("seat %d is asked instead of %d", table.turnOf(), seat)
		}
		action := table.choose(seat, generator("orders", "play", seat).IntN)
		action.Signal = 100 + seat
		if err := table.act(seat, action, Turn{Refusals: 1, Rejected: []avatar.Rejection{{Action: "secret plan"}}}, *now); err != nil {
			t.Fatal(err)
		}
		if seat < armies.Seats && (text(table.record) != before || text(table.specView(seat+1)) != views[seat+1]) {
			t.Fatalf("the orders of seat %d show before the round is over", seat)
		}
	}
	for seat, want := range map[int]string{2: "[101,102,103,104,105]", 9: "[106,107,108,109,110]"} {
		if got := text(table.specView(seat)["state"].(map[string]any)["signals"]); got != want {
			t.Errorf("seat %d hears %s", seat, got)
		}
	}
	for name, value := range map[string]any{"audience": table.broadcast(), "replay": table.replay(), "spectator": table.view("visitor")} {
		if shown := text(value); strings.Contains(shown, "signals") || strings.Contains(shown, "secret plan") {
			t.Errorf("%s reads what a team keeps to itself", name)
		}
	}
	if own := text(table.view(captain(3))); strings.Count(own, "secret plan") != 1 {
		t.Error("a captain cannot read why its own orders were refused")
	}
	for seat := table.turnOf(); seat > 0; seat = table.turnOf() {
		if err := table.act(seat, table.random(seat, generator("rest", "play", seat)), Turn{}, *now); err != nil {
			t.Fatal(err)
		}
	}
	if shown := text(table.replay()); !strings.Contains(shown, "secret plan") || !strings.Contains(shown, `"signals":[101,`) {
		t.Error("the replay leaves out signals and refusals")
	}
	scores, winners := table.standing()
	p := table.record.Position
	if len(scores) != armies.Seats || scores[0] != p.Points[0] || scores[9] != p.Points[1] || p.Points[0] != p.Points[1] && len(winners) != armies.TeamSize {
		t.Error(scores, winners, p.Points)
	}
}

func TestArmiesCheck(t *testing.T) {
	_, _, table := seatedArmies(t)
	try := func(seat int, action, reason string) {
		t.Helper()
		var given any
		if err := json.Unmarshal([]byte(action), &given); err != nil {
			t.Fatal(err)
		}
		err := judge(table.release, table, seat)(given)
		if (err == nil) != (reason == "") || err != nil && !strings.Contains(err.Error(), reason) {
			t.Errorf("%s: %v", action, err)
		}
	}
	try(1, `{"type":"pick","kind":"shark"}`, "")
	try(1, `{"type":"pick","kind":"whale"}`, "沒有這種")
	try(1, `{"type":"move","orders":[]}`, "先選")
	try(1, `{"type":"pick","kind":"shark","orders":[]}`, "格式")
	try(2, `{"type":"pick","kind":"shark"}`, "還沒輪到")
	table.enlist(t)
	u := table.battle.Units[0]
	at := func(x, y int) string {
		return fmt.Sprintf(`{"type":"move","orders":[{"unit":1,"x":%d,"y":%d}]}`, x, y)
	}
	try(1, `{"type":"move","orders":[]}`, "")
	try(1, at(u.X+1, u.Y), "")
	try(1, at(u.X+9, u.Y), "走不到")
	try(1, at(u.X, 0), "走出")
	try(1, `{"type":"move","orders":[],"signal":999}`, "")
	try(1, `{"type":"move","orders":[],"signal":1000}`, "暗號")
	try(1, `{"type":"move"}`, "格式")
	try(1, `{"type":"pick","kind":"shark"}`, "結束")
	try(1, `{"type":"move","orders":"all"}`, "格式")
	try(1, `{"type":"move","free":true}`, "格式")
	try(1, `{"type":"move","orders":[{"unit":1,"x":4.5,"y":2}]}`, "格式")
	try(1, `{"type":"move","orders":[{"unit":1,"x":1e300,"y":2}]}`, "格式")
	try(1, `{"type":"move","orders":[{"unit":1,"x":9007199254740991,"y":2}]}`, "走出")
	try(1, `{"type":"move","orders":[{"unit":11,"x":4,"y":2}]}`, "編號")
	try(1, `{"type":"move","orders":[{"unit":1,"seat":2,"x":4,"y":2}]}`, "格式")
	try(1, `{"type":"move","orders":[{"unit":1,"x":4,"y":2},{"unit":1,"x":4,"y":1}]}`, "重複")
}

func TestArmiesExpire(t *testing.T) {
	r, now, table := seatedArmies(t)
	if _, err := r.liveAct(captain(1), ActInput{Match: table.record.ID, Turn: 1, Action: map[string]any{"type": "pick", "kind": "shark"}}); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(time.Hour)
	r.listing()
	p := table.record.Position
	if !table.done() || len(p.Timeouts) != armies.Seats {
		t.Fatal(text(p))
	}
	for i, event := range table.record.Events {
		if event.At.After(*now) || event.Action == "round" && len(event.Turns) == 0 || i > 1 && event.Action == "pick" && event.Fault != outOfTime {
			t.Fatal(i, text(event))
		}
	}
}

// Every house script must finish a battle without a fault, both in teams of its
// own and mixed with the others, and a show must stay under ten minutes.
func TestArmiesHouse(t *testing.T) {
	game := newResort().games[armiesKind]
	refs, sources := armiesHouse(t)
	job := jobFor(t, game, sources...)
	job.Avatars = refs
	var players []loaded
	for i, source := range sources {
		players = append(players, loadAvatar(refs[i], source, job.Limits))
	}
	place, _ := islandOf(armiesKind)
	for i, seats := range [][]int{{0, 0, 0, 0, 0, 1, 1, 1, 1, 1}, {2, 1, 0, 2, 1, 0, 2, 1, 0, 2}} {
		pairing := Pairing{Index: 1, Seats: seats, Seed: fmt.Sprint("house", i)}
		log := job.duel(game, players, pairing)
		if log.Error != "" {
			t.Fatal(log.Error)
		}
		for _, step := range log.Steps {
			if step.Fault != "" || step.Refusals > 0 || step.Auto {
				t.Fatalf("seat %d: %s", step.Seat, text(step))
			}
		}
		table, err := job.rebuild("m", log, len(log.Steps), time.Unix(0, 0))
		if err != nil {
			t.Fatal(err)
		}
		scores, _ := table.standing()
		if !slices.Equal(scores, log.Scores) {
			t.Error("a rebuilt battle ends differently", scores, log.Scores)
		}
		times := place.offsets(table.pauses(place))
		if length := times[len(times)-1]; length > 9*time.Minute {
			t.Error("the show takes", length)
		}
	}
	longest := pickStep*time.Duration(len(armies.Turns)) + place.intro + armies.Rounds*(place.step+place.rest)
	if longest > 9*time.Minute {
		t.Error("a show can take", longest)
	}
}

// One script that uses up its whole allowance in every seat is the most a round can cost.
func BenchmarkArmies(b *testing.B) {
	game := newResort().games[armiesKind]
	rules, _ := json.Marshal(game.Rules)
	for name, source := range map[string]string{
		"full allowance": "def play(view):\n    submit(view['legal_actions'][0])\n    while True:\n        pass\n",
		"no work":        "def play(view):\n    return view['legal_actions'][0]\n",
	} {
		b.Run(name, func(b *testing.B) {
			job := &Job{Game: game, Rules: rules, Spec: game.Spec, Limits: avatar.DefaultLimits, Avatars: []AvatarRef{{ID: "a", Version: 1}}}
			players := []loaded{loadAvatar(job.Avatars[0], source, job.Limits)}
			for b.Loop() {
				log := job.duel(game, players, Pairing{Seats: make([]int, armies.Seats), Seed: "bench"})
				if log.Error != "" {
					b.Fatal(log.Error)
				}
			}
		})
	}
}

func TestArmiesSpecView(t *testing.T) {
	_, _, table := seatedArmies(t)
	table.enlist(t)
	view, err := spec.Decoded(table.specView(7))
	if err != nil {
		t.Fatal(err)
	}
	state := view["state"].(map[string]any)
	if len(state["units"].([]any)) != 100 || len(state["reach"].([]any)) != armies.Units {
		t.Error("characters are missing")
	}
	for _, r := range state["reach"].([]any) {
		reach := r.(map[string]any)
		for _, cell := range reach["cells"].([]any) {
			xy := cell.([]any)
			action := map[string]any{"type": "move", "orders": []any{map[string]any{"unit": reach["unit"], "x": xy[0], "y": xy[1]}}}
			if err := table.check(7, action); err != nil {
				t.Fatalf("%v is offered but refused: %v", action, err)
			}
		}
	}
}

// Teams win and lose together, and the rating must not hold that against anybody.
func TestBoardAddTeams(t *testing.T) {
	place, _ := islandOf(armiesKind)
	b := newBoard(place)
	show := &Show{ID: "s1", Game: Release{ID: armiesKind}, Scores: slices.Concat(slices.Repeat([]int{40}, 5), slices.Repeat([]int{20}, 5)), Winners: []int{1, 2, 3, 4, 5}, Faults: make([]int, armies.Seats)}
	for seat := range armies.Seats {
		show.Avatars = append(show.Avatars, AvatarRef{ID: captain(seat + 1), Version: 1, Author: AuthorRef{ID: captain(seat + 1)}})
	}
	b.add(show)
	for seat, ref := range show.Avatars {
		tally := b.of(ref)
		if won := seat < armies.TeamSize; won != (tally.rating > startRating) || len(tally.opponents) != armies.TeamSize || tally.opponents[captain(seat/5*5+1)] != nil {
			t.Errorf("seat %d: rating %.0f against %d opponents", seat+1, tally.rating, len(tally.opponents))
		}
	}
}

// Our own scripts can sit in several places. Nobody gains or loses more by it.
func TestBoardAddHelpers(t *testing.T) {
	place, _ := islandOf(armiesKind)
	rate := func(helpers ...string) *tally {
		b := newBoard(place)
		show := &Show{ID: "s1", Game: Release{ID: armiesKind}, Scores: slices.Concat(slices.Repeat([]int{40}, 5), slices.Repeat([]int{20}, 5)), Winners: []int{1, 2, 3, 4, 5}, Faults: make([]int, armies.Seats)}
		show.Avatars = []AvatarRef{{ID: "one", Version: 1, Author: AuthorRef{ID: "one"}}}
		for seat := 1; seat < armies.Seats; seat++ {
			show.Avatars = append(show.Avatars, AvatarRef{ID: helpers[seat%len(helpers)], Version: 1, House: true})
		}
		b.add(show)
		for _, id := range helpers {
			if own := b.of(AvatarRef{ID: id, House: true}); own.rating != startRating {
				t.Errorf("the rating of %s moved to %v", id, own.rating)
			}
		}
		return b.of(show.Avatars[0])
	}
	same, different := rate("a"), rate("a", "b", "c", "d", "e", "f", "g", "h", "i")
	if math.Abs(same.rating-different.rating) > 1e-9 || math.Abs(same.doubt-different.doubt) > 1e-9 || same.rating <= startRating {
		t.Error(same.strength, different.strength)
	}
}

func TestRunTallyTeams(t *testing.T) {
	game := newResort().games[armiesKind]
	refs, _ := armiesHouse(t)
	run := &Run{Game: game, Avatars: refs[:2], Rounds: 1, Seed: "tally"}
	pairings, err := run.pairings()
	if err != nil || len(pairings) != 2 {
		t.Fatal(err, len(pairings))
	}
	var logs []Log
	for i, pairing := range pairings {
		first, second := pairing.Seats[0], pairing.Seats[9]
		if first == second || first != i || !slices.Equal(pairing.Seats, lined(game, []int{first, second})) {
			t.Fatal(pairing.Seats)
		}
		// The first script wins from either side.
		log := Log{Pairing: pairing, Scores: slices.Repeat([]int{30}, armies.Seats), Winners: []int{1, 2, 3, 4, 5}}
		if first == 1 {
			log.Winners = []int{6, 7, 8, 9, 10}
		}
		logs = append(logs, log)
	}
	result := run.tally(logs)
	if s := result.Standings[0]; s.ID != refs[0].ID || s.Matches != 2 || s.Wins != 2 || s.WinRate != 1 {
		t.Error(text(result.Standings))
	}
	if p := result.Pairs; len(p) != 1 || p[0].Wins != 2 || p[0].Losses != 0 {
		t.Error(text(p))
	}
}

func TestTellArmies(t *testing.T) {
	at := func(points [2]int, team int, reason string) ArmiesEvent {
		return ArmiesEvent{Action: "round", Round: &armies.Round{Number: 30}, Position: ArmiesPosition{Points: points, Team: team, Reason: reason}}
	}
	for want, event := range map[string]ArmiesEvent{
		"兩隊正在輪流選角色。":                  {Action: "pick"},
		"第 30 回合剛打完，珊瑚隊 7 分，海浪隊 9 分。": at([2]int{7, 9}, 0, ""),
		"比賽結束，海浪隊獲勝。珊瑚隊 7 分，海浪隊 9 分。": at([2]int{7, 9}, 2, "score"),
		"比賽結束，兩隊平手。珊瑚隊 9 分，海浪隊 9 分。":  at([2]int{9, 9}, 0, "score"),
	} {
		data, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		if got := tellArmies(data, nil); got != want {
			t.Errorf("%q, not %q", got, want)
		}
	}
}
