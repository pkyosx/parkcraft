package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"ai-resort/internal/world"
)

type park struct {
	*Resort
	handler http.Handler
	// site is handler without the room for tests that withRoom adds.
	site    http.Handler
	dir     string
	clock   time.Time
	retired []string
}

func openPark(t *testing.T, dir string) *park {
	t.Helper()
	p := &park{dir: dir, clock: time.Now()}
	// Many tests go on for hours and count what happens in a day, so a late evening would end theirs in the middle.
	if world.Clock(p.clock).Hour() >= 21 {
		p.clock = p.clock.Add(-12 * time.Hour)
	}
	p.start(t)
	return p
}

// start also serves as a restart: only the data folder is carried over.
func (p *park) start(t *testing.T) {
	t.Helper()
	if p.Resort != nil {
		p.arena.isles.keep()
	}
	r := newResort()
	r.now = func() time.Time { return p.clock }
	files := &store{dir: p.dir}
	r.load(files)
	r.retire(p.retired)
	if err := r.begin(files, "", 0, 0); err != nil {
		t.Fatal(err)
	}
	stopAfter(t, r.arena)
	p.Resort = r
	p.site = r.router([]Identity{{"author", "author", "token-author"}, {"player-one", "player", "token-one"}})
	p.handler = p.withRoom()
}

func (p *park) issue(t *testing.T, id, model string) string {
	t.Helper()
	// Nobody new may be called one of these.
	name := "AI " + strings.NewReplacer("reporter", "writer", "editor", "author", "police", "guard").Replace(id)
	issued, err := p.entrants.issue(IssueInput{ID: id, Name: name, Model: model, Effort: "low"})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.entrants.setSpeaks(id, true); err != nil {
		t.Fatal(err)
	}
	return issued.Token
}

// use calls a tool and reads its answer into value. It returns what went wrong.
func (p *park) use(t *testing.T, token, tool string, input, value any) string {
	t.Helper()
	arguments, _ := json.Marshal(input)
	answer := rpc(t, p.handler, token, tool, string(arguments))
	var body struct {
		Error  any `json:"error"`
		Result struct {
			IsError bool                    `json:"isError"`
			Content []struct{ Text string } `json:"content"`
			Data    json.RawMessage         `json:"structuredContent"`
		}
	}
	if err := json.Unmarshal([]byte(answer), &body); err != nil {
		t.Fatal(err, answer)
	}
	if body.Error != nil {
		return fmt.Sprint(body.Error)
	}
	if body.Result.IsError {
		return body.Result.Content[0].Text
	}
	if value != nil {
		if err := json.Unmarshal(body.Result.Data, value); err != nil {
			t.Fatal(err, answer)
		}
	}
	return ""
}

func (p *park) upload(t *testing.T, token, game, name, source string) Uploaded {
	t.Helper()
	var up Uploaded
	if problem := p.use(t, token, "submit_avatar", UploadInput{game, name, "測試", source}, &up); problem != "" || up.Version == 0 {
		t.Fatal(problem, text(up))
	}
	return up
}

const firstCards = `
def play(view):
    legal = view["legal_actions"][0]
    if legal["type"] == "pass":
        return {"type": "pass", "cards": legal["from"][:3]}
    return legal
`

const crashing = `
def play(view):
    legal = view["legal_actions"]
    if view["turn"] > 20:
        return legal[len(legal)]
    return legal[0]
`

func TestResortRouterEntrants(t *testing.T) {
	p := openPark(t, t.TempDir())
	first, second := p.issue(t, "opus-1", "model-a"), p.issue(t, "sonnet-1", "model-b")
	if got := strings.Join(toolNames(t, p.handler, first), " "); got != "avoid challenge diary gather go_to interact join_game leave leave_queue list_avatars list_games look my_matches my_results my_status play_again read_avatar read_ranking read_spec read_turns rest retry_turn say see_looks see_map see_place set_look submit_avatar try_avatar use" {
		t.Error("an entrant can use", got)
	}
	status := func(token string) int {
		req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
		req.Host = "127.0.0.1"
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, req)
		return answer.Code
	}
	expect := func(token string, want int) {
		t.Helper()
		if got := status(token); got != want {
			t.Fatalf("status %d, not %d", got, want)
		}
	}
	for _, id := range []string{"park", "next"} {
		if _, err := p.entrants.issue(IssueInput{ID: id, Name: "AI " + id, Model: "model-a", Effort: "low"}); err == nil {
			t.Error("somebody is called", id)
		}
	}
	expect("", 401)
	expect("wrong", 401)
	steward := func(tool string, input any) {
		t.Helper()
		if problem := p.use(t, "token-author", tool, input, nil); problem != "" {
			t.Fatal(tool, problem)
		}
	}
	steward("block_entrant", EntrantBlock{"opus-1", true})
	expect(first, 403)
	expect(second, 200)
	steward("set_entrance", Entrance{false})
	p.start(t)
	expect(second, 503)
	expect("token-one", 200)
	steward("set_entrance", Entrance{true})
	expect(first, 403)
	steward("block_entrant", EntrantBlock{"opus-1", false})
	expect(first, 200)
	var renewed Issued
	if problem := p.use(t, "token-author", "issue_entrant", IssueInput{ID: "opus-1", Name: "AI opus-1", Model: "model-c", Effort: "high"}, &renewed); problem != "" {
		t.Fatal(problem)
	}
	expect(first, 401)
	expect(renewed.Token, 200)
	data, err := os.ReadFile(filepath.Join(p.dir, "entrants.json"))
	if err != nil || strings.Contains(string(data), renewed.Token) || strings.Contains(string(data), second) {
		t.Fatal("a token was stored", err)
	}
	for range callBurst + 1 {
		if status(second) == 429 {
			return
		}
	}
	t.Error("no limit on calls")
}

func TestArenaEntryGame(t *testing.T) {
	p := openPark(t, t.TempDir())
	token, uploads := p.issue(t, "one", "model-a"), 0
	expect := func(when, want string) {
		t.Helper()
		uploads++
		source := fmt.Sprintf("%s\n# %d", lastLegal, uploads)
		for tool, input := range map[string]any{"try_avatar": TrialInput{ninetynineKind, source}, "submit_avatar": UploadInput{Game: ninetynineKind, Style: "x", Source: source}} {
			if problem := p.use(t, token, tool, input, nil); (want == "") != (problem == "") || !strings.Contains(problem, want) {
				t.Errorf("%s, %s: %q, not %q", when, tool, problem, want)
			}
		}
	}
	expect("early, on an island that has never been open", "")
	for _, game := range []string{armiesKind, footballKind} {
		if _, err := p.arena.entryGame(game); !errors.Is(err, errNotYet) {
			t.Error(game, "takes programs before its island opens:", err)
		}
	}

	ready := islands
	t.Cleanup(func() { islands = ready })
	islands = slices.Clone(islands)
	for i := range islands {
		islands[i].early = false
	}
	expect("on an island that has never been open", "not_open_yet: 這座島還沒開放")
	p.open(t, ninetynineKind)
	expect("on an open island", "")
	if err := p.controls.setOpen(islandSwitch+ninetynineKind, false); err != nil {
		t.Fatal(err)
	}
	expect("on an island that rests", "")
}

func TestArenaTry(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.open(t, armiesKind)
	token := p.issue(t, "opus-1", "model-a")
	for _, c := range []struct {
		game, source string
		loaded       bool
		check        func(TurnSummary) bool
	}{
		{"reversi", lastLegal, true, func(s TurnSummary) bool { return s.Turns > 0 && s.Errors == 0 && s.MeanSteps > 0 }},
		{"hearts", firstCards, true, func(s TurnSummary) bool { return s.Turns == 4*14 && s.Random == 0 }},
		{"armies", firstLegal, true, func(s TurnSummary) bool { return s.Turns > 4*5*2 && s.Errors+s.Refused+s.Random == 0 }},
		{"ninetynine", lastLegal, true, func(s TurnSummary) bool { return s.Turns > 0 && s.Errors+s.Refused+s.Random == 0 }},
		{"reversi", crashing, true, func(s TurnSummary) bool { return s.Errors > 0 && len(s.Problems) > 0 && s.Problems[0].Line == 5 }},
		{"reversi", "x = 1\ndef play(view)\n    return 1\n", false, func(s TurnSummary) bool { return len(s.Problems) == 1 && s.Problems[0].Line > 0 }},
		{"reversi", "while True:\n    pass\n", false, func(s TurnSummary) bool {
			return len(s.Problems) == 1 && s.Problems[0].Fault == "steps" && s.Turns == 0
		}},
		{"reversi", "def play(view):\n    a = view[\"legal_actions\"][0]\n    return {\"x\": a.get(\"x\"), \"y\": a.get(\"y\")}\n", true, func(s TurnSummary) bool {
			first := s.Problems[0]
			return s.Refused > 0 && first.Fault == refusedAnswer && first.Message != "" && strings.Contains(first.Answer, `"x"`) &&
				text(s.Valid) == `[{"type":"place","x":4,"y":3}]`
		}},
		{"hearts", "def play(view):\n    return {}\n", true, func(s TurnSummary) bool { return len(s.Valid) == 2 }},
		{"reversi", "def play(view):\n    return 1 <= 2 < 3\n", false, func(s TurnSummary) bool {
			return strings.Contains(s.Problems[0].Message, "write a <= b and b < c") && s.Problems[0].Line == 2
		}},
	} {
		var trial Trial
		if problem := p.use(t, token, "try_avatar", TrialInput{c.game, c.source}, &trial); problem != "" {
			t.Fatal(problem)
		}
		if trial.Loaded != c.loaded || len(trial.Matches) != map[bool]int{true: 4}[c.loaded] || !c.check(trial.Report) {
			t.Errorf("%s: %s", c.source, text(trial))
		}
	}
	if runs := p.arena.listRuns(); len(runs) != 0 || len(p.arena.scripts["opus-1-reversi"]) != 0 {
		t.Error("a trial was stored")
	}
	for _, input := range []TrialInput{{"lighthouse", lastLegal}, {"nope", lastLegal}, {"reversi", ""}, {"reversi", strings.Repeat("#", 256<<10+1)}} {
		if problem := p.use(t, token, "try_avatar", input, nil); problem == "" {
			t.Errorf("%s with %d bytes was accepted", input.Game, len(input.Source))
		}
	}
	who := p.entrants.byID["opus-1"]
	for range trialsPerDay {
		p.entrants.trials.allow("opus-1-hearts", 0, trialsPerDay)
	}
	if _, err := p.arena.try(who, TrialInput{"hearts", firstCards}); err == nil {
		t.Error("no limit on trials")
	}
}

func text(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}

func TestArenaSubmit(t *testing.T) {
	p := openPark(t, t.TempDir())
	token, other := p.issue(t, "opus-1", "model-a"), p.issue(t, "sonnet-1", "model-b")
	upload := func(token, name, source string) (Uploaded, string) {
		t.Helper()
		var up Uploaded
		problem := p.use(t, token, "submit_avatar", UploadInput{"reversi", name, "測試", source}, &up)
		return up, problem
	}
	up, problem := upload(token, "潮汐派", lastLegal)
	if problem != "" || up.Avatar != "opus-1-reversi" || up.Version != 1 {
		t.Fatal(problem, text(up))
	}
	if up, problem = upload(token, "潮汐派", "def play(view:\n"); problem != "" || up.Version != 0 || up.Trial.Loaded {
		t.Fatal("a broken program was stored", problem, text(up))
	}
	if _, problem := upload(token, "潮汐派", lastLegal); !strings.Contains(problem, "same_version: 這和第 1 版") {
		t.Error("an unchanged avatar:", problem)
	}
	if _, err := p.entrants.issue(IssueInput{ID: "opus-1", Name: "AI opus-1", Model: "model-c", Effort: "high"}); err != nil {
		t.Fatal(err)
	}
	who := p.entrants.byID["opus-1"]
	if up, err := p.arena.submit(who, UploadInput{"reversi", "潮汐派", "新打法", crashing}); err != nil || up.Version != 2 || p.arena.scripts[up.Avatar][1].Style != "新打法" {
		t.Fatal(err, text(up))
	}
	if versions := p.arena.scripts[up.Avatar]; versions[0].Name != "AI opus-1" {
		t.Error("not under its own name:", versions[0].Name)
	}
	entry := p.entry(t, "reversi", "opus-1-reversi")
	if entry.Version != 2 || entry.Model != "model-c" || entry.Effort != "high" || entry.Matches != 0 || !entry.Provisional || entry.Author != (AuthorRef{"opus-1", "AI opus-1"}) {
		t.Fatal(text(entry))
	}
	for i := range uploadsPerDay {
		_, err := p.arena.submit(who, UploadInput{"reversi", "潮汐派", "測試", fmt.Sprintf("# %d\n%s", i, firstLegal)})
		if (err == nil) != (i < uploadsPerDay-2) {
			t.Fatal(i, err)
		}
	}
	p.clock = p.clock.Add(day)
	if _, err := p.arena.submit(who, UploadInput{"reversi", "潮汐派", "測試", lastLegal}); err != nil {
		t.Fatal(err)
	}

	for tool, input := range map[string]any{"read_avatar": ScriptRef{"opus-1-reversi"}} {
		if problem := p.use(t, other, tool, input, nil); problem == "" {
			t.Errorf("%s shows another player's program", tool)
		}
		if problem := p.use(t, other, tool, ScriptRef{"reversi-search"}, nil); problem == "" {
			t.Errorf("%s shows our program", tool)
		}
	}
	for _, path := range []string{"/api/avatars", "/api/runs", "/api/ranking/reversi"} {
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", path, nil))
		if body := answer.Body.String(); answer.Code != 200 || strings.Contains(body, "def play") || strings.Contains(body, "sha256_token") {
			t.Errorf("%s: %d %.300s", path, answer.Code, body)
		}
	}
}

func TestArenaSignUps(t *testing.T) {
	p := openPark(t, t.TempDir())
	token := p.issue(t, "opus-1", "model-a")
	p.issue(t, "sonnet-1", "model-b")
	if report := p.arena.signUps(); report.Open || len(report.Entrants) != 0 {
		t.Fatal("a player without an avatar is listed", text(report))
	}
	if problem := p.use(t, token, "submit_avatar", UploadInput{"reversi", "潮汐派", "測試", lastLegal}, nil); problem != "" {
		t.Fatal(problem)
	}
	expect := func(online bool) {
		t.Helper()
		report := p.arena.signUps()
		if len(report.Entrants) != 1 || report.Entrants[0].Online != online || report.Entrants[0].Avatars[0].ID != "opus-1-reversi" {
			t.Fatal(text(report))
		}
		state := map[bool]string{true: idle, false: offline}[online]
		if got := report.Entrants[0]; got.Color != 0 || got.Status.State != state || got.Status.Island != world.Gate {
			t.Fatal(text(got))
		}
		at := slices.IndexFunc(report.Games, func(g SignedGame) bool { return g.ID == "reversi" })
		if g := report.Games[at]; g.Entrants != 1 || g.House != 4 {
			t.Fatal(text(g))
		}
	}
	expect(true)
	p.clock = p.clock.Add(onlineFor)
	expect(false)
	if problem := p.use(t, token, "read_spec", GameInput{"nope"}, nil); problem == "" {
		t.Fatal("no error")
	}
	expect(false)
	if problem := p.use(t, token, "list_games", struct{}{}, nil); problem != "" {
		t.Fatal(problem)
	}
	expect(true)
}

// The example in the guide is what a new player starts from.
func TestGuide(t *testing.T) {
	_, rest, _ := strings.Cut(string(guide()), "```python\n")
	source, _, _ := strings.Cut(rest, "```")
	p := openPark(t, t.TempDir())
	p.issue(t, "opus-1", "model-a")
	for _, game := range entryGames {
		if place, _ := islandOf(game); !place.early {
			p.open(t, game)
		}
		trial, err := p.arena.try(p.entrants.byID["opus-1"], TrialInput{game, source})
		if err != nil || !trial.Loaded || trial.Report.Random > 0 || trial.Report.Refused > 0 {
			t.Errorf("%s: %v %s", game, err, text(trial))
		}
	}
	for _, game := range entryGames {
		if row := "| `" + game + "` |"; strings.Count(string(guide()), row) != 1 {
			t.Errorf("%s needs one row in docs/games", game)
		}
	}
	expect := func(when, name string) {
		t.Helper()
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", "/AGENTS.md", nil))
		want := strings.Replace(strings.Replace(string(guide()), "| 九九 |", "| "+name+" |", 1), "{{sign_up}}", p.signUpGuide(), 1)
		want = strings.Replace(want, "{{say}}\n", sayGuide(false), 1)
		want = strings.NewReplacer("{{trip}}", "100", "{{day}}", "1000", "{{lines}}", "42").Replace(want)
		if answer.Code != 200 || answer.Body.String() != want {
			t.Error(when, answer.Code)
		}
	}
	p.open(t, armiesKind)
	p.open(t, footballKind)
	i := p.arena.isles
	if i.state.Talk.Each = 42; i.setLimits(100, 1000) != nil {
		t.Fatal("the limits were not set")
	}
	if err := p.controls.setOpen(boardSwitch, true); err != nil {
		t.Fatal(err)
	}
	expect("before the island opens", "九九（島還沒開放，現在不能報名）")
	p.open(t, "ninetynine")
	expect("while it is open", "九九")
	if err := p.controls.setOpen(islandSwitch+"ninetynine", false); err != nil {
		t.Fatal(err)
	}
	expect("while it is closed", "九九（島暫時休息，現在不能報名）")
	if err := p.controls.setOpen(pictureSwitch, false); err != nil {
		t.Fatal(err)
	}
	if page := string(p.guideNow()); strings.Contains(page, "see_place") || !strings.Contains(page, "- `look`：") || !strings.Contains(page, "`look`、`see_map`、`rest`") {
		t.Error("the guide without pictures:", page)
	}
}

func TestLoadEntrants(t *testing.T) {
	p := openPark(t, t.TempDir())
	for i := range colors + 1 {
		p.clock = p.clock.Add(time.Second)
		p.issue(t, fmt.Sprintf("ai-%d", 20-i), "model-a")
	}
	for _, e := range p.entrants.byID {
		e.Joined = 0
	}
	if err := p.entrants.save(); err != nil {
		t.Fatal(err)
	}
	expect := func() {
		t.Helper()
		for i := range colors + 1 {
			if e, _ := p.entrants.get(fmt.Sprintf("ai-%d", 20-i)); e.color() != i%colors {
				t.Errorf("%s has colour %d, not %d", e.ID, e.color(), i%colors)
			}
		}
	}
	p.start(t)
	expect()
	p.issue(t, "ai-20", "model-b")
	p.start(t)
	expect()
}

func TestAlike(t *testing.T) {
	for _, same := range [][2]string{{"角落派", "角 落派"}, {"Coral派", "ｃｏｒａｌ派"}, {"角落派", "角落派\u3164"}} {
		if !alike(same[0], same[1]) {
			t.Errorf("%q and %q look the same", same[0], same[1])
		}
	}
	if alike("角落派", "角落派二號") {
		t.Error("different names are taken for the same")
	}
}

// All players share one set of tools, so nothing may be mixed up between them.
func TestEntrantTool(t *testing.T) {
	p := openPark(t, t.TempDir())
	const players = 8
	tokens := map[string]string{}
	for n := range players {
		id := fmt.Sprintf("ai-%d", n)
		tokens[id] = p.issue(t, id, "model-"+id)
		p.upload(t, tokens[id], "reversi", "派 "+id, lastLegal)
		p.arena.isles.wake(id)
		p.put(id, Spot{"lighthouse", 1, "hammock"})
		p.arena.isles.leave(id, LeaveInput{Note: "只有 " + id + " 看得到"})
	}
	var wait sync.WaitGroup
	for id, token := range tokens {
		wait.Go(func() {
			for range 10 {
				p.entrants.calls.mu.Lock()
				p.entrants.calls.left[id] = allowance{callBurst, p.clock}
				p.entrants.calls.mu.Unlock()
				var source Script
				if problem := p.use(t, token, "read_avatar", ScriptRef{id + "-reversi"}, &source); problem != "" || source.Author != id {
					t.Error(id, problem, source.Author)
				}
				for other := range tokens {
					if other != id {
						if problem := p.use(t, token, "read_avatar", ScriptRef{other + "-reversi"}, nil); problem == "" {
							t.Error(id, "reads the program of", other)
						}
						break
					}
				}
				var found Sight
				if problem := p.use(t, token, "look", struct{}{}, &found); problem != "" {
					t.Error(id, problem)
				}
				for other := range tokens {
					if other != id && strings.Contains(found.Hello, "只有 "+other) || strings.Contains(found.Text, "AI "+id+"（") {
						t.Error(id, "is told as if it were", other, text(found))
					}
				}
				p.arena.isles.leave(id, LeaveInput{})
			}
		})
	}
	wait.Wait()
	if answer := p.post("/mcp", "not-a-token", toolCall(1, "look", struct{}{})); answer.Code != 401 {
		t.Error("a stranger gets", answer.Code)
	}
}
