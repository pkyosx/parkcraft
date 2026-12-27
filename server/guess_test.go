package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type visitor struct {
	park   *park
	cookie *http.Cookie
}

func (v *visitor) ask(method, show, body string, answer any) int {
	req := httptest.NewRequest(method, "/api/guess/"+show, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if v.cookie != nil {
		req.AddCookie(v.cookie)
	}
	recorder := httptest.NewRecorder()
	v.park.handler.ServeHTTP(recorder, req)
	for _, cookie := range recorder.Result().Cookies() {
		v.cookie = cookie
	}
	if answer != nil {
		_ = json.Unmarshal(recorder.Body.Bytes(), answer)
	}
	return recorder.Code
}

func TestStageGuess(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	p.enter(t, "one", "reversi")
	p.enter(t, "two", "reversi")
	id := p.wait(t, "one", scheduled).Show
	first, second, idle := &visitor{park: p}, &visitor{park: p}, &visitor{park: p}
	var found Guess
	if code := first.ask("POST", id, `{"seat":2}`, nil); code != 200 {
		t.Fatal(code)
	}
	if code := first.ask("POST", id, `{"seat":1}`, &found); code != 200 || found.Mine != 1 || !found.Open || found.Seats != nil {
		t.Fatal("a guess cannot be changed before the match", code, text(found))
	}
	if c := first.cookie; !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.MaxAge <= 0 {
		t.Error(c)
	}
	second.ask("POST", id, `{"seat":2}`, nil)
	for _, body := range []string{`{"seat":0}`, `{"seat":3}`, `{}`, `two`, `{"seat":1,"x":"` + strings.Repeat("x", 300) + `"}`} {
		if code := idle.ask("POST", id, body, nil); code != 400 {
			t.Error(body[:min(len(body), 12)], code)
		}
	}
	p.wait(t, "one", playing)
	show := s.showOf("one")
	for _, v := range []*visitor{first, second, idle} {
		if code := v.ask("POST", id, `{"seat":2}`, nil); code != 409 {
			t.Error("a guess after the start", code)
		}
	}
	// Until viewers have seen the end, every answer is the same.
	first.ask("GET", id, "", &found)
	if found.Open || found.Mine != 1 || text(found.Seats) != "[1,1]" || found.Points+found.Guesses != 0 {
		t.Fatal(text(found))
	}
	for p.clock.Before(show.end().Add(liveDelay)) {
		var now Guess
		if first.ask("GET", id, "", &now); text(now) != text(found) {
			t.Fatal("the answer changed while the match is on", text(now))
		}
		p.pass(t, min(5*time.Second, show.end().Add(liveDelay).Sub(p.clock)))
	}
	p.pass(t, saveGuesses)
	// The points outlive a restart.
	p.start(t)
	for seat, v := range map[int]*visitor{1: first, 2: second} {
		var after Guess
		v.ask("GET", id, "", &after)
		want := 0
		if slices.Contains(show.Winners, seat) {
			want = 1
		}
		if after.Points != want || after.Guesses != min(1, len(show.Winners)) || after.Mine != 0 {
			t.Error(seat, show.Winners, text(after))
		}
	}
	data, err := os.ReadFile(filepath.Join(p.dir, "live", "guesses.json"))
	if err != nil || strings.Contains(string(data), first.cookie.Value) {
		t.Error("the cookie itself is stored", err)
	}
	if code := idle.ask("GET", "nothing", "", nil); code != 404 {
		t.Error(code)
	}
}

func TestStageGuessLimit(t *testing.T) {
	b := loadGuesses(nil)
	now := time.Now()
	for i := range mostGuessers {
		if _, err := b.admit(fmt.Sprint(i), now); err != nil {
			t.Fatal(i, err)
		}
	}
	if _, err := b.admit("more", now); err != errTooMany {
		t.Error("the points grow without end", err)
	}
	if _, err := b.admit("0", now); err != nil {
		t.Error("a known viewer is refused", err)
	}
	if _, err := b.admit("later", now.Add(viewerLife)); err != nil {
		t.Error("old points are never forgotten", err)
	}
}

func TestStageGuessForgets(t *testing.T) {
	files := &store{dir: t.TempDir()}
	b := loadGuesses(files)
	now := time.Now()
	for id, last := range map[string]time.Time{"stays": now, "goes": now.Add(-viewerLife + day)} {
		if _, err := b.admit(id, last); err != nil {
			t.Fatal(err)
		}
	}
	b.dirty = true
	b.flush(files, now)
	b.flush(files, now.Add(day))
	if kept := loadGuesses(files).Viewers; len(kept) != 1 || kept["stays"] == nil {
		t.Error("on file:", kept)
	}
	page, err := os.ReadFile("../web/privacy.html")
	if err != nil || !strings.Contains(string(page), fmt.Sprintf("%d 天沒有猜", viewerLife/day)) {
		t.Error("the page about privacy does not say when points are gone", err)
	}
	backup, err := os.ReadFile("../deploy/linux/backup.sh")
	if err != nil || !strings.Contains(string(backup), "data/live/guesses.json") {
		t.Error("guesses go into backups", err)
	}
}

func TestForgetGuesses(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	p.enter(t, "one", "reversi")
	p.enter(t, "two", "reversi")
	id := p.wait(t, "one", scheduled).Show
	stays, goes := p.guest("203.0.113.1"), p.guest("203.0.113.2")
	for _, g := range []*guest{stays, goes} {
		if answer := g.send("POST", "/api/guess/"+id, `{"seat":1}`); answer.Code != 200 {
			t.Fatal(answer.Code, answer.Body)
		}
	}
	first, other := goes.id(), stays.id()
	s.guesses.Viewers[first].Points = 3
	path := filepath.Join(p.dir, "live", "guesses.json")
	// A folder in place of the file: nothing can be written.
	_ = os.Remove(path)
	if err := os.MkdirAll(filepath.Join(path, "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if answer := goes.send("POST", "/api/viewer/forget", "{}"); answer.Code != 503 || s.guesses.Viewers[first] == nil || s.guesses.Shows[id][first] != 1 {
		t.Error("told that it is deleted while it is still on file:", answer.Code)
	}
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	if answer := goes.send("POST", "/api/viewer/forget", "{}"); answer.Code != 200 {
		t.Error(answer.Code, answer.Body)
	}
	kept := loadGuesses(p.arena.store)
	if kept.Viewers[first] != nil || kept.Shows[id][first] != 0 || kept.Viewers[other] == nil || kept.Shows[id][other] != 1 {
		t.Error("on file:", text(kept))
	}
}
