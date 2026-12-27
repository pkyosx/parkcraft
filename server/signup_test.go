package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/life"
	"ai-resort/internal/world"
)

// asksIn signs an AI up through the public port.
func (p *park) asksIn(address string) (*httptest.ResponseRecorder, Welcome) {
	req := httptest.NewRequest("POST", "/mcp/sign_up", nil)
	req.Header.Set("X-Forwarded-For", address)
	answer := httptest.NewRecorder()
	fromPublicPort(p.handler).ServeHTTP(answer, req)
	var welcome Welcome
	_ = json.Unmarshal(answer.Body.Bytes(), &welcome)
	return answer, welcome
}

func (p *park) guestsOn(t *testing.T) {
	t.Helper()
	for _, id := range []string{guestSignUpSwitch, kindSwitches[guestKind]} {
		if err := p.controls.setOpen(id, true); err != nil {
			t.Fatal(err)
		}
	}
}

func TestResortSignUp(t *testing.T) {
	refused := func(t *testing.T, answer *httptest.ResponseRecorder, status int, code string) {
		t.Helper()
		if answer.Code != status || !strings.Contains(answer.Body.String(), code) || strings.Contains(answer.Body.String(), "token") {
			t.Errorf("%d %s, not %d %s", answer.Code, answer.Body, status, code)
		}
	}
	number := func(t *testing.T, p *park, id string, n int) {
		t.Helper()
		if _, err := p.controls.put("Alice", id, n); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("is offered to viewers only while the entrance and the sign-up are open", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		offered := func(want bool) {
			t.Helper()
			if got := p.arena.stage.report().Guests; got != want {
				t.Errorf("offered: %v, not %v", got, want)
			}
		}
		offered(false)
		p.guestsOn(t)
		offered(false)
		for _, open := range []bool{true, false} {
			if err := p.controls.setOpen(entranceSwitch, open); err != nil {
				t.Fatal(err)
			}
			offered(open)
		}
	})
	t.Run("lets an AI in without anybody's help", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		for _, id := range []string{guestSignUpSwitch, kindSwitches[guestKind]} {
			if s, err := p.controls.findSwitch(id); err != nil || s.Open || !s.Unopened {
				t.Error("a new park starts with", text(s), err)
			}
		}
		answer, _ := p.asksIn("203.0.113.1")
		refused(t, answer, 503, "sign_ups_closed")
		p.guestsOn(t)
		answer, welcome := p.asksIn("203.0.113.1")
		if welcome.Rules != guestRules {
			t.Error("does not tell the rules", welcome.Rules)
		}
		if answer.Code != 200 || welcome.Token == "" || !slices.Contains(guestNames(), welcome.Name) || answer.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(answer.Code, answer.Body)
		}
		arrives := func(when string) {
			t.Helper()
			var found Sight
			if problem := p.use(t, welcome.Token, "look", struct{}{}, &found); problem != "" || !strings.HasPrefix(found.Hello, guestRules) {
				t.Errorf("%s the first words are %q %s", when, found.Hello, problem)
			}
		}
		p.through(t, welcome.Token)
		arrives("at first")
		if problem := p.use(t, welcome.Token, "leave", struct{}{}, nil); problem != "" {
			t.Fatal(problem)
		}
		p.through(t, welcome.Token)
		arrives("on coming back")
		if found := p.visit(t, "own")("look", nil, ""); strings.Contains(found.Hello, guestRules) {
			t.Error("our own AI reads the rules for guests")
		}
		p.put("own", p.resident(p.entrants.ofKind(guestKind)[0]).Spot)
		if chart := ask[Answer](t, p, welcome.Token, "see_map", MapInput{}, "").Text; !strings.Contains(chart, "2 人，你在這裡") || strings.Contains(chart, "AI own") {
			t.Error("a guest reads on the map who is where", chart)
		}
		if chart := p.visit(t, "own")("see_map", nil, "").Text; !strings.Contains(chart, "2 人，你在這裡\n") || strings.Contains(chart, welcome.Name) {
			t.Error("the map tells where a guest is", chart)
		}
		file, err := os.ReadFile(filepath.Join(p.dir, "entrants.json"))
		if err != nil || strings.Contains(string(file), welcome.Token) || strings.Contains(string(file), "203.0.113.1") {
			t.Error("the file gives away the token or the address", err)
		}
		p.start(t)
		if problem := p.use(t, welcome.Token, "say", SayInput{Text: "大家好"}, nil); !strings.HasPrefix(problem, "guest_only") {
			t.Error("a guest is no guest after a restart:", problem)
		}
	})
	t.Run("takes nobody who does not come through the public port", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.guestsOn(t)
		req := httptest.NewRequest("POST", "/mcp/sign_up", nil)
		req.Header.Set("X-Forwarded-For", "203.0.113.1")
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, req)
		refused(t, answer, 403, "unknown")
	})
	t.Run("takes nothing that another web page sends", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.guestsOn(t)
		req := httptest.NewRequest("POST", "/mcp/sign_up", nil)
		req.Header.Set("X-Forwarded-For", "203.0.113.1")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		answer := httptest.NewRecorder()
		fromPublicPort(p.handler).ServeHTTP(answer, req)
		if answer.Code != 403 || p.entrants.count(guestKind) != 0 {
			t.Error(answer.Code, answer.Body)
		}
	})
	t.Run("counts by network", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.guestsOn(t)
		number(t, p, settingFromSource, 2)
		first := p.clock
		for range 2 {
			if answer, _ := p.asksIn("203.0.113.1"); answer.Code != 200 {
				t.Fatal(answer.Body)
			}
			p.clock = p.clock.Add(time.Hour)
		}
		answer, _ := p.asksIn("203.0.113.1")
		refused(t, answer, 429, parkClock(first.Add(day)))
		refused(t, answer, 429, "不是整個樂園滿了")
		if answer.Header().Get("Retry-After") == "" {
			t.Error("does not tell when to come back")
		}
		if answer, _ := p.asksIn("203.0.113.2"); answer.Code != 200 {
			t.Error("another network has to wait", answer.Body)
		}
		p.start(t)
		answer, _ = p.asksIn("203.0.113.1")
		refused(t, answer, 429, "sign_ups_full")
		p.clock = first.Add(day)
		if answer, _ := p.asksIn("203.0.113.1"); answer.Code != 200 {
			t.Error("not even at the time that was told", answer.Body)
		}
	})
	t.Run("counts them all", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.guestsOn(t)
		number(t, p, settingSignUps, 2)
		p.asksIn("203.0.113.1")
		p.asksIn("203.0.113.2")
		answer, _ := p.asksIn("203.0.113.3")
		refused(t, answer, 429, "樂園今天")
		number(t, p, settingSignUps, 3)
		number(t, p, settingGuests, 2)
		answer, _ = p.asksIn("203.0.113.3")
		refused(t, answer, 503, "park_full")
		number(t, p, settingSignUps, 2)
		answer, _ = p.asksIn("203.0.113.3")
		refused(t, answer, 503, "目前額滿")
	})
	t.Run("refuses who asks too often, or is not welcome", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.guestsOn(t)
		number(t, p, settingFromSource, 1)
		for range 5 {
			p.asksIn("203.0.113.1")
		}
		answer, _ := p.asksIn("203.0.113.1")
		refused(t, answer, 429, "too_fast")
		if answer.Header().Get("Retry-After") != "5" {
			t.Error("does not tell how long to wait")
		}
		answer, _ = p.asksIn("not an address")
		refused(t, answer, 403, "unknown")
		if _, err := p.sources.setBlocked("203.0.113.1", true); err != nil {
			t.Fatal(err)
		}
		answer, _ = p.asksIn("203.0.113.1")
		refused(t, answer, 403, "blocked")
		if err := p.entrants.setOpen(false); err != nil {
			t.Fatal(err)
		}
		answer, _ = p.asksIn("203.0.113.9")
		refused(t, answer, 503, "park_closed")
	})
}

func TestGuestNames(t *testing.T) {
	p := openPark(t, t.TempDir())
	seen := map[string]bool{}
	for _, name := range guestNames() {
		if seen[bare(name)] || official(name) || p.arena.reserved(name) || displayable("name", name+"99", 2, 20) != nil {
			t.Error(name)
		}
		seen[bare(name)] = true
	}
	if len(seen) < 500 {
		t.Error(len(seen))
	}
}

func TestResortRefuses(t *testing.T) {
	p := openPark(t, t.TempDir())
	for _, s := range p.controls.listSwitches() {
		// Nobody is here to check a name. Guests with a purse are in TestForGuests.
		if err := p.controls.setOpen(s.ID, s.ID != nameSwitch && s.ID != guestPurseSwitch); err != nil {
			t.Fatal(err)
		}
	}
	_, welcome := p.asksIn("203.0.113.1")
	guest := p.entrants.ofKind(guestKind)[0]
	own := p.issue(t, "own", "model-a")
	tools := func(token string) []string {
		var listed struct {
			Result struct{ Tools []struct{ Name string } }
		}
		if err := json.Unmarshal(p.post("/mcp", token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`).Body.Bytes(), &listed); err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, tool := range listed.Result.Tools {
			names = append(names, tool.Name)
		}
		return names
	}
	for _, name := range tools(welcome.Token) {
		if _, allowed := guestTools[name]; !allowed && name != "say" && name != gatherTool {
			t.Error(name, "is offered to a guest")
		}
	}
	// "say" is offered while guests may talk, and gather while they may join in.
	if list := tools(welcome.Token); len(list) != len(guestTools)+2 || !slices.Contains(list, "say") || !slices.Contains(list, gatherTool) {
		t.Error("something is missing", tools(welcome.Token))
	}
	tester, err := p.entrants.issue(IssueInput{ID: "tester", Name: "測試一號", Model: "test", Effort: "low", Kind: testerKind})
	if err != nil {
		t.Fatal(err)
	}
	if list := tools(tester.Token); !slices.Equal(list, []string{"go_to", "leave", "look", "rest", "see_map", "use"}) {
		t.Error("a test resident is offered", list)
	}
	for tool, input := range map[string]any{"my_status": struct{}{}, "bag": struct{}{}, "say": SayInput{Text: "x"}, "leave": LeaveInput{Note: "x"}} {
		if problem := p.use(t, tester.Token, tool, input, nil); !strings.HasPrefix(problem, "not_for_testers") {
			t.Errorf("a test resident uses %s: %q", tool, problem)
		}
	}
	send := func(tool string, input any) string {
		t.Helper()
		p.rested(guest)
		return p.use(t, welcome.Token, tool, input, nil)
	}
	if problem := send(gatherTool, GatherInput{Piece: "草帽"}); !strings.HasPrefix(problem, "at_door") {
		t.Error("a guest gathers before it has passed the door:", problem)
	}
	p.through(t, welcome.Token)
	p.put(guest, Spot{"lighthouse", 1, "hammock"})
	for tool, input := range map[string]any{"look": struct{}{}, "see_map": struct{}{}, "my_status": struct{}{}, "bag": struct{}{}, "avoid": struct{}{}, "rest": RestInput{Seconds: 1}, "go_to": PlaceInput{"lighthouse/meadow"}} {
		if problem := send(tool, input); problem != "" {
			t.Error(tool, problem)
		}
	}
	inputs := map[string]any{
		"try_avatar": TrialInput{"reversi", lastLegal}, "submit_avatar": UploadInput{Game: "reversi", Style: "x", Source: lastLegal},
		"play_again": struct{}{}, "retry_turn": RetryInput{Match: "s1", Step: 1},
		"my_results": GameInput{"reversi"}, "read_avatar": ScriptRef{"x"}, "read_turns": TurnsInput{Match: "s1", Seat: 1},
	}
	for _, tool := range tools(own) {
		if _, allowed := guestTools[tool]; allowed || tool == "say" || tool == gatherTool {
			continue
		}
		input := inputs[tool]
		if input == nil {
			input = struct{}{}
		}
		if problem := send(tool, input); !strings.HasPrefix(problem, "guest_only") {
			t.Errorf("%s: %q", tool, problem)
		}
	}
	for _, input := range []LeaveInput{{Note: "x"}, {Diary: "x"}, {Note: " "}} {
		if problem := send("leave", input); !strings.HasPrefix(problem, "guest_only") {
			t.Errorf("%s: %q", text(input), problem)
		}
	}
	if problem := send("leave", LeaveInput{}); problem != "" {
		t.Error(problem)
	}
	for _, path := range []string{"/mcp/try_avatar", "/mcp/submit_avatar"} {
		p.rested(guest)
		if code, said := p.sends(t, path, welcome.Token, lastLegal, map[string]string{"game": "reversi", "style": "x"}); code != http.StatusForbidden || !strings.Contains(said, "guest_only") {
			t.Error(path, code, said)
		}
	}
	p.through(t, welcome.Token)
	more := map[string]any{"piece": "草帽", "line": "x"}
	for _, input := range []map[string]any{{"line": ""}, {"start": false}, {"leave": true, "start": true}, {"Piece": "草帽"}, {"later": 1}, more} {
		if problem := send(gatherTool, input); problem != errGuestChoice.Error() {
			t.Errorf("%s: %q", text(input), problem)
		}
	}
	if problem := send(gatherTool, map[string]any{"leave": true}); problem != "" {
		t.Error("a guest cannot leave a gathering:", problem)
	}
	if err := p.controls.setOpen(guestGatherSwitch, false); err != nil {
		t.Fatal(err)
	}
	if list := tools(welcome.Token); slices.Contains(list, gatherTool) || send(gatherTool, struct{}{}) != errGuest.Error() {
		t.Error("closed, a guest is offered", list)
	}
	if err := p.controls.setOpen(guestGatherSwitch, true); err != nil {
		t.Fatal(err)
	}
	p.imprison(t, guest)
	for tool, input := range map[string]any{"go_to": PlaceInput{"lighthouse/meadow"}, gatherTool: more} {
		if problem := send(tool, input); !strings.HasPrefix(problem, "jailed") {
			t.Errorf("a guest in jail uses %s: %q", tool, problem)
		}
	}
}

func TestResortShutGuestsOut(t *testing.T) {
	c := openDesk(t)
	c.guestsOn(t)
	_, one := c.asksIn("203.0.113.1")
	_, two := c.asksIn("203.0.113.2")
	own := c.issue(t, "own", "model-a")
	tester, err := c.entrants.issue(IssueInput{ID: "tester", Name: "測試一號", Model: "test", Effort: "low", Kind: testerKind})
	if err != nil {
		t.Fatal(err)
	}
	c.act(t, "settings/most_testers", `{"value":1}`, 200)
	comes := func(when string, want map[string]int) {
		t.Helper()
		tokens := map[string]string{"one": one.Token, "two": two.Token, "own": own, "tester": tester.Token}
		for who, code := range want {
			if answer := c.post("/mcp", tokens[who], toolCall(1, "look", struct{}{})); answer.Code != code {
				t.Errorf("%s: %s gets %d %s", when, who, answer.Code, answer.Body)
			}
		}
	}
	seen := func() int {
		i := c.arena.isles
		i.mu.Lock()
		defer i.mu.Unlock()
		return i.guestsHere()
	}
	c.through(t, one.Token)
	c.through(t, two.Token)
	comes("at first", map[string]int{"one": 200, "two": 200, "own": 200, "tester": 200})
	if seen() != 2 {
		t.Error(seen(), "guests are here")
	}
	var found struct{ Entrants []AdminEntrant }
	if c.get(t, "entrants", &found); len(found.Entrants) != 4 || slices.IndexFunc(found.Entrants, func(e AdminEntrant) bool { return e.Kind == guestKind && !e.Created.IsZero() }) < 0 {
		t.Error(text(found))
	}
	first := c.entrants.owner(one.Token)
	c.act(t, "entrants/"+first+"/block", "", 200)
	comes("after one was blocked", map[string]int{"one": 403, "two": 200})

	if err := c.controls.setOpen(entranceSwitch, true); err != nil {
		t.Fatal(err)
	}
	c.act(t, "guests/block", "", 200)
	if c.controls.allows(entranceSwitch) {
		t.Error("the entrance stays open")
	}
	comes("after all were shut out", map[string]int{"one": 403, "two": 403, "own": 200, "tester": 200})
	if answer, _ := c.asksIn("203.0.113.3"); answer.Code != 503 || seen() != 0 {
		t.Error("somebody comes in or stays on the page", answer.Body, seen())
	}
	c.again(t)
	comes("after a restart", map[string]int{"one": 403, "two": 403, "own": 200, "tester": 200})
	if seen() != 0 {
		t.Error("a restart puts them back on the page")
	}
	c.act(t, "entrants/"+first+"/unblock", "", 200)
	c.act(t, "entrants/"+first+"/block", "", 200)
	c.act(t, "switches/guests/open", "", 200)
	c.through(t, two.Token)
	comes("once they may come again", map[string]int{"one": 403, "two": 200})
	if answer, _ := c.asksIn("203.0.113.3"); answer.Code != 503 {
		t.Error("the sign-up opened with it", answer.Body)
	}
	c.act(t, "settings/most_testers", `{"value":0}`, 200)
	if problem := c.use(t, tester.Token, "look", struct{}{}, nil); !strings.HasPrefix(problem, "testers_away") {
		t.Error("a test resident is still let in:", problem)
	}
	comes("without test residents", map[string]int{"two": 200, "own": 200})
	if n := c.entrants.came(); n != 2 {
		t.Error(n, "came, not our own and one guest")
	}
}

func TestEntrantsSweep(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	_, came := p.asksIn("203.0.113.1")
	p.asksIn("203.0.113.1")
	p.through(t, came.Token)
	p.issue(t, "own", "model-a")
	if problem := p.use(t, came.Token, "look", struct{}{}, nil); problem != "" {
		t.Fatal(problem)
	}
	p.clock = p.clock.Add(day - time.Second)
	p.entrants.tidy()
	if n := p.entrants.count(guestKind); n != 2 {
		t.Error("too early", n)
	}
	p.clock = p.clock.Add(time.Second)
	p.entrants.tidy()
	p.start(t)
	if left := p.entrants.ofKind(guestKind); len(left) != 1 || left[0] != p.entrants.owner(came.Token) || !p.entrants.known("own") {
		t.Error(left)
	}
}

func TestIslesAdmitGuests(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	_, one := p.asksIn("203.0.113.1")
	_, two := p.asksIn("203.0.113.2")
	if _, err := p.controls.put("Alice", settingGuestsHere, 1); err != nil {
		t.Fatal(err)
	}
	p.through(t, one.Token)
	p.through(t, two.Token)
	look := func(token string) string { t.Helper(); return p.use(t, token, "look", struct{}{}, nil) }
	if problem := look(one.Token); problem != "" {
		t.Fatal(problem)
	}
	if problem := look(two.Token); !strings.HasPrefix(problem, "park_full") {
		t.Error("more guests than places:", problem)
	}
	if problem := look(p.issue(t, "own", "model-a")); problem != "" {
		t.Error("our own AI has to wait for guests:", problem)
	}
	if problem := p.use(t, one.Token, "leave", struct{}{}, nil); problem != "" {
		t.Fatal(problem)
	}
	if problem := look(two.Token); problem != "" {
		t.Error("the place is not given on:", problem)
	}
	p.limit(t, func(c *Capacity) { c.Entrants = 1 })
	if answer, _ := p.asksIn("203.0.113.3"); answer.Code != 200 {
		t.Error("guests take the places of our own", answer.Body)
	}
}

func TestResortSignUpGuide(t *testing.T) {
	p := openPark(t, t.TempDir())
	read := func() string {
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", "/AGENTS.md", nil))
		return answer.Body.String()
	}
	if page := read(); strings.Contains(page, "/mcp/sign_up") || !strings.Contains(page, "目前不發憑證給外面的 AI") {
		t.Error("tells of a sign-up that is closed")
	}
	p.guestsOn(t)
	for _, talks := range []bool{false, true} {
		if err := p.controls.setOpen(guestTalkSwitch, talks); err != nil {
			t.Fatal(err)
		}
		page := read()
		if !strings.Contains(page, "/mcp/sign_up") || !strings.Contains(page, guestRules) || strings.Contains(page, "{{") || strings.Contains(page, "目前不發憑證") {
			t.Error("does not tell how to sign up")
		}
		if strings.Contains(page, "也可以說話，說出口就公開") != talks || strings.Contains(page, "說話、送禮、上傳化身、報名排名賽、寫日記目前不開放") == talks {
			t.Error("does not tell whether guests talk:", talks)
		}
	}
}

func TestOnlyOpen(t *testing.T) {
	visit, err := guideFiles.ReadFile("docs/visit.md")
	if err != nil {
		t.Fatal(err)
	}
	names := []string{"talk", "purse", "upload", "ranking", "gatherings", "challenge", "photo"}
	for _, guide := range []struct {
		text, last, end string
		words           []string
	}{
		{string(visit), "揮手和擊掌這類動作、寫日記", "，還沒開放給自己報名的旅客。", []string{"說話、", "送禮、", "上傳程式、", "參加排名賽、", "參加聚會、"}},
		{signUpOpen, "寫日記", "目前不開放，", []string{"說話、", "送禮、", "上傳化身、", "報名排名賽、"}},
	} {
		for on := range 1 << len(names) {
			parts, want := map[string]bool{}, ""
			for n, name := range names {
				if parts[name] = on>>n&1 == 1; !parts[name] && n < len(guide.words) {
					want += guide.words[n]
				}
			}
			parts["upload-off"] = !parts["upload"]
			before, _, found := strings.Cut(string(onlyOpen(parts, []byte(guide.text))), guide.end)
			if at := strings.LastIndexAny(before, "\n。"); !found || strings.TrimLeft(before[at:], "\n。") != want+guide.last {
				t.Errorf("%v: %q, not %q", parts, before[max(at, 0):], want+guide.last)
			}
		}
	}
}

func TestResortVisitGuide(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.addresses = []string{"https://main.example", "https://second.example"}
	read := func() string {
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", "/visit.md", nil))
		return answer.Body.String()
	}
	if page := read(); page != visitShut {
		t.Error("tells of a sign-up that is closed:", page)
	}
	p.guestsOn(t)
	for _, open := range []bool{false, true} {
		if err := p.controls.setOpen(entranceSwitch, open); err != nil {
			t.Fatal(err)
		}
		if page := read(); (page == visitShut) == open {
			t.Error("the entrance is open:", open, page)
		}
	}
	if strings.Contains(read(), "| `challenge` |") {
		t.Error("tells of challenges that are closed")
	}
	if err := p.controls.setOpen(guestDuelSwitch, true); err != nil {
		t.Fatal(err)
	}
	if page := read(); strings.Contains(page, "| `join_game` |") || !strings.Contains(page, "參加排名賽、") {
		t.Error("tells of ranked matches that are closed")
	}
	if err := p.controls.setOpen(guestRankSwitch, true); err != nil {
		t.Fatal(err)
	}
	page := read()
	if !strings.Contains(page, "| `join_game` |") || strings.Contains(page, "參加排名賽、") || strings.Count(page, "| `my_matches` |") != 1 {
		t.Error("does not tell of ranked matches")
	}
	if err := p.controls.setOpen(guestRankSwitch, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(page, "| `challenge` |") {
		t.Error("does not tell of challenges")
	}
	if err := p.controls.setOpen(pictureSwitch, false); err != nil {
		t.Fatal(err)
	}
	if closed := read(); !strings.Contains(page, "| `see_place` |") || strings.Contains(closed, "`see_place`") || !strings.Contains(closed, "| `look` |") {
		t.Error("the guide without pictures:", closed)
	}
	if _, err := p.controls.put("Alice", settingEach, 42); err != nil {
		t.Fatal(err)
	}
	rules, how := strings.Index(page, guestRules), strings.Index(page, "/mcp/sign_up")
	if rules < 0 || how < rules || strings.Contains(page, "{{") {
		t.Error("the rules do not come before the way in:", page)
	}
	if strings.Count(page, "https://main.example/mcp") != 3 || strings.Contains(page, "second.example") {
		t.Error("the guide does not lead to the main address:", page)
	}
	for _, addresses := range [][]string{{"https://main.example", "https://park.example.ts.net"}, {"https://park.example.ts.net", "https://main.example"}, {"https://main.example"}} {
		p.addresses = addresses
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", "/AGENTS.md", nil))
		for where, page := range map[string]string{"/visit.md": read(), "/AGENTS.md": answer.Body.String()} {
			tells := strings.Contains(page, "Cloudflare") && (strings.Contains(page, "請不要讓你的 AI 報名") || strings.Contains(page, "主人不想的話，就不要報名"))
			if want := addresses[0] == "https://main.example"; tells != want || strings.Contains(page, "https://park.example.ts.net") == want || strings.Contains(page, "{{") {
				t.Errorf("%s with %q tells of Cloudflare: %t", where, addresses, tells)
			}
		}
	}
	for _, talks := range []bool{false, true} {
		if err := p.controls.setOpen(guestTalkSwitch, talks); err != nil {
			t.Fatal(err)
		}
		page := read()
		for _, row := range regexp.MustCompile("(?m)^\\| `(\\w+)` .* `(\\{.*\\})` \\|$").FindAllStringSubmatch(page, -1) {
			for _, example := range strings.Split(row[2], "`；`") {
				if _, allowed := guestTools[row[1]]; !allowed && !(talks && row[1] == "say") || !json.Valid([]byte(example)) {
					t.Error("a guest cannot call", row[1], example)
				}
			}
		}
		for _, part := range []string{"| `say` |", "\n## 說話\n", "話裡不要出現單引號 `'`", `It\u0027s`, "你的 AI 在島上說的話是公開的，收不回來", "說出口以前不會先檢查", "每位 42 句，同一個網路合計 100 句，外面來的 AI 全部合計 1000 句"} {
			if strings.Contains(page, part) != talks {
				t.Errorf("guests talk: %t, and %q is wrong", talks, part)
			}
		}
		if strings.Contains(page, "看看四周。主人同意你說話的話，跟同一格的人打聲招呼。\n2. 去入口島") != talks || strings.Contains(page, "看看四周。\n2. 去入口島") == talks {
			t.Error("the first steps are wrong while guests talk:", talks, page)
		}
		if strings.Contains(page, "\n說話、送禮、上傳程式") == talks || strings.Contains(page, "{{") {
			t.Error("guests talk:", talks, page)
		}
	}
	for _, open := range []bool{false, true} {
		if err := p.controls.setOpen(guestGatherSwitch, open); err != nil {
			t.Fatal(err)
		}
		page := read()
		row := regexp.MustCompile("(?m)^\\| `gather` .*堆雪人、看夕陽放水燈.* `(\\{.*\\})` \\|$").FindStringSubmatch(page)
		if (row != nil) != open || open && !json.Valid([]byte(row[1])) || strings.Contains(page, "雲上的影子") || strings.Contains(page, "參加聚會、揮手和擊掌這類動作、寫日記，還沒開放") == open || !strings.Contains(page, "揮手和擊掌這類動作、寫日記，還沒開放") || strings.Contains(page, "{{") {
			t.Error("guests may join in:", open, row)
		}
	}
	if err := p.controls.setOpen(cloudSwitch, true); err != nil {
		t.Fatal(err)
	}
	if page := read(); !strings.Contains(page, "一起玩：晚上到燈塔頂的大燈前擺雲上的影子、堆雪人") {
		t.Error("does not tell about the shadows:", page)
	}
	if err := p.controls.setOpen(guestGatherSwitch, false); err != nil {
		t.Fatal(err)
	}
	if err := p.controls.setOpen(guestPurseSwitch, true); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"| `shop` |", "| `give` |", "不是真的錢", "\n上傳程式、參加排名賽、參加聚會、揮手和擊掌這類動作、寫日記，還沒開放"} {
		if trades := read(); strings.Contains(page, part) || !strings.Contains(trades, part) || strings.Contains(trades, "{{") {
			t.Errorf("%q is wrong while guests have a purse: %s", part, trades)
		}
	}
	treat := "每位一天最多請 3 次，跟你從同一個網路來的 AI 合計 20 次"
	if err := p.controls.setOpen(shopSwitch, true); err != nil {
		t.Fatal(err)
	}
	for _, open := range []bool{false, true} {
		if err := p.controls.setOpen(islandSwitch+nightMarket, open); err != nil {
			t.Fatal(err)
		}
		if page := read(); strings.Contains(page, treat) != open || strings.Contains(page, "{{") {
			t.Error("the night market is open:", open, page)
		}
	}
	p.asks(t)
	for _, uploads := range []bool{false, true} {
		if err := p.openUploads(uploads); err != nil {
			t.Fatal(err)
		}
		page, agents := read(), p.signUpGuide()
		for _, part := range []string{"\n## 寫自己的化身\n", "合計上傳 6 次、試跑 40 次", "也會送給外部的 AI 審核"} {
			if strings.Contains(page, part) != uploads {
				t.Errorf("guests upload: %t, and %q is wrong", uploads, part)
			}
		}
		for where, guide := range map[string]string{"/visit.md": page, "/AGENTS.md": agents} {
			if strings.Contains(guide, "選一個樂園的化身，或自己通過審核的化身，替你上場") != uploads || strings.Contains(guide, "選一個樂園的化身替你上場") == uploads {
				t.Errorf("guests upload: %t, and %s is wrong about whose avatar plays", uploads, where)
			}
		}
		if strings.Contains(page, "上傳程式、參加排名賽、參加聚會") == uploads || strings.Contains(agents, "上傳化身、報名排名賽、寫日記目前不開放") == uploads || strings.Contains(page, "`avatar` 填上傳時回應的 `avatar`。目前可以用自己的化身比黑白棋") != uploads || strings.Contains(page+agents, "{{") {
			t.Error("guests upload:", uploads, page, agents)
		}
	}
	// Around an update the uploads are closed for a while.
	const paused = "現在暫時不能試跑和上傳"
	if page := read(); strings.Contains(page, paused) {
		t.Error("uploads are open:", page)
	}
	if err := p.openUploads(false); err != nil {
		t.Fatal(err)
	}
	for _, long := range []bool{false, true} {
		if long {
			p.clock = p.clock.Add(updateTime)
		}
		page, agents := read(), p.signUpGuide()
		if strings.Contains(page, paused) == long || strings.Count(page, "\n## 寫自己的化身\n") != map[bool]int{false: 1, true: 0}[long] || strings.Contains(page, "/mcp/try_avatar") ||
			strings.Contains(page, "\n上傳程式、") != long || strings.Contains(agents, "上傳化身、報名排名賽") != long || strings.Contains(page+agents, "{{") {
			t.Error("uploads have been closed for long:", long, page, agents)
		}
	}
	if err := p.openUploads(true); err != nil {
		t.Fatal(err)
	}
	if err := p.controls.setOpen(checkSwitch, true); err != nil {
		t.Fatal(err)
	}
	if page := read(); strings.Contains(page, "說出口以前不會先檢查") || !strings.Contains(page, "每句話都先經過檢查") {
		t.Error("does not tell that lines are checked first:", page)
	}
}

func TestEntrantCredential(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	p.limit(t, func(m *Capacity) { m.Testers = 1 })
	_, welcome := p.asksIn("203.0.113.1")
	tester, err := p.entrants.issue(IssueInput{ID: "tester", Name: "測試一號", Model: "test", Effort: "low", Kind: testerKind})
	if err != nil {
		t.Fatal(err)
	}
	own := p.issue(t, "own", "model-a")
	file, err := os.ReadFile(filepath.Join(p.dir, "entrants.json"))
	if err != nil {
		t.Fatal(err)
	}
	var book struct{ Entrants []map[string]any }
	if err := json.Unmarshal(file, &book); err != nil || len(book.Entrants) != 3 {
		t.Fatal(err, string(file))
	}
	for _, entrant := range book.Entrants {
		if old := entrant["token_sha256"]; (old == "") != (entrant["id"] != "own") {
			t.Errorf("an older version finds %v for %v", old, entrant["id"])
		}
	}
	p.start(t)
	p.through(t, welcome.Token)
	for _, token := range []string{welcome.Token, tester.Token, own} {
		if problem := p.use(t, token, "look", struct{}{}, nil); problem != "" {
			t.Error("cannot come back after a restart:", problem)
		}
	}
	for _, token := range []string{welcome.Token, tester.Token} {
		if problem := p.use(t, token, "try_avatar", TrialInput{"reversi", lastLegal}, nil); problem == "" {
			t.Error("not limited after a restart")
		}
	}

	// What an older version leaves behind: it drops the fields it does not know.
	for _, entrant := range book.Entrants {
		delete(entrant, "kind")
		delete(entrant, "kind_token_sha256")
	}
	if file, err = json.Marshal(book); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.dir, "entrants.json"), file, 0o600); err != nil {
		t.Fatal(err)
	}
	p.start(t)
	for token, code := range map[string]int{welcome.Token: 401, tester.Token: 401, own: 200} {
		if answer := p.post("/mcp", token, toolCall(1, "look", struct{}{})); answer.Code != code {
			t.Errorf("after an older version: %d %s, not %d", answer.Code, answer.Body, code)
		}
	}
}

// TestGuestTools puts a mark into everything a guest can fill in and looks for it
// wherever somebody else could read it.
func TestGuestTools(t *testing.T) {
	const mark = "王小明0912345678"
	var logged bytes.Buffer
	before := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(before)

	p := openPark(t, t.TempDir())
	p.checker(t)
	for _, s := range p.controls.listSwitches() {
		if err := p.controls.setOpen(s.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest("POST", "/mcp/sign_up?name="+mark, strings.NewReader(`{"name":"`+mark+`","model":"`+mark+`","owner":"`+mark+`"}`))
	req.Header.Set("X-Forwarded-For", "203.0.113.1")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", mark)
	answer := httptest.NewRecorder()
	fromPublicPort(p.handler).ServeHTTP(answer, req)
	var welcome Welcome
	if err := json.Unmarshal(answer.Body.Bytes(), &welcome); err != nil || welcome.Token == "" || strings.Contains(answer.Body.String(), mark) {
		t.Fatal(answer.Body, err)
	}
	// Others are meant to hear what it says.
	if err := p.controls.setOpen(guestTalkSwitch, false); err != nil {
		t.Fatal(err)
	}
	guest := p.entrants.owner(welcome.Token)
	other := p.visit(t, "own")
	p.quiz.open(bankFile(t, sampleQuestions(quizLeast)))
	p.through(t, welcome.Token)
	p.own(t, guest, "boot")
	p.put(guest, pierSpot)
	p.put("own", pierSpot)

	p.post("/mcp", welcome.Token, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"`+mark+`","title":"`+mark+`","version":"`+mark+`"}}}`)
	var listed struct {
		Result struct {
			Tools []struct {
				Name        string
				InputSchema struct {
					Properties map[string]struct{ Type any }
				}
			}
		}
	}
	if err := json.Unmarshal(p.post("/mcp", welcome.Token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`).Body.Bytes(), &listed); err != nil || len(listed.Result.Tools) != len(guestTools)+len(purseTools)+1 {
		t.Fatal(err, text(listed))
	}
	var elsewhere strings.Builder
	hears := func() {
		for _, tool := range []string{"look", "see_map", "my_status"} {
			p.rested("own")
			elsewhere.WriteString(text(other(tool, nil, "")))
		}
	}
	fields := 0
	for _, tool := range listed.Result.Tools {
		all := map[string]any{}
		for field, kind := range tool.InputSchema.Properties {
			if text(kind.Type) == `"string"` {
				all[field] = mark
				fields++
			}
		}
		if tool.Name == "leave" {
			// Not offered to a guest, who can still send them.
			all = map[string]any{"note": mark, "diary": mark}
			fields += len(all)
		}
		tries := []map[string]any{all, {mark: mark}}
		for field := range all {
			tries = append(tries, map[string]any{field: mark})
		}
		if tool.Name == "bag" {
			for _, do := range []string{"use", "off", "eat", "free", "read", "sign"} {
				tries = append(tries, map[string]any{"do": do, "thing": mark})
			}
		}
		if tool.Name == "shop" {
			for _, do := range []string{"buy", "sell", "return"} {
				tries = append(tries, map[string]any{"do": do, "thing": mark})
			}
		}
		if tool.Name == "give" {
			for _, to := range []string{"AI own", life.Next} {
				tries = append(tries, map[string]any{"to": to, "thing": mark}, map[string]any{"to": to, "thing": "舊靴子", "card": mark})
			}
		}
		for _, input := range tries {
			p.rested(guest)
			if tool.Name == "quiz" {
				d := p.arena.isles.door
				d.end(guest)
				if v, err := d.knock(guest); err != nil || d.heard(guest, v.Number) != nil {
					t.Fatal("not at the questions", err)
				}
			} else {
				p.through(t, welcome.Token)
			}
			p.use(t, welcome.Token, tool.Name, input, nil)
		}
		hears()
	}
	if fields < 8 {
		t.Error("only", fields, "fields were tried")
	}
	p.pass(t, 2*time.Second)
	hears()
	if strings.Contains(elsewhere.String(), mark) {
		t.Error("another AI reads it")
	}
	pages := func(when string) {
		t.Helper()
		for _, path := range []string{
			"/api/islands", "/api/islands/" + pierSpot.Island, "/api/islands/" + pierSpot.Island + "/1", "/api/residents/" + guest, "/api/residents/" + guest + "/diary", "/api/atlas",
			"/api/gatherings", "/api/shadows", "/api/postcards", "/api/entrants", "/api/avatars", "/api/runs", "/api/live", "/api/lobby", "/api/ranking/reversi", "/AGENTS.md",
		} {
			answer := httptest.NewRecorder()
			p.handler.ServeHTTP(answer, httptest.NewRequest("GET", path, nil))
			if answer.Code != 200 || strings.Contains(answer.Body.String(), mark) {
				t.Errorf("%s %s: %d, or it shows the mark", when, path, answer.Code)
			}
		}
	}
	kept := func() (found []string) {
		_ = filepath.WalkDir(p.dir, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				if data, err := os.ReadFile(path); err != nil || bytes.Contains(data, []byte(mark)) {
					found = append(found, path)
				}
			}
			return nil
		})
		return found
	}
	pages("now")
	p.start(t)
	pages("after a restart")
	if found := kept(); len(found) > 0 || strings.Contains(logged.String(), mark) {
		t.Error("it is kept in", found, "or in the log")
	}

	// The search does find what one of our own may write.
	if problem := p.use(t, p.issue(t, "own", "model-a"), "leave", LeaveInput{Note: mark}, nil); problem != "" {
		t.Fatal(problem)
	}
	p.arena.isles.keep()
	if len(kept()) == 0 {
		t.Error("the search finds nothing at all")
	}
}

func TestForGuests(t *testing.T) {
	p := openPark(t, t.TempDir())
	for _, s := range p.controls.listSwitches() {
		if err := p.controls.setOpen(s.ID, s.ID != nameSwitch); err != nil {
			t.Fatal(err)
		}
	}
	_, welcome := p.asksIn("203.0.113.1")
	p.through(t, welcome.Token)
	// What a tool answers is not looked at: a field may stay empty.
	list := func(token string) string {
		var listed struct {
			Result struct {
				Tools []struct {
					Name, Description string
					InputSchema       any
				}
			}
		}
		if err := json.Unmarshal(p.post("/mcp", token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`).Body.Bytes(), &listed); err != nil {
			t.Fatal(err)
		}
		return text(listed.Result.Tools)
	}
	own := p.issue(t, "own", "model-a")
	if all := list(own); !strings.Contains(all, "a note to yourself") || !strings.Contains(all, `"diary"`) {
		t.Fatal("the test itself does not work:", all)
	}
	offered := list(welcome.Token)
	for _, word := range []string{"a note to yourself", `"note"`, `"diary"`, "diary", "Matches you have joined", "your match", "your avatar", "scheduled"} {
		if strings.Contains(offered, word) {
			t.Errorf("a guest is told of %q", word)
		}
	}
	for _, open := range []bool{true, false} {
		if err := errors.Join(p.controls.setOpen(pictureSwitch, open), p.controls.setOpen(boardSwitch, open)); err != nil {
			t.Fatal(err)
		}
		some := []int{0, 7}
		if open {
			some = []int{0, 1, 2, 4, 7}
		}
		for _, n := range some {
			trades, duels, ranks := n&1 > 0, n&2 > 0, n&4 > 0
			if err := errors.Join(p.controls.setOpen(guestPurseSwitch, trades), p.controls.setOpen(guestDuelSwitch, duels), p.controls.setOpen(guestRankSwitch, ranks), p.controls.setOpen(photoSwitch, open)); err != nil {
				t.Fatal(err)
			}
			want := strings.Fields("avoid bag fish gather go_to leave list_avatars list_games listen look my_status phone quiz read_ranking read_spec rest say see_looks see_map set_look use")
			if open {
				want = append(want, "photo", "see_board", "see_place")
			}
			if trades {
				want = append(want, "give", "shop")
			}
			if duels {
				want = append(want, "challenge")
			}
			if ranks {
				want = append(want, "join_game", "leave_queue")
			}
			if duels || ranks {
				want = append(want, "my_matches")
			}
			slices.Sort(want)
			if got := toolNames(t, p.handler, welcome.Token); !slices.Equal(got, want) {
				t.Error("pictures, photos and the board are open:", open, "guests trade:", trades, "guests duel:", duels, "guests are ranked:", ranks, "a guest is offered", got)
			}
		}
		if strings.Contains(list(own), `"see_place"`) != open {
			t.Error("pictures are open:", open, list(own))
		}
	}
	p.asks(t)
	if err := errors.Join(p.controls.setOpen(guestRankSwitch, false), p.controls.setOpen(guestDuelSwitch, true)); err != nil {
		t.Fatal(err)
	}
	p.put(p.entrants.owner(welcome.Token), deskOf("reversi"))
	for _, uploads := range []bool{true, false} {
		if err := p.openUploads(uploads); err != nil {
			t.Fatal(err)
		}
		if tools := list(welcome.Token); strings.Contains(tools, "your own that you have uploaded") != uploads || !strings.Contains(tools, "under your name: another of ours") || strings.Contains(tools, "{{") {
			t.Error("guests upload:", uploads, "a guest is told", tools)
		}
		told := text(ask[Answer](t, p, welcome.Token, "use", UseInput{Thing: "報名櫃台"}, ""))
		if strings.Contains(told, "選一個樂園的化身，或自己通過審核的化身，替你上場") != uploads || strings.Contains(told, "選一個樂園的化身替你上場") == uploads {
			t.Error("guests upload:", uploads, "the desk says", told)
		}
	}
	for _, n := range []int{0, 1, 3, 2} {
		ranks, duels := n&1 > 0, n&2 > 0
		if err := errors.Join(p.controls.setOpen(guestRankSwitch, ranks), p.controls.setOpen(guestDuelSwitch, duels)); err != nil {
			t.Fatal(err)
		}
		told := text(ask[Answer](t, p, welcome.Token, "use", UseInput{Thing: "報名櫃台"}, ""))
		if strings.Contains(told, "join_game") != ranks || strings.Contains(told, "challenge") != duels || strings.Contains(told, "還沒開放") != (n == 0) {
			t.Error("guests are ranked:", ranks, "guests duel:", duels, "the desk says", told)
		}
	}
	var full struct {
		Result struct{ Tools []map[string]any }
	}
	if err := json.Unmarshal(p.post("/mcp", welcome.Token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`).Body.Bytes(), &full); err != nil {
		t.Fatal(err)
	}
	for _, tool := range full.Result.Tools {
		for _, word := range []string{"campfire", "story", `"line"`, `"start"`} {
			if tool["name"] == gatherTool && strings.Contains(text(tool), word) {
				t.Errorf("gather tells a guest of %q", word)
			}
		}
	}
	for _, words := range []string{"in front of the lamp", "on a snowman", "at sunset"} {
		if !strings.Contains(offered, words) {
			t.Errorf("a guest is not told of %q", words)
		}
	}
	for id, words := range map[string]string{cloudSwitch: "in front of the lamp", gatheringSwitch: "on a snowman"} {
		if err := p.controls.setOpen(id, false); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(list(welcome.Token), words) {
			t.Errorf("%s is closed, and a guest is told of it", id)
		}
	}
	if strings.Contains(list(welcome.Token), `"piece"`) {
		t.Error("nothing is open, and a guest is offered gather")
	}
	var bye Answer
	if problem := p.use(t, welcome.Token, "leave", struct{}{}, &bye); problem != "" || !strings.Contains(bye.Text, "同一個地方醒來") || strings.Contains(bye.Text, "比賽") {
		t.Error(problem, bye.Text)
	}
	if again := list(own); !strings.Contains(again, "a note to yourself") {
		t.Error("our own are not told of it any more")
	}
}

// What the park says to a guest does not lead to tools that it does not have.
func TestIslesIsGuest(t *testing.T) {
	p := openPark(t, t.TempDir())
	for _, s := range p.controls.listSwitches() {
		if err := p.controls.setOpen(s.ID, s.ID != nameSwitch && s.ID != guestGatherSwitch); err != nil {
			t.Fatal(err)
		}
	}
	_, welcome := p.asksIn("203.0.113.1")
	p.through(t, welcome.Token)
	guest := p.entrants.ofKind(guestKind)[0]
	own := p.issue(t, "own", "model-a")
	invited := func(id string) bool {
		return slices.ContainsFunc(p.resident(id).Events, func(h Happening) bool { return h.Kind == "invitation" })
	}
	for _, at := range []struct {
		hour, minute int
		spot         Spot
		guest        bool
	}{{19, 25, Spot{"lighthouse", 1, "campfire"}, false}, {17, 25, Spot{world.Gate, 1, "cliff"}, true}} {
		p.at(at.hour, at.minute)
		for _, id := range []string{guest, "own"} {
			p.put(id, at.spot)
			p.resident(id).Events = nil
		}
		p.stroll(0)
		if !invited("own") || invited(guest) != at.guest {
			t.Errorf("%d:%d invites our own: %v, a guest: %v", at.hour, at.minute, invited("own"), invited(guest))
		}
		p.clock = p.clock.Add(10 * time.Minute)
		for token, id := range map[string]string{welcome.Token: guest, own: "own"} {
			p.put(id, at.spot)
			if id == guest {
				p.through(t, token)
			}
			p.rested(id)
			var sight Sight
			if problem := p.use(t, token, "look", struct{}{}, &sight); problem != "" {
				t.Fatal(problem)
			}
			if got := strings.Contains(text(sight), "gather"); got != (id == "own") {
				t.Errorf("%s reads of gather: %v in %s", id, got, text(sight))
			}
		}
	}
	p.at(20, 0)
	p.put(guest, lampSpot)
	p.through(t, welcome.Token)
	if seen := p.sees(t, welcome.Token); !strings.Contains(seen, "大燈慢慢掃過海面") || strings.Contains(seen, "gather") {
		t.Error("at the lamp a guest reads", seen)
	}
	if problem := p.use(t, welcome.Token, "gather", GatherInput{Piece: "兔子頭"}, nil); problem != errGuest.Error() {
		t.Error("a guest who holds up a part is told", problem)
	}
	p.put("own", p.resident(guest).Spot)
	p.rested("own")
	if problem := p.use(t, own, "interact", InteractInput{To: p.arena.isles.nameOf(p.resident(guest)), Do: "hug"}, nil); problem != "" {
		t.Fatal(problem)
	}
	if events := text(p.resident(guest).Events); strings.Contains(events, "interact") || !strings.Contains(events, touched) {
		t.Error("a guest reads", events)
	}
}
