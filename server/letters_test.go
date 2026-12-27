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

type lettersPage struct {
	Open    bool
	Letters []SentLetter
	Line    string
}

func (g *guest) writes(t *testing.T, text string) (status int, code, said string) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"text": text})
	answer := g.send("POST", "/api/letters", string(body))
	var found struct{ Code, Text string }
	if err := json.Unmarshal(answer.Body.Bytes(), &found); err != nil {
		t.Fatal(answer.Code, answer.Body)
	}
	if answer.Header().Get("Cache-Control") != "no-store" {
		t.Error("an answer about letters can be kept")
	}
	return answer.Code, found.Code, found.Text
}

func (g *guest) mail(t *testing.T) lettersPage {
	t.Helper()
	var found lettersPage
	answer := g.send("GET", "/api/letters", "")
	if err := json.Unmarshal(answer.Body.Bytes(), &found); err != nil || answer.Code != 200 || answer.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(answer.Code, answer.Body)
	}
	return found
}

// Each letter keeps the name of the promise that its writer saw.
func TestLettersNotice(t *testing.T) {
	p := openPark(t, t.TempDir())
	a := p.guest("203.0.113.1")
	page, err := assets.ReadFile("web/letter.html")
	if err != nil || !strings.Contains(string(page), `data-notice="`+letterNotice+`"`) {
		t.Error("the page names another promise than the server:", err)
	}
	for _, body := range []string{`{"text":"old page"}`, `{"text":"unknown","notice":"x"}`, `{"text":"new page","notice":"` + letterNotice + `"}`} {
		if answer := a.send("POST", "/api/letters", body); answer.Code != 200 {
			t.Fatal(answer.Code, answer.Body)
		}
	}
	p.start(t)
	var got []string
	for _, letter := range p.arena.stage.letters.state.Letters {
		got = append(got, letter.Text+":"+letter.Notice)
	}
	if want := []string{"old page:", "unknown:", "new page:" + letterNotice}; !slices.Equal(got, want) {
		t.Error("kept:", got)
	}
}

func TestFitLetter(t *testing.T) {
	for text, want := range map[string]string{
		"hi": "hi",
		" 第一行 \r\n\r\n\r\n\r\n 第二行 \n": "第一行\n\n第二行",
		"a\u202eb\u200b":                   "ab",
		strings.Repeat("長", letterLimit):   strings.Repeat("長", letterLimit),
		"":                                 "",
		" \n\u200b ":                       "",
		strings.Repeat("長", letterLimit+1): "",
		"\xff":                             "",
	} {
		if got, err := fitLetter(text); got != want || (err != nil) != (want == "") {
			t.Errorf("%.20q: %.20q %v", text, got, err)
		}
	}
}

func TestLettersSend(t *testing.T) {
	p := openPark(t, t.TempDir())
	first := p.clock
	a := p.guest("203.0.113.1")
	if status, _, _ := a.writes(t, " "); status != 400 || a.cookie != nil {
		t.Error("nothing was written, and something was kept:", status)
	}
	for n := range lettersEach {
		if status, code, _ := a.writes(t, fmt.Sprint("letter ", n)); status != 200 || len(code) != 19 {
			t.Fatal(status, code)
		}
		p.clock = p.clock.Add(time.Minute)
	}
	when := first.Add(letterSpan).Add(time.Minute - 1).In(taiwan).Format("1/2 15:04")
	if status, _, said := a.writes(t, "one more"); status != 429 || !strings.Contains(said, when) {
		t.Error("the author is not told when to write again:", status, said, when)
	}
	if len(a.mail(t).Letters) != lettersEach || len(p.guest("203.0.113.1").mail(t).Letters) != 0 {
		t.Error("letters are for the browser that sent them")
	}
	if answer := a.send("POST", "/api/viewer/forget", "{}"); answer.Code != 200 {
		t.Fatal(answer.Code, answer.Body)
	}
	for n := lettersEach; n < lettersSource; n++ {
		if status, _, said := p.guest("203.0.113.1").writes(t, "x"); status != 200 {
			t.Fatal(n, status, said)
		}
	}
	if status, _, said := p.guest("203.0.113.1").writes(t, "x"); status != 429 || !strings.Contains(said, "你的網路") {
		t.Error("deleting gives a network more letters:", status, said)
	}
	p.start(t)
	if status, _, _ := p.guest("203.0.113.1").writes(t, "x"); status != 429 {
		t.Error("a restart gives a network more letters:", status)
	}
	p.clock = p.clock.Add(letterSpan)
	if status, _, said := p.guest("203.0.113.1").writes(t, "x"); status != 200 {
		t.Error("the next day:", status, said)
	}

	l := p.arena.stage.letters
	for n := range lettersPark {
		l.state.Posted = append(l.state.Posted, posted{At: p.clock, Source: fmt.Sprint("other ", n)})
	}
	b := p.guest("203.0.113.2")
	if status, _, said := b.writes(t, "x"); status != 429 || !strings.Contains(said, "整座樂園") {
		t.Error("the park has no limit:", status, said)
	}
	p.jail(t, b.id())
	if status, _, said := b.writes(t, "I object"); status != 200 {
		t.Error("others can take away the only way to object:", status, said)
	}
	l.state.Posted = nil
	for range mostOpenLetters {
		l.state.Letters = append(l.state.Letters, Letter{})
	}
	if status, _, _ := p.guest("203.0.113.3").writes(t, "x"); status != 503 {
		t.Error("letters that nobody reads pile up:", status)
	}
	if status, _, said := b.writes(t, "I object again"); status != 200 {
		t.Error(status, said)
	}

	if err := p.controls.setOpen(letterSwitch, false); err != nil {
		t.Fatal(err)
	}
	c := p.guest("203.0.113.4")
	if status, _, _ := c.writes(t, "x"); status != 403 || c.cookie != nil {
		t.Error("closed, and something was kept:", status)
	}
	if found := b.mail(t); found.Open || len(found.Letters) != 2 || found.Line == "" {
		t.Error("closed, the letters sent before are gone:", text(found))
	}
}

// Letters are open to those whom everything else stops, and only letters are.
func TestViewersAppeal(t *testing.T) {
	p, show, _ := openChatAndPlay(t)
	other := p.guest("203.0.113.9")
	other.say(show.ID, "小魚", "hi")
	remark := p.arena.stage.chat.shows[show.ID][0].ID
	jailed, blocked := p.guest("203.0.113.1"), p.guest("203.0.113.2")
	jailed.cheer(show.ID, 1, 1)
	blocked.cheer(show.ID, 1, 1)
	p.jail(t, jailed.id())
	if _, err := p.sources.setBlocked("203.0.113.2", true); err != nil {
		t.Fatal(err)
	}
	stopped := map[string]*guest{"in jail": jailed, "blocked": blocked, "blocked, in another browser": p.guest("203.0.113.2")}
	for who, g := range stopped {
		if status, _, said := g.writes(t, "I object"); status != 200 {
			t.Error(who, status, said)
		}
		for path, body := range map[string]string{
			"live/" + show.ID + "/cheers": `{"seat":1,"heart":1}`, "live/" + show.ID + "/phrases": `{"phrase":"go"}`,
			"live/" + show.ID + "/chat": `{"name":"阿海","text":"hi"}`, "live/" + show.ID + "/chat/" + remark + "/report": `{}`,
		} {
			if answer := g.send("POST", "/api/"+path, body); answer.Code != 403 {
				t.Error(who, path, answer.Code, answer.Body)
			}
		}
	}

	p.enter(t, "two", "reversi")
	next := p.wait(t, "two", scheduled).Show
	for who, g := range stopped {
		if answer := g.send("POST", "/api/guess/"+next, `{"seat":1}`); answer.Code != 403 {
			t.Error(who, "guess", answer.Code, answer.Body)
		}
	}

	letter := jailed.mail(t).Letters[0].ID
	p.clock = p.clock.Add(viewerLife - day)
	if jailed.cookie.MaxAge = 0; len(jailed.mail(t).Letters) != 1 || jailed.cookie.MaxAge != int(waitingLife.Seconds()) {
		t.Error("the browser forgets who waits for a reply")
	}
	if answer := jailed.send("POST", "/api/viewer/forget", "{}"); answer.Code != 403 {
		t.Error(answer.Code)
	}
	if answer := jailed.send("POST", "/api/letters/delete", `{"id":"`+letter+`"}`); answer.Code != 200 || len(jailed.mail(t).Letters) != 0 {
		t.Error("a letter is no evidence, and stays:", answer.Code, answer.Body)
	}
}

func TestLettersFind(t *testing.T) {
	p := openPark(t, t.TempDir())
	a := p.guest("203.0.113.1")
	_, code, _ := a.writes(t, "SECRET")
	a.writes(t, "another")
	data, _ := os.ReadFile(filepath.Join(p.dir, "letters.json"))
	if plain := strings.ReplaceAll(code, "-", ""); strings.Contains(string(data), code) || strings.Contains(string(data), plain) {
		t.Error("the code is on file")
	}
	b := p.guest("203.0.113.2")
	ask := func(path, code, id string) (int, string) {
		body, _ := json.Marshal(map[string]string{"code": code, "id": id})
		answer := b.send("POST", "/api/letters/"+path, string(body))
		return answer.Code, answer.Body.String()
	}
	for _, typed := range []string{code, " " + strings.ToLower(strings.ReplaceAll(code, "-", " "))} {
		if status, body := ask("find", typed, ""); status != 200 || !strings.Contains(body, "SECRET") || strings.Contains(body, "another") {
			t.Error(typed, status, body)
		}
	}
	id := a.mail(t).Letters[1].ID
	for _, typed := range []string{"", "AAAA-AAAA-AAAA-AAAA"} {
		if status, body := ask("find", typed, ""); status != 404 {
			t.Error("a wrong code:", status, body)
		}
		if status, _ := ask("delete", typed, id); status != 404 {
			t.Error("deleted by somebody else:", status)
		}
	}
	for range codePace.Burst {
		ask("find", "AAAA-AAAA-AAAA-AAAA", "")
	}
	for _, path := range []string{"find", "delete"} {
		if status, body := ask(path, code, id); status != 429 || !strings.Contains(body, "分鐘") {
			t.Error("codes can be guessed:", path, status, body)
		}
	}
	if status, _ := func() (int, string) { b = p.guest("203.0.113.3"); return ask("find", code, "") }(); status != 200 {
		t.Error("somebody else's guesses lock out another network:", status)
	}
	b, p.clock = p.guest("203.0.113.2"), p.clock.Add(time.Hour)
	if status, _ := ask("delete", code, id); status != 200 || len(a.mail(t).Letters) != 1 {
		t.Error("whoever has the code cannot delete:", status)
	}
}

func TestLettersForget(t *testing.T) {
	p := openPark(t, t.TempDir())
	a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")
	a.writes(t, "SECRET")
	b.writes(t, "kept")
	id := a.id()
	path := filepath.Join(p.dir, "letters.json")
	// A folder in place of the file: nothing can be written.
	_ = os.Remove(path)
	if err := os.MkdirAll(filepath.Join(path, "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if answer := a.send("POST", "/api/viewer/forget", "{}"); answer.Code != 503 || len(a.mail(t).Letters) != 1 {
		t.Error("told that it is deleted while it is still on file:", answer.Code)
	}
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	if answer := a.send("POST", "/api/viewer/forget", "{}"); answer.Code != 200 {
		t.Fatal(answer.Code, answer.Body)
	}
	if data, err := os.ReadFile(path); err != nil || strings.Contains(string(data), "SECRET") || strings.Contains(string(data), id) || !strings.Contains(string(data), "kept") {
		t.Error("on file:", string(data), err)
	}
	if backup, err := os.ReadFile("../deploy/linux/backup.sh"); err != nil || !strings.Contains(string(backup), "--exclude='data/letters.json'") {
		t.Error("backups would keep what was deleted", err)
	}
}

func TestLettersTidy(t *testing.T) {
	c := openDesk(t)
	g := c.guest("203.0.113.1")
	g.writes(t, "done")
	g.writes(t, "open")
	c.act(t, "letters/n1/done", `{}`, 200)
	for _, step := range []struct {
		wait time.Duration
		left int
	}{{letterLife - time.Hour, 2}, {time.Hour, 1}, {10 * letterLife, 1}} {
		c.clock = c.clock.Add(step.wait)
		c.arena.stage.letters.tidy(c.clock)
		if found := c.arena.stage.letters.state; len(found.Letters) != step.left || len(found.Posted) != 0 {
			t.Error(step, text(found))
		}
	}
}

func TestAdminLetters(t *testing.T) {
	c := openDesk(t)
	const secret = "PINEAPPLE"
	g := c.guest("203.0.113.1")
	g.writes(t, secret+" <a href=x>https://example.com</a>")
	id := c.jail(t, g.id())
	list := func() AdminLetter {
		t.Helper()
		var found struct{ Letters []AdminLetter }
		if c.get(t, "letters", &found); len(found.Letters) != 1 {
			t.Fatal(text(found))
		}
		return found.Letters[0]
	}
	unread := func(want int, state string) {
		t.Helper()
		_, found := gauges(t, c)
		if gauge := found[letterSwitch]; gauge.State != state || gauge.Value == nil || *gauge.Value != want {
			t.Error(text(gauge))
		}
	}
	unread(1, gaugeAlert)
	if x := list(); !strings.Contains(x.Text, "<a href=x>") || len(x.Cases) != 1 || x.Cases[0].ID != id || !x.Read.IsZero() {
		t.Error(text(x))
	}
	c.act(t, "letters/n1/read", `{}`, 200)
	unread(0, gaugeOK)
	c.act(t, "letters/n1/reply", `{"text":" "}`, 409)
	c.act(t, "letters/n1/reply", `{"text":"`+secret+` reply"}`, 200)
	c.act(t, "letters/n1/done", `{}`, 200)
	c.act(t, "letters/n1/done", `{}`, 409)
	if x := list(); x.Done.IsZero() || len(x.Replies) != 1 || x.Replies[0].By != "Alice" {
		t.Error(text(x))
	}
	if sent := g.mail(t).Letters[0]; !sent.Done || len(sent.Replies) != 1 || sent.Replies[0].Text != secret+" reply" {
		t.Error(text(sent))
	}
	if raw := g.send("GET", "/api/letters", "").Body.String(); strings.Contains(raw, "Alice") {
		t.Error("the author learns who replied:", raw)
	}
	c.act(t, "letters/n1/reopen", `{}`, 200)
	if !list().Done.IsZero() {
		t.Error("still done")
	}
	c.act(t, "letters/n9/done", `{}`, 409)
	if data, _ := os.ReadFile(filepath.Join(c.dir, "admin-log.jsonl")); strings.Contains(string(data), secret) || !strings.Contains(string(data), "n1") {
		t.Error("in the record:", string(data))
	}

	c.helperPassword(t, helperPassword)
	desk := newAdmin(c.Resort, AdminConfig{Host: consoleHost, PasswordFile: c.file, People: []string{"Alice"}, Helper: "Helper"})
	c.handler = desk.handler()
	if code := c.helperIn(t, helperPassword); code != 200 {
		t.Fatal(code)
	}
	tried := 0
	for _, route := range desk.routes {
		method, path, _ := strings.Cut(strings.NewReplacer("/admin/api/", "", "{id}", "n1").Replace(route), " ")
		if !strings.HasPrefix(path, "letters") {
			continue
		}
		tried++
		if answer := c.send(method, path, `{"text":"hi"}`, nil); answer.Code != 403 || strings.Contains(answer.Body.String(), secret) {
			t.Error("the second account:", route, answer.Code, answer.Body)
		}
	}
	if tried != 5 {
		t.Error("routes for letters:", tried)
	}
	g.writes(t, secret)
	unread(1, gaugeAlert)
	if raw := c.send("GET", "overview", "", nil).Body.String(); strings.Contains(raw, secret) || strings.Contains(raw, "n2") {
		t.Error("the second account sees more than a number:", raw)
	}

	token := c.park.issue(t, "listener", "model-a")
	for _, token := range []string{token, "token-one", "token-author"} {
		for _, tool := range toolNames(t, c.park.handler, token) {
			for _, input := range []string{`{}`, `{"id":"n1","game":"reversi"}`, fmt.Sprintf(`{"id":%q,"kind":"human"}`, g.id())} {
				if answer := rpc(t, c.park.handler, token, tool, input); strings.Contains(answer, secret) {
					t.Errorf("an AI can read it, %s %s: %s", tool, input, answer)
				}
			}
		}
	}
	for _, path := range []string{"/api/live", "/api/lobby", "/admin/api/letters"} {
		if answer := c.park.guest("203.0.113.5").send(http.MethodGet, path, ""); strings.Contains(answer.Body.String(), secret) {
			t.Error("anybody can read it:", path)
		}
	}
}
