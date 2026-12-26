package main

import (
	"encoding/json"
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

const (
	consoleHost  = "127.0.0.1:18753"
	testPassword = "correct horse battery"
)

type console struct {
	*park
	handler http.Handler
	file    string
	cookie  *http.Cookie
	token   string
}

func openConsole(t *testing.T) *console {
	t.Helper()
	return consoleOf(t, openPark(t, t.TempDir()))
}

func consoleOf(t *testing.T, p *park) *console {
	t.Helper()
	c := &console{park: p, file: filepath.Join(t.TempDir(), "admin.json")}
	if err := setAdminPassword(strings.NewReader(testPassword+"\n"), c.file); err != nil {
		t.Fatal(err)
	}
	c.restart()
	return c
}

func (c *console) restart() {
	c.handler = newAdmin(c.Resort, AdminConfig{Host: consoleHost, PasswordFile: c.file, BackupFile: c.file + ".backup", People: []string{"Alice", "Bob"}, Helper: "Helper"}).handler()
}

func (c *console) send(method, path, body string, change func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/admin/api/"+path, strings.NewReader(body))
	req.Host = consoleHost
	if method != "GET" {
		req.Header.Set("Origin", "http://"+consoleHost)
		req.Header.Set("X-Admin-Token", c.token)
	}
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	if change != nil {
		change(req)
	}
	answer := httptest.NewRecorder()
	c.handler.ServeHTTP(answer, req)
	return answer
}

func (c *console) login(t *testing.T, password string) int {
	t.Helper()
	answer := c.send("POST", "login", fmt.Sprintf(`{"name":"Alice","password":%q}`, password), nil)
	if answer.Code == 200 {
		var body struct{ Token string }
		_ = json.Unmarshal(answer.Body.Bytes(), &body)
		c.token, c.cookie = body.Token, answer.Result().Cookies()[0]
	}
	return answer.Code
}

func (c *console) get(t *testing.T, path string, value any) {
	t.Helper()
	answer := c.send("GET", path, "", nil)
	if answer.Code != 200 {
		t.Fatal(path, answer.Code, answer.Body)
	}
	if err := json.Unmarshal(answer.Body.Bytes(), value); err != nil {
		t.Fatal(err)
	}
}

func TestAdminLogin(t *testing.T) {
	c := openConsole(t)
	expect := func(what string, got, want int) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %d, not %d", what, got, want)
		}
	}
	expect("no login", c.send("GET", "summary", "", nil).Code, 401)
	expect("a name that is not ours", c.send("POST", "login", fmt.Sprintf(`{"name":"Eve","password":%q}`, testPassword), nil).Code, 400)
	expect("wrong password", c.login(t, "nope"), 403)
	expect("right password", c.login(t, testPassword), 200)
	if !c.cookie.HttpOnly || c.cookie.SameSite != http.SameSiteStrictMode {
		t.Error("the cookie is not protected")
	}
	expect("logged in", c.send("GET", "summary", "", nil).Code, 200)
	for name, change := range map[string]func(*http.Request){
		"another host name": func(r *http.Request) { r.Host = "park.example.com" },
		"through a proxy":   func(r *http.Request) { r.Header.Set("X-Forwarded-For", "127.0.0.1") },
		"another web page":  func(r *http.Request) { r.Header.Set("Origin", "http://evil.example") },
		"no origin":         func(r *http.Request) { r.Header.Del("Origin") },
		"no token":          func(r *http.Request) { r.Header.Del("X-Admin-Token") },
		"token of someone":  func(r *http.Request) { r.Header.Set("X-Admin-Token", "x") },
	} {
		expect(name, c.send("POST", "sign-ups/pause", "", change).Code, 403)
	}
	if c.arena.stage.state.Paused {
		t.Error("a refused request had an effect")
	}
	expect("a proper request", c.send("POST", "sign-ups/pause", "", nil).Code, 200)
	c.clock = c.clock.Add(ownerLife)
	expect("after a week without use", c.send("GET", "summary", "", nil).Code, 401)
	expect("again", c.login(t, testPassword), 200)
	if err := setAdminPassword(strings.NewReader("another long password"), c.file); err != nil {
		t.Fatal(err)
	}
	expect("after a new password", c.send("GET", "summary", "", nil).Code, 401)
	expect("old password", c.login(t, testPassword), 403)
	for i := range loginTries - 1 {
		want := 403
		if i == loginTries-2 {
			want = 429
		}
		expect("guess", c.login(t, "guess"), want)
	}
	expect("right password while locked", c.login(t, "another long password"), 429)
	c.clock = c.clock.Add(loginLock)
	expect("after the lock", c.login(t, "another long password"), 200)
	expect("logout", c.send("POST", "logout", "", nil).Code, 200)
	expect("after logout", c.send("GET", "summary", "", nil).Code, 401)
	if setAdminPassword(strings.NewReader("short"), c.file) == nil {
		t.Error("a short password was accepted")
	}
	data, _ := os.ReadFile(c.file)
	log, _ := os.ReadFile(filepath.Join(c.dir, "admin-log.jsonl"))
	if strings.Contains(string(data)+string(log), "password\"") || strings.Contains(string(data)+string(log), "guess") {
		t.Error("a password was stored")
	}
	public := httptest.NewRecorder()
	c.park.handler.ServeHTTP(public, httptest.NewRequest("GET", "/admin/", nil))
	expect("console on the public port", public.Code, 404)
}

type summaryAnswer struct {
	Entrants struct {
		Total, Blocked int
		Issued         int `json:"issued_only"`
		Active         int `json:"active_24h"`
	}
	Avatars struct {
		Total, House, Entrants int
		Games                  []struct {
			Game            string
			House, Entrants int
		} `json:"by_game"`
	}
	Matches struct{ Total, Today int }
	Live    Overview
}

type matchesAnswer struct {
	Total, Pages int
	Matches      []MatchRow
}

func TestAdminSummary(t *testing.T) {
	c := openConsole(t)
	token := c.issue(t, "opus-1", "model-a")
	c.issue(t, "sonnet-1", "model-b")
	run, err := c.arena.start(operator, RunInput{Avatars: []string{"reversi-corner", "reversi-mobility"}, Rounds: 2})
	if err != nil {
		t.Fatal(err)
	}
	finished(t, c.arena, run.ID)
	for _, source := range []string{lastLegal, crashing} {
		c.upload(t, token, "reversi", "潮汐派", source)
		c.join(t, "opus-1", "reversi")
		c.wait(t, "opus-1", playing)
		c.wait(t, "opus-1", idle)
	}
	if c.login(t, testPassword) != 200 {
		t.Fatal("no login")
	}
	var s summaryAnswer
	c.get(t, "summary", &s)
	if s.Entrants.Total != 1 || s.Entrants.Issued != 1 || s.Entrants.Active != 1 || s.Avatars.House != len(builtInIDs) || s.Avatars.Entrants != 1 {
		t.Error(text(s))
	}
	if s.Matches.Total != run.Total+2 {
		t.Errorf("%d matches, not %d", s.Matches.Total, run.Total+2)
	}
	var list matchesAnswer
	c.get(t, "matches", &list)
	kinds := map[string]int{}
	for _, m := range list.Matches {
		kinds[m.Kind]++
		if _, err := c.replay(m.ID); err != nil || len(m.Players) != 2 {
			t.Errorf("%+v %v", m, err)
		}
	}
	if list.Total != s.Matches.Total || kinds["live"] != 2 || kinds["tournament"] != run.Total {
		t.Error(list.Total, kinds)
	}
	for query, want := range map[string]int{"game=hearts": 0, "avatar=opus-1-reversi": 2, "status=failed": 0, "day=today": s.Matches.Today} {
		if c.get(t, "matches?"+query, &list); list.Total != want || len(list.Matches) != want {
			t.Errorf("%s: %d, %d shown, not %d", query, list.Total, len(list.Matches), want)
		}
	}
	c.clock = c.clock.Add(2 * day)
	if c.login(t, testPassword) != 200 {
		t.Fatal("no login")
	}
	if c.get(t, "summary", &s); s.Matches.Today != 0 || s.Matches.Total == 0 {
		t.Error("earlier matches count for today", text(s))
	}

	var avatars struct{ Avatars []AdminAvatar }
	c.get(t, "avatars", &avatars)
	if len(avatars.Avatars) != s.Avatars.Total {
		t.Error("the list and the total differ")
	}
	at := slices.IndexFunc(avatars.Avatars, func(a AdminAvatar) bool { return a.ID == "opus-1-reversi" })
	mine := avatars.Avatars[at]
	if len(mine.Versions) != 2 || mine.Versions[0].Errors != 0 || mine.Versions[1].Errors == 0 {
		t.Fatal(text(mine))
	}
	var version struct {
		Code     string
		Warnings []VersionProblem
		Errors   []VersionProblem
		Total    int `json:"errors_total"`
	}
	c.get(t, "avatars/opus-1-reversi/2", &version)
	if version.Code != crashing || len(version.Warnings) == 0 || version.Total != mine.Versions[1].Errors || len(version.Errors) == 0 || version.Errors[0].Line != 5 {
		t.Error(text(version))
	}
	if c.send("GET", "avatars/opus-1-reversi/9", "", nil).Code != 404 {
		t.Error("a version that does not exist")
	}
}

func TestAdminQueue(t *testing.T) {
	c := openConsole(t)
	if c.login(t, testPassword) != 200 {
		t.Fatal("no login")
	}
	act := func(path, body string, want int) {
		t.Helper()
		if answer := c.send("POST", path, body, nil); answer.Code != want {
			t.Fatal(path, answer.Code, answer.Body)
		}
	}
	queue := func(status string) []QueueItem {
		t.Helper()
		var list struct{ Queue []QueueItem }
		c.get(t, "queue", &list)
		return slices.DeleteFunc(list.Queue, func(q QueueItem) bool { return q.Status != status || q.Kind != liveShow })
	}
	for _, id := range []string{"one", "two", "three", "four", "five", "six", "seven", "eight"} {
		c.enter(t, id, "reversi")
	}
	act("sign-ups/pause", "", 200)
	c.pass(t, 5*time.Second)
	var s summaryAnswer
	if c.get(t, "summary", &s); !s.Live.Paused || s.Live.Queued != 8 || s.Live.Longest != 5 || len(queue(inQueue)) != 8 {
		t.Fatal(text(s))
	}
	c.wait(t, "one", playing)
	c.pass(t, 5*time.Second)
	waiting, on := queue(scheduled), queue(playing)
	if len(waiting) != 1 || len(on) != guestTables || !waiting[0].Cancel || waiting[0].Starts == nil || on[0].Cancel || len(on[0].Players) != 2 || on[0].Players[0].Score != nil {
		t.Fatal(text(waiting), text(on))
	}
	act("shows/"+on[0].ID+"/cancel", "", 409)
	act("shows/"+waiting[0].ID+"/cancel", "", 200)
	act("settings/at_once", `{"value":3}`, 200)
	act("settings/per_game", `{"value":2}`, 200)
	act("settings/at_once", `{"value":9}`, 409)
	act("settings/notice", `{"value":0}`, 200)
	act("settings/notice", `{"value":61}`, 409)
	if c.get(t, "summary", &s); s.Live.AtOnce != 3 || s.Live.PerGame != 2 || s.Live.Queued != 2 || s.Live.Playing != guestTables {
		t.Error(text(s))
	}
	act("entrants/one/block", "", 200)
	act("entrants/nobody/block", "", 409)
	act("entrants/one/unblock", "", 200)
	act("sign-ups/resume", "", 200)
	c.restart()
	if c.login(t, testPassword) != 200 {
		t.Fatal("no login")
	}
	var record struct{ Log []Action }
	c.get(t, "log", &record)
	got := []string{}
	for _, a := range slices.Backward(record.Log) {
		got = append(got, fmt.Sprintf("%s %v", a.Action, a.OK))
	}
	if want := "登入 true,暫停報名 true,取消場次 false,取消場次 true,調整設定 true,調整設定 true,調整設定 false,調整設定 true,調整設定 false,停用 AI true,停用 AI false,恢復 AI true,恢復報名 true,登入 true"; strings.Join(got, ",") != want {
		t.Error(got)
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var report struct {
			System struct {
				Isolation struct{ OK bool }
				Disk      uint64 `json:"disk_total_bytes"`
			}
		}
		if c.get(t, "summary", &report); report.System.Isolation.OK && report.System.Disk > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no isolation check")
		}
	}
}
