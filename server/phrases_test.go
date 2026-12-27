package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

func (g *guest) pick(show, phrase string) (int, string) {
	answer := g.send("POST", "/api/live/"+show+"/phrases", fmt.Sprintf(`{"phrase":%q}`, phrase))
	return answer.Code, answer.Body.String()
}

func TestCheersSay(t *testing.T) {
	dir := t.TempDir()
	p := openPark(t, dir)
	show := p.playing(t).ID
	g := p.guest("203.0.113.1")
	g.cheer(show, 1, 2)
	for n := range 3 {
		if status, body := p.guest(fmt.Sprintf("203.0.113.%d", n+1)).pick(show, "board"); status != 200 || !strings.Contains(body, fmt.Sprintf(`"board":%d`, n+1)) {
			t.Fatal(status, body)
		}
	}
	for _, phrase := range []string{"", "cards", "好棋！", "<b>"} {
		if status, body := g.pick(show, phrase); status != 400 || strings.Contains(body, "<b>") {
			t.Errorf("%q: %d %s", phrase, status, body)
		}
	}
	if found := p.cheersOf(t, show); !found.SaidOpen || len(found.Said) != 1 || found.Said["board"] != 3 || found.Seats[0].Heart != 2 {
		t.Errorf("%+v", found)
	}

	g.pick(show, "go")
	g.pick(show, "go")
	if status, body := g.pick(show, "go"); status != 429 || !strings.Contains(body, "slow") {
		t.Error(status, body)
	}
	var others int
	for n := range 20 {
		if status, _ := p.guest("198.51.100.1").pick(show, "wow"); status != 200 {
			others = n
			break
		}
	}
	if others != 10 {
		t.Error("one address can say", others, "at once")
	}
	if status, _ := p.guest("198.51.100.2").pick(show, "wow"); status != 200 {
		t.Error("one address stops the others:", status)
	}

	p.pass(t, saveCheers+time.Second)
	p.start(t)
	if found := p.cheersOf(t, show); found.Said["board"] != 3 {
		t.Error("forgotten by a restart:", found)
	}
	if err := p.controls.setOpen("phrases", false); err != nil {
		t.Fatal(err)
	}
	if status, body := g.pick(show, "go"); status != 403 || !strings.Contains(body, "closed") {
		t.Error(status, body)
	}
	if found := p.cheersOf(t, show); found.SaidOpen || found.SaidNote == "" || !found.Open {
		t.Errorf("%+v", found)
	}
	if status, _ := g.cheer(show, 1, 1); status != 200 {
		t.Error("the switch of phrases also stops cheers:", status)
	}
	if found := p.cheersOf(t, show); found.Hidden || found.SaidHidden {
		t.Errorf("something that was open is hidden: %+v", found)
	}
	if err := p.controls.setOpen("phrases", true); err != nil {
		t.Fatal(err)
	}
	p.jail(t, g.id())
	if status, body := g.pick(show, "go"); status != 403 || !strings.Contains(body, "jailed") {
		t.Error(status, body)
	}
}

func TestPhrasesFor(t *testing.T) {
	for _, game := range []string{"reversi", "hearts", "armies"} {
		seen, list := map[string]bool{}, phrasesFor(game)
		for _, p := range list {
			if seen[p.ID] || seen[p.Text] || p.Text == "" {
				t.Errorf("%s: %+v", game, p)
			}
			seen[p.ID], seen[p.Text] = true, true
		}
		if len(list) != 20 {
			t.Errorf("%s has %d phrases", game, len(list))
		}
	}
}

func TestViewersFlush(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	v := p.arena.stage.viewers
	stays, goes := p.guest("203.0.113.1"), p.guest("203.0.113.2")
	stays.cheer(show, 1, 1)
	goes.cheer(show, 1, 1)
	v.flush(p.clock, true)
	first := stays.cookie
	stays.cookie = &http.Cookie{Name: first.Name, Value: first.Value}
	p.clock = p.clock.Add(viewerLife - time.Hour)
	if err := v.admit(stays.id(), "203.0.113.1", "203.0.113.1"); err != nil {
		t.Fatal(err)
	}
	p.clock = p.clock.Add(day)
	v.flush(p.clock, true)
	var kept map[string]Viewer
	if err := p.arena.store.read(&kept, "live", "viewers"); err != nil || len(kept) != 1 {
		t.Error("on file:", len(kept), err)
	}
	if _, known := kept[stays.id()]; !known {
		t.Error("somebody who came back is forgotten")
	}
}

func TestViewersForget(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	v := p.arena.stage.viewers
	onFile := func() map[string]Viewer {
		t.Helper()
		kept := map[string]Viewer{}
		if err := p.arena.store.read(&kept, "live", "viewers"); err != nil {
			t.Fatal(err)
		}
		return kept
	}
	forget := func(g *guest) (int, string) {
		answer := g.send("POST", "/api/viewer/forget", "{}")
		return answer.Code, answer.Body.String()
	}
	stays, goes, jailed := p.guest("203.0.113.1"), p.guest("203.0.113.2"), p.guest("203.0.113.3")
	for _, g := range []*guest{stays, goes, jailed} {
		g.cheer(show, 1, 1)
	}
	if err := v.flush(p.clock, true); err != nil || len(onFile()) != 3 {
		t.Fatal(err, len(onFile()))
	}

	p.jail(t, jailed.id())
	if status, body := forget(jailed); status != 403 || !strings.Contains(body, "jailed") {
		t.Error("somebody in jail:", status, body)
	}
	first := goes.id()
	if status, body := forget(goes); status != 200 || goes.cookie.MaxAge >= 0 || goes.cookie.Value != "" {
		t.Error(status, body, goes.cookie)
	}
	kept := onFile()
	if _, found := kept[first]; found || len(kept) != 2 {
		t.Error("on file:", len(kept), "still there:", found)
	}
	if status, body := forget(p.guest("203.0.113.4")); status != 200 {
		t.Error("somebody who never took part:", status, body)
	}

	goes.cookie = nil
	if goes.cheer(show, 1, 1); goes.id() == first {
		t.Error("the same identifier again")
	}
	if _, err := p.sources.setBlocked("203.0.113.2", true); err != nil {
		t.Fatal(err)
	}
	if status, body := forget(goes); status != 200 {
		t.Error("from a blocked address:", status, body)
	}
	goes.cookie = nil
	if status, code := goes.cheer(show, 1, 1); status != 403 || code != "barred" {
		t.Error("deleting lifts a block:", status, code)
	}

	for n := range newViewers + 1 {
		g := p.guest("203.0.113.5")
		status, code := g.cheer(show, 1, 1)
		if full := n == newViewers; full != (code == "crowded") {
			t.Fatal("viewer", n+1, "from one address:", status, code)
		}
		if g.cookie != nil {
			if status, _ := forget(g); (status == 200) != (n < leavingPace.Burst) || status != 200 && status != 429 {
				t.Fatal("deletion", n+1, "from one address:", status)
			}
		}
		p.clock = p.clock.Add(time.Second)
	}
}

// The page about privacy has to say what the server does.
func TestPrivacyPage(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	page := p.guest("").send("GET", "/privacy", "")
	for what, line := range map[string]string{
		"addresses":   fmt.Sprintf("%d 天沒再出現就刪除", sourceLife/day),
		"identifiers": fmt.Sprintf("%d 天沒互動就刪除", viewerLife/day),
		"waiting":     fmt.Sprintf("最多 %d 天，你才看得到回覆", waitingLife/day),
		"letters":     fmt.Sprintf("處理完 %d 天後自動刪除", letterLife/day),
		"chat":        fmt.Sprintf("以及檢舉保留 %d 天", chatLife/day),
		"removed":     fmt.Sprintf("由管理員刪除的名字，%d 天內誰都不能取", removedLife/day),
		"names":       fmt.Sprintf("%d 天沒來，名字和識別碼就一起刪除", viewerLife/day),
		"cases":       fmt.Sprintf("再保留 %d 天就自動刪除", caseLife/day),
		"harm":        fmt.Sprintf("第一次 %d 小時、第二次 %d 天不能", harmFirst/time.Hour, harmSecond/day),
		"tips":        fmt.Sprintf("爆料 %d 天後從我們的伺服器刪除", tipLife/day),
		"flags":       fmt.Sprintf("相關的幾句留言，最多 %d 天", mostFlagDays),
	} {
		if page.Code != 200 || !strings.Contains(page.Body.String(), line) {
			t.Errorf("%s: the page does not say %q", what, line)
		}
	}
	g := p.guest("203.0.113.1")
	if g.cheer(show, 1, 1); g.cookie.MaxAge != int(viewerLife.Seconds()) {
		t.Error("the browser keeps the identifier for", g.cookie.MaxAge, "seconds")
	}
}

func TestControlsUnopened(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	expect := func(hidden, open bool, when string) {
		t.Helper()
		if found := p.cheersOf(t, show); found.Hidden != hidden || found.Open != open || p.controls.unopened("cheer") != hidden {
			t.Errorf("%s: %+v", when, found)
		}
	}
	set := func(open bool) {
		t.Helper()
		if err := p.controls.setOpen("cheer", open); err != nil {
			t.Fatal(err)
		}
	}
	expect(false, true, "without a closed start")
	p.controls.startClosed("cheer")
	expect(true, false, "before it opens")
	set(true)
	p.controls.startClosed("cheer")
	expect(false, true, "opened, and the server started again")
	set(false)
	expect(false, false, "closed for a while")
}
