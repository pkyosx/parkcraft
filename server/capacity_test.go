package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func (p *park) limit(t *testing.T, edit func(*Capacity)) {
	t.Helper()
	if err := p.capacity.set(edit); err != nil {
		t.Fatal(err)
	}
}

func TestIslesAdmit(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Residents = 2 })
	calls := map[string]func(string, any, string) Sight{}
	for _, id := range []string{"one", "two", "three", "four", "five"} {
		calls[id] = p.visit(t, id)
	}
	expect := func(awake, waiting int) {
		t.Helper()
		if a, w := p.arena.isles.crowd(); a != awake || w != waiting {
			t.Errorf("%d in the park and %d waiting, not %d and %d", a, w, awake, waiting)
		}
	}
	calls["one"]("look", nil, "")
	calls["two"]("look", nil, "")
	calls["three"]("look", nil, "park_full: 樂園客滿了。你在碼頭排隊，下一個就是你")
	calls["four"]("go_to", PlaceInput{"沙灘"}, "前面有 1 位")
	calls["five"]("look", nil, "前面有 2 位")
	calls["five"]("my_status", nil, "")
	calls["five"]("diary", DiaryInput{}, "park_full: ")
	calls["five"]("diary", DiaryInput{"海風"}, "park_full: ")
	calls["five"]("interact", InteractInput{To: "AI one", Do: "wave"}, "park_full: ")
	calls["five"]("interact", InteractInput{Quiet: "on"}, "park_full: ")
	calls["five"]("gather", GatherInput{}, "park_full: ")
	calls["five"]("gather", GatherInput{Leave: true}, "park_full: ")
	calls["five"]("leave", LeaveInput{Diary: "海風"}, "park_full: ")
	expect(2, 3)
	for id := range calls {
		if known := p.resident(id) != nil; known != (id == "one" || id == "two") {
			t.Error(id, "is a resident:", known)
		}
	}

	calls["one"]("leave", nil, "")
	expect(1, 3)
	calls["four"]("look", nil, "前面有 1 位")
	calls["one"]("diary", DiaryInput{"還想再玩"}, "前面有 3 位")
	calls["three"]("look", nil, "")
	calls["four"]("look", nil, "下一個就是你")
	expect(2, 3)

	p.clock = p.clock.Add(linePatience - time.Second)
	calls["five"]("look", nil, "前面有 1 位")
	p.clock = p.clock.Add(2 * time.Second)
	calls["five"]("look", nil, "下一個就是你")
	expect(2, 1)

	p.arena.isles.keep()
	p.start(t)
	calls["four"]("look", nil, "前面有 1 位")
	expect(2, 2)
	p.limit(t, func(m *Capacity) { m.Residents = 1 })
	calls["two"]("look", nil, "")
	calls["three"]("look", nil, "")
	calls["two"]("leave", nil, "")
	calls["five"]("look", nil, "下一個就是你")
	calls["three"]("leave", nil, "")
	calls["five"]("look", nil, "")
	expect(1, 1)

	p.capacity.strained = true
	p.limit(t, func(m *Capacity) { m.Residents = 100 })
	calls["four"]("look", nil, "park_busy: ")
	calls["five"]("look", nil, "")
	p.capacity.strained = false
	calls["four"]("look", nil, "")
	expect(2, 0)

	p.limit(t, func(m *Capacity) { m.Residents = 3 })
	var all sync.WaitGroup
	let := make([]error, 20)
	for n := range let {
		all.Go(func() { let[n] = p.arena.isles.wake(fmt.Sprintf("guest-%d", n)) })
	}
	all.Wait()
	in := 0
	for _, err := range let {
		if err == nil {
			in++
		}
	}
	if in != 1 {
		t.Error(in, "AIs got the last place")
	}
	expect(3, 19)
}

func TestAudienceOpen(t *testing.T) {
	p := openPark(t, t.TempDir())
	public := fromPublicPort(p.handler)
	p.limit(t, func(m *Capacity) { m.Viewers = 2 })
	watch := func(address, path string) int {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("X-Forwarded-For", address)
		answer := httptest.NewRecorder()
		public.ServeHTTP(answer, req)
		return answer.Code
	}
	for _, step := range []struct {
		address, path string
		code          int
	}{
		{"203.0.113.1", "/api/live", 200}, {"203.0.113.2", "/api/islands", 200}, {"203.0.113.3", "/api/live", 503},
		{"203.0.113.3", "/api/islands/gate/1", 503}, {"203.0.113.3", "/api/gatherings", 503}, {"203.0.113.3", "/api/shadows", 503}, {"203.0.113.3", "/api/postcards", 503}, {"203.0.113.3", "/api/photos/none", 503}, {"203.0.113.3", "/api/story/s1", 503}, {"203.0.113.3", "/api/guess/s1", 503}, {"203.0.113.1", "/api/story/none", 404}, {"203.0.113.1", "/api/guess/none", 404}, {"203.0.113.3", "/api/residents/one/diary", 503},
		{"203.0.113.1", "/api/gatherings", 200}, {"203.0.113.1", "/api/shadows", 200}, {"203.0.113.1", "/api/postcards", 200}, {"203.0.113.1", "/api/photos/none", 404}, {"203.0.113.1", "/api/residents/one/diary", 404}, {"203.0.113.3", "/", 200}, {"203.0.113.1", "/api/islands/gate/1", 200},
	} {
		if code := watch(step.address, step.path); code != step.code {
			t.Errorf("%s %s: %d, not %d", step.address, step.path, code, step.code)
		}
	}
	p.limit(t, func(m *Capacity) { m.Viewers = 1 })
	if a, b := watch("203.0.113.1", "/api/live"), watch("203.0.113.2", "/api/live"); a != 200 || b != 200 {
		t.Error("somebody was sent away", a, b)
	}
	if code := p.fetch("/api/live", nil); code != 200 {
		t.Error("the way for our own checks is closed", code)
	}
	p.clock = p.clock.Add(watchedFor)
	if a, b := watch("203.0.113.3", "/api/live"), watch("203.0.113.1", "/api/live"); a != 200 || b != 503 {
		t.Error("after everybody has left", a, b)
	}
}

func TestAudienceShare(t *testing.T) {
	const half, nearlyFull = testedViewers / 2, testedViewers * almostFull / 100
	var p *park
	var ends time.Time
	open := func() {
		p = openPark(t, t.TempDir())
		p.limit(t, func(m *Capacity) { m.Viewers = testedViewers })
		ends = p.clock.Add(20 * time.Second)
		p.arena.stage.audience.showEnds = func() time.Time { return ends }
	}
	come := func(address string, count int) (in int) {
		for n := range count {
			if p.watches(fmt.Sprintf(address, n), "Safari", "") == 200 {
				in++
			}
		}
		return in
	}
	const line, others = "2001:db8:0:%x::1", "2001:db9:%x::1"
	expect := func(what string, in, want int) {
		t.Helper()
		if in != want {
			t.Fatalf("%s: %d, not %d", what, in, want)
		}
	}

	open()
	expect("others when an office arrives", come(others, nearlyFull-fairShare/2), nearlyFull-fairShare/2)
	expect("an office with one address", come(line, fairShare), fairShare)
	expect("others until the park is full", come(others, testedViewers-fairShare), testedViewers-fairShare)
	expect("more than the park takes", p.watches("198.51.100.1", "Safari", ""), 503)
	p.clock = ends
	expect("the office after the show", come(line, fairShare), fairShare)

	open()
	expect("one line alone", come(line, testedViewers), half)
	expect("others", come(others, half), half)
	expect("more than the park takes", p.watches("198.51.100.1", "Safari", ""), 503)
	p.clock = p.clock.Add(10 * time.Second)
	expect("the line until the show is over", come(line, testedViewers), half)
	expect("others until the show is over", come(others, half), half)
	p.clock = ends
	expect("the line after the show, with what others leave free", come(line, testedViewers), nearlyFull-half)
	expect("room for somebody new", p.watches("198.51.100.1", "Safari", ""), 200)
	expect("somebody with one place", p.watches("2001:db9:1::1", "Safari", ""), 200)
}

func TestEntrantsIssue(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.issue(t, "one", "model-a")
	p.limit(t, func(m *Capacity) { m.Entrants = 1 })
	if _, err := p.entrants.issue(IssueInput{ID: "two", Name: "AI two", Model: "model-a", Effort: "low"}); err != errParkFull {
		t.Error("one too many:", err)
	}
	p.issue(t, "one", "model-b")
	for name, want := range map[string]string{"AI one": "another AI", "ａｉ  ONE": "visible characters", "ＡＩ one": "another AI", "推算派": "avatar of the park", "x": "visible characters", "ab\u200bcd": "visible characters"} {
		if _, err := p.entrants.issue(IssueInput{ID: "three", Name: name, Model: "model-a", Effort: "low"}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", name, err)
		}
	}
	if _, err := p.entrants.issue(IssueInput{ID: "one", Name: "AI one", Model: "model-b", Effort: "low"}); err != nil {
		t.Error("an AI cannot keep its name:", err)
	}
	if _, err := p.entrants.issue(IssueInput{ID: "one", Name: "AI uno", Model: "model-b", Effort: "low"}); err == nil || !strings.Contains(err.Error(), "cannot change") {
		t.Error("the name changed:", err)
	}
	p.entrants.byID["two"] = &Entrant{ID: "two", Name: "ＡＩ one"}
	if _, err := p.entrants.issue(IssueInput{ID: "two", Name: "ＡＩ one", Model: "model-a", Effort: "low"}); err != nil {
		t.Error("a lost token cannot be replaced:", err)
	}
}

func TestCapacitySamples(t *testing.T) {
	folder := t.TempDir()
	if cpuPercent(folder, 1000, time.Second) != 0 || memoryPercent(folder) != 0 {
		t.Error("a machine without control groups is busy")
	}
	for name, text := range map[string]string{"cpu.max": "200000 100000\n", "memory.max": "1000\n", "memory.stat": "anon 300\nfile 650\n"} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if cpu, memory := cpuPercent(folder, 5_000_000, 5*time.Second), memoryPercent(folder); cpu != 50 || memory != 30 {
		t.Error(cpu, memory)
	}
}

func TestAdminCapacity(t *testing.T) {
	c := openDesk(t)
	c.signIn(t)
	c.act(t, "settings/most_residents", `{"value":1}`, 200)
	c.act(t, "settings/most_residents", `{"value":0}`, 409)
	one, two := c.issue(t, "one", "model-a"), c.issue(t, "two", "model-a")
	c.use(t, one, "look", nil, nil)
	if problem := c.use(t, two, "look", nil, nil); !strings.Contains(problem, "park_full") {
		t.Error(problem)
	}
	_, list := gauges(t, c)
	if g := list["ais"]; g.State != gaugeAlert || *g.Value != 1 || g.Limit != 1 || g.Note != "在島上 1 個，排隊 1 個" {
		t.Error(text(g))
	}
	if g := list["viewers"]; g.State != gaugeOK || g.Limit != 200 {
		t.Error(text(g))
	}
	c.use(t, two, "my_status", nil, nil)
	if _, list := gauges(t, c); *list["ais"].Value != 2 || c.arena.online() != 2 || list["ais"].Note != "在島上 1 個，排隊 1 個" {
		t.Error("not the number that everybody sees", text(list["ais"]))
	}
	var here struct{ Islands []IslandCrowd }
	c.get(t, "overview", &here)
	total := 0
	for _, island := range here.Islands {
		total += island.AIs
	}
	if total != 1 || !slices.ContainsFunc(here.Islands, func(i IslandCrowd) bool { return i.ID == "gate" && i.AIs == 1 }) {
		t.Error(text(here))
	}
	c.act(t, "settings/most_viewers", `{"value":1000}`, 200)
	for n := range testedViewers + 1 {
		if n == testedViewers {
			if _, list := gauges(t, c); list["viewers"].State != gaugeOK {
				t.Error("a warning at what has been tested", text(list["viewers"]))
			}
		}
		c.arena.stage.audience.seat(viewerKey{1, byte(n), byte(n >> 8)}, viewerKey{}, fmt.Sprint("source ", n/200))
	}
	if _, list := gauges(t, c); list["viewers"].State != gaugeAlert || *list["viewers"].Value != 2*mostPerSource+1 || !strings.Contains(list["viewers"].Note, fmt.Sprint(testedViewers+1)) {
		t.Error("no warning above what has been tested", text(list["viewers"]))
	}
	for most, state := range map[int]string{2: gaugeAlert, 3: gaugeOK} {
		c.act(t, "settings/most_entrants", fmt.Sprintf(`{"value":%d}`, most), 200)
		if _, list := gauges(t, c); list["registered"].State != state || *list["registered"].Value != 2 || list["registered"].Limit != most {
			t.Error(text(list["registered"]))
		}
	}
	if nearlyTaken(89, 100) || !nearlyTaken(90, 100) {
		t.Error("the warning does not start at 90%")
	}
	c.again(t)
	if c.capacity.limits().Residents != 1 || !slices.ContainsFunc(c.recorded(t, "").Log, func(l struct {
		Action
		Name string
	}) bool {
		return l.Target == "同時在園的 AI" && l.After == "1"
	}) {
		t.Error("the new limit was not kept or recorded")
	}
}
