package main

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// tester brings a test resident in and answers a way to call its tools.
func (p *park) tester(t *testing.T, id string) func(tool string, input any, want string) Sight {
	t.Helper()
	issued, err := p.entrants.issue(IssueInput{ID: id, Name: "小浪 " + id, Model: "test-resident", Effort: "none", Kind: testerKind})
	if err != nil {
		t.Fatal(err)
	}
	return func(tool string, input any, want string) Sight {
		t.Helper()
		var found Sight
		problem := p.use(t, issued.Token, tool, input, &found)
		if want == "" && problem != "" || want != "" && !strings.Contains(problem, want) {
			t.Fatalf("%s: %q, not %q", tool, problem, want)
		}
		p.entrants.calls.left[id] = allowance{testerBurst, p.clock}
		return found
	}
}

func (p *park) testersHere() int {
	p.arena.isles.mu.Lock()
	defer p.arena.isles.mu.Unlock()
	return p.arena.isles.testers()
}

func TestEntrantsIssueTester(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Entrants = 1 })
	for n := range mostTesters {
		p.tester(t, fmt.Sprintf("test-%d", n))
	}
	if _, err := p.entrants.issue(IssueInput{ID: "test-more", Name: "多一位", Model: "none", Effort: "none", Kind: testerKind}); err == nil {
		t.Error("more test residents than allowed")
	}
	p.issue(t, "one", "model-a")
	if who, _ := p.entrants.get("one"); who.Joined != 1 || p.entrants.count("") != 1 {
		t.Error("test residents took a number or a place:", who.Joined, p.entrants.count(""))
	}
	if _, err := p.entrants.issue(IssueInput{ID: "one", Name: "AI one", Model: "model-a", Effort: "low", Kind: testerKind}); err == nil {
		t.Error("an AI became a test resident")
	}
	if _, err := p.entrants.issue(IssueInput{ID: "test-1", Name: "小浪 test-1", Model: "none", Effort: "none"}); err == nil {
		t.Error("a test resident became an AI")
	}
	p.start(t)
	if who, _ := p.entrants.get("test-1"); who.Kind != testerKind {
		t.Error("a restart made it an AI")
	}
}

func TestResortRefusesTester(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Testers = 1 })
	one := p.tester(t, "test-1")
	one("look", nil, "")
	for _, name := range toolNames(t, p.handler, p.issue(t, "ai", "model-a")) {
		_, known := kindTools[testerKind][name]
		if !known {
			one(name, map[string]any{}, " ")
		}
	}
}

func TestEntrantsEnterTester(t *testing.T) {
	p := openPark(t, t.TempDir())
	issued, err := p.entrants.issue(IssueInput{ID: "test-1", Name: "小浪", Model: "none", Effort: "none", Kind: testerKind})
	if err != nil {
		t.Fatal(err)
	}
	for range testerBurst {
		if _, err := p.entrants.enter(issued.Token); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := p.entrants.enter(issued.Token); err != errTooFast {
		t.Error("no limit:", err)
	}
	p.clock = p.clock.Add(2 * time.Second)
	if _, err := p.entrants.enter(issued.Token); err != nil {
		t.Error(err)
	}
}

func TestIslesTidyTesters(t *testing.T) {
	p := openPark(t, t.TempDir())
	expect := func(why string, want int) {
		t.Helper()
		p.pass(t, time.Second)
		if here := p.testersHere(); here != want {
			t.Errorf("%s: %d test residents, not %d", why, here, want)
		}
	}
	one, two := p.tester(t, "test-1"), p.tester(t, "test-2")
	one("look", nil, "testers_away")
	expect("closed at first", 0)
	p.limit(t, func(m *Capacity) { m.Testers, m.Residents = 2, 2 })
	one("look", nil, "")
	two("look", nil, "")
	expect("open", 2)

	p.limit(t, func(m *Capacity) { m.Testers = 1 })
	expect("fewer", 1)
	two("look", nil, "testers_away")
	p.limit(t, func(m *Capacity) { m.Testers = 0 })
	expect("none", 0)
	one("look", nil, "testers_away")
	p.start(t)
	one("look", nil, "testers_away")

	p.limit(t, func(m *Capacity) { m.Testers = 2 })
	one("look", nil, "")
	p.start(t)
	expect("after a restart nobody has called", 0)
	one("look", nil, "")
	two("look", nil, "")
	one("leave", nil, "")
	expect("one left", 1)
	p.pass(t, onlineFor+time.Second)
	expect("the program ended", 0)

	one("look", nil, "")
	a, b, c := p.visit(t, "ai-1"), p.visit(t, "ai-2"), p.visit(t, "ai-3")
	a("look", nil, "")
	b("look", nil, "")
	expect("full of AIs", 0)
	one("look", nil, "testers_away")
	c("look", nil, "下一個就是你")
	a("leave", nil, "")
	b("leave", nil, "")
	one("look", nil, "testers_away")
	p.pass(t, makeRoom+linePatience)
	one("look", nil, "")
	expect("quiet again", 1)

	p.capacity.strained = true
	expect("busy", 0)
}

func TestTestersCountNowhere(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Testers = 5 })
	ai := p.visit(t, "ai")
	ai("look", nil, "")
	type counts struct {
		Totals  map[string]int
		Islands []struct{ Zones []ZoneView }
	}
	testers := 0
	count := func() string {
		// Answers are kept for a second.
		p.clock = p.clock.Add(time.Second)
		var live, isles counts
		p.fetch("/api/live", &live)
		p.fetch("/api/islands", &isles)
		testers = isles.Totals["testers"]
		delete(isles.Totals, "testers")
		awake, waiting := p.arena.isles.crowd()
		return text([]any{live.Totals, isles.Totals, isles.Islands, awake, waiting, p.arena.isles.spread(), p.arena.signUps(), p.entrants.count(""), p.entrants.came()})
	}
	before := count()
	if testers != 0 {
		t.Error(testers, "test residents before any came")
	}
	for n := range 5 {
		p.tester(t, fmt.Sprintf("test-%d", n))("look", nil, "")
	}
	if after := count(); after != before {
		t.Errorf("counted:\n%s\n%s", before, after)
	}
	if testers != 5 {
		t.Error("the page is told of", testers, "test residents, not 5")
	}
	seen := ai("look", nil, "")
	if !strings.Contains(seen.Text, testerTag) || len(seen.Happened) > 0 {
		t.Error("an AI reads:", text(seen))
	}
	if chart := ai("see_map", nil, ""); !strings.Contains(chart.Text, "5 位測試居民") {
		t.Error(chart.Text)
	}
	// The islands open and close zones by themselves as time goes by.
	p.pass(t, 4*time.Second)
	before = count()
	ai("interact", InteractInput{To: "小浪 test-1", Do: "wave"}, "")
	for range 4 {
		p.clock = p.clock.Add(time.Second)
		p.arena.isles.tick(p.clock)
	}
	if after := count(); after != before {
		t.Errorf("counted after a wave:\n%s\n%s", before, after)
	}
	marked := 0
	for _, view := range p.arena.isles.zoneView(gateSpot.Island, gateSpot.Zone) {
		if view.Test && strings.HasSuffix(view.Name, testerTag) {
			marked++
		}
	}
	if marked != 5 {
		t.Error(marked, "are marked for viewers, not 5")
	}
}

func TestIslesUseTester(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Testers = 1 })
	one := p.tester(t, "test-1")
	one("look", nil, "")
	i := p.arena.isles
	allowed, refused := 0, 0
	for _, island := range i.world.Islands {
		for _, c := range island.Cells {
			for _, thing := range c.Things {
				if !c.Visitors || i.shut(island.ID) != nil {
					continue
				}
				p.put("test-1", Spot{island.ID, 1, c.ID})
				i.residents["test-1"].Holding = nil
				if seatsOn[thing] > 0 || treats[thing].item != "" {
					allowed++
					one("use", UseInput{Thing: thing}, "")
				} else {
					refused++
					one("use", UseInput{Thing: thing}, "not_for_testers")
				}
			}
		}
	}
	if allowed == 0 || refused == 0 {
		t.Error("tried", allowed, refused)
	}
}

func TestResortFromFileTester(t *testing.T) {
	p := openPark(t, t.TempDir())
	issued, err := p.entrants.issue(IssueInput{ID: "test-1", Name: "小浪", Model: "none", Effort: "none", Kind: testerKind})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/mcp/try_avatar", "/mcp/submit_avatar"} {
		req := httptest.NewRequest("POST", path, nil)
		req.Host = "127.0.0.1"
		req.Header.Set("Authorization", "Bearer "+issued.Token)
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, req)
		if answer.Code != 403 || !strings.Contains(answer.Body.String(), "not_for_testers") {
			t.Error(path, answer.Code, answer.Body)
		}
	}
}

func TestIslesFullTester(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Testers = mostTesters })
	i := p.arena.isles
	at, seat := Spot{}, ""
	for _, island := range i.world.Islands {
		for _, c := range island.Cells {
			for _, thing := range c.Things {
				if limit := c.Limit(); at.Cell == "" && c.Visitors && limit > 0 && limit < mostTesters && seatsOn[thing] > 0 && i.shut(island.ID) == nil {
					at, seat = Spot{island.ID, 1, c.ID}, thing
				}
			}
		}
	}
	if at.Cell == "" {
		t.Fatal("no small cell with a seat")
	}
	for n := range i.cell(at).Limit() {
		id := fmt.Sprintf("test-%d", n)
		call := p.tester(t, id)
		call("look", nil, "")
		p.put(id, at)
		if n < seatsOn[seat] {
			call("use", UseInput{Thing: seat}, "")
		} else {
			call("use", UseInput{Thing: seat}, errSeatTaken.Error())
		}
	}
	ai := p.visit(t, "ai")
	ai("look", nil, "")
	if i.full(at, p.resident("ai")) || !i.full(at, &Resident{test: true}) {
		t.Error("test residents fill the place for an AI, or not for each other")
	}
	p.put("ai", at)
	ai("use", UseInput{Thing: seat}, "")
}

func TestIslesRestTester(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Testers = 1 })
	one := p.tester(t, "test-1")
	one("look", nil, "")
	rested := make(chan error, 1)
	go func() {
		_, err := p.arena.isles.rest("test-1", RestInput{Seconds: 25})
		rested <- err
	}()
	for sitting := false; !sitting; time.Sleep(time.Millisecond) {
		p.arena.isles.mu.Lock()
		sitting = p.resident("test-1").Sits
		p.arena.isles.mu.Unlock()
	}
	p.limit(t, func(m *Capacity) { m.Testers = 0 })
	p.pass(t, time.Second)
	select {
	case <-rested:
	case <-time.After(5 * time.Second):
		t.Error("a call goes on after everybody was sent away")
	}
}

func TestIslesTidyTestersOnTheWay(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Testers = 1 })
	one, ai := p.tester(t, "test-1"), p.visit(t, "ai")
	for _, call := range []func(string, any, string) Sight{one, ai} {
		call("go_to", PlaceInput{"燈塔島"}, "")
	}
	for p.resident("ai").Aboard == "" || p.resident("test-1").Aboard == "" {
		p.pass(t, time.Second)
	}
	p.limit(t, func(m *Capacity) { m.Testers = 0 })
	p.pass(t, time.Second)
	if p.testersHere() != 0 || p.resident("ai").Aboard == "" {
		t.Error("the boat did not go on without the test resident")
	}
	p.pass(t, time.Minute)
	if r := p.resident("ai"); r.Island == gateSpot.Island || r.Aboard != "" {
		t.Error("the AI did not arrive:", r.Spot)
	}
}

func TestIslesPerformTester(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Testers = 1 })
	p.guestsOn(t)
	_, welcome := p.asksIn("203.0.113.1")
	p.through(t, welcome.Token)
	limits := &p.arena.isles.state
	if limits.PerTrip != 100 || limits.PerDay != 300 {
		t.Error("an AI may do", limits.PerTrip, limits.PerDay)
	}
	up := UseInput{Thing: getUp}
	one := p.tester(t, "test-1")
	one("look", nil, "")
	for n := range limits.PerDay + 10 {
		if found := one("use", up, ""); found.Left != limits.PerTrip {
			t.Fatalf("after %d things a test resident may do %d more", n+1, found.Left)
		}
	}
	const most = 2
	for who, token := range map[string]string{"a guest": welcome.Token, "our own": p.issue(t, "own", "model-a")} {
		limits.PerTrip, limits.PerDay = 100, most
		for range most {
			if problem := p.use(t, token, "use", up, nil); problem != "" {
				t.Fatal(who, problem)
			}
		}
		if problem := p.use(t, token, "use", up, nil); problem != errTired.Error() {
			t.Errorf("%s goes on after a day: %q", who, problem)
		}
		limits.PerTrip, limits.PerDay = most, 300
		if problem := p.use(t, token, "use", up, nil); problem != errTripOver.Error() {
			t.Errorf("%s goes on after a trip: %q", who, problem)
		}
	}
	one("use", up, "")
}
