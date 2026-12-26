package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// What an entrant can choose, short enough for the limits. Both would add an
// element to a page that takes text for HTML.
const (
	hostileName  = `<b id=pwn>名`
	hostileStyle = `<img src=x id=pwn onerror="document.title='pwn'">`
)

// offlineHarness opens the replay that viewers download, made by the real script.
const offlineHarness = `<!doctype html><meta charset="utf-8"><p id="verdict">waiting</p>
<script src="/tables.js"></script><script src="/download.js"></script>
<script>(async () => {
  const id = new URLSearchParams(location.search).get("id");
  const match = await json("/api/matches/" + id);
  const page = await offlinePage(match, {kind: "reversi", rules: {title: "黑白棋"}});
  const frame = document.createElement("iframe");
  frame.srcdoc = page;
  frame.onload = () => setTimeout(() => {
    const inside = frame.contentDocument;
    document.getElementById("verdict").textContent = (inside.querySelector("#pwn") ? "injected" : "clean") + " " + (inside.body.textContent.includes("<b id=pwn>") ? "shown" : "missing");
  }, 500);
  document.body.append(frame);
})()</script>`

// TestPagesHostileNames opens every page in a real browser. CHROME names it; the
// pages job in CI sets it, and that job fails if this test did not run.
func TestPagesHostileNames(t *testing.T) {
	chrome := os.Getenv("CHROME")
	if chrome == "" {
		t.Skip("CHROME is not set")
	}
	c := openConsole(t)
	enter := func(id string) {
		t.Helper()
		issued, err := c.entrants.issue(IssueInput{ID: id, Name: hostileName + id, Model: `<b id=pwn>model`, Effort: "low"})
		if err != nil {
			t.Fatal(err)
		}
		var up Uploaded
		if problem := c.use(t, issued.Token, "submit_avatar", UploadInput{"reversi", hostileName + id, hostileStyle, lastLegal}, &up); problem != "" || up.Version != 1 {
			t.Fatal(problem, text(up))
		}
	}
	enter("one")
	enter("two")
	c.join(t, "one", "reversi")
	c.wait(t, "one", playing)
	match := c.wait(t, "one", idle).Last.Match
	c.pass(t, resultHold)
	c.join(t, "one", "reversi")
	c.wait(t, "one", playing)
	c.join(t, "two", "reversi")
	c.pass(t, 20*time.Second)

	said := hostileName + "one"
	if _, err := c.Resort.cases.open(Case{
		Subject: Party{aiKind, "one", said}, Origin: "report", Rule: "override", Charge: said, Scan: said, Review: said, Reason: said, Judge: said,
		Evidence: []Utterance{{ID: "u1", Kind: "say", Place: said, From: said, Text: said}},
	}, []Party{{aiKind, "two", said}}); err != nil {
		t.Fatal(err)
	}
	c.journal.note(Action{Who: said, Action: "停用 AI", Target: "one", Before: said, After: said, OK: true, Detail: said})
	c.feeds.said = func(string, string) []Utterance {
		return []Utterance{{ID: "u1", Kind: "say", Place: said, From: said, Text: hostileStyle}}
	}
	c.feeds.undecided = func() []Undecided {
		return []Undecided{{ID: "c1", Subject: Party{aiKind, "two", said}, Origin: hostileStyle, Failure: hostileStyle}}
	}
	// Nobody has decided about this one when the court closes, so the owner is asked.
	if err := c.controls.setOpen(courtSwitch, true); err != nil {
		t.Fatal(err)
	}
	line := []Utterance{{ID: "u9", Kind: saying, At: c.clock, Place: "gate/arch", From: "one", Text: hostileName}}
	noticed := sighting{Suspect{ID: "v1", Kind: flaggedSuspect, At: c.clock, Who: "one", Why: said, Records: line}, line}
	c.patrols.suspects = []Suspect{noticed.Suspect}
	c.sue(noticed)
	if err := c.controls.setOpen(courtSwitch, false); err != nil {
		t.Fatal(err)
	}
	if c.court.tend(); len(c.court.list()) != 1 || c.court.list()[0].Stage != atOwner {
		t.Fatal("nobody is asked:", text(c.court.list()))
	}
	if err := c.controls.announce(hostileName, 1); err != nil {
		t.Fatal(err)
	}

	if _, err := c.entrants.issue(IssueInput{ID: "writer", Name: hostileName + "writer", Model: "model", Effort: "low"}); err != nil {
		t.Fatal(err)
	}
	isles := c.arena.isles
	isles.wake("writer")
	isles.mu.Lock()
	trip := isles.holiday.trip(isles.residents["writer"])
	trip.Words = hostileStyle
	isles.holiday.state.Park.Running = []*Gathering{{
		ID: "story-1-1", Spot: Spot{"lighthouse", 1, "campfire"}, Kind: story, Start: c.clock, End: c.clock.Add(time.Hour),
		Lines: []StoryLine{{ID: "story-1-1-1", By: "writer", Text: hostileStyle, At: c.clock}}, Guests: []*Guest{{ID: "writer", Here: true}},
	}}
	isles.sleep(isles.residents["writer"], c.clock)
	isles.mu.Unlock()

	public := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/offline-harness" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(offlineHarness))
			return
		}
		if req.URL.Path == "/hold" {
			time.Sleep(3 * time.Second)
			return
		}
		if req.URL.Path == "/" || req.URL.Path == "/reversi" || req.URL.Path == "/postcards" {
			// These pages draw themselves after loading. The browser waits for the
			// picture in real time, so that they can.
			page := httptest.NewRecorder()
			req.Header.Del("Accept-Encoding")
			c.park.handler.ServeHTTP(page, req)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(page.Body.String() + `<img src="/hold" alt="">`))
			return
		}
		c.park.handler.ServeHTTP(w, req)
	}))
	defer public.Close()
	// The browser starts without a cookie, so the login is added on the way.
	desk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if c.cookie != nil {
			req.AddCookie(c.cookie)
		}
		c.handler.ServeHTTP(w, req)
	}))
	defer desk.Close()
	if code := c.login(t, testPassword); code != 200 {
		t.Fatal(code)
	}
	c.handler = newAdminAt(c, strings.TrimPrefix(desk.URL, "http://"))

	open := func(address string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		page, err := exec.CommandContext(ctx, chrome, "--headless=new", "--no-sandbox", "--disable-gpu", "--no-first-run", "--force-prefers-reduced-motion",
			"--user-data-dir="+t.TempDir(), "--window-size=1400,1600", "--virtual-time-budget=6000", "--dump-dom", address).Output()
		if err != nil {
			t.Fatalf("%s: %v", address, err)
		}
		return string(page)
	}
	for name, address := range map[string]string{
		"home":               public.URL + "/",
		"live match":         public.URL + "/reversi",
		"ranking":            public.URL + "/ranking?game=reversi&avatar=one-reversi",
		"postcards":          public.URL + "/postcards",
		"replay":             public.URL + "/watch?match=" + match,
		"console, entrants":  desk.URL + "/admin/#entrants",
		"console, avatars":   desk.URL + "/admin/#avatars",
		"console, version":   desk.URL + "/admin/#avatars?id=one-reversi&version=1",
		"console, matches":   desk.URL + "/admin/#matches",
		"console, queue":     desk.URL + "/admin/#queue",
		"console, sources":   desk.URL + "/admin/#sources",
		"console, residents": desk.URL + "/admin/#residents",
		"console, profile":   desk.URL + "/admin/#residents?kind=ai&id=one",
		"console, cases":     desk.URL + "/admin/#cases",
		"console, log":       desk.URL + "/admin/#log",
		"console, court":     desk.URL + "/admin/#court",
		"console, suspects":  desk.URL + "/admin/#suspects",
		"console, controls":  desk.URL + "/admin/#controls",
	} {
		page := open(address)
		if strings.Contains(page, `id="pwn"`) || strings.Contains(page, "<title>pwn") {
			t.Errorf("%s: a name became part of the page", name)
		}
		// Otherwise the page proves nothing.
		if !strings.Contains(page, "&lt;b id=pwn&gt;") {
			t.Errorf("%s: the name is not on the page", name)
		}
	}
	if page := open(desk.URL + "/admin/#court"); !strings.Contains(page, "<dt>為什麼停下</dt><dd class=\"wrap\">法院關閉了</dd>") {
		t.Error("the court does not tell why the trial waits for the owner")
	}
	if page := open(public.URL + "/offline-harness?id=" + match); !strings.Contains(page, `<p id="verdict">clean shown</p>`) {
		at := strings.Index(page, `<p id="verdict">`)
		t.Errorf("downloaded replay: %.60s", page[max(at, 0):])
	}
}

// newAdminAt keeps the login of the console but answers at another address.
func newAdminAt(c *console, host string) http.Handler {
	return newAdmin(c.Resort, AdminConfig{Host: host, PasswordFile: c.file, People: []string{"Alice"}}).handler()
}
