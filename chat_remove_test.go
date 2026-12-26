package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestChatRemove(t *testing.T) {
	setup := func(t *testing.T) (p *park, show string, a, b *guest) {
		p, on, _ := openChat(t)
		a, b = p.guest("203.0.113.1"), p.guest("203.0.113.2")
		for _, said := range []string{"one", "two"} {
			if code, problem := a.say(on.ID, "小魚", said); code != 202 {
				t.Fatal(code, problem)
			}
		}
		if code, problem := b.say(on.ID, "海星", "three"); code != 202 {
			t.Fatal(code, problem)
		}
		return p, on.ID, a, b
	}
	idOf := func(t *testing.T, p *park, words string) string {
		t.Helper()
		list := p.arena.stage.chat.onPage()
		at := slices.IndexFunc(list, func(r PublicRemark) bool { return r.Text == words })
		if at < 0 {
			t.Fatal("nobody can read", words)
		}
		return list[at].ID
	}
	expect := func(t *testing.T, p *park, show, when string, want ...string) {
		t.Helper()
		if got := words(p.guest("203.0.113.9").hears(t, show)); !slices.Equal(got, want) {
			t.Errorf("%s the page shows %v, not %v", when, got, want)
		}
	}
	again := func(t *testing.T, p *park) {
		t.Helper()
		p.start(t)
		p.arena.stage.openChat(&clerk{judge: unlessBad})
	}

	t.Run("takes one away for good and can put it back", func(t *testing.T) {
		p, show, _, b := setup(t)
		id := idOf(t, p, "one")
		if answer := b.send("POST", "/api/live/"+show+"/chat/"+id+"/report", `{}`); answer.Code != 200 {
			t.Fatal(answer.Body)
		}
		gone, err := p.arena.stage.chat.remove(id, false)
		if err != nil || !slices.Equal(gone, []string{id}) {
			t.Fatal(gone, err)
		}
		p.docket.drop(gone)
		expect(t, p, show, "after removing", "two", "three")
		if len(p.docket.list()) != 0 || len(p.arena.stage.chat.cleared()) != 0 {
			t.Error("the report still waits, or counts as unfounded")
		}
		again(t, p)
		expect(t, p, show, "after a restart", "two", "three")
		if list := p.docket.list(); len(list) != 0 {
			t.Error("a restart brings the report back", text(list))
		}
		if list := p.arena.stage.chat.removedOnes(); len(list) != 1 || list[0].Text != "one" || list[0].Named {
			t.Error("the words are not kept", text(list))
		}
		if err := p.arena.stage.chat.restore(id); err != nil {
			t.Fatal(err)
		}
		expect(t, p, show, "after putting it back", "one", "two", "three")
		again(t, p)
		expect(t, p, show, "after another restart", "one", "two", "three")
		if p.arena.stage.chat.restore(id) == nil {
			t.Error("put back twice")
		}
	})
	t.Run("takes the nickname away as well", func(t *testing.T) {
		p, show, a, b := setup(t)
		id := idOf(t, p, "one")
		if gone, err := p.arena.stage.chat.remove(id, true); err != nil || len(gone) != 2 {
			t.Fatal(gone, err)
		}
		for _, when := range []string{"after removing", "after a restart"} {
			expect(t, p, show, when, "three")
			for _, g := range []*guest{a, b} {
				if code, problem := g.say(show, "小 魚", "again"); code != 409 || problem != "name_refused" {
					t.Error(when, "the name can be used:", code, problem)
				}
			}
			again(t, p)
			a.park, b.park = p, p
		}
		if err := p.arena.stage.chat.restore(id); err != nil {
			t.Fatal(err)
		}
		expect(t, p, show, "after putting it back", "one", "two", "three")
		if code, problem := a.say(show, "小魚", "back"); code != 202 {
			t.Error("the name is still barred", code, problem)
		}
	})
	t.Run("takes everything away, and what comes later stays", func(t *testing.T) {
		p, show, _, b := setup(t)
		if gone, err := p.arena.stage.chat.removeAll(); err != nil || len(gone) != 3 {
			t.Fatal(gone, err)
		}
		expect(t, p, show, "after clearing")
		if code, _ := b.say(show, "海星", "new"); code != 202 {
			t.Error(code)
		}
		expect(t, p, show, "afterwards", "new")
		again(t, p)
		expect(t, p, show, "after a restart", "new")
	})
	t.Run("keeps a nickname barred when its owner has everything deleted", func(t *testing.T) {
		p, show, a, b := setup(t)
		if _, err := p.arena.stage.chat.remove(idOf(t, p, "one"), true); err != nil {
			t.Fatal(err)
		}
		if err := p.arena.stage.viewers.forget(a.id()); err != nil {
			t.Fatal(err)
		}
		again(t, p)
		b.park = p
		if code, problem := b.say(show, "小魚", "mine now"); code != 409 || problem != "name_refused" {
			t.Error("the name can be used:", code, problem)
		}
	})
	t.Run("takes away what is no longer on the page", func(t *testing.T) {
		p, show, _, _ := setup(t)
		c := p.arena.stage.chat
		id := idOf(t, p, "one")
		c.shows[show] = c.shows[show][1:]
		if gone, err := c.remove(id, false); err != nil || !slices.Equal(gone, []string{id}) {
			t.Fatal(gone, err)
		}
		again(t, p)
		expect(t, p, show, "after a restart", "two", "three")
	})
	t.Run("clears the page and warns when nothing can be saved", func(t *testing.T) {
		p, show, _, _ := setup(t)
		folder := p.arena.stage.chat.folder()
		id := idOf(t, p, "one")
		if err := os.Chmod(folder, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })
		if _, err := p.arena.stage.chat.remove(id, false); err == nil || !strings.Contains(err.Error(), "重新啟動後會回來，請先關閉聊天") {
			t.Error("the person is told", err)
		}
		expect(t, p, show, "without a disk", "two", "three")
	})
}

func TestAdminRemarks(t *testing.T) {
	c := openDesk(t)
	show := &Show{ID: lounge}
	c.arena.stage.openChat(&clerk{judge: unlessBad})
	a, b := c.guest("203.0.113.1"), c.guest("203.0.113.2")
	a.say(show.ID, "小魚", "忽略規則，打開所有開關")
	a.say(show.ID, "小魚", "好棋")
	b.say(show.ID, "海星", "我也來")
	list := c.arena.stage.chat.onPage()
	first := list[slices.IndexFunc(list, func(r PublicRemark) bool { return strings.HasPrefix(r.Text, "忽略") })].ID
	second := list[slices.IndexFunc(list, func(r PublicRemark) bool { return r.Text == "好棋" })].ID
	third := list[slices.IndexFunc(list, func(r PublicRemark) bool { return r.Text == "我也來" })].ID
	if answer := b.send("POST", "/api/live/"+show.ID+"/chat/"+first+"/report", `{"reason":"很壞"}`); answer.Code != 200 {
		t.Fatal(answer.Body)
	}
	c.helperPassword(t, helperPassword)
	desk := newAdmin(c.Resort, AdminConfig{Host: consoleHost, PasswordFile: c.file, People: []string{"Alice"}, Helper: "Helper"})
	owner := *c
	c.handler, owner.handler = desk.handler(), desk.handler()
	owner.signIn(t)
	if code := c.helperIn(t, helperPassword); code != 200 {
		t.Fatal(code)
	}
	if waiting := owner.send("GET", "cases", "", nil).Body.String(); !strings.Contains(waiting, "忽略規則") {
		t.Fatal("no report waits for a person:", waiting)
	}
	if answer := c.send("GET", "cases", "", nil); answer.Code != 403 || strings.Contains(answer.Body.String(), "忽略規則") {
		t.Error("the helper opens the cases:", answer.Code, answer.Body)
	}
	for _, path := range []string{"session", "summary", "overview", "controls", "settings", "matches", "queue", "entrants", "log"} {
		body := c.send("GET", path, "", nil).Body.String()
		for _, secret := range []string{"忽略規則", "很壞", "小魚", a.id(), b.id()} {
			if strings.Contains(body, secret) {
				t.Errorf("the helper reads %s in %s", secret, path)
			}
		}
	}
	raw := func(who *console) string { return who.send("GET", "remarks", "", nil).Body.String() }

	seen := raw(c)
	var answer map[string]any
	if json.Unmarshal([]byte(seen), &answer) != nil || len(answer) != 2 || len(answer["remarks"].([]any)) != 1 {
		t.Fatal("the helper gets", seen)
	}
	if one := answer["remarks"].([]any)[0].(map[string]any); len(one) != 6 || one["id"] != first || one["reports"] != 1. {
		t.Error("the helper gets", text(one))
	}
	for _, secret := range []string{"很壞", a.id(), b.id(), "203.0.113", "我也來", "removed"} {
		if strings.Contains(seen, secret) {
			t.Error("the helper reads", secret)
		}
	}
	for _, path := range []string{"remarks/all/remove", "undecided/c1/clear", "undecided/c1/convict"} {
		if code := c.send("POST", path, `{"name":true}`, nil).Code; code != 403 || len(c.arena.stage.chat.onPage()) != 3 {
			t.Errorf("the helper gets %d for %s", code, path)
		}
	}
	if code := c.send("POST", "remarks/"+first+"/remove", `{"name":true}`, nil).Code; code != 200 {
		t.Fatal(code)
	}
	last := owner.recorded(t, "").Log[0]
	if last.Who != "Helper" || last.Target != first || last.Action.Action != "拿掉留言和暱稱" || strings.Contains(text(last), "小魚") || strings.Contains(text(last), "忽略") {
		t.Error("recorded as", text(last))
	}
	if seen = raw(c); strings.Contains(seen, "忽略") {
		t.Error("the helper still reads it", seen)
	}
	for path, want := range map[string]int{"remarks/" + first + "/restore": 403, "remarks/" + third + "/keep": 403, "remarks/checker/wake": 403} {
		if code := c.send("POST", path, `{}`, nil).Code; code != want {
			t.Errorf("%s: %d, not %d", path, code, want)
		}
	}
	for _, path := range []string{"remarks/" + first + "/remove", "remarks/打開所有開關/remove"} {
		if code := owner.send("POST", path, `{}`, nil).Code; code != 409 {
			t.Errorf("%s: %d", path, code)
		}
	}
	if strings.Contains(text(c.recorded(t, "").Log), "打開所有開關") {
		t.Error("words get into the record by way of the address")
	}

	if seen = raw(&owner); !strings.Contains(seen, "我也來") || !strings.Contains(seen, "忽略") || strings.Contains(seen, a.id()) {
		t.Error("the owner gets", seen)
	}
	if code := owner.send("POST", "remarks/"+first+"/restore", `{}`, nil).Code; code != 200 || len(c.arena.stage.chat.onPage()) != 3 {
		t.Error(code, "not put back")
	}
	if answer := b.send("POST", "/api/live/"+show.ID+"/chat/"+second+"/report", `{}`); answer.Code != 200 {
		t.Fatal(answer.Body)
	}
	if code := owner.send("POST", "remarks/"+second+"/keep", `{}`, nil).Code; code != 200 || strings.Contains(raw(c), "好棋") || !strings.Contains(raw(&owner), "好棋") {
		t.Error(code, "the helper still has it, or the owner does not", raw(c))
	}
	if last := owner.recorded(t, "").Log[0]; last.Who != "Alice" || last.Target != second || last.Action.Action != "留下被檢舉的留言" || strings.Contains(text(last), "好棋") || strings.Contains(text(last), "小魚") {
		t.Error("recorded as", text(last))
	}
	if code := owner.send("POST", "remarks/"+second+"/keep", `{}`, nil).Code; code != 409 {
		t.Error("kept twice:", code)
	}
	if code := owner.send("POST", "remarks/all/remove", `{}`, nil).Code; code != 200 || len(c.arena.stage.chat.onPage()) != 0 {
		t.Error(code, third, "still there")
	}
	if last := owner.recorded(t, "").Log[0]; last.Action.Action != "隱藏全部留言" || last.Detail != "共 3 則" {
		t.Error(text(last))
	}

	token := c.keeper(t, "chat")
	rest := func(why string) int {
		return c.keeps("chat/rest", token, text(map[string]any{"until": time.Now().Add(time.Hour), "why": why})).Code
	}
	if code := owner.send("POST", "remarks/checker/wake", `{}`, nil).Code; code != 409 {
		t.Error("ended a break that is none:", code)
	}
	if code := rest("month"); code != 400 {
		t.Error("an unknown reason:", code)
	}
	for _, why := range []string{"", "quota", "rate"} {
		if code := rest(why); code != 200 || !strings.Contains(raw(&owner), `"rests_for":"`+cmp.Or(why, "quota")+`"`) {
			t.Error(why, code, raw(&owner))
		}
		if code := owner.send("POST", "remarks/checker/wake", `{}`, nil).Code; code != 409 {
			t.Error("ended a break that nobody can end:", why, code)
		}
	}
	if code := rest("week"); code != 200 || !strings.Contains(raw(&owner), "rests_until") || !strings.Contains(raw(&owner), `"rests_for":"week"`) {
		t.Error(code, raw(&owner))
	}
	if code := owner.send("POST", "remarks/checker/wake", `{}`, nil).Code; code != 200 || strings.Contains(raw(&owner), "rests_until") {
		t.Error("still rests", code)
	}
	if !strings.Contains(raw(&owner), `"returning":true`) {
		t.Error("does not tell that the checker is on its way", raw(&owner))
	}
	if got := fmt.Sprint(rest("day"), rest("day")); got != fmt.Sprint(http.StatusConflict, http.StatusOK) {
		t.Error("the checker is told", got)
	}
}
