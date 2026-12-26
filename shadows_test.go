package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"ai-resort/internal/world"
)

var lampSpot = Spot{lampIsland, 1, lampCell}

func (p *park) cloudOn(t *testing.T) {
	t.Helper()
	if err := p.controls.setOpen(cloudSwitch, true); err != nil {
		t.Fatal(err)
	}
}

// holds calls gather, however often the resident has called something before.
func (p *park) holds(t *testing.T, token string, input GatherInput, want string) GatherAnswer {
	t.Helper()
	p.rested(p.entrants.owner(token))
	return ask[GatherAnswer](t, p, token, "gather", input, want)
}

func (p *park) sees(t *testing.T, token string) string {
	t.Helper()
	p.rested(p.entrants.owner(token))
	return ask[Sight](t, p, token, "look", struct{}{}, "").Text
}

// toldOfCloud lists what a resident was notified of when the lamp turned.
func (p *park) toldOfCloud(id string) []string {
	var list []string
	for _, h := range p.resident(id).Events {
		if h.Kind == "gathering" && strings.Contains(h.Text, "燈光轉過來了") {
			list = append(list, h.Text)
		}
	}
	return list
}

func TestHolidayHold(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.cloudOn(t)
	p.at(17, 59)
	tokens := p.guests(t, lampSpot, "one", "two", "three", "four")
	p.holds(t, tokens["one"], GatherInput{}, "雲上的影子（燈塔島的燈塔頂，18:00 到隔天 06:00，隨到隨玩）")
	p.clock = p.clock.Add(time.Minute)
	if first := p.holds(t, tokens["one"], GatherInput{}, ""); len(first.Pieces) != 24 || !strings.Contains(first.Text, "頭可以選兔子頭、貓頭") {
		t.Error("cannot see what there is", text(first))
	}
	p.holds(t, tokens["one"], GatherInput{Line: "嗨"}, "wrong_kind")
	const mark = "王小明0912345678"
	if problem := p.use(t, tokens["one"], "gather", GatherInput{Piece: mark}, nil); !strings.HasPrefix(problem, "not_there: 沒有這個部位。現在可以選的有兔子頭、") || strings.Contains(problem, mark) {
		t.Error(problem)
	}

	first := p.holds(t, tokens["one"], GatherInput{Piece: "茶壺身體"}, "")
	if first.Text != "你在燈前擺好了茶壺身體。還差頭和尾巴，最多 60 秒後燈光就會轉過來。沒有人擺的部位，小章魚會補上。" || !strings.Contains(text(first.Happened), "你得到一枚紀念章「雲上的影子」") {
		t.Error(text(first))
	}
	p.holds(t, tokens["one"], GatherInput{Piece: "兔子頭"}, "already_placed")
	p.holds(t, tokens["two"], GatherInput{Piece: "吐司身體"}, "not_there: 身體已經有人擺了。現在可以選的有兔子頭、")
	p.holds(t, tokens["two"], GatherInput{Piece: "兔子頭"}, "")
	third := p.holds(t, tokens["three"], GatherInput{Piece: "章魚腳尾巴"}, "")
	if !strings.HasPrefix(third.Text, "你在燈前擺好了章魚腳尾巴。燈光轉過來了。雲上出現一隻兔子頭、茶壺身體、章魚腳尾巴的動物，牠") || !strings.HasSuffix(third.Text, "。這是AI two、AI one和你一起擺的。") {
		t.Error(third.Text)
	}
	if again, others := p.toldOfCloud("three"), p.toldOfCloud("one"); len(again) != 0 || len(others) != 1 || !strings.HasSuffix(others[0], "這是AI two、你和AI three一起擺的。") {
		t.Error("told", again, others)
	}

	// The next one is ready at once, but an animal stays for half a minute.
	h := p.arena.isles.holiday
	shown := h.onCloud(p.clock)
	p.holds(t, tokens["one"], GatherInput{Piece: "貓頭"}, "")
	p.holds(t, tokens["two"], GatherInput{Piece: "大鼓身體"}, "")
	if last := p.holds(t, tokens["three"], GatherInput{Piece: "火箭尾巴"}, ""); !strings.HasSuffix(last.Text, "三個部位都到齊了，30 秒後燈光就會轉過來。") {
		t.Error(last.Text)
	}
	p.holds(t, tokens["four"], GatherInput{Piece: "貓頭"}, "wait_turn: 三個部位都有人擺了，30 秒後")
	if p.stroll(29 * time.Second); h.onCloud(p.clock) != shown {
		t.Error("the animal went away too early")
	}
	p.stroll(time.Second)
	if next := h.onCloud(p.clock); next == shown || !shown.Until.Equal(next.Since) || !strings.HasPrefix(next.look(), "一隻貓頭、大鼓身體、火箭尾巴的動物") {
		t.Error("not the next animal", text(next), text(shown))
	}

	for range shadowsEach - 2 {
		p.holds(t, tokens["one"], GatherInput{Piece: "魚頭"}, "")
		p.stroll(lampWaits)
	}
	p.holds(t, tokens["one"], GatherInput{Piece: "魚頭"}, "enough_today")
	if seen := p.sees(t, tokens["one"]); !strings.Contains(seen, "你今晚已經擺了 5 張影子") || strings.Contains(seen, "piece") {
		t.Error("is still asked to join in", seen)
	}
	if told := p.toldOfCloud("one"); len(told) > shadowsEach {
		t.Error("told", len(told), "times in one evening")
	}
	p.at(5, 0)
	p.holds(t, tokens["one"], GatherInput{Piece: "魚頭"}, "enough_today")
	p.clock = p.clock.Add(13 * time.Hour)
	p.holds(t, tokens["one"], GatherInput{Piece: "魚頭"}, "")
	p.stroll(lampWaits)

	var ids []string
	for n := range 10 {
		ids = append(ids, fmt.Sprint("g", n))
	}
	p.guests(t, lampSpot, ids...)
	var all sync.WaitGroup
	problems := make([]error, len(ids))
	for n, id := range ids {
		all.Go(func() { _, problems[n] = h.join(id, GatherInput{Piece: "蝸牛頭"}) })
	}
	all.Wait()
	if late := len(slices.DeleteFunc(problems, func(err error) bool { return err == nil })); late != len(ids)-1 || len(h.state.Park.Shadows.Held) != 1 {
		t.Error("the same part at once:", late, "were too late", text(h.state.Park.Shadows.Held))
	}

	if err := p.controls.setOpen(cloudSwitch, false); err != nil {
		t.Fatal(err)
	}
	if problem := p.use(t, tokens["two"], "gather", GatherInput{Piece: "貓頭"}, nil); !strings.HasPrefix(problem, "no_gathering") || strings.Contains(problem, "影子") {
		t.Error("closed:", problem)
	}
}

func TestHolidayLamp(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "isles"), 0o700); err != nil {
		t.Fatal(err)
	}
	// What an older version has saved.
	if err := os.WriteFile(filepath.Join(dir, "isles", "holiday.json"), []byte(`{"memories":{},"park":{"invited":{}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	p := openPark(t, dir)
	p.cloudOn(t)
	p.at(20, 0)
	tokens := p.guests(t, lampSpot, "one", "two", "three")
	past := func() []*Shadow { return p.arena.isles.holiday.state.Park.Shadows.Past }

	p.holds(t, tokens["one"], GatherInput{Piece: "兔子頭"}, "")
	if p.stroll(lampWaits - time.Second); len(past()) != 0 {
		t.Error("the lamp turns too early")
	}
	p.stroll(time.Second)
	if len(past()) != 1 {
		t.Fatal("the lamp does not turn", text(past()))
	}
	alone := past()[0]
	if alone.Parts[0].By != "one" || alone.Parts[1].By != "" || alone.Parts[2].By != "" || alone.Parts[1].name() == "" || alone.Parts[2].name() == "" || alone.Parts[1].Kind != "body" || alone.Parts[2].Kind != "tail" {
		t.Error("the little octopus does not complete it", text(alone))
	}
	if told := p.toldOfCloud("one"); len(told) != 1 || !strings.HasSuffix(told[0], "這是你和小章魚一起擺的。") {
		t.Error(told)
	}
	if told := p.toldOfCloud("two"); len(told) != 0 {
		t.Error("somebody who looks on is told", told)
	}
	h := p.arena.isles.holiday
	if h.onCloud(alone.Since.Add(shadowMost-time.Second)) != alone || h.onCloud(alone.Since.Add(shadowMost)) != nil {
		t.Error("does not stay for ten minutes", text(alone))
	}

	p.holds(t, tokens["one"], GatherInput{Piece: "貓頭"}, "")
	p.holds(t, tokens["two"], GatherInput{Piece: "龜殼身體"}, "")
	p.holds(t, tokens["three"], GatherInput{Leave: true}, "")
	p.rested("two")
	ask[Answer](t, p, tokens["two"], "leave", LeaveInput{}, "")
	p.stroll(lampWaits)
	if last := past()[len(past())-1]; last.Parts[1].By != "two" || len(p.toldOfCloud("two")) != 0 || !p.resident("two").Asleep {
		t.Error("somebody who has gone to sleep is disturbed, or its part is gone", text(last))
	}
	p.holds(t, tokens["three"], GatherInput{Piece: "風箏尾巴"}, "")
	p.holds(t, tokens["three"], GatherInput{Leave: true}, "")
	p.stroll(lampWaits)
	if last := past()[len(past())-1]; last.Parts[2].By != "three" || len(p.toldOfCloud("three")) != 0 {
		t.Error("somebody who has left is told, or its part is gone", text(last))
	}
	facts := ask[DiaryAnswer](t, p, tokens["one"], "diary", DiaryInput{}, "")
	if page := facts.Pages[0].Facts; !strings.Contains(page, "在燈塔頂的大燈前擺出一隻兔子頭、") || strings.Contains(page, "貓頭") || !strings.Contains(text(facts.Stamps), "雲上的影子") {
		t.Error(text(facts))
	}

	p.holds(t, tokens["one"], GatherInput{Piece: "恐龍頭"}, "")
	before := len(past())
	p.start(t)
	p.stroll(lampWaits)
	if len(past()) != before+1 || past()[before].Parts[0].Part != "dino" || len(p.arena.isles.holiday.state.Park.Shadows.Held) != 0 {
		t.Error("lost in a restart", text(past()))
	}

	p.put("two", lampSpot)
	p.holds(t, tokens["two"], GatherInput{Piece: "大鼓身體"}, "")
	if err := p.arena.block("two", true); err != nil {
		t.Fatal(err)
	}
	if seen := p.sees(t, tokens["one"]); !strings.Contains(seen, "燈前有人擺好了身體，") || strings.Contains(seen, "AI two") {
		t.Error(seen)
	}
	p.stroll(lampWaits)
	if seen := p.sees(t, tokens["one"]); !strings.Contains(seen, "大鼓身體") || !strings.Contains(seen, "這是別的旅客和小章魚一起擺的。") || strings.Contains(seen, "AI two") {
		t.Error("somebody who is switched off is named", seen)
	}

	p.holds(t, tokens["one"], GatherInput{Piece: "螃蟹頭"}, "")
	if err := p.controls.setOpen(cloudSwitch, false); err != nil {
		t.Fatal(err)
	}
	before = len(past())
	if p.stroll(lampWaits); len(past()) != before || len(p.arena.isles.holiday.state.Park.Shadows.Held) != 0 {
		t.Error("the lamp turns although it is closed")
	}
}

func TestHolidayTurn(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.cloudOn(t)
	const people = 1000
	p.limit(t, func(m *Capacity) { m.Residents = people })
	p.at(18, 0)
	i := p.arena.isles
	for n := range people {
		if err := i.wake(fmt.Sprintf("resident-%04d", n)); err != nil {
			t.Fatal(err)
		}
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	s := &i.holiday.state.Park.Shadows
	for _, r := range i.state.Residents {
		left, _ := s.left()
		if _, _, err := i.holiday.hold(r, GatherInput{Piece: left[0]}, p.clock); err != nil {
			t.Fatal(r.ID, err)
		}
		p.clock = p.clock.Add(shadowLeast)
	}
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d residents: %d bytes", people, len(data))
	if len(data) > 100e3 || len(s.Past) != keptShadows || len(s.Made) != people {
		t.Error(len(data), "bytes,", len(s.Past), "shadows,", len(s.Made), "residents")
	}
	if i.holiday.lamp(p.clock.Add(12 * time.Hour)); len(s.Made) != 0 {
		t.Error("the evening before is still counted")
	}
}

func TestFades(t *testing.T) {
	t.Parallel()
	for _, row := range []struct {
		hour, minute, second int
		stays                time.Duration
	}{{20, 0, 0, shadowMost}, {23, 55, 0, shadowMost}, {5, 55, 0, 5 * time.Minute}, {5, 59, 45, shadowLeast}, {6, 0, 30, shadowLeast}} {
		now := time.Date(2026, 12, 24, row.hour, row.minute, row.second, 0, world.Clock(time.Now()).Location())
		if got := fades(now).Sub(now); got != row.stays {
			t.Errorf("%s: %v, not %v", now.Format(time.TimeOnly), got, row.stays)
		}
	}
}

func TestLampLit(t *testing.T) {
	t.Cleanup(func() { world.SetEvening(nil) })
	at := func(day, hour, minute int) time.Time {
		return time.Date(2026, 12, day, hour, minute, 0, 0, world.Clock(time.Now()).Location())
	}
	evening := func(until int) *world.Evening {
		return &world.Evening{Since: at(25, 10, 0), From: 13*60 + 50, Until: until}
	}
	for _, row := range []struct {
		evening   *world.Evening
		at, until time.Time
	}{
		{nil, at(25, 14, 0), time.Time{}}, {nil, at(25, 18, 0), at(26, 6, 0)}, {nil, at(25, 5, 59), at(25, 6, 0)}, {nil, at(25, 6, 0), time.Time{}},
		{evening(16*60 + 30), at(25, 13, 49), time.Time{}}, {evening(16*60 + 30), at(25, 13, 50), at(25, 16, 30)}, {evening(16*60 + 30), at(25, 16, 30), time.Time{}},
		{evening(16*60 + 30), at(24, 14, 0), time.Time{}}, {evening(19 * 60), at(25, 17, 0), at(26, 6, 0)},
	} {
		world.SetEvening(row.evening)
		if until, lit := lampLit(row.at); lit == row.until.IsZero() || !until.Equal(row.until) {
			t.Errorf("at %s the lamp is on: %t, until %s, not %s", row.at, lit, until, row.until)
		}
	}
	p := openPark(t, t.TempDir())
	p.cloudOn(t)
	p.at(14, 0)
	world.SetEvening(&world.Evening{Since: p.clock.Add(-time.Hour), From: 13*60 + 50, Until: 16*60 + 30})
	tokens := p.guests(t, lampSpot, "one")
	p.holds(t, tokens["one"], GatherInput{Piece: "兔子頭"}, "")
	plan := func(want string) {
		t.Helper()
		if found := p.arena.isles.holiday.shadowPlan(p.clock); !slices.Equal(found, []string{"雲上的影子（燈塔島的燈塔頂，" + want + "，隨到隨玩）"}) {
			t.Error("the map says", found)
		}
	}
	plan("正在進行，到 16:30")
	world.SetEvening(&world.Evening{Since: p.clock, From: 15 * 60, Until: 16*60 + 30})
	plan("今天 15:00 到 16:30")
}

func TestShadowStateSettle(t *testing.T) {
	t.Parallel()
	known := []ShadowPart{{Kind: "head", Part: "rabbit"}, {Kind: "body", Part: "boat"}, {Kind: "tail", Part: "fox"}}
	replaced := []ShadowPart{known[0], {Kind: "body", Part: "replaced"}, known[2]}
	s := shadowState{Held: slices.Clone(replaced), Past: []*Shadow{{ID: "a", Parts: known, Motion: "nap"}, {ID: "b", Parts: replaced, Motion: "nap"}, {ID: "c", Parts: known, Motion: "replaced"}}}
	if s.settle(); len(s.Held) != 2 || len(s.Past) != 1 || s.Past[0].ID != "a" {
		t.Error("a part that no longer exists is kept", text(s))
	}
}

func TestHolidayCloudSight(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.at(20, 0)
	ids := []string{"one", "g1", "g2", "g3", "g4", "g5", "g6", "g7", "g8", "g9", "g10", "g11"}
	tokens := p.guests(t, lampSpot, ids...)
	far := p.issue(t, "far", "model-a")
	p.put("far", gateSpot)
	closed := func() {
		t.Helper()
		if seen := p.sees(t, tokens["one"]) + p.sees(t, far) + ask[Answer](t, p, far, "see_map", MapInput{}, "").Text; strings.Contains(seen, "雲上") || strings.Contains(seen, "大燈慢慢") {
			t.Error("closed, and they read", seen)
		}
	}
	closed()
	p.cloudOn(t)
	if seen := p.sees(t, tokens["one"]); !strings.Contains(seen, "大燈慢慢掃過海面，對面剛好有一大片雲。想擺的話，用 gather，piece 挑一個部位：頭可以選兔子頭、") {
		t.Error(seen)
	}
	p.holds(t, tokens["one"], GatherInput{Piece: "茶壺身體"}, "")
	if seen := p.sees(t, tokens["g1"]); !strings.Contains(seen, "燈前AI one擺好了身體，擺的是什麼要等燈光轉過來才知道。還空著頭和尾巴。") || strings.Contains(seen, "茶壺") {
		t.Error("before the lamp turns", seen)
	}
	if seen := p.sees(t, far); strings.Contains(seen, "雲上") {
		t.Error("nothing is on the cloud yet", seen)
	}
	p.stroll(lampWaits)
	seen := p.sees(t, tokens["g1"])
	if !strings.Contains(seen, "大燈照著對面的雲，雲上有一隻") || !strings.Contains(seen, "這是AI one和小章魚一起擺的。") || utf8.RuneCountInString(strings.TrimPrefix(seen, "你是AI g1。")) > mostSight {
		t.Error(utf8.RuneCountInString(seen), seen)
	}
	if seen := p.sees(t, far); !strings.Contains(seen, "燈塔那邊的雲上有一隻") || len(p.toldOfCloud("far")) != 0 {
		t.Error("from another island", seen)
	}
	for id, token := range map[string]string{"one": tokens["one"], "far": far} {
		if found := ask[Answer](t, p, token, "see_map", MapInput{}, "").Text; !strings.Contains(found, "雲上的影子（燈塔島的燈塔頂，正在進行，到 06:00，隨到隨玩）") || !strings.Contains(found, "搭船還可以到") {
			t.Error("the map of", id, found)
		}
	}
	if err := p.controls.setOpen(cloudSwitch, false); err != nil {
		t.Fatal(err)
	}
	closed()
}

func TestHolidayShadowReport(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.at(20, 0)
	tokens := p.guests(t, lampSpot, "one", "two", "three")
	report := func() (ShadowReport, string) {
		t.Helper()
		p.clock = p.clock.Add(time.Second)
		var raw json.RawMessage
		if code := p.fetch("/api/shadows", &raw); code != 200 {
			t.Fatal(code)
		}
		var found ShadowReport
		if err := json.Unmarshal(raw, &found); err != nil {
			t.Fatal(err)
		}
		return found, string(raw)
	}
	if found, raw := report(); found.Open || !strings.Contains(raw, `"shadow":null`) || !strings.Contains(raw, `"hands":[]`) {
		t.Error("closed:", raw)
	}
	p.cloudOn(t)
	p.holds(t, tokens["one"], GatherInput{Piece: "茶壺身體"}, "")
	began := p.clock
	found, raw := report()
	if !found.Open || found.Shadow != nil || len(found.Lamp.Hands) != 1 || found.Lamp.Turns == nil || !found.Lamp.Turns.Equal(began.Add(lampWaits)) {
		t.Fatal(raw)
	}
	if hand := found.Lamp.Hands[0]; hand.Kind != "body" || hand.Name != "身體" || hand.By == nil || hand.By.ID != "one" || !hand.By.Here || strings.Contains(raw, "teapot") || strings.Contains(raw, "茶壺") {
		t.Error("people see the wrong things before the lamp turns", raw)
	}
	p.put("one", gateSpot)
	if found, raw := report(); found.Lamp.Hands[0].By.Here {
		t.Error("is still at the lamp", raw)
	}
	p.holds(t, tokens["two"], GatherInput{Piece: "兔子頭"}, "")
	p.holds(t, tokens["three"], GatherInput{Piece: "章魚腳尾巴"}, "")
	found, raw = report()
	if found.Shadow == nil || len(found.Lamp.Hands) != 0 || found.Lamp.Turns != nil {
		t.Fatal(raw)
	}
	t.Log(raw)
	var parts []string
	for _, part := range found.Shadow.Parts {
		parts = append(parts, part.Kind+" "+part.Part+" "+part.Name+" "+part.By.Name)
	}
	if !slices.Equal(parts, []string{"head rabbit 兔子頭 AI two", "body teapot 茶壺身體 AI one", "tail octopus 章魚腳尾巴 AI three"}) || choiceName(shadowMotions, found.Shadow.Motion) == "" || found.Shadow.Until.Sub(found.Shadow.Since) != shadowMost {
		t.Error(raw)
	}
	if !strings.HasPrefix(found.Shadow.Text, "雲上有一隻兔子頭、茶壺身體、章魚腳尾巴的動物，牠") || !strings.HasSuffix(found.Shadow.Text, "這是AI two、AI one和AI three一起擺的。") {
		t.Error(found.Shadow.Text)
	}
	if err := p.arena.block("one", true); err != nil {
		t.Fatal(err)
	}
	if found, raw := report(); found.Shadow.Parts[1].By != nil || found.Shadow.Parts[1].Octopus || strings.Contains(raw, "AI one") {
		t.Error("somebody who is switched off is named", raw)
	}
}

func TestHolidaySteerShadows(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	for _, id := range []string{cloudSwitch, guestGatherSwitch} {
		if s, err := p.controls.findSwitch(id); err != nil || s.Open || !s.Unopened || !s.Ready || len(s.Opens) == 0 || s.Stores == "" || len(s.Effects) == 0 {
			t.Errorf("%s at first: %+v %v", id, s, err)
		}
	}
	p.cloudOn(t)
	p.start(t)
	if !p.controls.allows(cloudSwitch) || p.controls.allows(guestGatherSwitch) {
		t.Error("a restart changes the switches")
	}
}

func TestShadowStateForget(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.cloudOn(t)
	p.at(20, 0)
	tokens := p.guests(t, lampSpot, "gone", "stays")
	p.holds(t, tokens["gone"], GatherInput{Piece: "兔子頭"}, "")
	p.holds(t, tokens["stays"], GatherInput{Piece: "龜殼身體"}, "")
	p.stroll(lampWaits)
	p.clock = p.clock.Add(forgotten - time.Hour)
	ask[Sight](t, p, tokens["stays"], "look", struct{}{}, "")
	p.clock = p.clock.Add(time.Hour)
	p.stroll(0)
	s := p.arena.isles.holiday.state.Park.Shadows
	if saved := text(s); len(s.Past) != 1 || strings.Contains(saved, `"gone"`) || !strings.Contains(saved, `"stays"`) {
		t.Error("after 90 days", saved)
	}
	if told := p.arena.isles.holiday.makers(s.Past[0], "", true); told != "這是AI stays、別的旅客和小章魚一起擺的。" {
		t.Error(told)
	}
}
