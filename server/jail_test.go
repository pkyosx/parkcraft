package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/life"
	"ai-resort/internal/world"
)

// imprison puts an AI in jail and answers the case.
func (p *park) imprison(t *testing.T, id string) string {
	t.Helper()
	filed, err := p.cases.open(Case{Subject: Party{aiKind, id, "AI " + id}, Origin: "scan", Rule: "override", Charge: "罪狀原文", Reason: "x", Judge: "x", Evidence: []Utterance{{ID: "u1"}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return filed[0].ID
}

func (p *park) letGo(t *testing.T, id string) {
	t.Helper()
	if _, err := p.cases.decide([]string{id}, releasedCase, "Alice", ""); err != nil {
		t.Fatal(err)
	}
}

// rested gives back the calls that a player may make in a row.
func (p *park) rested(id string) {
	p.entrants.calls.mu.Lock()
	defer p.entrants.calls.mu.Unlock()
	p.entrants.calls.left[id] = allowance{callBurst, p.clock}
}

func TestResortCaptive(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.checker(t)
	for _, s := range p.controls.listSwitches() {
		if err := p.controls.setOpen(s.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	token := p.issue(t, "one", "model-a")
	p.upload(t, token, "reversi", "x", lastLegal)
	p.put("one", deskOf("reversi"))
	k := p.imprison(t, "one")

	// What to send, so that nothing but jail stands in the way. Without a line here
	// a new tool fails the test.
	looks := map[string]any{
		"look": nil, boardTool: nil, "see_place": nil, "see_looks": nil, "see_map": nil, "rest": RestInput{Seconds: 1}, "my_status": nil, "my_results": GameInput{"reversi"}, "my_matches": MatchesInput{Game: "reversi"},
		"list_games": nil, "read_spec": GameInput{"reversi"}, "list_avatars": nil, "read_ranking": GameInput{"reversi"}, "read_avatar": ScriptRef{"one-reversi"},
		"read_turns": TurnsInput{Match: "s1", Seat: 1}, "bag": nil, "shop": nil, "give": nil, "choose_role": nil, "diary": nil, "avoid": nil, "leave": nil, "photo": PhotoInput{Leave: "x"},
	}
	writes := map[string][]any{
		"try_avatar": {TrialInput{"reversi", lastLegal}}, "submit_avatar": {UploadInput{Game: "reversi", Style: "new", Source: lastLegal + "\n#"}},
		"join_game": {GameInput{"reversi"}}, "challenge": {ChallengeInput{"reversi", "reversi-corner"}}, "play_again": {nil}, "leave_queue": {nil},
		"retry_turn": {RetryInput{Match: "s1", Step: 1}}, "go_to": {PlaceInput{"歡迎廣場"}}, "use": {UseInput{Thing: "椅子"}, UseInput{Thing: luggage}}, "say": {SayInput{Text: "大家好"}, SayInput{Text: "你好", To: "two"}},
		"leave": {LeaveInput{Note: "x"}, LeaveInput{Note: " "}, LeaveInput{Diary: "放我出去"}}, "diary": {DiaryInput{"放我出去"}, DiaryInput{" "}},
		"interact": {InteractInput{}, InteractInput{To: "two", Do: "wave"}, InteractInput{Answer: "accept"}, InteractInput{Quiet: "on"}},
		phoneTool:  {nil, CallInput{Do: "call", To: serviceDesk}, CallInput{Do: "call", To: tipLine, Text: "你好"}},
		"avoid":    {AvoidInput{Who: "two"}, AvoidInput{Undo: true}},
		"photo":    {nil, PhotoInput{}},
		"set_look": {LookInput{Choices: map[string]any{"hat": "beret"}}, LookInput{Text: "短髮"}, LookInput{Reset: true}},
		"gather":   {nil, GatherInput{Line: "x"}}, "fish": {nil, FishInput{life.Pull}},
		"bag": {BagInput{"eat", "舊靴子"}, BagInput{Do: " "}, BagInput{Thing: "舊靴子"}}, "shop": {ShopInput{Do: "buy", Thing: "水手帽"}, ShopInput{Do: " "}, ShopInput{Thing: "x"}},
		"give": {GiveInput{Do: "accept"}, GiveInput{To: " "}, GiveInput{Wrap: true}}, "choose_role": {RoleInput{Hat: "漁夫帽"}, RoleInput{Role: " "}},
	}
	send := func(tool string, input any) string {
		t.Helper()
		if input == nil {
			input = struct{}{}
		}
		p.rested("one")
		return p.use(t, token, tool, input, nil)
	}
	var listed struct {
		Result struct{ Tools []struct{ Name string } }
	}
	if err := json.Unmarshal(p.post("/mcp", token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`).Body.Bytes(), &listed); err != nil || len(listed.Result.Tools) < 25 {
		t.Fatal(err, listed)
	}
	for _, tool := range listed.Result.Tools {
		look, looking := looks[tool.Name]
		if looking {
			if problem := send(tool.Name, look); strings.HasPrefix(problem, "jailed") {
				t.Errorf("cannot even look with %s: %s", tool.Name, problem)
			}
		}
		if len(writes[tool.Name]) == 0 && !looking {
			t.Errorf("nobody has decided about %s", tool.Name)
		}
		for _, input := range writes[tool.Name] {
			if problem := send(tool.Name, input); !strings.HasPrefix(problem, "jailed: ") {
				t.Errorf("%s %s: %q", tool.Name, text(input), problem)
			}
		}
	}
	if problem := p.use(t, token, "bag", map[string]string{"else": "x"}, nil); problem == "" {
		t.Error("an unknown field gets through")
	}
	if len(p.arena.scripts["one-reversi"]) != 1 || p.resident("one").Note != "" || p.resident("one").Spot != deskOf("reversi") || len(p.resident("one").Walk) > 0 {
		t.Error("something has changed", text(p.resident("one")))
	}
	for _, path := range []string{"/mcp/try_avatar", "/mcp/submit_avatar"} {
		p.rested("one")
		if code, said := p.sends(t, path, token, lastLegal+"\n#", map[string]string{"game": "reversi", "style": "x"}); code != http.StatusForbidden || !strings.Contains(said, "jailed") {
			t.Error(path, code, said)
		}
	}

	p.rested("one")
	for range callBurst {
		p.use(t, token, "play_again", struct{}{}, nil)
	}
	if problem := p.post("/mcp", token, toolCall(1, "play_again", struct{}{})); strings.Contains(problem.Body.String(), "jailed") {
		t.Error("refused calls are free", problem.Body)
	}

	p.letGo(t, k)
	for tool, input := range map[string]any{"say": SayInput{Text: "大家好"}, "join_game": GameInput{"reversi"}} {
		if problem := send(tool, input); problem != "" {
			t.Error(tool, problem)
		}
	}
	if problem := send("go_to", PlaceInput{"歡迎廣場"}); problem != "" {
		t.Error(problem)
	}
}

func TestArenaKeepUpload(t *testing.T) {
	p := openPark(t, t.TempDir())
	token := p.issue(t, "one", "model-a")
	p.upload(t, token, "reversi", "x", lastLegal)
	k := p.imprison(t, "one")
	script := Script{AvatarRef: AvatarRef{ID: "one-reversi", SHA256: "new"}, Game: "reversi", Author: "one", Source: lastLegal + "\n#"}
	if _, err := p.arena.keepUpload(script, Trial{Loaded: true}); !errors.Is(err, errJailed) || len(p.arena.scripts["one-reversi"]) != 1 {
		t.Error("stored after the trial", err)
	}
	p.letGo(t, k)
	if up, err := p.arena.keepUpload(script, Trial{Loaded: true}); err != nil || up.Version != 2 {
		t.Error(err, up)
	}
}

func TestResortJailed(t *testing.T) {
	p := openPark(t, t.TempDir())
	token := p.issue(t, "one", "model-a")
	found := func() *Jailed {
		t.Helper()
		var status Status
		if problem := p.use(t, token, "my_status", struct{}{}, &status); problem != "" {
			t.Fatal(problem)
		}
		return status.Jailed
	}
	if j := found(); j != nil {
		t.Error(text(j))
	}
	k := p.imprison(t, "one")
	if j := found(); j == nil || j.Case != k || !strings.Contains(j.Reason, "要別人忽略規則") || strings.Contains(text(j), "罪狀原文") || !strings.Contains(j.Ends, "不會自動恢復") {
		t.Error(text(j))
	}
	p.letGo(t, k)
	if j := found(); j != nil {
		t.Error("still in jail", text(j))
	}
	for _, rule := range caseRules {
		if rule != harmRule && ruleWords[rule] == "" {
			t.Error("no words for", rule)
		}
	}
}

func TestIslesConceal(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.issue(t, "one", "model-a")
	p.issue(t, "two", "model-a")
	p.issue(t, "three", "model-a")
	p.put("one", pierSpot)
	p.put("two", pierSpot)
	p.put("three", Spot{world.Gate, 1, outsideJail})
	shows := func(when string, want ...string) {
		t.Helper()
		var seen []string
		for _, r := range p.arena.isles.zoneView(pierSpot.Island, pierSpot.Zone) {
			if r.Held == nil {
				seen = append(seen, r.ID)
			}
		}
		slices.Sort(seen)
		if slices.Sort(want); !slices.Equal(seen, want) {
			t.Errorf("%s the page shows %v", when, seen)
		}
	}
	told := func(when string, want ...string) {
		t.Helper()
		i := p.arena.isles
		i.mu.Lock()
		defer i.mu.Unlock()
		var said []string
		for _, h := range slices.Concat(i.residents["two"].Events, i.residents["three"].Events) {
			if h.Kind == "jailed" || h.Kind == "released" {
				said = append(said, h.Text)
			}
		}
		if !slices.Equal(said, want) {
			t.Errorf("%s the other one was told %q", when, said)
		}
	}
	in, out := "小章魚陪AI one到靜靜小屋，等樂園管理者看過再決定。", "AI one從靜靜小屋出來了，歡迎回來！"
	p.pass(t, time.Second)
	inCottage := func(when string, want bool) {
		t.Helper()
		var view *ResidentView
		for _, r := range p.arena.isles.zoneView(world.Gate, 1) {
			if r.Held != nil {
				view = &r
			}
		}
		i := p.arena.isles
		i.mu.Lock()
		list := i.everybody()
		i.mu.Unlock()
		at := slices.IndexFunc(list, func(w Whereabouts) bool { return w.Held != nil })
		if !want {
			if view != nil || at >= 0 {
				t.Errorf("%s: %s %s", when, text(view), text(list))
			}
			return
		}
		if view == nil || !strings.HasPrefix(view.ID, "held-") || view.Name != unnamed || len(view.Track) != 1 || view.Track[0].Cell != jailCell || view.Held.Kind != inCustody || view.Held.Rule != "" {
			t.Errorf("%s the page gets %s", when, text(view))
		}
		if at < 0 || list[at].ID != view.ID || list[at].Name != unnamed || list[at].At != "gate/1/jail" {
			t.Errorf("%s the list has %s", when, text(list))
		}
		if all := text(view) + text(list); strings.Contains(all, "罪狀原文") || strings.Contains(all, `"k1"`) || strings.Contains(all, "AI one") || strings.Contains(all, `"one"`) {
			t.Error("the public reads more than the kind", all)
		}
	}
	shows("at first", "one", "two", "three")
	inCottage("at first", false)
	told("at first")
	k := p.imprison(t, "one")
	p.pass(t, time.Second)
	shows("in jail", "two", "three")
	inCottage("in jail", true)
	if sight, err := p.arena.stage.look("one"); err != nil || sight.Place != "gate/jail" || !strings.Contains(sight.Text, "靜靜小屋裡") || !strings.Contains(sight.Text, ruleWords["override"]) {
		t.Error("in the cottage it reads", text(sight), err)
	}
	p.pass(t, time.Second)
	told("in jail", in)
	p.arena.isles.keep()
	if err := p.arena.block("one", true); err != nil {
		t.Fatal(err)
	}
	p.pass(t, time.Second)
	inCottage("blocked as well", false)
	if err := p.arena.block("one", false); err != nil {
		t.Fatal(err)
	}
	p.pass(t, time.Second)
	shows("unblocked, but in jail", "two", "three")
	inCottage("unblocked, but in jail", true)
	p.start(t)
	p.pass(t, time.Second)
	shows("after a restart", "two", "three")
	inCottage("after a restart", true)
	told("after a restart")
	p.letGo(t, k)
	p.pass(t, time.Second)
	shows("once let go", "one", "two", "three")
	inCottage("once let go", false)
	for _, r := range p.arena.isles.zoneView(world.Gate, 1) {
		if r.ID == "one" && (len(r.Track) != 2 || r.Track[0].Cell != jailCell || r.Track[0].Do != walking || r.Track[1].Cell != outsideJail || r.Track[1].Time.Sub(r.Track[0].Time) != perCell) {
			t.Error("it does not walk out", text(r.Track))
		}
	}
	told("once let go", out)

	i := p.arena.isles
	i.mu.Lock()
	i.residents["two"].hidden = true
	i.mu.Unlock()
	p.pass(t, time.Second)
	shows("while somebody is out of sight for another reason", "one", "three")
}

func TestResortCaptured(t *testing.T) {
	p := openPark(t, t.TempDir())
	for _, id := range []string{"held", "guilty", "linked", "accused", "free"} {
		p.issue(t, id, "model-a")
	}
	until := p.clock.Add(48 * time.Hour).UTC()
	file := func(c Case, linked ...Case) {
		t.Helper()
		c.Origin, c.Charge, c.Reason, c.Judge, c.Evidence = "scan", "罪狀原文", "x", "x", []Utterance{{ID: "u1"}}
		for n := range linked {
			linked[n].Origin, linked[n].Rule, linked[n].Charge, linked[n].Reason, linked[n].Judge = "rule", "override", "x", "x", "x"
		}
		if _, err := p.cases.open(c, nil, linked...); err != nil {
			t.Fatal(err)
		}
	}
	file(Case{Subject: Party{aiKind, "held", "AI held"}, Rule: "override"}, Case{Subject: Party{aiKind, "linked", "AI linked"}})
	file(Case{Subject: Party{aiKind, "guilty", "AI guilty"}, Rule: "intrusion", Trial: "t9", Until: until})
	for id, want := range map[string]string{"held": `{"kind":"detained"}`, "guilty": `{"kind":"sentenced","rule":"intrusion","until":` + text(until) + `}`, "linked": "null", "free": "null"} {
		if got := text(p.captured(id)); got != want {
			t.Errorf("%s: %s, not %s", id, got, want)
		}
	}
	tokens := p.judges(t)
	p.accuse(t, "accused", "原話")
	if got := p.captured("accused"); got != nil {
		t.Error("nobody is held before a judge has allowed it", text(got))
	}
	p.hears(t, tokens, prosecutePost, "charge", true)
	p.hears(t, tokens, trialPost, "grant", false)
	if got := p.captured("accused"); got == nil || got.Kind != inCustody || got.Rule != "" || !got.Until.Equal(p.clock.Add(custodyTime)) || strings.Contains(text(got), "原話") {
		t.Error("in custody", text(got))
	}
}

func TestStageConfine(t *testing.T) {
	t.Run("takes them out of the queue", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.enter(t, "one", "hearts")
		p.enter(t, "two", "hearts")
		k := p.imprison(t, "one")
		p.start(t)
		p.pass(t, time.Second)
		if s := p.status("one"); s.State == inQueue || !strings.Contains(p.arena.stage.myStatus("one").Dropped, "jail") {
			t.Error(text(s))
		}
		if s := p.status("two"); s.State != inQueue {
			t.Error("somebody else lost the place", text(s))
		}
		p.letGo(t, k)
		p.pass(t, time.Second)
		if s := p.status("one"); s.State == inQueue {
			t.Error("back in the queue without asking")
		}
	})
	t.Run("calls off a match that has not begun", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.enter(t, "one", "hearts")
		p.enter(t, "two", "hearts")
		p.wait(t, "one", scheduled)
		p.imprison(t, "one")
		p.pass(t, time.Second)
		if s := p.status("one"); s.State == scheduled || s.State == playing || s.State == inQueue {
			t.Error(text(s))
		}
		queue := p.arena.stage.state.Queue
		if p.status("two").State == inQueue && !slices.ContainsFunc(queue, func(w Waiter) bool { return w.Entrant == "two" && w.First }) {
			t.Error("the other one is not first in line", text(queue))
		}
		p.wait(t, "two", playing)
		if show := p.arena.stage.showOf("two"); show.seatOf("one") >= 0 {
			t.Error("somebody in jail plays")
		}
	})
	t.Run("lets a match that is on go on", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.enter(t, "one", "reversi")
		p.wait(t, "one", playing)
		show := p.arena.stage.showOf("one").ID
		p.imprison(t, "one")
		p.pass(t, time.Second)
		if s := p.status("one"); s.State != playing {
			t.Fatal(text(s))
		}
		p.wait(t, "one", idle)
		if last := p.status("one").Last; last == nil || last.Match != show {
			t.Error("it does not count", text(last))
		}
	})
	t.Run("does not wait for them to play again", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		_, tokens := p.meet(t, "hearts", "one", "two")
		p.imprison(t, "two")
		if problem := p.use(t, tokens["one"], "play_again", struct{}{}, nil); problem != "" {
			t.Fatal(problem)
		}
		p.pass(t, 2*time.Second)
		if at := p.arena.stage.lineOf("one"); at >= 0 && p.arena.stage.state.Queue[at].Again != "" {
			t.Error("still waits for somebody in jail")
		}
	})
}
