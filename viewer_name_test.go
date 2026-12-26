package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func (g *guest) rename(t *testing.T, name string) (status int, code, shown string) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"name": name})
	answer := g.send("POST", "/api/viewer/name", string(body))
	var found struct{ Code, Name string }
	if err := json.Unmarshal(answer.Body.Bytes(), &found); err != nil || answer.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(answer.Code, answer.Body)
	}
	return answer.Code, found.Code, found.Name
}

func (g *guest) greeted(t *testing.T) (name string, open bool) {
	t.Helper()
	answer := g.send("GET", "/api/viewer", "")
	var found struct {
		Name string
		Open bool
	}
	if err := json.Unmarshal(answer.Body.Bytes(), &found); answer.Code != 200 || err != nil || answer.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(answer.Code, answer.Body)
	}
	return found.Name, found.Open
}

func TestViewersRename(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.enter(t, "one", "reversi")
	a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")
	if status, _, shown := a.rename(t, "  小\u200b魚  Lee "); status != 200 || shown != "小魚 Lee" {
		t.Fatal(status, shown)
	}
	for name, want := range map[string]string{
		"": "name_unfit", "\u200b": "name_unfit", strings.Repeat("長", nickLimit+1): "name_unfit",
		"小魚lee": "name_refused", "小魚-ＬＥＥ": "name_refused", "管理員": "name_refused", "ai ONE": "name_refused", "趕羚羊": "name_refused",
	} {
		if status, code, _ := b.rename(t, name); status < 400 || code != want || b.cookie != nil {
			t.Errorf("%q: %d %s, not %s; cookie %v", name, status, code, want, b.cookie)
		}
	}
	if name, _ := b.greeted(t); name != "" || b.cookie != nil {
		t.Error("looking leaves something behind:", name, b.cookie)
	}
	if status, _, _ := b.rename(t, "🐙"); status != 200 {
		t.Error("a name of signs:", status)
	}
	if _, code, _ := p.guest("203.0.113.3").rename(t, "🐙"); code != "name_refused" {
		t.Error("the same signs:", code)
	}

	for n := range renamePace.Burst - 1 {
		if status, _, _ := a.rename(t, fmt.Sprint("fish ", n)); status != 200 {
			t.Fatal(n, status)
		}
	}
	if status, code, _ := a.rename(t, "one more"); status != 429 || code != "slow" {
		t.Error("no limit for new names:", status, code)
	}
	if status, _, _ := b.rename(t, "小魚 Lee"); status != 200 {
		t.Error("a name that was given up:", status)
	}

	prober := func() *guest { return p.guest("203.0.113.8") }
	for n := range renamerPace.Burst {
		if _, code, _ := prober().rename(t, "小魚 Lee"); code != "name_refused" {
			t.Fatal(n, code)
		}
	}
	for _, name := range []string{"小魚 Lee", "nobody has this"} {
		if status, code, _ := prober().rename(t, name); status != 429 || code != "slow" {
			t.Error("trying tells who is here:", name, status, code)
		}
	}

	v := p.arena.stage.viewers
	crowd := map[string]*Viewer{}
	for n := range namesFromSource {
		crowd[fmt.Sprint("near ", n)] = &Viewer{Last: p.clock, Name: "x", Visits: []Visit{{Source: p.sources.meet("203.0.113.5", "203.0.113.5")}}}
	}
	maps.Copy(v.known, crowd)
	if status, code, _ := p.guest("203.0.113.5").rename(t, "late"); status != 503 || code != "name_full" {
		t.Error("one source can take any number of names:", status, code)
	}
	if status, _, _ := p.guest("203.0.113.6").rename(t, "elsewhere"); status != 200 {
		t.Error("one source stops the others:", status)
	}
	for n := range mostNames {
		v.known[fmt.Sprint("far ", n)] = &Viewer{Last: p.clock, Name: "x"}
	}
	if status, code, _ := p.guest("203.0.113.7").rename(t, "too many"); status != 503 || code != "name_full" {
		t.Error("no limit for all names:", status, code)
	}
	if status, _, _ := b.rename(t, "still mine"); status != 200 {
		t.Error("whoever has a name cannot change it:", status)
	}
	maps.DeleteFunc(v.known, func(id string, _ *Viewer) bool {
		return strings.HasPrefix(id, "near ") || strings.HasPrefix(id, "far ")
	})

	req := httptest.NewRequest("POST", "/api/viewer/name", strings.NewReader(`{"name":"other site"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	answer := httptest.NewRecorder()
	if p.handler.ServeHTTP(answer, req); answer.Code != 403 {
		t.Error("another site can give a name:", answer.Code)
	}

	p.jail(t, a.id())
	if _, code, _ := a.rename(t, "from jail"); code != "jailed" {
		t.Error(code)
	}
	if _, err := p.sources.setBlocked("203.0.113.2", true); err != nil {
		t.Fatal(err)
	}
	if _, code, _ := b.rename(t, "blocked"); code != "barred" {
		t.Error(code)
	}
	if err := p.controls.setOpen(viewerNameSwitch, false); err != nil {
		t.Fatal(err)
	}
	c := p.guest("203.0.113.4")
	if _, code, _ := c.rename(t, "closed"); code != "closed" || c.cookie != nil {
		t.Error(code, c.cookie)
	}
	if _, open := c.greeted(t); open {
		t.Error("the page would ask")
	}
}

func TestViewersGreet(t *testing.T) {
	p := openPark(t, t.TempDir())
	a := p.guest("203.0.113.1")
	a.rename(t, "小魚")
	v := func() *viewers { return p.arena.stage.viewers }
	for range 3 {
		p.clock = p.clock.Add(viewerLife - day)
		moved := p.guest("203.0.113.77")
		moved.cookie = a.cookie
		if name, _ := moved.greeted(t); name != "小魚" || moved.cookie.MaxAge != int(viewerLife.Seconds()) {
			t.Fatal("somebody who came back:", name, moved.cookie)
		}
		if err := v().flush(p.clock, true); err != nil {
			t.Fatal(err)
		}
		p.start(t)
	}
	if visits := v().known[a.id()].Visits; len(visits) != 1 {
		t.Error("looking at a page leaves an address:", text(visits))
	}
	if _, code, _ := p.guest("203.0.113.2").rename(t, "小魚"); code != "name_refused" {
		t.Error("after a restart:", code)
	}
	p.clock = p.clock.Add(viewerLife + day)
	if err := v().flush(p.clock, true); err != nil {
		t.Fatal(err)
	}
	if name, _ := a.greeted(t); name != "" {
		t.Error("kept for too long:", name)
	}

	// An older version knows nothing of names and saves without them.
	old := p.guest("203.0.113.8")
	old.rename(t, "gone")
	if err := v().flush(p.clock, true); err != nil {
		t.Fatal(err)
	}
	type viewerBefore struct {
		First  time.Time `json:"first"`
		Last   time.Time `json:"last"`
		Visits []Visit   `json:"visits"`
	}
	var before map[string]viewerBefore
	if err := p.arena.store.read(&before, "live", "viewers"); err != nil || len(before[old.id()].Visits) != 1 {
		t.Fatal("an older version cannot read the file:", err, text(before))
	}
	if _, err := p.sources.setBlocked("203.0.113.8", true); err != nil {
		t.Fatal(err)
	}
	if err := p.arena.store.save(before, "live", "viewers"); err != nil {
		t.Fatal(err)
	}
	p.start(t)
	if name, _ := old.greeted(t); name != "" || v().known[old.id()] == nil {
		t.Error("back from an older version:", name, v().known[old.id()])
	}
	if _, code, _ := old.rename(t, "back"); code != "barred" {
		t.Error("the block is lost:", code)
	}

	b := p.guest("203.0.113.3")
	b.rename(t, "PINEAPPLE")
	if err := v().flush(p.clock, true); err != nil {
		t.Fatal(err)
	}
	if answer := b.send("POST", "/api/viewer/forget", "{}"); answer.Code != 200 {
		t.Fatal(answer.Code, answer.Body)
	}
	if data, err := os.ReadFile(filepath.Join(p.dir, "live", "viewers.json")); err != nil || strings.Contains(string(data), "PINEAPPLE") {
		t.Error("still on file:", string(data), err)
	}
}

// Nobody else gets to see a name before it is used in the chat, and AIs never do.
func TestViewerNameShown(t *testing.T) {
	const secret = "PINEAPPLE"
	p, show, _ := openChatAndPlay(t)
	a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")
	a.rename(t, secret)
	a.cheer(show.ID, 1, 1)
	seen := func() (list []string) {
		for _, path := range []string{"/api/live", "/api/live/" + show.ID, "/api/live/" + show.ID + "/chat", "/api/islands", "/api/lobby", "/api/viewer"} {
			if strings.Contains(b.send("GET", path, "").Body.String(), secret) {
				list = append(list, path)
			}
		}
		return list
	}
	if list := seen(); len(list) != 0 {
		t.Error("before the chat:", list)
	}
	if status, _ := a.say(show.ID, "", "hi"); status != 202 {
		t.Error("the chat does not know the name:", status)
	}
	if list := seen(); len(list) != 1 || list[0] != "/api/live/"+show.ID+"/chat" {
		t.Error("after a remark:", list)
	}
	token := p.issue(t, "listener", "model-a")
	for _, tool := range toolNames(t, p.handler, token) {
		for _, input := range []string{`{}`, `{"game":"reversi"}`, fmt.Sprintf(`{"id":%q,"kind":"human"}`, a.id())} {
			if answer := rpc(t, p.handler, token, tool, input); strings.Contains(answer, secret) {
				t.Errorf("an AI can read it, %s %s: %s", tool, input, answer)
			}
		}
	}

	if answer := a.send("POST", "/api/viewer/forget", "{}"); answer.Code != 200 || len(seen()) != 0 {
		t.Error("after deleting:", answer.Code, seen())
	}
}
