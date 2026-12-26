package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// guest is somebody at a browser. A test makes one for every person.
type guest struct {
	*park
	origin string
	cookie *http.Cookie
	host   string
}

func (p *park) guest(origin string) *guest { return &guest{park: p, origin: origin} }

func (g *guest) send(method, path, body string) *httptest.ResponseRecorder {
	return g.sendAs("", method, path, body)
}

func (g *guest) sendAs(bearer, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if g.origin != "" {
		req.Header.Set("X-Forwarded-For", g.origin)
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	if g.host != "" {
		req.Host = g.host
	}
	if g.cookie != nil {
		req.AddCookie(g.cookie)
	}
	recorder := httptest.NewRecorder()
	handler := g.handler
	if g.origin != "" {
		handler = fromPublicPort(handler)
	}
	handler.ServeHTTP(recorder, req)
	for _, cookie := range recorder.Result().Cookies() {
		g.cookie = cookie
	}
	return recorder
}

func (g *guest) cheer(show string, seat, hearts int) (int, string) {
	answer := g.send("POST", "/api/live/"+show+"/cheers", fmt.Sprintf(`{"seat":%d,"heart":%d}`, seat, hearts))
	var problem struct{ Code string }
	_ = json.Unmarshal(answer.Body.Bytes(), &problem)
	return answer.Code, problem.Code
}

// playing brings the park to the middle of a match and answers its show.
func (p *park) playing(t *testing.T) *Show {
	t.Helper()
	p.enter(t, "one", "reversi")
	p.wait(t, "one", playing)
	return p.arena.stage.showOf("one")
}

func (p *park) cheersOf(t *testing.T, show string) Cheers {
	t.Helper()
	var found Broadcast
	if status := p.fetch("/api/live/"+show, &found); status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	return found.Cheers
}

func TestCheersAdd(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID

	var all sync.WaitGroup
	for n := range 40 {
		all.Go(func() {
			g := p.guest(fmt.Sprintf("203.0.113.%d", n+1))
			for range 5 {
				if status, code := g.cheer(show, 1+n%2, 2); status != http.StatusOK {
					t.Errorf("status %d %s", status, code)
				}
			}
		})
	}
	all.Wait()
	if found := p.cheersOf(t, show); !found.Open || found.Seats[0].Heart != 200 || found.Seats[1].Heart != 200 || found.Seats[0].sum() != 200 {
		t.Fatalf("%+v", found)
	}

	for body, want := range map[string]int{
		`{"seat":1,"heart":1,"clap":1,"stick":1}`: 200,
		`{"seat":0,"heart":1}`:                    400,
		`{"seat":3,"heart":1}`:                    400,
		`{"seat":1}`:                              400,
		`{"seat":1,"heart":-1,"clap":2}`:          400,
		`{"seat":1,"heart":51}`:                   400,
		`{"seat":1,"heart":9223372036854775807,"clap":9223372036854775807}`: 400,
		`{"seat":1,"heart":"1"}`: 400,
		`[1]`:                    400,
		``:                       400,
	} {
		if answer := p.guest("198.51.100.1").send("POST", "/api/live/"+show+"/cheers", body); answer.Code != want {
			t.Errorf("%s: %d %s", body, answer.Code, answer.Body)
		}
	}
	if status, code := p.guest("").cheer("s999", 1, 1); status != 404 || code != "gone" {
		t.Error(status, code)
	}
	req := httptest.NewRequest("POST", "/api/live/"+show+"/cheers", strings.NewReader(`{"seat":1,"heart":1}`))
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	recorder := httptest.NewRecorder()
	if p.handler.ServeHTTP(recorder, req); recorder.Code != http.StatusForbidden {
		t.Error("another site can cheer:", recorder.Code)
	}
}

func TestCheersPace(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	c := p.arena.stage.cheers
	c.source = func() Pace { return Pace{Rate: 1000, Burst: 1000} }
	c.each, c.all = func() Pace { return Pace{Rate: 10, Burst: 20} }, func() Pace { return Pace{Rate: 20, Burst: 56} }

	fast := p.guest("203.0.113.1")
	if status, _ := fast.cheer(show, 1, 20); status != 200 {
		t.Fatal(status)
	}
	answer := fast.send("POST", "/api/live/"+show+"/cheers", `{"seat":2,"heart":15}`)
	if answer.Code != 429 || answer.Header().Get("Retry-After") != "2" {
		t.Fatal(answer.Code, answer.Header())
	}
	p.clock = p.clock.Add(1500 * time.Millisecond)
	if status, _ := fast.cheer(show, 2, 15); status != 200 {
		t.Error("still held back after the wait:", status)
	}

	for n := range 2 {
		p.guest(fmt.Sprintf("203.0.113.%d", n+2)).cheer(show, 1, 20)
	}
	if status, code := p.guest("203.0.113.9").cheer(show, 1, 20); status != 429 || code != "slow" {
		t.Error("a show has no limit:", status, code)
	}
	if found := p.cheersOf(t, show); found.Seats[0].Heart != 60 || found.Seats[1].Heart != 15 {
		t.Errorf("%+v", found)
	}
}

func TestCheersRefuse(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	g := p.guest("203.0.113.1")
	g.cheer(show, 1, 3)

	if err := p.controls.setOpen("cheer", false); err != nil {
		t.Fatal(err)
	}
	if status, code := g.cheer(show, 1, 1); status != 403 || code != "closed" {
		t.Error(status, code)
	}
	if found := p.cheersOf(t, show); found.Open || found.Note == "" || found.Seats[0].Heart != 3 {
		t.Errorf("%+v", found)
	}
	if err := p.controls.setOpen("cheer", true); err != nil {
		t.Fatal(err)
	}
	p.jail(t, g.id())
	if status, code := g.cheer(show, 1, 1); status != 403 || code != "jailed" {
		t.Error(status, code)
	}
	if answer := g.send("GET", "/api/live/"+show, ""); answer.Code != 200 {
		t.Error("jail also stops watching:", answer.Code)
	}
	if status, _ := p.guest("203.0.113.1").cheer(show, 1, 1); status != 200 {
		t.Error(status)
	}

	if _, err := p.sources.setBlocked("203.0.113.1", true); err != nil {
		t.Fatal(err)
	}
	if status, code := p.guest("203.0.113.1").cheer(show, 1, 1); status != 403 || code != "barred" {
		t.Error(status, code)
	}
	if found := p.cheersOf(t, show); found.Seats[0].Heart != 4 {
		t.Errorf("%+v", found)
	}
}

// The server is ahead of the screens, so nothing about cheers may change when
// the last move is out but not yet seen.
func TestCheersSecrecy(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t)
	g := p.guest("203.0.113.1")
	for p.clock.Before(show.end().Add(liveDelay - time.Second)) {
		p.pass(t, time.Second)
		if status, code := g.cheer(show.ID, 1, 1); status != 200 || !p.cheersOf(t, show.ID).Open {
			t.Fatalf("%v before viewers see the end: %d %s", show.end().Sub(p.clock), status, code)
		}
	}
	p.pass(t, 3*time.Second)
	if status, _ := g.cheer(show.ID, 1, 1); show.Status != over || status != 200 {
		t.Error("nobody can cheer for the winner:", show.Status, status)
	}
	p.pass(t, clearTable)
	if status, code := g.cheer(show.ID, 1, 1); status != 409 || code != "over" {
		t.Error(status, code)
	}
}

func TestCheersTidy(t *testing.T) {
	dir := t.TempDir()
	p := openPark(t, dir)
	show := p.playing(t).ID
	g := p.guest("203.0.113.1")
	g.cheer(show, 2, 7)
	p.pass(t, saveCheers+time.Second)

	p.start(t)
	if found := p.cheersOf(t, show); found.Seats[1].Heart != 7 {
		t.Fatalf("forgotten by a restart: %+v", found)
	}
	if status, _ := g.cheer(show, 2, 1); status != 200 || len(p.arena.stage.viewers.known) != 1 {
		t.Error("a restart makes everybody new:", status, len(p.arena.stage.viewers.known))
	}
	p.wait(t, "one", idle)
	p.pass(t, keptShows+saveCheers)
	if kept := p.arena.stage.cheers.shows; kept[show] != nil {
		t.Error("kept for good:", kept)
	}
}

func TestViewersEnter(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	for n := range newViewers {
		if status, code := p.guest("203.0.113.1").cheer(show, 1, 1); status != 200 {
			t.Fatal(n, status, code)
		}
	}
	if status, code := p.guest("203.0.113.1").cheer(show, 1, 1); status != 429 || code != "crowded" {
		t.Error(status, code)
	}
	invented := p.guest("203.0.113.1")
	invented.cookie = &http.Cookie{Name: guardedCookie, Value: strings.Repeat("a", 32)}
	if status, code := invented.cheer(show, 1, 1); status != 429 || code != "crowded" {
		t.Error("a made-up cookie gets around the limit:", status, code)
	}
	if status, _ := p.guest("203.0.113.2").cheer(show, 1, 1); status != 200 {
		t.Error("the limit of one source stops another:", status)
	}
	p.clock = p.clock.Add(time.Hour)
	if err := p.arena.stage.viewers.admit("later", "203.0.113.1", "203.0.113.1"); err != nil {
		t.Error(err)
	}
	for _, viewer := range p.arena.stage.viewers.known {
		if len(viewer.Visits) != 1 || !strings.HasPrefix(viewer.Visits[0].Source, "source:") {
			t.Errorf("%+v", viewer)
		}
	}
}

func TestViewersCookie(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	g := p.guest("203.0.113.1")
	if g.send("GET", "/api/live/"+show, ""); g.cookie != nil {
		t.Error("watching alone gives a cookie")
	}
	g.cheer(show, 1, 1)
	if c := g.cookie; c == nil || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode {
		t.Errorf("%+v", c)
	}
	for kind, want := range map[string]int{"text/plain": 415, "": 415, "application/json; charset=utf-8": 200} {
		req := httptest.NewRequest("POST", "/api/live/"+show+"/cheers", strings.NewReader(`{"seat":1,"heart":1}`))
		req.Header.Set("Content-Type", kind)
		recorder := httptest.NewRecorder()
		if p.handler.ServeHTTP(recorder, req); recorder.Code != want {
			t.Errorf("%q: %d", kind, recorder.Code)
		}
	}
}

func TestViewersCookieFitsTheAddress(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	for host, want := range map[string]http.Cookie{
		"park.example":     {Name: "__Host-octopark_viewer", Path: "/", Secure: true},
		"park.example:443": {Name: "__Host-octopark_viewer", Path: "/", Secure: true},
		parkName:           {Name: "octopark_viewer", Path: "/api/", Secure: true},
		parkName + ":443":  {Name: "octopark_viewer", Path: "/api/", Secure: true},
	} {
		g := p.guest("203.0.113.1")
		g.host = host
		g.cheer(show, 1, 1)
		c := g.cookie
		if c == nil || c.Name != want.Name || c.Path != want.Path || c.Secure != want.Secure || c.Domain != "" {
			t.Fatalf("%s: %+v", host, c)
		}
		secret := c.Value
		if g.cheer(show, 1, 1); g.cookie.Value != secret {
			t.Error(host, "does not know its viewer again")
		}
		if g.send("POST", "/api/viewer/forget", "{}"); g.cookie.Name != want.Name || g.cookie.Path != want.Path || g.cookie.MaxAge >= 0 {
			t.Errorf("%s: forgotten with %+v", host, g.cookie)
		}
	}
	inside := p.guest("")
	if inside.cheer(show, 1, 1); inside.cookie == nil || inside.cookie.Name != "octopark_viewer" || inside.cookie.Secure {
		t.Errorf("inside: %+v", inside.cookie)
	}
	// Another app below the same domain can set a cookie with the first name for all of them.
	planted := p.guest("203.0.113.2")
	planted.host, planted.cookie = "park.example", &http.Cookie{Name: viewerCookie, Value: strings.Repeat("a", 32)}
	if planted.cheer(show, 1, 1); planted.cookie.Name != guardedCookie || planted.cookie.Value == strings.Repeat("a", 32) {
		t.Errorf("a planted cookie: %+v", planted.cookie)
	}
}

func TestOpenCrowd(t *testing.T) {
	p := openPark(t, t.TempDir())
	if err := p.putSetting("Alice", "cheer_each", 2); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"cheer_each", "cheer_source", "cheer_show", "phrase_gap", "phrase_source", "phrase_show", "chat_gap", "chat_source", "chat_lounge", "chat_park"} {
		if err := p.putSetting("Alice", id, 0); err == nil {
			t.Error(id, "can be 0")
		}
	}
	p.start(t)
	if pace := p.arena.stage.cheers.each(); pace != (Pace{Rate: 2, Burst: 12}) {
		t.Error("a restart forgets the limit:", pace)
	}
	ready := map[string]bool{}
	for _, item := range p.controls.listSwitches() {
		ready[item.ID] = item.Ready
	}
	if !ready["cheer"] || ready["chat"] {
		t.Error("the console shows the wrong switches as in use:", ready)
	}
}
