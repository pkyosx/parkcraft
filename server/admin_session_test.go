package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAdminSessions(t *testing.T) {
	c := openConsole(t)
	c.helperPassword(t, helperPassword)
	file := filepath.Join(c.dir, sessionsFile+".json")
	as := func(cookie *http.Cookie, token string) { c.cookie, c.token = cookie, token }
	expect := func(what string, want int) {
		t.Helper()
		for method, path := range map[string]string{"GET": "summary", "POST": "sign-ups/pause"} {
			if got := c.send(method, path, "", nil).Code; got != want {
				t.Errorf("%s: %s %d, not %d", what, method, got, want)
			}
		}
	}
	if c.helperIn(t, helperPassword) != 200 {
		t.Fatal("no login of the helper")
	}
	helper, helperToken := c.cookie, c.token
	if c.login(t, testPassword) != 200 {
		t.Fatal("no login")
	}
	owner, ownerToken := c.cookie, c.token
	if owner.MaxAge != int(ownerLife.Seconds()) || helper.MaxAge != int(helperLife.Seconds()) {
		t.Error("the browser keeps them for", owner.MaxAge, helper.MaxAge)
	}

	c.start(t)
	c.restart()
	expect("an owner after a restart", 200)
	var known struct{ Token, Who string }
	if c.get(t, "session", &known); known.Token != ownerToken || known.Who != "Alice" {
		t.Error("the page is told", known)
	}
	as(helper, helperToken)
	expect("the helper after a restart", 200)
	as(helper, ownerToken)
	if code := c.send("POST", "sign-ups/pause", "", nil).Code; code != 403 {
		t.Error("the token of another login:", code)
	}

	saved, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{owner.Value, ownerToken, helper.Value, helperToken, testPassword, helperPassword} {
		if strings.Contains(string(saved), secret) {
			t.Error("the file would let somebody in")
		}
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Error("others may read the file:", info.Mode(), err)
	}

	renewed := func() int { return len(c.send("GET", "summary", "", nil).Result().Cookies()) }
	as(owner, ownerToken)
	c.clock = c.clock.Add(renewEvery - time.Second)
	if renewed() != 0 {
		t.Error("renewed again within an hour")
	}
	c.clock = c.clock.Add(time.Second)
	if renewed() != 1 {
		t.Error("not renewed while it is used")
	}
	as(helper, helperToken)
	c.clock = c.clock.Add(helperLife - renewEvery - time.Second)
	if renewed() != 0 {
		t.Error("the login of the helper was renewed")
	}
	expect("the helper before eight hours", 200)
	c.clock = c.clock.Add(time.Second)
	expect("the helper after eight hours", 401)

	as(owner, ownerToken)
	expect("an owner on the same day", 200)
	for range 3 {
		c.clock = c.clock.Add(ownerLife - 2*renewEvery)
		c.restart()
		expect("an owner who comes back every few days", 200)
	}
	c.clock = c.clock.Add(ownerLife)
	c.restart()
	expect("an owner after a week without use", 401)

	if c.login(t, testPassword) != 200 || c.send("POST", "logout", "", nil).Code != 200 {
		t.Fatal("no login or logout")
	}
	c.restart()
	expect("a restart after a logout", 401)
	if c.login(t, testPassword) != 200 {
		t.Fatal("no login")
	}
	if err := setAdminPassword(strings.NewReader("another long password"), c.file); err != nil {
		t.Fatal(err)
	}
	c.restart()
	expect("a restart after a new password", 401)

	if err := os.WriteFile(file, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.restart()
	expect("a file that cannot be read", 401)
	if c.login(t, "another long password") != 200 {
		t.Error("nobody can log in any more")
	}
}
