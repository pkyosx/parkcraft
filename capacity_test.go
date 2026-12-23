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
	expect(2, 3)
	for id := range calls {
		if known := p.resident(id) != nil; known != (id == "one" || id == "two") {
			t.Error(id, "is a resident:", known)
		}
	}

	calls["one"]("leave", nil, "")
	expect(1, 3)
	calls["four"]("look", nil, "前面有 1 位")
	calls["one"]("look", nil, "前面有 3 位")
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
		{"203.0.113.3", "/api/islands/gate/1", 503}, {"203.0.113.3", "/", 200}, {"203.0.113.1", "/api/islands/gate/1", 200},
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
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Viewers = 12 })
	ends := p.clock.Add(20 * time.Second)
	p.arena.stage.audience.showEnds = func() time.Time { return ends }
	crowd := func() (in int) {
		for n := range 20 {
			if p.watches(fmt.Sprintf("2001:db8:0:%x::1", n), "Safari", "") == 200 {
				in++
			}
		}
		return in
	}
	if in := crowd(); in != 9 {
		t.Fatal(in, "from one line got in before the park was nearly full")
	}
	for n := range 3 {
		if code := p.watches(fmt.Sprintf("203.0.113.%d", n), "Safari", ""); code != 200 {
			t.Fatal("no room for others", n, code)
		}
	}
	if code := p.watches("198.51.100.1", "Safari", ""); code != 503 {
		t.Fatal("more than the park takes", code)
	}
	p.clock = p.clock.Add(10 * time.Second)
	if in := crowd(); in != 9 {
		t.Error("only", in, "could watch until the show was over")
	}
	for n := range 3 {
		p.watches(fmt.Sprintf("203.0.113.%d", n), "Safari", "")
	}
	p.clock = ends
	if in := crowd(); in != 6 {
		t.Error("the line took", in, "places, not its share and what others leave free")
	}
	if code := p.watches("198.51.100.1", "Safari", ""); code != 200 {
		t.Error("still no room", code)
	}
	if code := p.watches("203.0.113.1", "Safari", ""); code != 200 {
		t.Error("somebody with one place was sent away", code)
	}
}

func TestEntrantsIssue(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.issue(t, "one", "model-a")
	p.limit(t, func(m *Capacity) { m.Entrants = 1 })
	if _, err := p.entrants.issue(IssueInput{ID: "two", Name: "AI two", Model: "model-a", Effort: "low"}); err != errParkFull {
		t.Error("one too many:", err)
	}
	p.issue(t, "one", "model-b")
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
	if g := list["ais"]; g.State != gaugeAlert || *g.Value != 1 || g.Limit != 1 || g.Note != "排隊 1 個" {
		t.Error(text(g))
	}
	if g := list["viewers"]; g.State != gaugeOK || g.Limit != 200 {
		t.Error(text(g))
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
