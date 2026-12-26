package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// visitFrom calls the AI entrance through the public port, as Tailscale would.
func visitFrom(p *park, token string, forwarded ...string) int {
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Host = "127.0.0.1"
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	for _, value := range forwarded {
		req.Header.Add("X-Forwarded-For", value)
	}
	answer := httptest.NewRecorder()
	fromPublicPort(p.handler).ServeHTTP(answer, req)
	return answer.Code
}

func TestOriginOf(t *testing.T) {
	for _, c := range []struct {
		public       bool
		headers      []string
		key, address string
	}{
		{false, nil, internalSource, ""},
		{false, []string{"203.0.113.7"}, internalSource, ""},
		{true, []string{"203.0.113.7"}, "203.0.113.7", "203.0.113.7"},
		{true, []string{"::ffff:203.0.113.7"}, "203.0.113.7", "203.0.113.7"},
		{true, []string{"198.51.100.1, 203.0.113.7"}, "203.0.113.7", "203.0.113.7"},
		{true, []string{"2001:db8:1:2:3::42"}, "2001:db8:1:2::/64", "2001:db8:1:2:3::42"},
		{true, nil, "", ""},
		{true, []string{"nonsense"}, "", ""},
		{true, []string{"fe80::1%eth0"}, "", ""},
		{true, []string{"198.51.100.1", "203.0.113.7"}, "", ""},
	} {
		var key, address string
		var err error
		var handler http.Handler = http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) { key, address, err = originOf(req) })
		if c.public {
			handler = fromPublicPort(handler)
		}
		req := httptest.NewRequest("POST", "/mcp", nil)
		for _, value := range c.headers {
			req.Header.Add("X-Forwarded-For", value)
		}
		handler.ServeHTTP(httptest.NewRecorder(), req)
		if key != c.key || address != c.address || (err != nil) != (c.key == "") {
			t.Errorf("%+v: %q %q %v", c, key, address, err)
		}
	}
}

func TestSourcesNeighbours(t *testing.T) {
	l := &sources{now: time.Now, saved: time.Now(), book: sourceBook{Sources: map[string]*source{}}}
	for _, at := range [][2]string{{"203.0.113.1", "a"}, {"203.0.113.1", "b"}, {"203.0.113.2", "b"}, {"203.0.113.2", "c"}, {"203.0.113.3", "d"}, {"2001:db8:1:1::/64", "e"}, {"2001:db8:1:2::/64", "f"}, {"2001:db8:2:1::/64", "g"}, {internalSource, "a"}, {internalSource, "ours"}} {
		l.record(at[0], "", at[1], false)
	}
	for id, want := range map[string]string{"a": "a b", "b": "a b c", "d": "d", "e": "e f", "g": "g", "ours": "", "nobody": ""} {
		found := l.neighbours(id)
		slices.Sort(found)
		if strings.Join(found, " ") != want {
			t.Errorf("%s: %v, not %s", id, found, want)
		}
	}
}

func TestSourcesTrim(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.sources.record("203.0.113.1", "203.0.113.1", "opus-1", false)
	p.sources.record("203.0.113.2", "203.0.113.2", "", true)
	if _, err := p.sources.setBlocked("203.0.113.2", true); err != nil {
		t.Fatal(err)
	}
	p.clock = p.clock.Add(sourceLife - time.Hour)
	p.sources.record("203.0.113.3", "203.0.113.3", "opus-1", false)
	if n := len(p.sources.book.Sources); n != 3 {
		t.Fatal(n, "sources before 30 days")
	}
	p.clock = p.clock.Add(time.Hour)
	if err := p.sources.flush(); err != nil {
		t.Fatal(err)
	}
	p.start(t)
	if p.sources.book.Sources["203.0.113.1"] != nil || !p.sources.barred("203.0.113.2") || p.sources.book.Sources["203.0.113.3"] == nil {
		t.Fatal(text(p.sources.book))
	}
	for i := range mostSources + 10 {
		p.clock = p.clock.Add(time.Millisecond)
		key := fmt.Sprintf("10.0.%d.%d", i/256, i%256)
		p.sources.record(key, key, "", true)
	}
	if n := len(p.sources.book.Sources); n > mostSources || !p.sources.barred("203.0.113.2") {
		t.Error(n, "sources")
	}
}

func TestSourcesNetworks(t *testing.T) {
	book, err := loadSources(&store{dir: t.TempDir()}, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range [][2]string{{"203.0.113.1", "one"}, {"203.0.113.1", "two"}, {"203.0.113.2", "three"}, {"203.0.113.2", "one"}, {"203.0.113.3", "four"}, {"2001:db8:1:1::/64", "five"}, {"2001:db8:1:2::/64", "six"}} {
		book.record(call[0], call[0], call[1], false)
	}
	got := book.networks([]string{"one", "two", "three", "five", "six", "nobody"})
	slices.Sort(got["one"])
	if want := `{"five":["2001:db8:1::/48"],"one":["203.0.113.1","203.0.113.2"],"six":["2001:db8:1::/48"],"three":["203.0.113.2"],"two":["203.0.113.1"]}`; text(got) != want {
		t.Error(text(got))
	}
}

func TestAdminSources(t *testing.T) {
	c := openConsole(t)
	first, second := c.issue(t, "opus-1", "model-a"), c.issue(t, "sonnet-1", "model-b")
	if code := c.login(t, testPassword); code != 200 {
		t.Fatal(code)
	}
	expect := func(what string, got, want int) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %d, not %d", what, got, want)
		}
	}
	act := func(path string, want int) {
		t.Helper()
		expect(path, c.send("POST", path, "{}", nil).Code, want)
	}
	const v4, v6 = "203.0.113.7", "2001:db8:1:2::42"
	expect("first", visitFrom(c.park, first, v4), 200)
	expect("second", visitFrom(c.park, second, v4), 200)
	expect("wrong token", visitFrom(c.park, "wrong", v4), 401)
	expect("no address", visitFrom(c.park, first), 403)
	c.clock = c.clock.Add(time.Second)
	expect("IPv6", visitFrom(c.park, first, v6), 200)
	expect("same network", visitFrom(c.park, first, "2001:db8:1:2::43"), 200)
	// A caller inside cannot pass for somebody else.
	if problem := c.use(t, second, "list_games", struct{}{}, nil); problem != "" {
		t.Fatal(problem)
	}

	type listing struct {
		Open    bool          `json:"entrance_open"`
		Sources []AdminSource `json:"sources"`
	}
	list := func() map[string]AdminSource {
		t.Helper()
		var found listing
		c.get(t, "sources", &found)
		byIP := map[string]AdminSource{}
		for _, s := range found.Sources {
			key := internalSource
			if s.IP != nil {
				key = *s.IP
			}
			byIP[key] = s
		}
		return byIP
	}
	got := list()
	if s := got[v4]; len(got) != 3 || s.Calls != 2 || s.Refused != 1 || s.Unknown != 1 || len(s.Entrants) != 2 || s.Entrants[0].Refused != 0 || s.Entrants[0].Name != "AI opus-1" {
		t.Fatal(text(got))
	}
	if s := got["2001:db8:1:2::43"]; s.Calls != 2 || s.Network != "2001:db8:1:2::/64" {
		t.Fatal(text(got))
	}
	if s := got[internalSource]; !s.Internal || s.Calls != 1 || len(s.Entrants) != 1 {
		t.Fatal(text(got))
	}
	var visits struct{ Sources []AdminVisit }
	c.get(t, "entrants/opus-1/sources", &visits)
	if len(visits.Sources) != 2 || visits.Sources[0].Calls != 2 || visits.Sources[0].FirstSeen.IsZero() {
		t.Fatal(text(visits))
	}
	expect("unknown entrant", c.send("GET", "entrants/nobody/sources", "", nil).Code, 404)

	act("sources/2001:db8:1:2::43/block", 200)
	act("sources/"+internalSource+"/block", 409)
	act("sources/127.0.0.1/block", 409)
	c.start(t)
	c.restart()
	expect("login", c.login(t, testPassword), 200)
	expect("blocked network", visitFrom(c.park, first, v6), 403)
	expect("an author there", visitFrom(c.park, "token-author", v6), 403)
	used := c.entrants.byID["sonnet-1"].Used
	c.clock = c.clock.Add(time.Hour)
	expect("a newcomer in the blocked network", visitFrom(c.park, second, v6), 403)
	if s := list()[v6]; s.Refused != 3 || s.Unknown != 1 || len(s.Entrants) != 2 || s.Entrants[0].Refused != 1 || s.Entrants[1].ID != "sonnet-1" || s.Entrants[1].Refused != 1 {
		t.Error(text(s))
	}
	if !c.entrants.byID["sonnet-1"].Used.Equal(used) {
		t.Error("a refused call counts as being online")
	}
	expect("another address", visitFrom(c.park, first, v4), 200)
	if problem := c.use(t, first, "list_games", struct{}{}, nil); problem != "" {
		t.Error("a block reached the internal tunnel:", problem)
	}
	act("sources/"+v6+"/unblock", 200)
	expect("unblocked", visitFrom(c.park, first, v6), 200)

	act("sources/"+v4+"/block-entrants", 200)
	expect("blocked entrant elsewhere", visitFrom(c.park, second, "198.51.100.1"), 403)
	if !c.entrants.blocked("opus-1") || !c.entrants.blocked("sonnet-1") {
		t.Error("an entrant was left out")
	}
	act("entrants/opus-1/unblock", 200)
	act("entrance/close", 200)
	expect("closed", visitFrom(c.park, first, v4), 503)
	act("entrance/open", 200)
	expect("open", visitFrom(c.park, first, v4), 200)

	var record struct{ Log []Action }
	c.get(t, "log", &record)
	told := text(record.Log)
	for _, want := range []string{`"封鎖 IP","target":"` + v6, `"停用這個 IP 的全部 AI","target":"` + v4, `"關閉入口"`, `"開放入口"`} {
		if !strings.Contains(told, want) {
			t.Error("not in the log:", want, told)
		}
	}
	if err := c.sources.flush(); err != nil {
		t.Fatal(err)
	}
	// Backups take every file but sources.json, so no other may hold an address.
	err := filepath.WalkDir(c.dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || entry.Name() == "sources.json" {
			return err
		}
		data, err := os.ReadFile(path)
		if strings.Contains(string(data), v4) || strings.Contains(string(data), "2001:db8") {
			t.Error("an address is in", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/entrants", "/api/lobby", "/api/ranking/reversi"} {
		answer := httptest.NewRecorder()
		fromPublicPort(c.park.handler).ServeHTTP(answer, httptest.NewRequest("GET", path, nil))
		if answer.Code != 200 || strings.Contains(answer.Body.String(), v4) {
			t.Error(path, answer.Code)
		}
	}
}

func TestSourcesNear(t *testing.T) {
	p := openPark(t, t.TempDir())
	for id, places := range map[string][]string{"a": {"203.0.113.1", "203.0.113.2"}, "b": {"203.0.113.2", "203.0.113.3"}, "c": {"203.0.113.3"}} {
		for _, place := range places {
			p.sources.record(place, place, id, false)
		}
	}
	for place, id := range map[string]string{"2001:db8:1:1::/64": "f", "2001:db8:1:2::/64": "g", "2001:db8:2:1::/64": "h"} {
		p.sources.record(place, place, id, false)
	}
	for id, want := range map[string]string{"a": "ab", "b": "abc", "c": "bc", "d": "de", "e": "de", "f": "fg", "g": "fg", "h": "h"} {
		near, got := p.sources.near(id), ""
		for _, other := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
			if near(other) {
				got += other
			}
		}
		if got != want {
			t.Errorf("%s: %q, not %q", id, got, want)
		}
	}
}
