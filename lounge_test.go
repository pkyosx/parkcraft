package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func (g *guest) lounge(t *testing.T, bearer string) (int, string) {
	t.Helper()
	answer := g.sendAs(bearer, "GET", "/api/lounge/chat", "")
	return answer.Code, answer.Body.String()
}

// join lets enough time go by to say something after it.
func (g *guest) join(t *testing.T, name string) (int, Person) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"name": name})
	answer := g.send("POST", "/api/lounge/join", string(body))
	g.clock = g.clock.Add(4 * time.Second)
	var who Person
	_ = json.Unmarshal(answer.Body.Bytes(), &who)
	return answer.Code, who
}

func (g *guest) sayInside(text string) (int, string) {
	body, _ := json.Marshal(map[string]string{"text": text})
	answer := g.send("POST", "/api/lounge/chat", string(body))
	g.clock = g.clock.Add(4 * time.Second)
	var problem struct{ Code string }
	_ = json.Unmarshal(answer.Body.Bytes(), &problem)
	return answer.Code, problem.Code
}

func (g *guest) inside(t *testing.T) (found LoungeReport) {
	t.Helper()
	code, body := g.lounge(t, "")
	if err := json.Unmarshal([]byte(body), &found); code != 200 || err != nil {
		t.Fatal(code, body)
	}
	return found
}

func namesOf(people []Person) []string {
	list := []string{}
	for _, one := range people {
		list = append(list, one.Name)
	}
	return list
}

func TestLoungeRoutes(t *testing.T) {
	t.Run("shows words and people only to those who joined", func(t *testing.T) {
		p, _, _ := openChat(t)
		p.handler = p.site
		a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")
		code, who := a.join(t, "小明")
		if code != 200 || who.Name != "小明" || who.Number < 1000 || who.Number > 9999 {
			t.Fatal(code, who)
		}
		if code, _ := a.sayInside("大家好"); code != 202 {
			t.Error("cannot talk:", code)
		}
		if seen := a.inside(t); !slices.Equal(words(seen.ChatReport), []string{"大家好"}) || seen.Messages[0].Number != who.Number || !seen.Messages[0].Mine {
			t.Error("the author sees", text(seen))
		}
		code, body := b.lounge(t, "")
		var door LoungeDoor
		_ = json.Unmarshal([]byte(body), &door)
		if code != 403 || door.Code != "join" || !door.Open || door.Here != 1 || strings.Contains(body, "小明") || strings.Contains(body, "大家好") {
			t.Error("from outside:", code, body)
		}
		if code, reason := b.sayInside("偷偷說"); code != 403 || reason != "join" {
			t.Error("can talk from outside:", code, reason)
		}
		if answer := b.send("POST", "/api/lounge/chat/"+a.inside(t).Messages[0].ID+"/report", "{}"); answer.Code != 403 {
			t.Error("can report without joining:", answer.Code)
		}
		if code, other := b.join(t, "小華"); code != 200 || other.Number == who.Number {
			t.Fatal(code, other)
		}
		if seen := b.inside(t); !slices.Equal(namesOf(seen.People), []string{"小明", "小華"}) && !slices.Equal(namesOf(seen.People), []string{"小華", "小明"}) || !slices.Equal(words(seen.ChatReport), []string{"大家好"}) || seen.Messages[0].Mine {
			t.Error("another one sees", text(seen))
		}
		if raw := text(b.inside(t)); strings.Contains(raw, a.id()) || strings.Contains(raw, "203.0.113") {
			t.Error("tells who it is:", raw)
		}
		const markup = "<img src=x onerror=alert(1)>"
		if code, _ := a.sayInside(markup); code != 202 || !slices.Contains(words(b.inside(t).ChatReport), markup) {
			t.Error("signs do not stay as they are:", code, text(b.inside(t)))
		}
	})

	t.Run("leaves matches without a chat", func(t *testing.T) {
		p, show, _ := openChatAndPlay(t)
		p.handler = p.site
		a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")
		a.join(t, "小明")
		a.sayInside("大家好")
		id := p.arena.stage.chat.shows[lounge][0].ID
		for _, room := range []string{show.ID, lounge} {
			for _, request := range [][2]string{{"GET", "/chat"}, {"POST", "/chat"}, {"POST", "/chat/" + id + "/report"}} {
				if answer := b.send(request[0], "/api/live/"+room+request[1], `{"name":"小華","text":"嗨"}`); answer.Code != 404 || strings.Contains(answer.Body.String(), "大家好") {
					t.Error(room, request, answer.Code, answer.Body)
				}
			}
		}
		if said := p.arena.stage.chat.shows; len(said) != 1 || len(said[lounge]) != 1 || b.cookie != nil {
			t.Error("something was kept:", text(said))
		}
	})

	t.Run("gives another number to whoever joins again", func(t *testing.T) {
		p, _, _ := openChat(t)
		p.handler = p.site
		a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")
		_, first := a.join(t, "小明")
		b.join(t, "小華")
		a.sayInside("第一句")
		_, second := a.join(t, "")
		a.sayInside("第二句")
		if code, _ := a.join(t, "小美"); code != 200 {
			t.Fatal(code)
		}
		seen := b.inside(t)
		if len(seen.Messages) != 2 || seen.Messages[0].Number != first.Number || seen.Messages[1].Number != second.Number || first.Number == second.Number {
			t.Error("remarks do not keep the number they were made with:", text(seen))
		}
		at := slices.IndexFunc(seen.People, func(one Person) bool { return one.Name == "小美" })
		if at < 0 || seen.People[at].Number == first.Number || seen.People[at].Number == second.Number {
			t.Error("a new name can be told from the number:", text(seen))
		}
		if err := p.controls.setOpen(viewerNameSwitch, true); err != nil {
			t.Fatal(err)
		}
		if status, _, _ := a.rename(t, "小新"); status != 200 {
			t.Fatal(status)
		}
		if code, _ := a.lounge(t, ""); code != 403 {
			t.Error("inside with a name that others have not seen:", code)
		}
		if people := b.inside(t).People; len(people) != 1 {
			t.Error("the old name stays on the list:", text(people))
		}
		if data, err := os.ReadFile(filepath.Join(p.dir, "live", "viewers.json")); err == nil && strings.Contains(string(data), `"number"`) {
			t.Error("the number is kept with the viewer")
		}
	})

	t.Run("lets nobody keep a number for a day", func(t *testing.T) {
		p, _, _ := openChat(t)
		p.handler = p.site
		c, a, b := p.arena.stage.chat, p.guest("203.0.113.1"), p.guest("203.0.113.2")
		inside := func(g *guest, after time.Duration) bool {
			p.clock = p.clock.Add(after)
			c.tidy(p.clock, nil)
			code, _ := g.lounge(t, "")
			return code == 200
		}
		a.join(t, "小明")
		if !inside(a, awayFor-time.Minute) || inside(a, awayFor) {
			t.Error("away for an hour")
		}
		b.join(t, "小華")
		for spent := awayFor / 2; spent < longestStay; spent += awayFor / 2 {
			if !inside(b, awayFor/2) {
				t.Fatal("sent out after", spent)
			}
		}
		if inside(b, awayFor/2) {
			t.Error("the same number after", longestStay)
		}
	})

	t.Run("lists 200 people and counts the others", func(t *testing.T) {
		p, _, _ := openChat(t)
		c := p.arena.stage.chat
		c.watching = func() int { return 260 }
		a := p.guest("203.0.113.1")
		a.join(t, "最後一位")
		c.mu.Lock()
		for n := range mostListed + 30 {
			id, name := fmt.Sprintf("v%d", n), fmt.Sprintf("a%03d", n)
			c.viewers.known[id] = &Viewer{Name: name}
			c.names[id], c.here[id] = name, stay{p.clock, p.clock, 1000 + n}
		}
		c.mu.Unlock()
		seen := a.inside(t)
		if len(seen.People) != mostListed || seen.Others != 260-mostListed || !slices.Contains(namesOf(seen.People), "最後一位") {
			t.Error(len(seen.People), seen.Others)
		}
		made := c.roll.at
		p.clock = p.clock.Add(rollFor / 2)
		if a.inside(t); !c.roll.at.Equal(made) {
			t.Error("the list is made anew each time")
		}
		p.clock = p.clock.Add(rollFor)
		if a.inside(t); c.roll.at.Equal(made) {
			t.Error("the list is never made anew")
		}
	})

	t.Run("lets every name in but those that pass for somebody else", func(t *testing.T) {
		p, _, k := openChat(t)
		k.away.Store(true)
		a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")
		for _, name := range []string{"趕羚羊", "BAD fish"} {
			if code, _ := a.join(t, name); code != 200 {
				t.Error(name, "cannot join:", code)
			}
		}
		for _, name := range []string{"BAD fish", "章魚管理員"} {
			if code, _ := b.join(t, name); code != 409 {
				t.Error(name, "joins:", code)
			}
		}
		if code, _ := b.join(t, "小華"); code != 200 {
			t.Fatal(code)
		}
		if seen := b.inside(t); len(seen.People) != 2 || !slices.Contains(namesOf(seen.People), "BAD fish") {
			t.Error(text(seen.People))
		}
	})

	t.Run("forgets who is away, held, unnamed or deleted", func(t *testing.T) {
		p, _, _ := openChat(t)
		a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")
		a.join(t, "小明")
		b.join(t, "小華")
		a.sayInside("你好")
		number := a.inside(t).People[0].Number
		p.clock = p.clock.Add(hereFor)
		if seen := b.inside(t); len(seen.People) != 1 || len(seen.Messages) != 1 {
			t.Error("who left is listed, or the words are gone:", text(seen))
		}
		if seen := a.inside(t); len(seen.People) != 2 || !slices.ContainsFunc(seen.People, func(one Person) bool { return one.Number == number }) {
			t.Error("who comes back has another number:", text(seen))
		}
		if err := p.arena.stage.viewers.flush(p.clock, true); err != nil {
			t.Fatal(err)
		}
		p.start(t)
		p.arena.stage.openChat(&clerk{judge: unlessBad})
		if code, _ := a.lounge(t, ""); code != 403 {
			t.Error("inside after a restart:", code)
		}
		if code, who := a.join(t, ""); code != 200 || who.Name != "小明" || !slices.Equal(words(a.inside(t).ChatReport), []string{"你好"}) {
			t.Error("a restart loses the name or the words:", code, who)
		}
		b.join(t, "")
		if seen := b.inside(t); len(seen.People) != 2 {
			t.Fatal(text(seen))
		}
		held := p.jail(t, a.id())
		if seen := b.inside(t); len(seen.People) != 1 || held == "" {
			t.Error("somebody in jail is listed:", text(seen))
		}
		if code, reason := a.sayInside("還在"); code != 403 || reason != "jailed" {
			t.Error("talks from jail:", code, reason)
		}
		if err := p.arena.stage.chat.removeName(b.id(), "小華"); err != nil {
			t.Fatal(err)
		}
		if code, body := b.lounge(t, ""); code != 403 || strings.Contains(body, "小華") {
			t.Error("inside with a name that was taken away:", code, body)
		}
		c := p.guest("203.0.113.4")
		c.join(t, "小美")
		c.sayInside("再見")
		if answer := c.send("POST", "/api/viewer/forget", "{}"); answer.Code != 200 {
			t.Fatal(answer.Code, answer.Body)
		}
		if code, _ := c.lounge(t, ""); code != 403 || slices.ContainsFunc(p.arena.stage.chat.shows[lounge], func(r Remark) bool { return r.Text == "再見" }) {
			t.Error("still there after deleting:", code, text(p.arena.stage.chat.shows[lounge]))
		}
	})

	t.Run("keeps words for 7 days, also while matches come and go", func(t *testing.T) {
		p, _, _ := openChat(t)
		a := p.guest("203.0.113.1")
		a.join(t, "小明")
		a.sayInside("第一句")
		c := p.arena.stage.chat
		c.shows["s1"] = []Remark{{ID: "h1", Show: "s1"}}
		for _, step := range []struct {
			after time.Duration
			want  int
		}{{time.Hour, 1}, {chatLife - 2*time.Hour, 1}, {2 * time.Hour, 0}} {
			p.clock = p.clock.Add(step.after)
			c.tidy(p.clock, nil)
			if got := len(c.shows[lounge]); got != step.want {
				t.Errorf("%d remarks %v later, not %d", got, step.after, step.want)
			}
			if len(c.shows["s1"]) != 0 {
				t.Error("remarks beside a match of an earlier version stay")
			}
		}
	})

	t.Run("goes by the switch and its own limit", func(t *testing.T) {
		p, _, _ := openChat(t)
		if err := p.putSetting("Alice", "chat_lounge", 1); err != nil {
			t.Fatal(err)
		}
		var list []*guest
		for n := range 4 {
			g := p.guest(fmt.Sprintf("203.0.113.%d", n+1))
			if code, _ := g.join(t, fmt.Sprintf("旅客%d", n)); code != 200 {
				t.Fatal(code)
			}
			list = append(list, g)
		}
		passed := 0
		for _, g := range list {
			if answer := g.send("POST", "/api/lounge/chat", `{"text":"嗨"}`); answer.Code == http.StatusAccepted {
				passed++
			}
		}
		if passed != 2 {
			t.Error("at once:", passed)
		}
		if err := p.controls.setOpen("chat", false); err != nil {
			t.Fatal(err)
		}
		id := p.arena.stage.chat.shows[lounge][0].ID
		code, body := list[0].lounge(t, "")
		var door map[string]any
		if err := json.Unmarshal([]byte(body), &door); err != nil || code != 403 || door["open"] != false || door["code"] != "closed" || door["note"] == "" || door["here"] != 0. || strings.Contains(body, "嗨") || strings.Contains(body, "旅客") {
			t.Error("closed:", code, body)
		}
		if answer := list[3].send("POST", "/api/lounge/chat/"+id+"/report", "{}"); answer.Code != 403 {
			t.Error("takes reports while closed:", answer.Code)
		}
		if code, _ := p.guest("203.0.113.9").join(t, "小明"); code != 403 {
			t.Error("joins a closed chat:", code)
		}
	})

	t.Run("is closed before the chat was ever open", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.controls.startClosed("chat")
		p.arena.stage.openChat(&clerk{judge: unlessBad})
		g := p.guest("203.0.113.1")
		if code, body := g.lounge(t, ""); code != 403 || !strings.Contains(body, `"open":false`) {
			t.Error(code, body)
		}
		if code, _ := g.join(t, "小明"); code == 200 {
			t.Error("can join")
		}
	})
}
