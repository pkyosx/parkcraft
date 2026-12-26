package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func (c *console) uses(t *testing.T, name string) []NameUse {
	t.Helper()
	var found struct{ Uses []NameUse }
	c.get(t, "names?name="+url.QueryEscape(name), &found)
	return found.Uses
}

func TestChatRemoveName(t *testing.T) {
	const name = "PINEAPPLE"
	c := openDesk(t)
	show := &Show{ID: lounge}
	c.arena.stage.openChat(&clerk{judge: unlessBad})
	a, b := c.guest("203.0.113.1"), c.guest("203.0.113.2")
	a.rename(t, name)
	a.say(show.ID, "", "first")
	a.say(show.ID, "", "second")
	reported := c.arena.stage.chat.shows[show.ID][1].ID
	if answer := b.send("POST", "/api/live/"+show.ID+"/chat/"+reported+"/report", `{}`); answer.Code != 200 {
		t.Fatal(answer.Code, answer.Body)
	}
	a.rename(t, "other")
	a.say(show.ID, "", "kept")
	b.rename(t, name)
	p := c.park
	p.jail(t, b.id())
	if _, err := p.sources.setBlocked("203.0.113.2", true); err != nil {
		t.Fatal(err)
	}

	if list := c.uses(t, "pineapple"); len(list) != 0 {
		t.Error("one that only looks alike:", text(list))
	}
	list := c.uses(t, name)
	if len(list) != 2 {
		t.Fatal(text(list))
	}
	for _, u := range list {
		if want := map[string]int{a.id(): 2, b.id(): 0}[u.Viewer]; u.Remarks != want || u.Current != (u.Viewer == b.id()) || u.Last.IsZero() {
			t.Error(text(u))
		}
	}

	remove := func(g *guest, want int) {
		t.Helper()
		c.act(t, "names/remove", fmt.Sprintf(`{"viewer":%q,"name":%q}`, g.id(), name), want)
	}
	remove(a, 200)
	remove(a, 409)
	if got, _ := a.greeted(t); got != "other" {
		t.Error("another name went as well:", got)
	}
	if heard := words(p.guest("203.0.113.9").hears(t, show.ID)); len(heard) != 1 || heard[0] != "kept" {
		t.Error("the page still has:", heard)
	}
	if got, _ := b.greeted(t); got != name {
		t.Error("one removal took the name from both:", got)
	}
	// The reported one waits for the keepers, hidden.
	files, _ := filepath.Glob(filepath.Join(c.dir, "live", "chat", "said-*.jsonl"))
	said := ""
	for _, file := range files {
		data, _ := os.ReadFile(file)
		said += string(data)
	}
	if strings.Contains(said, "first") || !strings.Contains(said, "second") || !strings.Contains(said, withdrawn) {
		t.Error("on file:", said)
	}

	cases, sources := text(p.cases.find(func(Case) bool { return true })), text(p.sources.list(p.entrants))
	visits := text(p.arena.stage.viewers.known[b.id()].Visits)
	remove(b, 200)
	if text(p.cases.find(func(Case) bool { return true })) != cases || text(p.sources.list(p.entrants)) != sources || text(p.arena.stage.viewers.known[b.id()].Visits) != visits {
		t.Error("more changed than the name")
	}
	if !p.cases.held(humanKind, b.id()) {
		t.Error("a removal is a way out of jail")
	}
	removed := func(g *guest) bool {
		var found struct{ Removed bool }
		_ = json.Unmarshal(g.send("GET", "/api/viewer", "").Body.Bytes(), &found)
		return found.Removed
	}
	if !removed(b) || removed(a) {
		t.Error("told that a name was removed:", removed(b), removed(a))
	}

	late := p.guest("203.0.113.3")
	late.rename(t, "late")
	for _, wish := range []string{name, "Pine-apple"} {
		if _, code, _ := late.rename(t, wish); code != "name_refused" {
			t.Error("the name can be taken at once:", wish, code)
		}
	}
	data, err := os.ReadFile(filepath.Join(c.dir, "live", "removed-names.json"))
	if err != nil || strings.Contains(strings.ToLower(string(data)), "pineapple") || strings.Contains(string(data), a.id()) {
		t.Error("on file:", string(data), err)
	}
	if record, _ := os.ReadFile(filepath.Join(c.dir, "admin-log.jsonl")); strings.Contains(string(record), name) || !strings.Contains(string(record), "依名字刪除") {
		t.Error("in the record:", string(record))
	}
	c.again(t)
	if _, code, _ := late.rename(t, name); code != "name_refused" {
		t.Error("after a restart:", code)
	}
	c.clock = c.clock.Add(removedLife + time.Hour)
	if status, _, _ := late.rename(t, name); status != 200 {
		t.Error("for good:", status)
	}
	if err := c.arena.stage.viewers.flush(c.clock, true); err != nil || len(c.arena.stage.viewers.removed) != 0 {
		t.Error("kept after it ended:", err, len(c.arena.stage.viewers.removed))
	}
}
