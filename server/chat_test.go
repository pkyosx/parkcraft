package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// clerk is a checker that a test can tell what to do.
type clerk struct {
	away  atomic.Bool
	judge func(ctx context.Context, lines []Line) (map[string]string, error)
}

func (k *clerk) ready() error {
	if k.away.Load() {
		return errNoChecker
	}
	return nil
}

func (k *clerk) check(ctx context.Context, lines []Line) (map[string]string, error) {
	return k.judge(ctx, lines)
}

func unlessBad(_ context.Context, lines []Line) (map[string]string, error) {
	verdicts := map[string]string{}
	for _, line := range lines {
		verdicts[line.ID] = verdictPass
		if strings.Contains(line.Text, "BAD") {
			verdicts[line.ID] = verdictBlock
		}
	}
	return verdicts, nil
}

// withRoom adds a room of the chat for each show that takes a name with every remark,
// so that a test need not join the lounge first. The park itself has no such room.
func (p *park) withRoom() http.Handler {
	chat, mux := p.arena.stage.chat, http.NewServeMux()
	room := func(req *http.Request) (string, error) { return req.PathValue("show"), nil }
	mux.Handle("/", p.site)
	mux.HandleFunc("GET /api/live/{show}/chat", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, http.StatusOK, chat.read(req.PathValue("show"), viewerOf(req)))
	})
	mux.Handle("POST /api/live/{show}/chat", chat.sayIn(room))
	mux.Handle("POST /api/live/{show}/chat/{id}/report", chat.reportIn(room))
	return mux
}

// openChat answers the lounge in the place of a show. No match is on.
func openChat(t *testing.T) (*park, *Show, *clerk) {
	t.Helper()
	p := openPark(t, t.TempDir())
	k := &clerk{judge: unlessBad}
	p.arena.stage.openChat(k)
	return p, &Show{ID: lounge}, k
}

func openChatAndPlay(t *testing.T) (*park, *Show, *clerk) {
	t.Helper()
	p := openPark(t, t.TempDir())
	show := p.playing(t)
	k := &clerk{judge: unlessBad}
	p.arena.stage.openChat(k)
	return p, show, k
}

// say lets enough time go by to speak again.
func (g *guest) say(show, name, text string) (int, string) {
	body, _ := json.Marshal(map[string]string{"name": name, "text": text})
	answer := g.send("POST", "/api/live/"+show+"/chat", string(body))
	g.clock = g.clock.Add(4 * time.Second)
	var problem struct{ Code string }
	_ = json.Unmarshal(answer.Body.Bytes(), &problem)
	return answer.Code, problem.Code
}

func (g *guest) hears(t *testing.T, show string) ChatReport {
	t.Helper()
	var found ChatReport
	answer := g.send("GET", "/api/live/"+show+"/chat", "")
	if err := json.Unmarshal(answer.Body.Bytes(), &found); answer.Code != 200 || err != nil {
		t.Fatal(answer.Code, answer.Body)
	}
	return found
}

func words(r ChatReport) []string {
	list := []string{}
	for _, m := range r.Messages {
		list = append(list, m.Text)
	}
	return list
}

func (g *guest) id() string {
	return hashOf(g.cookie.Value)
}

func TestChatSay(t *testing.T) {
	p, show, k := openChatAndPlay(t)
	a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")

	k.judge = func(_ context.Context, lines []Line) (map[string]string, error) {
		t.Error("a checker gets", text(lines))
		return nil, nil
	}
	for _, away := range []bool{false, true} {
		k.away.Store(away)
		for _, said := range [][2]string{{"小魚", "BAD words"}, {"BAD name", "hello"}, {"小魚", "holy sh1t"}, {"趕羚羊", "hello"}, {"小魚", "這步好厲害"}} {
			if status, code := a.say(show.ID, said[0], said[1]); status != 202 {
				t.Fatal(said, status, code)
			}
			// Long enough to change the name again.
			p.clock = p.clock.Add(10 * time.Minute)
			for _, g := range []*guest{a, b} {
				heard := g.hears(t, show.ID)
				if last := heard.Messages[len(heard.Messages)-1]; !heard.Open || last.Name != said[0] || last.Text != said[1] || last.Mine != (g == a) {
					t.Errorf("%v: %v", said, text(heard))
				}
			}
		}
	}
	for _, c := range []struct {
		who        *guest
		name, text string
		status     int
		code       string
	}{
		{b, "小 魚", "hi", 409, "name_refused"},
		{b, "章魚管理員", "hi", 409, "name_refused"},
		{b, "園方公告", "hi", 409, "name_refused"},
		{b, "島上廣播", "hi", 409, "name_refused"},
		{b, "Park Craft", "hi", 409, "name_refused"},
		{b, "ＯｃｔｏＰａｒｋ", "hi", 409, "name_refused"},
		{b, "系・統 通.知", "hi", 409, "name_refused"},
		{b, "\u0430dm\u0456n", "hi", 409, "name_refused"},
		{b, "ai ONE", "hi", 409, "name_refused"},
		{b, "推算派", "hi", 409, "name_refused"},
		{p.guest("203.0.113.3"), "", "hi", 400, "name_unfit"},
		{b, strings.Repeat("長", nickLimit+1), "hi", 400, "name_unfit"},
		{b, "阿海", " \u200b\u202e ", 400, "bad"},
		{b, "阿海", strings.Repeat("長", remarkLimit+1), 400, "bad"},
		{b, "阿海", strings.Repeat("長", remarkLimit), 202, ""},
	} {
		if status, code := c.who.say(show.ID, c.name, c.text); status != c.status || code != c.code {
			t.Errorf("%q %q: %d %s", c.name, c.text, status, code)
		}
	}
	for sent, want := range map[string]string{
		"<img src=x onerror=alert(1)> https://example.com": "<img src=x onerror=alert(1)> https://example.com",
		"gnp\u202eexe\u200b.\u2066a\x00":                   "gnpexe.a",
		"two\n\n lines\t":                                  "two lines",
		"❤\ufe0f👨\u200d👩":                                  "❤👨👩",
		"z\u0335\u0336\u0337\u0338\u0339":                  "z\u0335\u0336",
	} {
		if status, code := b.say(show.ID, "阿海", sent); status != 202 {
			t.Errorf("%q: %d %s", sent, status, code)
		}
		if got := a.hears(t, show.ID).Messages; got[len(got)-1].Text != want {
			t.Errorf("%q became %q", sent, got[len(got)-1].Text)
		}
	}
	if raw := a.send("GET", "/api/live/"+show.ID+"/chat", "").Body.String(); strings.Contains(raw, "203.0.113") || strings.Contains(raw, "source:") || strings.Contains(raw, b.id()) {
		t.Error("the answer tells who somebody is:", raw)
	}
}

func TestChatWrite(t *testing.T) {
	p, show, k := openChat(t)
	a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")
	a.say(show.ID, "小魚", "first")
	if raw := (&court{park: p}).onFile(t); !strings.Contains(raw, `"state":"unscreened"`) || strings.Contains(raw, `"passed"`) {
		t.Error("a version with a checker would show it:", raw)
	}
	folder := p.arena.stage.chat.folder()
	set := func(mode os.FileMode) {
		if err := os.Chmod(folder, mode); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })
	set(0o500)
	// The file of the day is there already, one for another day cannot be made.
	p.clock = p.clock.Add(day)
	if status, code := a.say(show.ID, "小魚", "second"); status != 503 || code != "unsaved" {
		t.Error(status, code)
	}
	set(0o700)
	for _, when := range []string{"at once", "after a restart"} {
		if heard := words(b.hears(t, show.ID)); !slices.Equal(heard, []string{"first"}) {
			t.Error(when, "others hear", heard)
		}
		if said := p.feeds.said(humanKind, a.id()); len(said) != 1 || said[0].Text != "first" || said[0].Kind != humanKind {
			t.Error(when, "the console shows", text(said))
		}
		p.start(t)
		p.arena.stage.openChat(k)
	}
}

func TestChatPace(t *testing.T) {
	p, show, _ := openChat(t)
	a := p.guest("203.0.113.1")
	quick := func(g *guest, name string) (int, string) {
		answer := g.send("POST", "/api/live/"+show.ID+"/chat", fmt.Sprintf(`{"name":%q,"text":"hi"}`, name))
		return answer.Code, answer.Header().Get("Retry-After")
	}
	if status, _ := quick(a, "小魚"); status != 202 {
		t.Fatal(status)
	}
	if status, wait := quick(a, "小魚"); status != 429 || wait != "3" {
		t.Error(status, wait)
	}
	for n := range 7 {
		if status, _ := quick(p.guest(fmt.Sprintf("203.0.113.%d", n+10)), fmt.Sprint("viewer ", n)); status != 202 {
			t.Error(n, status)
		}
	}
	if status, wait := quick(p.guest("203.0.113.99"), "late"); status != 429 || wait != "1" {
		t.Error("a room has no limit:", status, wait)
	}
}

func TestChatPaceSource(t *testing.T) {
	p, show, _ := openChat(t)
	send := func(origin, name string) int {
		answer := p.guest(origin).send("POST", "/api/live/"+show.ID+"/chat", fmt.Sprintf(`{"name":%q,"text":"hi"}`, name))
		return answer.Code
	}
	for n, want := range []int{202, 202, 429, 429} {
		if status := send("203.0.113.1", fmt.Sprint("viewer ", n)); status != want {
			t.Error(n, status)
		}
	}
	if status := send("203.0.113.2", "another"); status != 202 {
		t.Error("one address stops the others:", status)
	}

	var crowd []*guest
	for range 8 {
		crowd = append(crowd, p.guest("203.0.113.3"))
	}
	loud := 0
	for second := range 30 {
		p.clock = p.clock.Add(time.Second)
		for n, g := range crowd {
			if answer := g.send("POST", "/api/live/"+show.ID+"/chat", fmt.Sprintf(`{"name":"crowd %d","text":"hi"}`, n)); answer.Code == 202 {
				loud++
			}
		}
		if status := send(fmt.Sprintf("198.51.100.%d", second+1), fmt.Sprint("other ", second)); status != 202 {
			t.Errorf("second %d: a crowd at one address keeps others from talking: %d", second, status)
		}
	}
	if loud < 25 || loud > 32 {
		t.Error("the crowd got through", loud, "times in 30 seconds")
	}

	passed := 0
	for n := range 6 {
		if send(fmt.Sprintf("2001:db8:1:%d::1", n), fmt.Sprint("part ", n)) == 202 {
			passed++
		}
	}
	if passed != 2 {
		t.Error("parts of one household count as", passed)
	}
}

func TestChatFits(t *testing.T) {
	p, show, k := openChat(t)
	p.clock = p.clock.Truncate(day).Add(day)
	limit := func() {
		p.arena.stage.chat.most = map[string]linesADay{"said": {2, 3}, "reported": {1, 2}}
	}
	limit()
	a, near, b, late := p.guest("203.0.113.1"), p.guest("203.0.113.1"), p.guest("203.0.113.2"), p.guest("203.0.113.3")
	expect := func(when string, g *guest, name string, status int) {
		t.Helper()
		if got, code := g.say(show.ID, name, "hi"); got != status || status == 429 && code != "today" {
			t.Errorf("%s, %s: %d %s", when, name, got, code)
		}
	}
	report := func(when string, g *guest, at, status int) {
		t.Helper()
		answer := g.send("POST", "/api/live/"+show.ID+"/chat/"+p.arena.stage.chat.shows[show.ID][at].ID+"/report", `{}`)
		if answer.Code != status {
			t.Errorf("%s, a report: %d %s", when, answer.Code, answer.Body)
		}
	}
	expect("first", a, "小魚", 202)
	expect("first", near, "海星", 202)
	report("first", b, 0, 200)
	for _, when := range []string{"full", "full after a restart"} {
		expect(when, a, "小魚", 429)
		report(when, b, 1, 429)
		p.start(t)
		p.arena.stage.openChat(k)
		limit()
	}
	expect("another network", b, "貝殼", 202)
	report("another network", late, 1, 200)
	expect("all is full", late, "海葵", 429)

	p.clock = p.clock.Add(day)
	expect("the next day", a, "小魚", 202)
	report("the next day", b, 1, 200)

	p.clock = p.clock.Add(day)
	one, two, other := p.guest("2001:db8:1:1::1"), p.guest("2001:db8:1:2::1"), p.guest("2001:db8:2::1")
	expect("one part of a household", one, "一號", 202)
	expect("another part of it", two, "二號", 202)
	last := len(p.arena.stage.chat.shows[show.ID]) - 1
	report("one part of a household", one, last, 200)
	for _, when := range []string{"the household is full", "the household is full after a restart"} {
		expect(when, one, "一號", 429)
		expect(when, two, "二號", 429)
		report(when, two, last-1, 429)
		p.start(t)
		p.arena.stage.openChat(k)
		limit()
	}
	expect("another household", other, "三號", 202)
}

func TestChatRead(t *testing.T) {
	p, show, _ := openChat(t)
	a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")
	a.say(show.ID, "小魚", "first")

	if err := p.controls.setOpen("chat", false); err != nil {
		t.Fatal(err)
	}
	if status, code := a.say(show.ID, "小魚", "second"); status != 403 || code != "closed" {
		t.Error(status, code)
	}
	if found := b.hears(t, show.ID); found.Open || found.Why != "closed" || len(found.Messages) != 0 {
		t.Errorf("%+v", found)
	}
	if err := p.controls.setOpen("chat", true); err != nil {
		t.Fatal(err)
	}

	filed := p.jail(t, a.id())
	if status, code := a.say(show.ID, "小魚", "second"); status != 403 || code != "jailed" {
		t.Error(status, code)
	}
	if found := a.hears(t, show.ID); found.Open || found.Why != "jailed" || len(found.Messages) != 1 {
		t.Errorf("%+v", found)
	}
	if found := b.hears(t, show.ID); !found.Open || len(found.Messages) != 0 {
		t.Errorf("words of somebody in jail stay on the page: %+v", found)
	}
	if _, err := p.cases.decide([]string{filed}, releasedCase, "Alice", ""); err != nil {
		t.Fatal(err)
	}
}

func TestChatReport(t *testing.T) {
	p, show, _ := openChat(t)
	c := p.arena.stage.chat
	var filed []Complaint
	c.complain = func(found Complaint) error { filed = append(filed, found); return nil }
	a, b, d := p.guest("203.0.113.1"), p.guest("203.0.113.2"), p.guest("203.0.113.3")
	a.say(show.ID, "小魚", "rude")
	id := c.shows[show.ID][0].ID
	report := func(g *guest, id, body string) int {
		return g.send("POST", "/api/live/"+show.ID+"/chat/"+id+"/report", body).Code
	}
	if status := report(b, id, `{"reason":"罵人"}`); status != 200 || report(b, id, `{}`) != 200 || report(d, id, `{}`) != 200 {
		t.Fatal(status)
	}
	if len(filed) != 2 || filed[0].Reason != "罵人" || filed[0].Remark.Text != "rude" || filed[0].Remark.Viewer != a.id() || filed[0].Viewer != b.id() || filed[0].ID == filed[1].ID {
		t.Fatalf("%+v", filed)
	}
	if len(b.hears(t, show.ID).Messages) != 0 || len(p.guest("203.0.113.4").hears(t, show.ID).Messages) != 1 {
		t.Error("a report should hide a remark from the one who reported, and from nobody else")
	}
	own := a.send("GET", "/api/live/"+show.ID+"/chat", "").Body.String()
	if !strings.Contains(own, "rude") || strings.Contains(own, "罵人") || strings.Contains(own, "report") {
		t.Error("the author can tell:", own)
	}
	for what, status := range map[string]int{
		"what never was":  report(b, "h1", `{}`),
		"one's own words": report(a, id, `{}`),
	} {
		if status != 404 {
			t.Errorf("reported %s: %d", what, status)
		}
	}
	if status := report(d, id, `{}`); status != 200 {
		t.Fatal(status)
	}
	p.abuse.state.Findings = []Finding{{Review: "q1", Reporter: Party{Kind: humanKind, ID: d.id()}, Until: p.clock.Add(day)}}
	paused := d.send("POST", "/api/live/"+show.ID+"/chat/"+id+"/report", `{}`)
	if resumes := p.clock.Add(day).In(taiwan).Format("1/2 15:04"); paused.Code != 403 || !strings.Contains(paused.Body.String(), "對不上") || !strings.Contains(paused.Body.String(), resumes) {
		t.Error("not told why and until when:", paused.Code, paused.Body)
	}

	if err := p.controls.setOpen("chat", false); err != nil {
		t.Fatal(err)
	}
	refused := func(p *park, show, id, when string) {
		t.Helper()
		viewers, sources := len(p.arena.stage.viewers.known), len(p.arena.stage.viewers.sources.book.Sources)
		g := p.guest("203.0.113.7")
		if status := g.send("POST", "/api/live/"+show+"/chat/"+id+"/report", `{}`).Code; status != 403 {
			t.Errorf("%s: %d", when, status)
		}
		if g.cookie != nil || len(p.arena.stage.viewers.known) != viewers || len(p.arena.stage.viewers.sources.book.Sources) != sources {
			t.Errorf("%s: something was kept about who reported", when)
		}
	}
	refused(p, show.ID, id, "closed")

	fresh := openPark(t, t.TempDir())
	fresh.controls.startClosed("chat")
	fresh.arena.stage.openChat(&clerk{judge: unlessBad})
	refused(fresh, lounge, "h1", "never opened")
}

func TestChatForget(t *testing.T) {
	p, show, k := openChat(t)
	c := p.arena.stage.chat
	stays, goes := p.guest("203.0.113.1"), p.guest("203.0.113.2")
	report := func(g *guest, at int, reason string) string {
		t.Helper()
		id := c.shows[show.ID][at].ID
		if answer := g.send("POST", "/api/live/"+show.ID+"/chat/"+id+"/report", `{"reason":"`+reason+`"}`); answer.Code != 200 {
			t.Fatal(answer.Code, answer.Body)
		}
		return id
	}
	stays.say(show.ID, "小魚", "kept")
	goes.say(show.ID, "OPEN name", "OPEN words")
	goes.say(show.ID, "SECRET name", "SECRET words")
	goes.say(show.ID, "SECRET name", "SECRET done")
	first := goes.id()
	other := report(goes, 0, "SECRET reason")
	open, done := report(stays, 1, "rude"), report(stays, 3, "rude")
	if err := c.resolve(done); err != nil || len(c.shows[show.ID]) != 4 {
		t.Fatal("a report that led to nothing changes the page:", err)
	}
	forget := func(g *guest) int { return g.send("POST", "/api/viewer/forget", "{}").Code }
	onFile := func() string {
		t.Helper()
		var all []byte
		files, _ := filepath.Glob(filepath.Join(c.folder(), "*"))
		for _, name := range files {
			data, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, data...)
		}
		return string(all)
	}

	if err := os.Chmod(c.folder(), 0o500); err != nil {
		t.Fatal(err)
	}
	status := forget(goes)
	if err := os.Chmod(c.folder(), 0o700); err != nil {
		t.Fatal(err)
	}
	if status != 503 || goes.id() != first || len(c.shows[show.ID]) != 4 {
		t.Error("told that it is deleted while it is still on file:", status)
	}
	if status := forget(goes); status != 200 {
		t.Fatal(status)
	}
	if found := onFile(); strings.Contains(found, "SECRET") || !strings.Contains(found, "kept") || strings.Count(found, "OPEN words") != 2 {
		t.Error("on file with an open report:", found)
	}
	for _, when := range []string{"at once", "after a restart"} {
		c = p.arena.stage.chat
		if found := words(p.guest("").hears(t, show.ID)); !slices.Equal(found, []string{"kept"}) || c.names[first] != "" {
			t.Error(when, found)
		}
		if said := c.saidBy(first); len(said) != 1 || said[0].Kind != humanKind || said[0].Text != "OPEN words" {
			t.Error(when, "the keepers read", text(said))
		}
		p.start(t)
		p.arena.stage.openChat(k)
	}
	c = p.arena.stage.chat
	for _, id := range []string{open, other} {
		if err := c.resolve(id); err != nil {
			t.Fatal(err)
		}
	}
	if found := onFile(); strings.Contains(found, "OPEN") || strings.Contains(found, first) || !strings.Contains(found, "kept") {
		t.Error("on file once the keepers are done:", found)
	}

}

func TestChatTidy(t *testing.T) {
	p, show, _ := openChat(t)
	a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")
	a.say(show.ID, "小魚", "kept")
	a.say(show.ID, "小魚", "rude")
	a.say(show.ID, "小魚", "BAD")
	last := p.arena.stage.chat.last
	b.send("POST", "/api/live/"+show.ID+"/chat/"+p.arena.stage.chat.shows[show.ID][1].ID+"/report", `{}`)
	files, _ := filepath.Glob(filepath.Join(p.dir, "live", "chat", "said-*.jsonl"))
	file, err := os.OpenFile(files[0], os.O_APPEND|os.O_WRONLY, 0)
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	_, _ = file.WriteString(`{"id":"h`)
	_ = file.Close()

	p.start(t)
	p.arena.stage.openChat(&clerk{judge: unlessBad})
	if found := words(p.guest("").hears(t, show.ID)); !slices.Equal(found, []string{"kept", "rude", "BAD"}) {
		t.Fatal(found)
	}
	if found := words(b.hears(t, show.ID)); !slices.Equal(found, []string{"kept", "BAD"}) {
		t.Error("a restart brings back what was reported:", found)
	}
	if p.arena.stage.chat.last < last {
		t.Error("numbers are used again")
	}
	p.clock = p.clock.Add(chatLife + day)
	p.arena.stage.chat.tidy(p.clock, nil)
	if files, _ := filepath.Glob(filepath.Join(p.dir, "live", "chat", "*")); len(files) != 0 || len(p.arena.stage.chat.undecided) != 0 {
		t.Error("kept for good, though a report is open:", files)
	}
}

// Nothing that people write may reach an AI, whatever tool it calls.
func TestChatStaysAmongPeople(t *testing.T) {
	p, show, _ := openChatAndPlay(t)
	p.handler = p.site
	const secret = "PINEAPPLE"
	g, other := p.guest("203.0.113.1"), p.guest("203.0.113.2")
	g.join(t, secret+" name")
	g.sayInside(secret + " text")
	g.sayInside(secret + " BAD")
	other.join(t, secret+" other")
	if answer := other.send("POST", "/api/lounge/chat/"+p.arena.stage.chat.shows[lounge][0].ID+"/report", `{"reason":"`+secret+` reason"}`); answer.Code != 200 {
		t.Fatal(answer.Code, answer.Body)
	}
	g.cheer(show.ID, 1, 3)
	if code, inside := g.lounge(t, ""); code != 200 || strings.Count(inside, secret) != 6 {
		t.Fatal("the test itself does not work:", code, inside)
	}
	token := p.issue(t, "listener", "model-a")
	arguments := fmt.Sprintf(`{"match":%q,"show":%q,"game":"reversi","island":"reversi","avatar":"x","run":"r1","id":%q,"replay":true}`, show.ID, show.ID, show.ID)
	events, err := p.entrants.issueEvents(EventsRef{"one"})
	if err != nil {
		t.Fatal(err)
	}
	p.guestsOn(t)
	for _, id := range []string{entranceSwitch, guestTalkSwitch, guestPurseSwitch, guestDuelSwitch, photoSwitch, lineSwitch, tipSwitch, bulletinSwitch, pastSwitch} {
		if err := p.controls.setOpen(id, true); err != nil {
			t.Fatal(err)
		}
	}
	outside := outsider{t, p.publicSite(p.handler, parkName)}
	check := func(moment, address string) {
		t.Helper()
		id, visitor := p.visitor(t, address, "reversi")
		p.arena.isles.mu.Lock()
		p.arena.isles.push(p.arena.isles.residents[id], touched, "貝殼向你揮了揮手。")
		p.arena.isles.mu.Unlock()
		if answer := outside.ask("POST", "/mcp/events", visitor, address, ""); answer.Code != 200 || !strings.Contains(answer.Body.String(), "揮手") || strings.Contains(answer.Body.String(), secret) {
			t.Errorf("%s, events of a visitor: %d %s", moment, answer.Code, answer.Body)
		}
		if code, news := p.send(t, p.handler, "/events", events.Token, `{"open":["one"],"after":{"one":0},"wait":0}`); code != 200 || strings.Contains(news, secret) {
			t.Errorf("%s, events: %d %s", moment, code, news)
		}
		for _, token := range []string{token, "token-one", "token-author", visitor} {
			for _, tool := range toolNames(t, p.handler, token) {
				for _, input := range []string{`{}`, arguments, fmt.Sprintf(`{"match":%q}`, show.ID), `{"game":"reversi"}`, `{"island":"reversi"}`} {
					if answer := rpc(t, p.handler, token, tool, input); strings.Contains(answer, secret) {
						t.Errorf("%s, %s %s: %s", moment, tool, input, answer)
					}
				}
			}
		}
		for _, path := range []string{"/api/live", "/api/live/" + show.ID, "/api/lobby", "/api/matches/" + show.ID, "/api/ranking/reversi/matches", "/api/islands", "/api/news", "/api/paper"} {
			want := 200
			if path == "/api/matches/"+show.ID && moment == "during the match" {
				want = 404 // Only a match that is over has a record.
			}
			if answer := g.send("GET", path, ""); answer.Code != want || strings.Contains(answer.Body.String(), secret) {
				t.Errorf("%s, %s: %d", moment, path, answer.Code)
			}
		}
		for _, bearer := range []string{token, "token-one", "token-author", visitor, "x"} {
			if code, inside := g.lounge(t, bearer); code != 403 || strings.Contains(inside, secret) {
				t.Errorf("%s, the lounge with a credential: %d %s", moment, code, inside)
			}
		}
		if code, inside := p.guest("203.0.113.9").lounge(t, ""); code != 403 || strings.Contains(inside, secret) {
			t.Errorf("%s, the lounge from outside: %d %s", moment, code, inside)
		}
		for _, path := range []string{"/AGENTS.md", "/visit.md"} {
			if answer := g.send("GET", path, ""); answer.Code != 200 || strings.Contains(answer.Body.String(), secret) || strings.Contains(answer.Body.String(), "/chat") || strings.Contains(answer.Body.String(), lounge) {
				t.Errorf("%s, %s tells of the chat: %d", moment, path, answer.Code)
			}
		}
	}
	check("during the match", "203.0.113.3")
	p.wait(t, "one", idle)
	check("after the match", "203.0.113.4")
}

// jail puts a viewer in jail and answers the case.
func (p *park) jail(t *testing.T, viewer string) string {
	t.Helper()
	filed, err := p.cases.open(Case{Subject: Party{humanKind, viewer, "旅客"}, Origin: "scan", Rule: "override", Charge: "x", Reason: "x", Judge: "x", Evidence: []Utterance{{ID: "h1"}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return filed[0].ID
}

func TestStageOpenChat(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.arena.stage.chat.help = helplines{}
	p.arena.stage.openChat(&clerk{judge: unlessBad})
	if code, body := p.guest("203.0.113.1").lounge(t, ""); code != 403 || !strings.Contains(body, `"open":false`) {
		t.Error("the chat opens without a number to call:", code, body)
	}
	offered := func(p *park) any { return p.arena.stage.overviewOfIslands().(map[string]any)["chat"] }
	if offered(p) != false {
		t.Error("the page has a button for a chat that is not there")
	}
	with, _, _ := openChat(t)
	if offered(with) != true {
		t.Error("the page does not know that there is a chat")
	}
	if err := with.controls.setOpen("chat", false); err != nil || offered(with) != false {
		t.Error("the button stays when the chat is closed:", err)
	}
}
