package main

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func (p *park) teachingOn(t *testing.T) {
	t.Helper()
	p.duelsOn(t)
	p.asks(t)
	if err := p.openUploads(true); err != nil {
		t.Fatal(err)
	}
	if err := p.controls.setOpen(teachSwitch, true); err != nil {
		t.Fatal(err)
	}
}

var toCopy = regexp.MustCompile(`\{"game":[^}]*\}`)

// TestTeachGuest follows nothing but what the park says, from the island to a match.
func TestTeachGuest(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.teachingOn(t)
	guest, token := p.visitor(t, "203.0.113.1", "reversi")
	look := func() string {
		t.Helper()
		return ask[Sight](t, p, token, "look", struct{}{}, "").Text
	}
	says := func(what, text string, want ...string) {
		t.Helper()
		for _, w := range want {
			if !strings.Contains(text, w) {
				t.Errorf("%s does not say %q: %s", what, w, text)
			}
		}
	}
	const asks = "想玩一場的話"
	desk := deskOf("reversi")
	p.put(guest, Spot{"reversi", 1, "pier"})
	says("the island", look(), asks, `{"place":"reversi/signup"}`, "不想玩也很好")
	if text := look(); strings.Contains(text, asks) {
		t.Error("asks twice:", text)
	}
	p.put(guest, desk)
	first := look()
	says("the desk", first, "要不要玩一場", "不用等別人", "不用自己寫程式", "小程式替你比賽")
	if strings.Contains(first, "化身") {
		t.Error("the desk starts with a word that nobody knows yet:", first)
	}
	if text := look(); strings.Contains(text, "要不要玩") {
		t.Error("the desk asks twice:", text)
	}

	var duel DuelInput
	if err := json.Unmarshal([]byte(toCopy.FindString(first)), &duel); err != nil {
		t.Fatal("nothing to copy:", first, err)
	}
	booked := ask[Status](t, p, token, "challenge", duel, "")
	says("a challenge", booked.Next, "my_status")
	number := p.resident(guest).Number
	p.wait(t, guest, idle)
	over := ""
	for _, h := range p.resident(guest).Events {
		if h.Number > number && h.Kind == matchOver {
			over += h.Text
		}
	}
	says("the end", over, "再玩一場", "read_spec", `{"game":"reversi"}`)

	var spec struct{ Title, Next string }
	if problem := p.use(t, token, "read_spec", GameInput{"reversi"}, &spec); problem != "" || spec.Title == "" {
		t.Fatal("no spec:", problem)
	}
	says("read_spec", spec.Next, "try_avatar", "/visit.md", "/AGENTS.md")
	for _, on := range []bool{false, true} {
		if err := p.controls.setOpen(teachSwitch, on); err != nil {
			t.Fatal(err)
		}
		football := ask[struct{ Title, Starter, Next string }](t, p, token, "read_spec", GameInput{"football"}, "")
		if football.Title == "" || !strings.Contains(football.Starter, "def play(view):") || (football.Next != "") != on {
			t.Error("read_spec of football, teaching", on, text(football))
		}
		if on {
			says("read_spec of football", football.Next, "從 starter 改起", "try_avatar", "/visit.md")
		}
	}
	broken := ask[Trial](t, p, token, "try_avatar", TrialInput{"reversi", "def play(:"}, "")
	says("a broken program", broken.Next, "problems")
	trial := ask[Trial](t, p, token, "try_avatar", TrialInput{"reversi", lastLegal}, "")
	says("a trial", trial.Next, "submit_avatar", "先問過主人", "主人說好才", "主人還沒回答就先不要傳", "外部的 AI 審核", "憑證")
	who, _ := p.entrants.get(guest)
	tried := func(game string) string {
		t.Helper()
		done, err := p.arena.resort.tried(&who, game, Trial{Loaded: true}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return done.Next
	}
	quiet := func(when, game string) {
		t.Helper()
		if text := tried(game); text != "" {
			t.Errorf("tells to upload %s: %s", when, text)
		}
		spec, _ := p.arena.resort.specFor(&who, game)
		if _, told := spec.(lesson); told {
			t.Errorf("read_spec teaches to write %s", when)
		}
	}
	if tried("reversi") == "" {
		t.Fatal("says nothing after a trial")
	}
	quiet("for a game that is not reviewed", "armies")
	if err := p.openUploads(false); err != nil {
		t.Fatal(err)
	}
	quiet("while uploads are closed", "reversi")
	if err := p.openUploads(true); err != nil {
		t.Fatal(err)
	}
	usual := p.arena.resort.guestNumber(settingUploadsHand)
	p.sets(t, settingUploadsHand, 1)
	if got := p.stores(p.entrants.byID[guest], "hearts", 1); got != "" {
		t.Fatal(got)
	}
	quiet("once the uploads of today are used up", "reversi")
	p.sets(t, settingUploadsHand, usual)
	code, said := p.sends(t, "/mcp/submit_avatar", token, lastLegal, map[string]string{"game": "reversi", "style": "測試"})
	var up Uploaded
	if err := json.Unmarshal([]byte(said), &up); err != nil || code != 200 {
		t.Fatal(code, said, err)
	}
	says("an upload", up.Next, "avatars_ready", `"avatar":"`+up.Avatar+`"`)
	if up.Trial.Next != "" {
		t.Error("two next steps at once:", up.Trial.Next)
	}

	// The next visit asks again.
	if _, err := p.arena.isles.leave(guest, LeaveInput{}); err != nil {
		t.Fatal(err)
	}
	i := p.arena.isles
	i.mu.Lock()
	i.residents[guest].Asleep = true
	i.mu.Unlock()
	p.through(t, token)
	p.put(guest, Spot{"reversi", 1, "pier"})
	says("the next visit", look(), asks)
}

// An island with one table makes a guest wait for the match before, so it is told that it
// may walk around and is called in time.
func TestTeachOneTable(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.teachingOn(t)
	const wait = "可能要等 4 到 5 分鐘"
	p.open(t, "football")
	other, busy := p.visitor(t, "203.0.113.1", "football")
	duel := DuelInput{"football", "football-rush", "football-wall"}
	ask[Status](t, p, busy, "challenge", duel, "")
	p.wait(t, other, playing)

	guest, token := p.visitor(t, "203.0.113.2", "football")
	booked := ask[Status](t, p, token, "challenge", duel, "")
	if !strings.Contains(booked.Next, wait) || booked.Starts == nil || booked.Starts.Sub(p.clock) < time.Minute {
		t.Error("not told to wait:", text(booked))
	}
	ask[any](t, p, token, "go_to", PlaceInput{"football/pier"}, "")
	number := p.resident(guest).Number
	p.wait(t, guest, playing)
	if !slices.ContainsFunc(p.resident(guest).Events, func(h Happening) bool { return h.Number > number && h.Kind == calledUp }) {
		t.Error("not called when its turn came")
	}

	_, quick := p.visitor(t, "203.0.113.3", "reversi")
	if status := ask[Status](t, p, quick, "challenge", DuelInput{"reversi", "reversi-scout", "reversi-corner"}, ""); strings.Contains(status.Next, wait) {
		t.Error("where there are more tables:", status.Next)
	}
}

func TestTeachSpares(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.teachingOn(t)
	guest, _ := p.visitor(t, "203.0.113.1", "reversi")
	p.issue(t, "own", "model-a")
	p.put("own", deskOf("reversi"))
	s, at := p.arena.stage, Spot{"reversi", 1, "pier"}
	if text := s.invites("own", at); text != "" {
		t.Error("asks one of ours:", text)
	}
	for _, id := range []string{teachSwitch, guestDuelSwitch, islandSwitch + "reversi"} {
		if err := p.controls.setOpen(id, false); err != nil {
			t.Fatal(err)
		}
		if text := s.invites(guest, at); text != "" {
			t.Errorf("asks while %s is closed: %s", id, text)
		}
		if err := p.controls.setOpen(id, true); err != nil {
			t.Fatal(err)
		}
	}
	if text := s.invites(guest, Spot{"lighthouse", 1, "pier"}); text != "" {
		t.Error("asks where there is no game:", text)
	}
	if err := s.setPaused(true); err != nil {
		t.Fatal(err)
	}
	if text := s.invites(guest, at); text != "" {
		t.Error("asks while no matches start:", text)
	}
	if err := s.setPaused(false); err != nil {
		t.Fatal(err)
	}
	if text := s.invites(guest, at); text == "" {
		t.Error("does not ask at all")
	}
	if line := s.duelLine("reversi", `x","opponent":"y`); line != "" {
		t.Error("an odd ID goes into a line to copy:", line)
	}
	// Every line to copy has to be one that is taken.
	for _, game := range []string{"reversi", "hearts", "ninetynine", "football"} {
		if err := p.controls.setOpen(islandSwitch+game, true); err != nil {
			t.Fatal(err)
		}
		_, token := p.visitor(t, "198.51.100."+string(rune('1'+len(game)%9)), game)
		var duel DuelInput
		if err := json.Unmarshal([]byte(s.duelLine(game, "")), &duel); err != nil {
			t.Fatal(game, err)
		}
		ask[Status](t, p, token, "challenge", duel, "")
	}
}

func TestTeachReviewed(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.teachingOn(t)
	r := p.reviewer(t)
	guest, token := p.visitor(t, "203.0.113.1", "reversi")
	i := p.arena.isles
	n, undisturbed := 0, false
	decide := func(answer func(*ReviewWork) map[string]any) []Happening {
		t.Helper()
		n++
		if got := p.stores(p.entrants.byID[guest], "reversi", n); got != "" {
			t.Fatal(got)
		}
		p.clock = p.clock.Add(reviewPause)
		if status := ask[Status](t, p, token, "my_status", struct{}{}, ""); len(status.Ready) != 0 {
			t.Error("ready before it was reviewed:", status.Ready)
		}
		work := r.next(t)
		i.mu.Lock()
		before := i.residents[guest].Number
		i.residents[guest].Undisturbed = undisturbed
		i.mu.Unlock()
		r.answer(t, answer(work), 200)
		var list []Happening
		for _, h := range p.resident(guest).Events {
			if h.Number > before {
				list = append(list, h)
			}
		}
		return list
	}
	told := decide(approval)
	if len(told) != 1 || !told[0].rings || !strings.Contains(told[0].Text, "通過審核了") || !strings.Contains(told[0].Text, `{"place":"reversi/signup"}`) {
		t.Fatal("the author is not told:", text(told))
	}
	status := ask[Status](t, p, token, "my_status", struct{}{}, "")
	if len(status.Ready) != 1 || !strings.Contains(status.Ready[0], "第 1 版通過審核了") {
		t.Fatal("my_status does not tell:", text(status))
	}
	var one, two DuelInput
	if json.Unmarshal([]byte(toCopy.FindString(told[0].Text)), &one) != nil || json.Unmarshal([]byte(toCopy.FindString(status.Ready[0])), &two) != nil || one != two {
		t.Fatal("nothing to copy:", told[0].Text, status.Ready[0])
	}
	ask[Status](t, p, token, "challenge", one, "")
	p.wait(t, guest, idle)

	if list := decide(rejection); len(list) != 0 {
		t.Error("told of a rejection:", text(list))
	}
	undisturbed = true
	if list := decide(approval); len(list) != 0 {
		t.Error("disturbed:", text(list))
	}
	undisturbed = false
	if err := p.controls.setOpen(teachSwitch, false); err != nil {
		t.Fatal(err)
	}
	if list := decide(approval); len(list) != 0 {
		t.Error("told while the switch is closed:", text(list))
	}
	if status := ask[Status](t, p, token, "my_status", struct{}{}, ""); len(status.Ready) != 0 {
		t.Error("my_status tells while the switch is closed:", status.Ready)
	}
}

// TestTeachReviewedWaits is about an approved program that cannot play right now, and
// about approvals that no longer count.
func TestTeachReviewedWaits(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.teachingOn(t)
	r := p.reviewer(t)
	guest, token := p.visitor(t, "203.0.113.1", "reversi")
	other, _ := p.visitor(t, "203.0.113.2", "reversi")
	s, resort := p.arena.stage, p.arena.resort
	news := func(who string, act func()) []string {
		t.Helper()
		before := p.resident(who).Number
		act()
		var list []string
		for _, h := range p.resident(who).Events {
			if h.Number > before && h.Kind == reviewed {
				list = append(list, h.Text)
			}
		}
		return list
	}
	ready := func() []string {
		t.Helper()
		return ask[Status](t, p, token, "my_status", struct{}{}, "").Ready
	}
	waits := func(when string, list []string) {
		t.Helper()
		if len(list) != 1 || !strings.Contains(list[0], "通過審核了。現在還不能挑戰") || strings.Contains(list[0], "可以上場") || toCopy.MatchString(list[0]) {
			t.Errorf("%s: %s", when, text(list))
		}
	}
	plays := func(when string) {
		t.Helper()
		if list := ready(); len(list) != 1 || !strings.Contains(list[0], "可以上場") || !toCopy.MatchString(list[0]) {
			t.Errorf("%s: %s", when, text(list))
		}
	}
	set := func(id string, open bool) {
		t.Helper()
		if err := p.controls.setOpen(id, open); err != nil {
			t.Fatal(err)
		}
	}
	upload := func(n int) {
		t.Helper()
		if got := p.stores(p.entrants.byID[guest], "reversi", n); got != "" {
			t.Fatal(got)
		}
		p.clock = p.clock.Add(reviewPause)
	}

	upload(1)
	work := r.next(t)
	set(guestDuelSwitch, false)
	var theirs []string
	waits("told while challenges are closed", news(guest, func() {
		theirs = news(other, func() { r.answer(t, approval(work), 200) })
	}))
	if len(theirs) != 0 {
		t.Error("somebody else is told:", theirs)
	}
	waits("my_status while challenges are closed", ready())
	set(guestDuelSwitch, true)
	plays("challenges are open again")
	set(islandSwitch+"reversi", false)
	waits("the island is closed", ready())
	set(islandSwitch+"reversi", true)
	if err := s.setPaused(true); err != nil {
		t.Fatal(err)
	}
	waits("no matches start", ready())
	if err := s.setPaused(false); err != nil {
		t.Fatal(err)
	}
	plays("matches start again")

	first := p.script(t, avatarID(guest, "reversi"))
	if list := news(guest, func() { resort.tellReviewed(first) }); len(list) != 1 {
		t.Fatal("not told of a version that is approved:", list)
	}
	upload(2)
	if list := news(guest, func() { resort.tellReviewed(first) }); len(list) != 0 {
		t.Error("told of a version that was replaced:", list)
	}
	r.answer(t, approval(r.next(t)), 200)
	plays("the second version")
	second := p.script(t, avatarID(guest, "reversi"))
	if err := p.reviews.revoke(second.programKey(), "Alice", "測試"); err != nil {
		t.Fatal(err)
	}
	if list := news(guest, func() { resort.tellReviewed(second) }); len(list) != 0 {
		t.Error("told of an approval that was taken back:", list)
	}
	status := ask[Status](t, p, token, "my_status", struct{}{}, "")
	if len(status.Ready) != 0 || len(status.Reviews) != 1 {
		t.Error("my_status after the approval was taken back:", text(status))
	}
}
