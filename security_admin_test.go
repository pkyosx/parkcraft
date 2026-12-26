package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// A web page that the owner has open must not be able to work the console, even
// though the browser may send the cookie along.
func TestAdminSecurityOtherPages(t *testing.T) {
	c := openConsole(t)
	c.issue(t, "one", "model-a")
	if code := c.login(t, testPassword); code != 200 {
		t.Fatal(code)
	}
	changes := map[string]func(*http.Request){
		"another page":             func(r *http.Request) { r.Header.Set("Origin", "http://evil.example") },
		"another port":             func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:18742") },
		"a page without an origin": func(r *http.Request) { r.Header.Set("Origin", "null") },
		"a form without the token": func(r *http.Request) { r.Header.Del("X-Admin-Token") },
		"a name that leads here":   func(r *http.Request) { r.Host = "evil.example:18753" },
		"a request passed on":      func(r *http.Request) { r.Header.Set("X-Forwarded-For", "127.0.0.1") },
		"another page, a GET":      func(r *http.Request) { r.Method = "GET" },
	}
	before, tables := len(c.actions(t)), c.arena.stage.overview().AtOnce
	for path, body := range map[string]string{
		"sign-ups/pause": "", "sign-ups/resume": "", "shows/s1/cancel": "", "settings/at_once": `{"value":6}`,
		"entrants/one/block": "", "entrants/one/unblock": "", "entrance/close": "", "entrance/open": "",
		"sources/192.0.2.1/block": "", "sources/192.0.2.1/unblock": "", "sources/192.0.2.1/block-entrants": "", "logout": "",
	} {
		for name, change := range changes {
			if code := c.send("POST", path, body, change).Code; code != 403 && code != 404 && code != 405 {
				t.Errorf("%s from %s: status %d", path, name, code)
			}
		}
	}
	state := c.arena.stage.overview()
	if state.Paused || state.AtOnce != tables || state.PerGame != 1 || c.entrants.blocked("one") || c.entrants.list()["open"] != true {
		t.Error("a refused request had an effect")
	}
	if after := len(c.actions(t)); after != before {
		t.Errorf("%d refused requests reached an action", after-before)
	}
	if code := c.send("POST", "settings/at_once", fmt.Sprintf(`{"value":%d}`, tables+1), nil).Code; code != 200 || c.arena.stage.overview().AtOnce != tables+1 {
		t.Error("the console itself cannot do it either:", code)
	}
}

func (c *console) actions(t *testing.T) []Action {
	t.Helper()
	var answer struct{ Log []Action }
	c.get(t, "log", &answer)
	return answer.Log
}

// TestAdminSecurityLongRecord writes one line that is too long to read at once.
// What is done after it must still be in the record.
func TestAdminSecurityLongRecord(t *testing.T) {
	c := openConsole(t)
	c.Resort.journal.note(Action{Who: "工具 author", Action: "發放身分", Target: strings.Repeat("a", 70_000)})
	c.Resort.journal.note(Action{Who: "工具 author", Action: "停用 AI", Target: "one", OK: true})
	if list := c.Resort.journal.list(); len(list) == 0 || list[0].Action != "停用 AI" {
		t.Errorf("the record stops at a long line; %d lines are left", len(list))
	}
}
