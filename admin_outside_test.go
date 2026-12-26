package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const deskName = "desk.example"

func TestAdminOutside(t *testing.T) {
	c := openConsole(t)
	c.helperPassword(t, helperPassword)
	entrance := filepath.Join(t.TempDir(), "desk-entrance")
	reach := func(number string) {
		t.Helper()
		if err := os.WriteFile(entrance, []byte(number+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var desk *admin
	var inside, outside http.Handler
	restart := func() {
		desk = newAdmin(c.Resort, AdminConfig{Host: consoleHost, PasswordFile: c.file, People: []string{"Alice", "Bob"}, Helper: "Helper", OutsideURL: "https://" + deskName, EntranceFile: entrance})
		inside, outside = desk.handler(), desk.outside()
		c.handler = inside
	}
	restart()
	address := "203.0.113.9"
	var cookie, known *http.Cookie
	secrets := map[string][]byte{}
	code := func(name string) string { return codeAt(secrets[name], c.clock.Unix()/codeEvery) }
	// phone has an owner on this machine set up the code for the name of the login there.
	phone := func(name string) {
		t.Helper()
		c.clock = c.clock.Add(3 * codeEvery * time.Second)
		answer := c.send("POST", "login", fmt.Sprintf(`{"name":%q,"password":%q}`, name, testPassword), nil)
		var body struct{ Token, Secret string }
		if err := json.Unmarshal(answer.Body.Bytes(), &body); err != nil || answer.Code != 200 {
			t.Fatal(answer.Code, answer.Body)
		}
		c.token, c.cookie = body.Token, answer.Result().Cookies()[0]
		if err := json.Unmarshal(c.send("POST", "desk-code/draw", "", nil).Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		fresh, err := codeText.DecodeString(body.Secret)
		if err != nil {
			t.Fatal(err)
		}
		for what, given := range map[string][2]string{"a wrong password": {"guess", codeAt(fresh, c.clock.Unix()/codeEvery)}, "a wrong code": {testPassword, "12345"}} {
			if got := c.send("POST", "desk-code/set", fmt.Sprintf(`{"password":%q,"code":%q}`, given[0], given[1]), nil).Code; got != 409 {
				t.Errorf("set up with %s: %d", what, got)
			}
		}
		if answer := c.send("POST", "desk-code/set", fmt.Sprintf(`{"password":%q,"code":%q}`, testPassword, codeAt(fresh, c.clock.Unix()/codeEvery)), nil); answer.Code != 200 {
			t.Fatal(answer.Code, answer.Body)
		}
		secrets[name] = fresh
		if log, _ := os.ReadFile(filepath.Join(c.dir, "admin-log.jsonl")); strings.Contains(string(log), body.Secret) {
			t.Error("the secret is in the journal")
		}
	}
	token := ""
	send := func(method, path, body string, change func(*http.Request)) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/admin/api/"+path, strings.NewReader(body))
		req.Host = deskName
		req.Header.Set("X-Forwarded-Proto", "https")
		req.Header.Set("X-Forwarded-For", "198.51.100.77, "+address)
		req.Header.Set("X-Admin-Token", token)
		if method != "GET" {
			req.Header.Set("Origin", "https://"+deskName)
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		if known != nil {
			req.AddCookie(known)
		}
		if change != nil {
			change(req)
		}
		answer := httptest.NewRecorder()
		outside.ServeHTTP(answer, req)
		return answer
	}
	enter := func(name, password, code string) int {
		answer := send("POST", "login", fmt.Sprintf(`{"name":%q,"password":%q,"code":%q}`, name, password, code), nil)
		if answer.Code == 200 {
			var body struct{ Token string }
			_ = json.Unmarshal(answer.Body.Bytes(), &body)
			token = body.Token
			for _, set := range answer.Result().Cookies() {
				if set.Name == trustCookie {
					known = set
				} else {
					cookie = set
				}
			}
		}
		return answer.Code
	}
	login := func(name, password string) int {
		t.Helper()
		// A code works once, and another browser knows nothing of this one.
		c.clock, known = c.clock.Add(codeEvery*time.Second), nil
		return enter(name, password, code(name))
	}
	expect := func(what string, got, want int) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %d, not %d", what, got, want)
		}
	}

	expect("without an entrance", login("Alice", testPassword), 404)
	reach("too short")
	expect("an entrance that can be guessed", login("Alice", testPassword), 404)
	reach("the first long entrance number")
	expect("before a code is set up", login("Alice", testPassword), 503)
	phone("Alice")
	expect("the other owner, who has set up none", login("Bob", testPassword), 503)
	phone("Bob")
	expect("an owner", login("Alice", testPassword), 200)
	if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || !strings.HasPrefix(cookie.Name, "__Host-") || cookie.Path != "/" {
		t.Error("the cookie is not protected")
	}
	if last := c.Resort.journal.list()[0]; last.Who != "Alice" || !strings.Contains(last.Detail, "從外面的網址，來源 ") || strings.Contains(text(last), address) {
		t.Error("the record of the login:", text(last))
	}
	answer := send("GET", "summary", "", nil)
	expect("logged in", answer.Code, 200)
	if answer.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
		t.Error("search engines may keep it")
	}
	expect("a change", send("POST", "sign-ups/pause", "", nil).Code, 200)
	for name, change := range map[string]func(*http.Request){
		"another host name":        func(r *http.Request) { r.Host = "park.example" },
		"the name on this machine": func(r *http.Request) { r.Host = consoleHost },
		"without encryption":       func(r *http.Request) { r.Header.Set("X-Forwarded-Proto", "http") },
		"another web page":         func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") },
		"the origin over http":     func(r *http.Request) { r.Header.Set("Origin", "http://"+deskName) },
		"no origin":                func(r *http.Request) { r.Header.Del("Origin") },
		"token of someone":         func(r *http.Request) { r.Header.Set("X-Admin-Token", "x") },
		"no address":               func(r *http.Request) { r.Header.Del("X-Forwarded-For") },
		"two lists of addresses":   func(r *http.Request) { r.Header.Add("X-Forwarded-For", "203.0.113.10") },
	} {
		expect(name, send("POST", "sign-ups/resume", "", change).Code, 403)
	}
	if !c.arena.stage.state.Paused {
		t.Error("a refused request had an effect")
	}

	used := code("Alice")
	browser := known
	known = nil
	expect("a code for the second time", enter("Alice", testPassword, used), 403)
	expect("no code", enter("Alice", testPassword, ""), 403)
	expect("a right code with a wrong password", login("Alice", "guess"), 403)
	expect("the code of the other owner", enter("Alice", testPassword, code("Bob")), 403)
	expect("the code after that", enter("Alice", testPassword, code("Alice")[:3]+" "+code("Alice")[3:]), 200)
	c.clock, known = c.clock.Add(3*codeEvery*time.Second), nil
	expect("a code that is over", enter("Alice", testPassword, codeAt(secrets["Alice"], c.clock.Unix()/codeEvery-2)), 403)
	expect("one that is just over", enter("Alice", testPassword, codeAt(secrets["Alice"], c.clock.Unix()/codeEvery-1)), 200)
	known = browser
	expect("a browser that gave a code before", enter("Alice", testPassword, ""), 200)
	expect("its password still counts", enter("Alice", "guess", ""), 403)
	expect("it is not known for the other owner", enter("Bob", testPassword, ""), 403)
	restart()
	expect("it is known after a restart", enter("Alice", testPassword, ""), 200)
	for method, path := range map[string]string{"GET": "desk-code", "POST": "desk-code/draw"} {
		expect("setting up a code from outside", send(method, path, "", nil).Code, 403)
	}

	expect("the helper", enter("Helper", helperPassword, code("Alice")), 403)
	var form struct {
		People []string
		Code   bool
		Known  string
	}
	if _ = json.Unmarshal(send("GET", "people", "", nil).Body.Bytes(), &form); strings.Join(form.People, " ") != "Alice Bob" || !form.Code || form.Known != "Alice" {
		t.Error("the form outside:", form)
	}
	if c.helperIn(t, helperPassword) != 200 {
		t.Fatal("the helper on this machine")
	}
	expect("a login of this machine used outside", send("GET", "summary", "", func(r *http.Request) { r.Header.Del("Cookie"); r.AddCookie(c.cookie) }).Code, 401)
	expect("a login on this machine", c.login(t, testPassword), 200)
	expect("a login of this machine used outside", send("GET", "summary", "", func(r *http.Request) { r.Header.Del("Cookie"); r.AddCookie(c.cookie) }).Code, 401)
	expect("a login from outside used on this machine", c.send("GET", "summary", "", func(r *http.Request) { r.Header.Del("Cookie"); r.AddCookie(cookie) }).Code, 401)
	if saved, err := os.ReadFile(filepath.Join(c.dir, sessionsFile+".json")); err != nil || strings.Contains(string(saved), digest(cookie.Value)) || !strings.Contains(string(saved), digest(c.cookie.Value)) {
		t.Error("only logins on this machine are saved:", string(saved), err)
	}
	restart()
	expect("a login from outside after a restart", send("GET", "summary", "", nil).Code, 401)
	expect("a login on this machine after a restart", c.send("GET", "summary", "", nil).Code, 200)
	expect("a new login after the restart", login("Alice", testPassword), 200)
	if cookie.MaxAge != int(outsideLife.Seconds()) {
		t.Error("the browser outside keeps the login for", cookie.MaxAge)
	}
	c.clock = c.clock.Add(outsideLife - time.Second)
	answer = send("GET", "summary", "", nil)
	expect("before eight hours", answer.Code, 200)
	if len(answer.Result().Cookies()) != 0 {
		t.Error("a login from outside was renewed")
	}
	c.clock = c.clock.Add(time.Second)
	expect("after eight hours", send("GET", "summary", "", nil).Code, 401)

	address = "2001:db8:1:1::1"
	for range loginTries - 1 {
		expect("a guess", login("Alice", "guess"), 403)
	}
	address = "2001:db8:1:2::1"
	expect("the last guess, from a neighbouring address", login("Bob", "guess"), 429)
	expect("the right password from there", login("Alice", testPassword), 429)
	address = "203.0.113.9"
	expect("an owner elsewhere meanwhile", login("Alice", testPassword), 200)
	expect("an owner on this machine meanwhile", c.login(t, testPassword), 200)
	address = "2001:db8:1:1::1"
	c.clock = c.clock.Add(loginLock)
	expect("after the lock", login("Alice", testPassword), 200)
	c.clock = c.clock.Add(time.Hour)
	browser, known = known, nil
	checked := 0
	for n := range 3 * outsideBurst {
		address = fmt.Sprintf("203.0.113.%d", n+20)
		if enter("Alice", "guess", "000000") == 403 {
			checked++
		}
	}
	if checked != outsideBurst {
		t.Errorf("%d guesses from as many places were checked, not %d", checked, outsideBurst)
	}
	expect("an owner on this machine during an attack", c.login(t, testPassword), 200)
	expect("an owner in another browser meanwhile", enter("Alice", testPassword, code("Alice")), 429)
	known = browser
	expect("the other owner in the browser of this one", enter("Bob", testPassword, code("Bob")), 429)
	address = "203.0.113.20"
	expect("an owner in a known browser, in the network of a guesser", enter("Alice", testPassword, ""), 200)
	for range loginTries - 1 {
		expect("a wrong password in a known browser", enter("Alice", "guess", ""), 403)
	}
	address = "203.0.113.200"
	expect("the last one, from another network", enter("Alice", "guess", ""), 429)
	expect("the right one after that", enter("Alice", testPassword, ""), 429)
	c.clock = c.clock.Add(loginLock)
	expect("a known browser after its lock", enter("Alice", testPassword, ""), 200)

	address = "203.0.113.9"
	expect("still logged in", send("GET", "summary", "", nil).Code, 200)
	if err := os.Remove(entrance); err != nil {
		t.Fatal(err)
	}
	expect("once it is shut", send("GET", "summary", "", nil).Code, 404)
	expect("on this machine once it is shut", c.send("GET", "summary", "", nil).Code, 200)
	reach("the second long entrance number")
	expect("the old login once it is open again", send("GET", "summary", "", nil).Code, 401)
	c.clock = c.clock.Add(time.Hour)
	expect("a login before it is shut", login("Alice", testPassword), 200)
	if err := os.Remove(entrance); err != nil {
		t.Fatal(err)
	}
	desk.forgetOutside()
	reach("the second long entrance number")
	expect("the old login at the same entrance", send("GET", "summary", "", nil).Code, 401)
	expect("the browser at the same entrance", enter("Alice", testPassword, ""), 403)
	expect("on this machine after that", c.send("GET", "summary", "", nil).Code, 200)
	restart()
	expect("the browser after a restart", enter("Alice", testPassword, ""), 403)
	c.clock = c.clock.Add(time.Hour)
	expect("a new login", login("Alice", testPassword), 200)
	phone("Alice")
	expect("after a new phone", send("GET", "summary", "", nil).Code, 401)
	expect("the browser after a new phone", enter("Alice", testPassword, ""), 403)
	expect("a login with the new phone", login("Alice", testPassword), 200)
	c.clock = c.clock.Add(trustLife - time.Second)
	expect("the browser before a week is over", enter("Alice", testPassword, ""), 200)
	c.clock = c.clock.Add(time.Second)
	expect("the browser after a week", enter("Alice", testPassword, ""), 403)
	expect("a login after a week", login("Alice", testPassword), 200)
	expect("logout", send("POST", "logout", "", nil).Code, 200)
	expect("after the logout", send("GET", "summary", "", nil).Code, 401)
	if err := setAdminPassword(strings.NewReader("another long password"), c.file); err != nil {
		t.Fatal(err)
	}
	expect("the browser after a new password", enter("Alice", "another long password", ""), 403)
	if err := setAdminPassword(strings.NewReader("only 15 letters"), c.file); err != nil {
		t.Fatal(err)
	}
	expect("a password that is too short for outside", login("Alice", "only 15 letters"), 503)
	expect("the same on this machine", c.login(t, "only 15 letters"), 200)
	expect("not logged in", send("GET", "session", "", nil).Code, 401)
}

func TestToDesk(t *testing.T) {
	p := openPark(t, t.TempDir())
	site := outsider{t, p.publicSite(p.handler, parkName)}
	for _, path := range []string{"/desk", "/desk/"} {
		p.desk = ""
		site.expect(path+" without a console outside", site.ask("GET", path, "", "203.0.113.9", ""), 404)
		p.desk = "https://" + deskName
		answer := site.ask("GET", path, "", "203.0.113.9", "")
		site.expect(path, answer, 302)
		if to := answer.Header().Get("Location"); to != "https://"+deskName+"/admin/" || answer.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
			t.Error(path, "leads to", to, answer.Header())
		}
	}
	site.expect("the console at the address of the park", site.ask("GET", "/admin/", "", "203.0.113.9", ""), 404)
}
