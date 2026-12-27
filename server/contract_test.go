package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/spec"
)

var writeExamples = flag.Bool("write-examples", false, "replace the examples in specs/ with turns from a real match")

var firstLegal = `
def play(view):
    action = view["legal_actions"][0]
    if "from" in action:
        return {"type": "pass", "cards": action["from"][-3:]}
    return action
`

var lastLegal = "def play(view):\n    return view['legal_actions'][-1]\n"

func jobFor(t *testing.T, game Release, sources ...string) *Job {
	t.Helper()
	rules, err := json.Marshal(game.Rules)
	if err != nil {
		t.Fatal(err)
	}
	job := &Job{Game: game, Rules: rules, Spec: game.Spec, Limits: limitsOf(game), Parallel: 1}
	for i, source := range sources {
		job.Sources = append(job.Sources, source)
		job.Avatars = append(job.Avatars, AvatarRef{ID: string(rune('a' + i)), Version: 1})
	}
	return job
}

func TestWriteExamples(t *testing.T) {
	if !*writeExamples {
		t.Skip("run with -write-examples")
	}
	write := func(path string, value any) {
		var out bytes.Buffer
		encoder := json.NewEncoder(&out)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(value); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) *spec.Spec {
		data, err := os.ReadFile("../specs/" + name + ".json")
		s := &spec.Spec{}
		if err == nil {
			err = json.Unmarshal(data, s)
		}
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	for _, game := range []Release{
		{ID: "lighthouse", Kind: boardKind, Rules: starter()},
		{ID: "reversi", Kind: reversiKind, Rules: reversiRules()},
		{ID: "hearts", Kind: heartsKind, Rules: heartsRules()},
		{ID: "ninetynine", Kind: ninetynineKind, Rules: ninetynineRules()},
		{ID: "armies", Kind: armiesKind, Rules: armiesRules()},
		{ID: "football", Kind: footballKind, Rules: footballRules()},
	} {
		game.Spec = read(game.ID)
		game.Spec.Examples = examplesOf(t, game)
		write("../specs/"+game.ID+".json", game.Spec)
	}

	var sample struct {
		ID    string     `json:"id"`
		Rules Rules      `json:"rules"`
		Spec  *spec.Spec `json:"spec"`
	}
	data, err := os.ReadFile("../examples/game.json")
	if err == nil {
		err = json.Unmarshal(data, &sample)
	}
	if err != nil {
		t.Fatal(err)
	}
	sample.Spec = renamed(t, sample.ID)
	sample.Spec.Title = sample.Rules.Title
	sample.Spec.Examples = examplesOf(t, Release{ID: sample.ID, Kind: boardKind, Rules: sample.Rules, Spec: sample.Spec})
	write("../examples/game.json", sample)
}

// examplesOf takes the first, a middle and the last turn of a random match.
func examplesOf(t *testing.T, game Release) []spec.Example {
	t.Helper()
	game.Version = 1
	game.Spec.Examples = nil
	_ = game.Spec.Prepare()
	rng := generator("examples", "deal")
	table, err := opened("", game, strangers(game), nil, dealt(rng), time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	var turns []spec.Example
	for number := 0; table.turnOf() > 0; number++ {
		seat := table.turnOf()
		view, err := scriptView(game, table, seat, turnSeed("examples", seat, number), limitsOf(game).Steps)
		if err != nil {
			t.Fatal(err)
		}
		action, _ := spec.Decoded(table.random(seat, rng))
		turns = append(turns, spec.Example{Input: view, Output: action})
		if err := table.act(seat, action, Turn{}, time.Unix(0, 0)); err != nil {
			t.Fatal(err)
		}
	}
	examples := []spec.Example{turns[0], turns[min(len(turns)/2, 12)], turns[len(turns)-1]}
	for i := range examples {
		examples[i].Stage = spec.Stages[i]
	}
	// Then one more for each way to write an action that is not shown yet.
	shape := func(e spec.Example) string {
		return strings.Join(slices.Sorted(maps.Keys(e.Output.(map[string]any))), " ")
	}
	for _, turn := range turns {
		if !slices.ContainsFunc(examples, func(e spec.Example) bool { return shape(e) == shape(turn) }) {
			turn.Stage = "middle"
			examples = append(examples, turn)
		}
	}
	return examples
}

func TestAudit(t *testing.T) {
	r := newResort()
	for id, game := range r.games {
		if err := audit(game); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
	broken := map[string]func(*Release, map[string]any){
		"no spec":                func(g *Release, _ map[string]any) { g.Spec = nil },
		"another game's spec":    func(g *Release, _ map[string]any) { g.Spec = r.games["hearts"].Spec },
		"missing ending example": func(_ *Release, s map[string]any) { s["examples"] = s["examples"].([]any)[:2] },
		"example output illegal": func(_ *Release, s map[string]any) {
			example(s, 0)["output"] = map[string]any{"type": "place", "x": 1, "y": 1}
		},
		"example output unknown":   func(_ *Release, s map[string]any) { example(s, 0)["output"] = "d3" },
		"example input incomplete": func(_ *Release, s map[string]any) { delete(example(s, 1)["input"].(map[string]any), "state") },
		"schema misses the real view": func(_ *Release, s map[string]any) {
			properties := s["input_schema"].(map[string]any)["properties"].(map[string]any)
			properties["turn"].(map[string]any)["maximum"] = 58
		},
		"no visibility": func(_ *Release, s map[string]any) { s["visibility"] = map[string]any{} },
		"self reference": func(_ *Release, s map[string]any) {
			s["output_schema"] = map[string]any{"type": "object", "allOf": []any{map[string]any{"$ref": "#"}}}
		},
	}
	for name, damage := range broken {
		game := r.games["reversi"]
		view, err := spec.Decoded(game.Spec)
		if err != nil {
			t.Fatal(err)
		}
		fresh := game
		damage(&fresh, view)
		if fresh.Spec == game.Spec {
			data, _ := json.Marshal(view)
			fresh.Spec, err = spec.Parse(data)
		}
		if err == nil {
			err = audit(fresh)
		}
		if err == nil {
			t.Errorf("%s: listed", name)
		} else {
			t.Logf("%s: %v", name, err)
		}
	}
}

func TestAuditSeats(t *testing.T) {
	defer delete(gameKinds, "odd")
	for _, c := range []struct{ seats, team int }{{3, 1}, {6, 1}, {2, 0}, {10, 4}, {12, 4}} {
		odd := boards
		odd.seats, odd.team = c.seats, c.team
		gameKinds["odd"] = odd
		game := newResort().games["reversi"]
		game.Kind = "odd"
		if err := audit(game); err == nil || !strings.Contains(err.Error(), "sides") && !strings.Contains(err.Error(), "teams") {
			t.Errorf("%d seats in teams of %d: %v", c.seats, c.team, err)
		}
	}
}

func TestAuditNinetynine(t *testing.T) {
	game := newResort().games[ninetynineKind]
	shown := map[string]bool{}
	for i, e := range game.Spec.Examples {
		output := e.Output.(map[string]any)
		for key := range output {
			shown[key] = true
		}
		for _, wrong := range []map[string]any{
			{"type": "play", "card": output["card"], "change": 5}, {"type": "play", "card": output["card"], "target": e.Input["you"]}, {"type": "play"},
		} {
			view, err := spec.Decoded(game.Spec)
			if err != nil {
				t.Fatal(err)
			}
			example(view, i)["output"] = wrong
			data, _ := json.Marshal(view)
			if _, err := spec.Parse(data); err == nil {
				t.Errorf("example %d was accepted with %v", i+1, wrong)
			}
		}
	}
	if !shown["change"] || !shown["target"] {
		t.Error("the examples must show how to write change and target", shown)
	}
}

func example(s map[string]any, i int) map[string]any {
	return s["examples"].([]any)[i].(map[string]any)
}

// renamed reuses the lighthouse contract for another board game.
func renamed(t *testing.T, id string) *spec.Spec {
	t.Helper()
	data, err := specFiles.ReadFile("specs/lighthouse.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := spec.Parse(bytes.ReplaceAll(data, []byte(`"lighthouse"`), []byte(strconv.Quote(id))))
	if err != nil {
		t.Fatal(err)
	}
	return s
}
