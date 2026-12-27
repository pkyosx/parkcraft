package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

const helperPassword = "only for the tests of this helper"

func (c *console) helperIn(t *testing.T, password string) int {
	t.Helper()
	answer := c.send("POST", "login", fmt.Sprintf(`{"name":"Helper","password":%q}`, password), nil)
	if answer.Code == 200 {
		var body struct{ Token string }
		_ = json.Unmarshal(answer.Body.Bytes(), &body)
		c.token, c.cookie = body.Token, answer.Result().Cookies()[0]
	}
	return answer.Code
}

func (c *console) helperPassword(t *testing.T, password string) {
	t.Helper()
	if err := setAdminPassword(strings.NewReader(password+"\n"), (AdminConfig{PasswordFile: c.file}).helperFile()); err != nil {
		t.Fatal(err)
	}
}

func (c *console) names(t *testing.T) []string {
	t.Helper()
	var found struct{ People []string }
	if err := json.Unmarshal(c.send("GET", "people", "", nil).Body.Bytes(), &found); err != nil {
		t.Fatal(err)
	}
	return found.People
}

func TestAccountOf(t *testing.T) {
	c := openConsole(t)
	expect := func(what string, got, want int) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %d, not %d", what, got, want)
		}
	}
	if names := c.names(t); !slices.Equal(names, []string{"Alice", "Bob"}) {
		t.Error("names without a password for the helper:", names)
	}
	expect("the helper has no password", c.helperIn(t, testPassword), 503)
	expect("an owner while the helper has none", c.login(t, testPassword), 200)

	c.helperPassword(t, helperPassword)
	if names := c.names(t); !slices.Equal(names, []string{"Alice", "Bob", "Helper"}) {
		t.Error("names:", names)
	}
	expect("the owners' password for the helper", c.helperIn(t, testPassword), 403)
	expect("the helper's password for an owner", c.login(t, helperPassword), 403)
	expect("the owner is still in", c.send("GET", "summary", "", nil).Code, 200)
	for range loginTries - 1 {
		c.helperIn(t, "guess")
	}
	expect("the helper after too many guesses", c.helperIn(t, helperPassword), 429)
	expect("an owner while the helper is locked", c.login(t, testPassword), 200)
	owner, ownerToken := c.cookie, c.token
	c.clock = c.clock.Add(loginLock)
	expect("the helper after the lock", c.helperIn(t, helperPassword), 200)
	helper, helperToken := c.cookie, c.token
	for range loginTries {
		c.login(t, "guess")
	}
	expect("an owner after too many guesses", c.login(t, testPassword), 429)
	expect("the helper while the owners are locked", c.helperIn(t, helperPassword), 200)

	c.helperPassword(t, "Y3pL9dW6sF2gN8kT5vC7bM4x")
	c.cookie, c.token = helper, helperToken
	expect("the helper after a new password", c.send("GET", "summary", "", nil).Code, 401)
	c.cookie, c.token = owner, ownerToken
	expect("an owner after a new password of the helper", c.send("GET", "summary", "", nil).Code, 200)

	c.clock = c.clock.Add(loginLock)
	if code := c.helperIn(t, "Y3pL9dW6sF2gN8kT5vC7bM4x"); code != 200 {
		t.Error("the helper with the new password:", code)
	}
	if err := setAdminPassword(strings.NewReader("another long password"), c.file); err != nil {
		t.Fatal(err)
	}
	expect("the helper after a new password of the owners", c.send("GET", "summary", "", nil).Code, 200)
	c.cookie, c.token = owner, ownerToken
	expect("an owner after a new password of the owners", c.send("GET", "summary", "", nil).Code, 401)
	if err := setAdminPassword(strings.NewReader("short for a program"), (AdminConfig{PasswordFile: c.file}).helperFile()); err == nil {
		t.Error("a short password for the helper was accepted")
	}
	log, _ := os.ReadFile(filepath.Join(c.dir, "admin-log.jsonl"))
	if !strings.Contains(string(log), "Helper 的密碼不正確") || strings.Contains(string(log), "guess") {
		t.Error("the record of wrong passwords:", string(log))
	}
}

func TestAdminConfigCheck(t *testing.T) {
	if err := (AdminConfig{People: []string{"Alice", "Bob"}, Helper: "Helper"}).check(); err != nil {
		t.Error(err)
	}
	if (AdminConfig{People: []string{"Alice", "Helper"}, Helper: "Helper"}).check() == nil {
		t.Error("a name may have the password of the owners and be the helper")
	}
}

func TestHelperMay(t *testing.T) {
	c := openDesk(t)
	c.enter(t, "one", "reversi")
	fileCase(t, c, theft("one"))
	c.send("POST", "settings/at_once", `{"value":3}`, nil)
	c.helperPassword(t, helperPassword)
	desk := newAdmin(c.Resort, AdminConfig{Host: consoleHost, PasswordFile: c.file, People: []string{"Alice"}, Helper: "Helper"})
	c.handler = desk.handler()
	if code := c.helperIn(t, helperPassword); code != 200 {
		t.Fatal("login:", code)
	}

	open := map[string]string{
		"GET session": "", "GET summary": "", "GET overview": "", "GET controls": "", "GET settings": "", "GET matches": "", "GET queue": "", "GET entrants": "", "GET log": "",
		"POST notice": `{"text":"好","hours":1}`, "POST notice/withdraw": "", "GET board": "", "POST broadcasts": `{"texts":["好"],"minutes":60}`, "POST fireworks": "", "POST sign-ups/pause": "", "POST sign-ups/resume": "", "POST guests/block": "", "GET remarks": "", "GET handed": "", "GET mutings": "", "POST logout": "",
	}
	// These are tried below or in TestPaperHelper, or need no login.
	apart := []string{"POST switches/{id}/open", "POST switches/{id}/close", "POST settings/{id}", "POST remarks/{remark}/remove", "POST mutings/{muting}/free", "POST mutings/{muting}/block", "POST staff/{id}/dismiss", "POST login", "GET people",
		"GET paper", "GET paper/{issue}", "GET paper/{issue}/video", "GET paper/{issue}/poster",
		"POST paper", "POST paper/{issue}/media", "POST paper/{issue}/media/remove", "POST paper/{issue}/publish", "POST paper/{issue}/withdraw", "POST fireworks/plan", "POST fireworks/cancel", "POST events/{id}/withdraw",
		// TestBoardRoutes tries these.
		"POST board", "POST board/{item}", "POST board/{item}/up", "POST board/{item}/down", "POST board/{item}/delete", "POST board-parts/{part}"}
	short := func(route string) string { return strings.Replace(route, "/admin/api/", "", 1) }
	state := func() string {
		return text(c.arena.reviewReport()) + text(c.Resort.controls.listSettings()) + text(c.Resort.entrants.list()) + text(c.Resort.cases.held(aiKind, "one")) + text(c.Resort.entrants.duty("one"))
	}
	real := strings.NewReplacer("{kind}", "ai", "{ip}", "203.0.113.1", "{case}", "k1", "{review}", "q1", "{flag}", "f1", "{remark}", "h1", "{muting}", "w1", "{version}", "1", "{post}", "police")
	before := state()
	for _, route := range desk.routes {
		name := short(route)
		if _, may := open[name]; may || slices.Contains(apart, name) {
			continue
		}
		method, path, _ := strings.Cut(strings.ReplaceAll(real.Replace(name), "{id}", "one"), " ")
		if code := c.send(method, path, `{"cases":["k1"],"value":1}`, nil).Code; code != 403 {
			t.Errorf("%s: %d", name, code)
		}
		if last := c.Resort.journal.list()[0]; last.Who != "Helper" || last.Target != name || last.OK {
			t.Errorf("%s is recorded as %s", name, text(last))
		}
	}
	if after := state(); after != before {
		t.Error("a refused request had an effect", before, after)
	}

	// Closing one that is closed changes nothing, and the helper cannot open these.
	c.staffOn(t)
	// Without reviews nobody can open the uploads.
	c.asks(t)
	for _, id := range []string{staffTalkSwitch, guestSignUpSwitch, guestTalkSwitch, guestPurseSwitch, guestDuelSwitch, guestUploadSwitch, photoSwitch, guestRankSwitch} {
		if err := c.Resort.controls.setOpen(id, true); err != nil {
			t.Fatal(err)
		}
	}
	// Guests may only talk while somebody patrols.
	c.patrols.arrive()
	for _, s := range c.Resort.controls.listSwitches() {
		for _, on := range []bool{!s.Open, s.Open} {
			path, want := "switches/"+s.ID+"/"+map[bool]string{true: "open", false: "close"}[on], 200
			if (s.ID == nameSwitch || s.ID == checkSwitch) && !on || slices.Contains([]string{staffSwitch, staffTalkSwitch, guestTalkSwitch, guestSignUpSwitch, guestPurseSwitch, guestDuelSwitch, guestUploadSwitch, photoSwitch, guestRankSwitch}, s.ID) && on || slices.Contains([]string{lineSwitch, tipSwitch, waysSwitch, entranceSwitch, guestGatherSwitch, courtSwitch, hearingSwitch, opinionSwitch, kindSwitches[guestKind], kindSwitches[testerKind]}, s.ID) {
				want = 403
			}
			if slices.Contains(helperForNow, s.ID) {
				want = 200
			}
			code := c.send("POST", path, "", nil).Code
			if last := c.Resort.journal.list()[0]; code != want || last.Who != "Helper" || last.OK != (want == 200) {
				t.Errorf("%s: %d, not %d; recorded as %s", path, code, want, text(last))
			}
		}
	}
	// What only the park has written may be shown and hidden by the helper.
	for _, id := range []string{sceneSwitch, sideSwitch, partSwitch, resultSwitch, keepsakeSwitch} {
		for _, on := range []bool{true, false} {
			c.send("POST", "switches/"+id+"/"+map[bool]string{true: "open", false: "close"}[on], "", nil)
			if c.Resort.controls.allows(id) != on {
				t.Errorf("%s: open is not %v", id, on)
			}
		}
	}
	may := []string{"most_residents", "most_viewers", "actions_per_trip", "actions_per_day", "at_once", "per_game", "notice", "fill_seconds", "challenges_per_day", "talk_per_day", "talk_each_per_day", settingTesters, settingGuestsHere, settingDark, settingLight, settingParkDay}
	may = slices.AppendSeq(may, maps.Keys(helperMost))
	for _, s := range c.Resort.controls.listSettings() {
		value, want := s.Value-1, 403
		if s.Value == s.Min {
			value = s.Value + 1
		}
		if s.ID == settingParkDay {
			value = 480
			t.Cleanup(func() { world.SetPaces(nil) })
		}
		if slices.Contains(may, s.ID) {
			want = 200
		}
		code := c.send("POST", "settings/"+s.ID, fmt.Sprintf(`{"value":%d}`, value), nil).Code
		now := c.Resort.controls.listSettings()
		changed := now[slices.IndexFunc(now, func(n Setting) bool { return n.ID == s.ID })].Value != s.Value
		if last := c.Resort.journal.list()[0]; code != want || changed != (want == 200) || last.Who != "Helper" || last.OK != changed {
			t.Errorf("setting %s: %d, not %d; recorded as %s", s.ID, code, want, text(last))
		}
	}
	if code := c.send("POST", "settings/"+settingTesters, fmt.Sprintf(`{"value":%d}`, mostTesters+1), nil).Code; code != 409 {
		t.Error("too many test residents:", code)
	}
	here := func() int {
		s, err := c.Resort.controls.findSetting(settingGuestsHere)
		if err != nil {
			t.Fatal(err)
		}
		return s.Value
	}
	lowered := here()
	if code := c.send("POST", "settings/"+settingGuestsHere, fmt.Sprintf(`{"value":%d}`, lowered+1), nil).Code; code != 409 || here() != lowered {
		t.Error("the helper let more guests in:", code, here())
	}
	if last := c.Resort.journal.list()[0]; last.Who != "Helper" || last.OK || last.Before != fmt.Sprint(lowered) || last.After != fmt.Sprint(lowered+1) {
		t.Error("the attempt is recorded as", text(last))
	}
	if err := c.Resort.controls.setOpen(guestSignUpSwitch, true); err != nil {
		t.Fatal(err)
	}
	if code := c.send("POST", "switches/"+guestSignUpSwitch+"/close", "", nil).Code; code != 200 || c.Resort.controls.allows(guestSignUpSwitch) {
		t.Error("the helper cannot stop sign-ups:", code)
	}
	if code := c.send("POST", "switches/"+guestSignUpSwitch+"/open", "", nil).Code; code != 403 || c.Resort.controls.allows(guestSignUpSwitch) {
		t.Error("the helper opened sign-ups:", code)
	}
	c.act(t, "fireworks/plan", fmt.Sprintf(`{"at":%q}`, c.clock.Add(time.Hour).Format(time.RFC3339)), 200)
	c.act(t, "fireworks/cancel", "", 200)
	c.act(t, "events/nothing/withdraw", "", 409)
	for _, route := range desk.routes {
		name := short(route)
		method, path, _ := strings.Cut(name, " ")
		body, may := open[name]
		if !may || name == "POST logout" {
			continue
		}
		if code := c.send(method, path, body, nil).Code; code != 200 {
			t.Errorf("%s: %d", name, code)
		}
	}
	for name := range open {
		if !slices.ContainsFunc(desk.routes, func(route string) bool { return short(route) == name }) {
			t.Error("there is no", name)
		}
	}
	for _, query := range []string{"", "who=Alice"} {
		own := c.recorded(t, query)
		if len(own.Log) == 0 || slices.ContainsFunc(own.Log, func(a struct {
			Action
			Name string
		}) bool {
			return a.Who != "Helper"
		}) {
			t.Errorf("the record for %q has more or less than what the helper did: %s", query, text(own.Log))
		}
	}
	if code := c.send("POST", "logout", "", nil).Code; code != 200 {
		t.Error("logout:", code)
	}
}

func TestHelperMost(t *testing.T) {
	c := openConsole(t)
	c.helperPassword(t, helperPassword)
	if code := c.login(t, testPassword); code != 200 {
		t.Fatal("login of an owner:", code)
	}
	owner, ownerToken := c.cookie, c.token
	if code := c.helperIn(t, helperPassword); code != 200 {
		t.Fatal("login of the helper:", code)
	}
	helper, helperToken := c.cookie, c.token
	put := func(byOwner bool, id string, value, want int) {
		t.Helper()
		who := "Helper"
		if c.cookie, c.token = helper, helperToken; byOwner {
			who, c.cookie, c.token = "Alice", owner, ownerToken
		}
		before, err := c.controls.findSetting(id)
		if err != nil {
			t.Fatal(err)
		}
		answer := c.send("POST", "settings/"+id, fmt.Sprintf(`{"value":%d}`, value), nil)
		after, _ := c.controls.findSetting(id)
		held := before.Value
		if want == 200 {
			held = value
		}
		if answer.Code != want || after.Value != held {
			t.Errorf("%s puts %s from %d to %d: %d, now %d", who, id, before.Value, value, answer.Code, after.Value)
		}
		if want == 403 && !strings.Contains(answer.Body.String(), "超過這個數字要 Owner 改") {
			t.Errorf("%s: %s", id, answer.Body)
		}
		last := c.journal.list()[0]
		if last.Who != who || last.OK != (want == 200) || last.Target != before.Title || last.Before != fmt.Sprint(before.Value) || last.After != fmt.Sprint(value) {
			t.Errorf("%s is recorded as %s", id, text(last))
		}
	}
	most := map[string]int{
		"sign_ups_per_source": 200, "guest_challenges_per_source": 30, "quiz_fails_per_source": 100, "guest_talk_voices": 60,
		"guest_uploads_network_per_day": 40, "guest_uploads_per_day": 80, "guest_trials_network_per_day": 200, "guest_retries_network_per_day": 500,
		"guest_purse_welcomes_network": 30, "guest_purse_paid_network": 30, "guest_gifts_network_per_day": 100, "guest_picks_network_per_day": 100, "tips_each_per_day": 3,
	}
	if !maps.Equal(most, helperMost) {
		t.Error("the numbers of the helper:", helperMost)
	}
	for id, n := range most {
		put(false, id, n, 200)
		put(false, id, n+1, 403)
		put(true, id, n+3, 200)
		put(false, id, n+4, 403)
		put(false, id, n+3, 403)
		put(false, id, n+2, 200)
		put(false, id, n-1, 200)
	}
	c.cookie, c.token = helper, helperToken
	if code := c.send("POST", "settings/"+settingGuestNetwork, `{"value":1}`, nil).Code; code != 403 || c.controls.number(settingGuestNetwork, 100) != 100 {
		t.Error("the helper changed what is not listed:", code)
	}
	put(true, settingGuestNetwork, 101, 200)
}

func TestHelperFull(t *testing.T) {
	c := openConsole(t)
	c.helperPassword(t, helperPassword)
	desk := func(full bool) {
		c.handler = newAdmin(c.Resort, AdminConfig{Host: consoleHost, PasswordFile: c.file, People: []string{"Alice"}, Helper: "Helper", HelperFull: full}).handler()
		if code := c.helperIn(t, helperPassword); code != 200 {
			t.Fatal("login:", code)
		}
	}
	const only = "switches/" + guestSignUpSwitch + "/open"
	desk(false)
	if code := c.send("POST", only, "{}", nil).Code; code != 403 {
		t.Error("a helper with less rights has opened the sign-up of strangers:", code)
	}
	desk(true)
	c.act(t, only, "{}", 200)
	if !c.controls.allows(guestSignUpSwitch) {
		t.Error("a helper with all rights cannot open the sign-up of strangers")
	}
}

func TestTalkNeedsPatrol(t *testing.T) {
	for _, id := range []string{talkSwitch, guestTalkSwitch} {
		c := openConsole(t)
		c.signIn(t)
		if err := c.controls.setOpen(id, false); err != nil {
			t.Fatal(err)
		}
		path := "switches/" + id
		if said := c.act(t, path+"/open", "{}", 409); !strings.Contains(said, "沒有警察值勤") || c.controls.allows(id) {
			t.Error(id, "opens while nobody patrols:", said)
		}
		c.patrols.arrive()
		c.act(t, path+"/open", "{}", 200)
		if !c.controls.allows(id) {
			t.Error(id, "stays closed while somebody patrols")
		}
		c.act(t, path+"/close", "{}", 200)
	}
}
