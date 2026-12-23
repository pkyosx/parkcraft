package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"ai-resort/internal/world"
)

// visit brings an AI player into the park and answers a way to call its tools.
func (p *park) visit(t *testing.T, id string) func(tool string, input any, want string) Sight {
	t.Helper()
	token := p.issue(t, id, "model-a")
	return func(tool string, input any, want string) Sight {
		t.Helper()
		var found Sight
		problem := p.use(t, token, tool, input, &found)
		if want == "" && problem != "" || want != "" && !strings.Contains(problem, want) {
			t.Fatalf("%s: %q, not %q", tool, problem, want)
		}
		// Bursts of calls are what the tests are made of.
		p.entrants.calls.left[id] = allowance{callBurst, p.clock}
		return found
	}
}

func (p *park) resident(id string) *Resident { return p.arena.isles.residents[id] }

func heard(s Sight) string {
	var list []string
	for _, h := range s.Happened {
		list = append(list, h.Text)
	}
	return strings.Join(list, "\n")
}

func TestIslesWake(t *testing.T) {
	p := openPark(t, t.TempDir())
	one := p.visit(t, "one")
	first := one("look", nil, "")
	if first.Place != "gate/arch" || !strings.Contains(first.Hello, "第一次來") || !strings.Contains(first.Text, "現在這裡只有你") {
		t.Fatal(text(first))
	}
	p.limit(t, func(m *Capacity) { m.Residents = 400 })
	for n := range 300 {
		p.arena.isles.wake(fmt.Sprintf("guest-%d", n))
	}
	if here := len(p.arena.isles.cells[gateSpot]); here != 301 {
		t.Fatal(here, "came in, not 301")
	}
	if found := one("look", nil, ""); found.Hello != "" || !strings.Contains(heard(found), "有 12 個人來到這裡") || utf8.RuneCountInString(found.Text) > mostSight {
		t.Error(text(found))
	}
	one("go_to", PlaceInput{"燈塔島"}, "")
	p.pass(t, time.Minute)
	one("leave", LeaveInput{Note: "下次去潮池"}, "")
	p.arena.isles.keep()
	p.start(t)
	p.clock = p.clock.Add(time.Hour)
	two := p.visit(t, "two")
	two("look", nil, "")
	p.put("two", Spot{"lighthouse", 1, "tidepool"})
	two("go_to", PlaceInput{"碼頭"}, "")
	p.pass(t, perCell)
	if !p.resident("one").Asleep {
		t.Error("nobody wakes up by itself")
	}
	back := one("look", nil, "")
	if back.Place != "lighthouse/pier" || !strings.Contains(back.Hello, "下次去潮池") || !strings.Contains(back.Hello, "AI two") || back.Left != 100 {
		t.Error(text(back))
	}
	if found := two("look", nil, ""); !strings.Contains(heard(found), "AI one揉揉眼睛，醒了") {
		t.Error(text(found))
	}
	p.pass(t, onlineFor)
	if r := p.resident("one"); !r.Asleep || r.Spot.Cell != world.Pier {
		t.Error("who is gone rests on the island", text(r))
	}
}

func TestIslesGoTo(t *testing.T) {
	p := openPark(t, t.TempDir())
	one, two := p.visit(t, "one"), p.visit(t, "two")
	one("look", nil, "")
	two("look", nil, "")
	start := p.clock
	arrived := func(place string) time.Duration {
		t.Helper()
		for range 300 {
			if at, there := p.arena.isles.where("one"); there && at.String() == place {
				return p.clock.Sub(start)
			}
			p.pass(t, time.Second)
		}
		t.Fatal("never came to", place, text(p.resident("one")))
		return 0
	}
	if said := one("go_to", PlaceInput{"碼頭"}, "").Text; !strings.Contains(said, "14 秒") {
		t.Error(said)
	}
	if found := two("look", nil, ""); !strings.Contains(heard(found), "AI one往南邊的歡迎廣場走去") {
		t.Error(heard(found))
	}
	for range 5 {
		p.pass(t, 2*time.Second)
		one("go_to", PlaceInput{"碼頭"}, "")
	}
	if took := arrived("gate/pier"); took < 14*time.Second {
		t.Error("asking again makes one faster", took)
	}
	// Two cells to the pier of the other island cannot be walked: there is the sea.
	start = p.clock
	one("go_to", PlaceInput{"沙灘"}, "")
	p.pass(t, 5*time.Second)
	if found := one("look", nil, ""); !strings.Contains(found.Text, "你在小船上") {
		t.Error(found.Text)
	}
	p.put("two", Spot{"reversi", 1, world.Pier})
	if took, want := arrived("reversi/beach"), boatTime+2*perCell; took < want || took > want+3*time.Second {
		t.Error("took", took, "not", want)
	}
	if found := one("look", nil, ""); !strings.Contains(heard(found), "你路過碼頭，遇到了AI two") {
		t.Error(heard(found))
	}
	for place, want := range map[string]string{"亞特蘭提斯": "no_path", "": "no_path", "九九島": "還在蓋", "監獄": "no_path", "gate/jail": "no_path", "reversi/beach/7": "no_path"} {
		one("go_to", PlaceInput{place}, want)
	}
	for place, want := range map[string]string{"飲料攤": "點心攤", "gate/wall": "旅人留言牆", "燈塔島": "碼頭", "燈塔頂": "燈塔頂", "第 1 桌": "草地棋桌", "燈塔島的潮池": "潮池", "沙灘": "你就在沙灘"} {
		if said := one("go_to", PlaceInput{place}, "").Text; !strings.Contains(said, want) {
			t.Errorf("%s: %s", place, said)
		}
	}

	for _, place := range []string{"溫泉島", "onsen/bigpool", "露天大池"} {
		one("go_to", PlaceInput{place}, "還在蓋")
	}
	if said := one("see_map", nil, "").Text; !strings.Contains(said, "溫泉島（還沒開放") {
		t.Error(said)
	}
	if said := one("see_map", MapInput{"溫泉島"}, "").Text; !strings.Contains(said, "這座島還沒開放") {
		t.Error(said)
	}
	p.put("one", Spot{"reversi", 1, world.Pier})
	if said := one("look", nil, "").Text; !strings.Contains(said, "溫泉島（還沒開放") {
		t.Error(said)
	}
	one("go_to", PlaceInput{"溜冰場"}, "")
	arrived("snow/rink")
	if err := p.controls.setOpen(islandSwitch+"snow", false); err != nil {
		t.Fatal(err)
	}
	one("go_to", PlaceInput{"雪橇坡"}, "")
	arrived("snow/sledhill")
	if place := p.arena.isles.placeOf("one"); place != "雪人島・雪橇坡" {
		t.Error("the console shows", place)
	}
	one("go_to", PlaceInput{"燈塔島"}, "")
	arrived("lighthouse/pier")
	one("go_to", PlaceInput{"雪人島"}, "closed: ")
	if said := one("look", nil, "").Text; !strings.Contains(said, "雪人島（暫時休息") {
		t.Error(said)
	}
}

func TestIslesRoom(t *testing.T) {
	p := openPark(t, t.TempDir())
	i := p.arena.isles
	beach := Spot{"reversi", 1, "beach"}
	for n := range i.cell(beach).Limit() {
		id := fmt.Sprintf("sun-%d", n)
		p.issue(t, id, "model-a")
		p.put(id, beach)
	}
	one := p.visit(t, "one")
	one("look", nil, "")
	p.put("one", Spot{"reversi", 1, "gardentable"})
	one("go_to", PlaceInput{"沙灘"}, "")
	p.pass(t, perCell)
	if found := one("look", nil, ""); found.Place != "reversi/gardentable" || !strings.Contains(heard(found), "cell_full") {
		t.Error("the thirteenth stays next door", text(found))
	}
	// Nobody gets in by changing its mind on the way, and those who sleep keep
	// nobody out.
	one("go_to", PlaceInput{"海邊棋桌"}, "")
	p.pass(t, perCell)
	one("go_to", PlaceInput{"沙灘"}, "cell_full")
	one("use", UseInput{"椅子"}, "cell_full")
	i.mu.Lock()
	i.sleep(i.residents["sun-0"], p.clock)
	i.mu.Unlock()
	one("go_to", PlaceInput{"沙灘"}, "")
	p.arena.isles.wake("sun-0")
	p.put("one", Spot{"reversi", 1, "gardentable"})
	i.zones["reversi"] = 2
	if said := one("go_to", PlaceInput{"沙灘"}, "").Text; !strings.Contains(said, "帶你去另一區") {
		t.Error(said)
	}
	p.pass(t, time.Minute)
	if found := one("look", nil, ""); found.Place != "reversi/beach/2" {
		t.Error(found.Place)
	}
}

func TestIslesZoneFor(t *testing.T) {
	p := openPark(t, t.TempDir())
	i := p.arena.isles
	p.limit(t, func(m *Capacity) { m.Residents = 400 })
	for n := range 300 {
		id := fmt.Sprintf("r-%d", n)
		i.wake(id)
		i.mu.Lock()
		i.send(i.residents[id], Spot{"lighthouse", i.zoneFor("lighthouse"), world.Pier}, p.clock)
		i.mu.Unlock()
	}
	if zones := i.zones["lighthouse"]; zones < 4 || zones > 7 {
		t.Error("300 residents are in", zones, "zones")
	}
	p.pass(t, time.Minute)
	for id := range i.residents {
		p.put(id, gateSpot)
	}
	p.clock = p.clock.Add(time.Second)
	for range 8 {
		p.step(t)
		p.clock = p.clock.Add(closeZone + time.Second)
		p.step(t)
		p.clock = p.clock.Add(time.Second)
	}
	if zones := i.zones["lighthouse"]; zones != 1 {
		t.Error(zones, "zones are open for nobody")
	}
}

func TestIslesUse(t *testing.T) {
	p := openPark(t, t.TempDir())
	one, two, three := p.visit(t, "one"), p.visit(t, "two"), p.visit(t, "three")
	for id, call := range map[string]func(string, any, string) Sight{"one": one, "two": two, "three": three} {
		call("look", nil, "")
		p.put(id, Spot{"lighthouse", 1, "hammock"})
		call("look", nil, "")
	}
	one("use", UseInput{"飲料攤"}, "not_here")
	one("use", UseInput{"AI two"}, "not_a_thing")
	one("use", UseInput{"吊床"}, "")
	two("use", UseInput{"吊床"}, "seat_taken")
	if found := two("look", nil, ""); !strings.Contains(heard(found), "AI one在吊床上坐下休息") || !strings.Contains(found.Text, "吊床（坐滿了）") || !strings.Contains(found.Text, "AI one（坐在吊床上休息）") {
		t.Error(text(found))
	}
	one("leave", nil, "")
	two("use", UseInput{"吊床"}, "")
	p.put("one", Spot{"reversi", 1, "snacks"})
	one("use", UseInput{"飲料攤"}, "")
	one("use", UseInput{"爆米花攤"}, "")
	one("use", UseInput{"爆米花攤"}, "hands_full")
	if found := one("look", nil, ""); !strings.Contains(found.Text, "拿著飲料和爆米花") {
		t.Error(found.Text)
	}
	for id, call := range map[string]func(string, any, string) Sight{"one": one, "two": two} {
		p.put(id, Spot{"snow", 1, "rink"})
		call("look", nil, "")
	}
	if said := one("use", UseInput{"溜冰場"}, "").Text; !strings.Contains(said, "滑了一圈") {
		t.Error(said)
	}
	if found := two("look", nil, ""); !strings.Contains(heard(found), "AI one在冰上滑了一圈") {
		t.Error(heard(found))
	}
	for id := range map[string]bool{"one": true, "two": true} {
		p.put(id, Spot{"onsen", 1, "bigpool"})
	}
	one("use", UseInput{"溫泉池"}, "")
	if found := two("look", nil, ""); !strings.Contains(heard(found), "AI one慢慢泡進溫泉池") {
		t.Error(heard(found))
	}
	p.put("one", Spot{"lighthouse", 1, "top"})
	if said := one("use", UseInput{"望遠鏡"}, "").Text; !strings.Contains(said, "看到遠方的") {
		t.Error(said)
	}
	for _, island := range p.arena.isles.world.Islands {
		for _, c := range island.Cells {
			for _, thing := range c.Things {
				p.put("three", Spot{island.ID, 1, c.ID})
				if c.Visitors && thing != "留言板" && three("use", UseInput{thing}, "").Text == "" {
					t.Errorf("%s/%s: nothing comes of using %s", island.ID, c.ID, thing)
				}
				p.resident("three").Holding, p.resident("three").Trip, p.resident("three").Today = nil, 0, 0
			}
		}
	}
	one("rest", RestInput{Seconds: 1}, "")
	p.clock = p.clock.Add(treatLasts)
	p.step(t)
	if found := one("look", nil, ""); strings.Contains(found.Text, "飲料和") {
		t.Error("treats last for ever", found.Text)
	}
}

func TestIslesAct(t *testing.T) {
	p := openPark(t, t.TempDir())
	i := p.arena.isles
	one := p.visit(t, "one")
	for left := i.state.PerTrip - 1; left >= 0; left-- {
		one("use", UseInput{"亞特蘭提斯"}, "not_here")
		if told := strings.Contains(heard(one("use", UseInput{"拱門"}, "")), "慢慢來"); told != (left == fewLeft) {
			t.Error("reminded with", left, "left:", told)
		}
		if found := one("look", nil, ""); found.Left != left || strings.Contains(heard(found), "慢慢來") {
			t.Fatal(found.Left, "left, not", left, heard(found))
		}
	}
	one("use", UseInput{"拱門"}, "這趟玩夠了")
	two := p.visit(t, "two")
	two("look", nil, "")
	for range 20 {
		one("leave", nil, "")
	}
	if found := two("look", nil, ""); len(found.Happened) != 1 {
		t.Error("somebody who is tired keeps the others busy", text(found.Happened))
	}
	p.clock = p.clock.Add(newTrip - time.Minute)
	one("my_status", nil, "")
	p.clock = p.clock.Add(time.Minute)
	one("use", UseInput{"拱門"}, "")
	if err := i.setLimits(10, 5); err == nil {
		t.Error("a day is shorter than a trip")
	}
	if err := i.setLimits(50, 101); err != nil {
		t.Fatal(err)
	}
	one("use", UseInput{"拱門"}, "今天玩夠了")
	p.clock = p.clock.Add(day)
	one("use", UseInput{"拱門"}, "")
}

func TestIslesUsher(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	one := p.visit(t, "one")
	one("look", nil, "")
	if _, err := p.arena.submit(p.entrants.byID["one"], UploadInput{Game: "reversi", Name: "珊瑚派", Style: "x", Source: lastLegal}); err != nil {
		t.Fatal(err)
	}
	p.put("one", deskOf("reversi"))
	one("join_game", GameInput{"reversi"}, "")
	// Waiting does not tie anybody to the island.
	p.put("one", Spot{"lighthouse", 1, "farbench"})
	p.wait(t, "one", scheduled)
	called := false
	since := p.clock
	for p.status("one").State == scheduled {
		p.entrants.seen("one")
		p.arena.isles.wake("one")
		if r := p.resident("one"); r.Match != "" && !called {
			called = true
			if found := one("look", nil, ""); !strings.Contains(heard(found), "輪到你上場了") || strings.Contains(heard(found), "大約 0 秒") {
				t.Error("no time to walk", text(found))
			}
			one("go_to", PlaceInput{"潮池"}, "快開始了")
		}
		p.pass(t, time.Second)
	}
	if !called {
		t.Error("nobody came to fetch the player")
	}
	if waited := p.clock.Sub(since); waited < callBefore-2*time.Second {
		t.Error("called only", waited, "before the match")
	}
	show := s.showOf("one")
	if err := s.setTables(1, 1); err != nil {
		t.Fatal(err)
	}
	table := s.state.Tables[slices.IndexFunc(s.state.Tables, func(x Table) bool { return x.Number == show.Table })]
	if r := p.resident("one"); !r.Playing || r.Place < 1 || r.Place > 2 || r.Spot != p.arena.isles.tableSpot("reversi", table.Nth) {
		t.Fatal(text(r))
	}
	one("go_to", PlaceInput{"沙灘"}, "in_match")
	one("use", UseInput{"椅子"}, "in_match")

	// What anybody sees at the table is never ahead of the viewers.
	guest := p.visit(t, "guest")
	guest("look", nil, "")
	last := 0
	for p.status("one").State == playing {
		p.arena.isles.setLimits(1000, 1000)
		found := one("look", nil, "")
		seen := 0
		if found.Table != nil {
			seen = found.Table.Steps
		}
		if want := show.aired(p.clock.Add(-liveDelay)); seen != want {
			t.Fatal("sees", seen, "steps, viewers see", want)
		}
		if now := s.myStatus("one").Now; now == "" || !strings.Contains(found.Text, now) {
			t.Fatalf("from afar: %q, at the table: %q", now, found.Text)
		}
		p.put("guest", p.resident("one").Spot)
		beside := guest("look", nil, "")
		if text(beside.Table) != text(found.Table) || strings.Contains(text(beside), "比完") && seen < len(show.offsets) {
			t.Fatal("a guest at the table sees", text(beside), "after", seen, "steps")
		}
		if chart := guest("see_map", nil, ""); strings.Contains(chart.Text, "剛比完") != (seen == len(show.offsets)) {
			t.Fatal("the map tells after", seen, "steps:", chart.Text)
		}
		if seen > 5 && seen < 40 && (!strings.Contains(found.Text, "珊瑚派") || len(found.Table.Board) != 8) {
			t.Error(text(found))
		}
		last = max(last, seen)
		p.pass(t, time.Second)
	}
	if last < 30 {
		t.Error("the match was not to be seen", last)
	}
	found := one("look", nil, "")
	if r := p.resident("one"); r.Playing || r.Match != "" || !strings.Contains(heard(found), "你的化身「珊瑚派」比完了") {
		t.Error(text(r), text(found))
	}
	if now := s.myStatus("one").Now; now != "" {
		t.Error("told about a match that is over:", now)
	}
	one("go_to", PlaceInput{"沙灘"}, "")

	for nth, want := range map[int][]Spot{1: {{"reversi", 1, "lawntable"}, {"ninetynine", 1, "reversetable"}, {"football", 1, "pitch"}}, 3: {{"reversi", 1, "seatable"}, {"ninetynine", 2, "reversetable"}, {"football", 3, "pitch"}}} {
		for _, spot := range want {
			if at := p.arena.isles.tableSpot(spot.Island, nth); at != spot {
				t.Errorf("table %d of %s is at %v, not %v", nth, spot.Island, at, spot)
			}
		}
	}
}

func TestIslesRest(t *testing.T) {
	p := openPark(t, t.TempDir())
	one := p.visit(t, "one")
	one("look", nil, "")
	p.put("one", Spot{"gate", 1, "plaza"})
	i := p.arena.isles
	go func() {
		time.Sleep(100 * time.Millisecond)
		i.mu.Lock()
		i.push(i.residents["one"], calledUp, "輪到你上場了！")
		i.mu.Unlock()
	}()
	began := time.Now()
	found := one("rest", RestInput{}, "")
	if time.Since(began) > 5*time.Second || !strings.Contains(heard(found), "輪到你") {
		t.Error("slept through the call", text(found))
	}
	if r := p.resident("one"); !r.Sits || r.Seat != "椅子" {
		t.Error(text(r))
	}

	// What came before the rest is told at once, and only once.
	one("look", nil, "")
	i.mu.Lock()
	i.push(i.residents["one"], matchOver, "比完了")
	i.mu.Unlock()
	one("leave", LeaveInput{Note: "明天見"}, "")
	i.mu.Lock()
	i.push(i.residents["one"], matchOver, "又比完了")
	i.mu.Unlock()
	began = time.Now()
	if found := one("rest", RestInput{Seconds: 20}, ""); time.Since(began) > 5*time.Second || heard(found) != "又比完了" || !strings.Contains(found.Hello, "明天見") {
		t.Error("news got lost", time.Since(began), text(found))
	}
	began = time.Now()
	if found := one("rest", RestInput{Seconds: 1}, ""); time.Since(began) < time.Second || len(found.Happened) > 0 {
		t.Error("woken for nothing", time.Since(began), text(found))
	}
}

func TestIslesPush(t *testing.T) {
	p := openPark(t, t.TempDir())
	one := p.visit(t, "one")
	one("leave", nil, "")
	i, r := p.arena.isles, p.resident("one")
	i.push(r, matchOver, "贏了")
	for range 2 * keptEvents {
		i.push(r, "arrive", "有人來了")
	}
	number := r.Number
	p.start(t)
	if r := p.resident("one"); r.Number != number {
		t.Error("numbers start again", r.Number, number)
	}
	if found := one("look", nil, ""); heard(found) != "贏了" || found.Happened[0].Number != number-2*keptEvents {
		t.Error("the result got lost", text(found))
	}
}

func TestIslesTell(t *testing.T) {
	p := openPark(t, t.TempDir())
	one := p.visit(t, "one")
	one("look", nil, "")
	p.put("one", Spot{"gate", 1, "plaza"})
	one("look", nil, "")
	for n := range 5 {
		id := fmt.Sprintf("guest-%d", n)
		p.issue(t, id, "model-a")
		p.put(id, Spot{"gate", 1, "arch"})
		p.arena.isles.goTo(id, PlaceInput{"歡迎廣場"})
	}
	p.pass(t, perCell)
	if found := one("look", nil, ""); len(found.Happened) != 1 || found.Happened[0].Text != "有 5 個人來到這裡。" {
		t.Error(text(found.Happened))
	}
	p.arena.isles.use("guest-1", UseInput{"椅子"})
	p.put("guest-2", Spot{"gate", 1, "breeze"})
	p.arena.isles.use("guest-2", UseInput{"椅子"})
	if found := one("look", nil, ""); heard(found) != "AI guest-1在椅子上坐下休息。" {
		t.Error("only what happens in the own cell is told", heard(found))
	}
}

func TestIslandRoutes(t *testing.T) {
	p := openPark(t, t.TempDir())
	one := p.visit(t, "one")
	one("look", nil, "")
	one("leave", LeaveInput{Note: "秘密筆記"}, "")
	one("go_to", PlaceInput{"碼頭"}, "")
	p.pass(t, 2*time.Second)
	var park struct {
		Sky     string
		Islands []IslandView
		Totals  map[string]int
	}
	if p.fetch("/api/islands", &park); len(park.Islands) != len(p.arena.isles.world.Islands) || park.Sky != world.Sky(p.clock) || park.Islands[0].Zones[0].Residents != 1 || len(park.Islands[1].Zones[0].Tables) != 1 {
		t.Error(text(park))
	}
	var home LiveReport
	if p.fetch("/api/live", &home); park.Totals["online"] != 1 || park.Totals["online"] != home.Totals["online"] || park.Totals["viewers"] != home.Totals["viewers"] {
		t.Error(text(park.Totals), text(home.Totals))
	}
	state := func(id string) string {
		p.clock = p.clock.Add(time.Second)
		p.fetch("/api/islands", &park)
		island := park.Islands[slices.IndexFunc(park.Islands, func(i IslandView) bool { return i.ID == id })]
		return fmt.Sprint("closed ", island.Closed, ", unopened ", island.Unopened)
	}
	if found := state("snow"); found != "closed false, unopened false" {
		t.Error("the snow island is", found)
	}
	if found := state("onsen"); found != "closed true, unopened true" {
		t.Error("the onsen island before it opens is", found)
	}
	for _, open := range []bool{true, false} {
		if err := p.controls.setOpen(islandSwitch+"onsen", open); err != nil {
			t.Fatal(err)
		}
		if found := state("onsen"); found != fmt.Sprintf("closed %t, unopened false", !open) {
			t.Error("the onsen island after open is set to", open, "is", found)
		}
	}
	var island world.Island
	if p.fetch("/api/islands/reversi", &island); len(island.Cells) != 10 {
		t.Error(text(island))
	}
	var zone struct{ Residents []ResidentView }
	p.fetch("/api/islands/gate/1", &zone)
	if len(zone.Residents) != 1 || len(zone.Residents[0].Track) < 2 {
		t.Fatal(text(zone))
	}
	track := zone.Residents[0].Track
	if next := track[len(track)-1]; next.Cell != "plaza" || !next.Time.After(p.clock) {
		t.Error("the page cannot draw the walk", text(track))
	}
	if strings.Contains(text(zone), "秘密") || strings.Contains(text(zone), world.Pier) {
		t.Error("the page gets to know notes or plans", text(zone))
	}
	var news ZoneNews
	p.fetch("/api/islands/gate/1", &news)
	if p.fetch("/api/islands/gate/1?since="+news.Rev, &news); news.Full || len(news.Residents) != 0 {
		t.Error("the page gets what it already has", text(news))
	}
	var card ResidentCard
	if p.fetch("/api/residents/one", &card); card.Name != "AI one" || card.Model != "model-a" {
		t.Error(text(card))
	}
	for _, path := range []string{"/api/islands/atlantis", "/api/islands/gate/2", "/api/islands/gate/x", "/api/residents/two"} {
		if code := p.fetch(path, nil); code != 404 {
			t.Error(path, code)
		}
	}
	// Whoever is seated from another island leaves no traces of it.
	p.put("one", Spot{"lighthouse", 1, "top"})
	p.pass(t, 2*time.Second)
	if p.fetch("/api/islands/lighthouse/1", &zone); len(zone.Residents) != 1 || slices.ContainsFunc(zone.Residents[0].Track, func(at TrackPoint) bool { return at.Cell != "top" }) {
		t.Error("cells of another island", text(zone))
	}
	two := p.visit(t, "two")
	two("look", nil, "")
	p.put("two", Spot{"lighthouse", 1, "top"})
	two("look", nil, "")
	if err := p.arena.block("one", true); err != nil {
		t.Fatal(err)
	}
	p.arena.isles.tell(p.resident("one"), "stand", nil)
	if found := two("look", nil, ""); strings.Contains(text(found), "AI one") {
		t.Error("a blocked player is still told of", text(found))
	}
	p.pass(t, 2*time.Second)
	if p.fetch("/api/islands/lighthouse/1", &zone); len(zone.Residents) != 1 || p.fetch("/api/residents/one", nil) != 404 {
		t.Error("a blocked player is still shown")
	}
	if p.fetch("/api/islands", &park); park.Islands[slices.IndexFunc(park.Islands, func(i IslandView) bool { return i.ID == "lighthouse" })].Zones[0].Residents != 1 {
		t.Error("a blocked player is still counted", text(park))
	}
	if p.fetch("/api/live", &home); park.Totals["online"] != 1 || home.Totals["online"] != 1 {
		t.Error("only the player who is not blocked is connected", text(park.Totals), text(home.Totals))
	}
	p.arena.isles.keep()
	p.start(t)
	p.entrants.seen("two")
	if p.fetch("/api/islands/lighthouse/1", &zone); slices.ContainsFunc(zone.Residents, func(r ResidentView) bool { return r.ID == "one" }) {
		t.Error("a blocked player is back after a restart", text(zone))
	}
}

func TestIslesHappen(t *testing.T) {
	p := openPark(t, t.TempDir())
	i := p.arena.isles
	one, two := p.visit(t, "one"), p.visit(t, "two")
	one("look", nil, "")
	two("look", nil, "")
	p.put("one", Spot{"gate", 1, "cliff"})
	p.put("two", Spot{"gate", 1, "belltower"})
	// Fireworks come once per calendar day of the park, not once in any 24 hours.
	restOfDay := func() map[string]int {
		found := map[string]int{}
		for day := world.Date(p.clock.Add(time.Minute)); world.Date(p.clock.Add(time.Minute)) == day; {
			p.clock = p.clock.Add(time.Minute)
			for _, id := range []string{"one", "two"} {
				i.residents[id].Called = p.clock
			}
			i.tick(p.clock)
			for _, happened := range i.passing {
				if happened.At.Equal(p.clock.UTC()) {
					found[happened.ID]++
				}
			}
		}
		return found
	}
	restOfDay()
	if found := restOfDay(); len(found) > 0 {
		t.Fatal("nobody has switched this on", found)
	}
	for _, id := range []string{"fireworks", "octopus"} {
		if err := p.controls.setOpen(ambientSwitch+id, true); err != nil {
			t.Fatal(err)
		}
	}
	restOfDay()
	if found := restOfDay(); found["fireworks"] != 1 || found["octopus"] < 4 || len(found) != 2 {
		t.Error(found)
	}
	seen := func(id string) bool {
		return slices.ContainsFunc(i.residents[id].Events, func(h Happening) bool { return strings.Contains(h.Text, "小章魚從海裡") })
	}
	if !seen("one") || seen("two") {
		t.Error("the octopus shows itself to those by the sea")
	}
}
