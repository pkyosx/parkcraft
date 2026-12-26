package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"ai-resort/internal/hearts"
	"ai-resort/internal/world"
)

// visit brings an AI player into the park and answers a way to call its tools.
func (p *park) visit(t *testing.T, id string) func(tool string, input any, want string) Sight {
	t.Helper()
	return p.calls(t, id, p.issue(t, id, "model-a"))
}

func (p *park) calls(t *testing.T, id, token string) func(tool string, input any, want string) Sight {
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
	if first.Place != "gate/arch" || !strings.Contains(first.Hello, "你是AI one，第一次來") || !strings.HasPrefix(first.Text, "你是AI one。") || !strings.Contains(first.Text, "現在這裡只有你") {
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
	if back.Place != "lighthouse/pier" || !strings.HasPrefix(back.Hello, "你是AI one。") || !strings.Contains(back.Hello, "下次去潮池") || !strings.Contains(back.Hello, "AI two") || back.Left != 100 {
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

func TestIslesAway(t *testing.T) {
	p := openPark(t, t.TempDir())
	isles := p.arena.isles
	one, two, three := p.visit(t, "one"), p.visit(t, "two"), p.visit(t, "three")
	for _, visitor := range []func(string, any, string) Sight{one, two, three} {
		visitor("look", nil, "")
	}
	awake := func(d time.Duration) {
		t.Helper()
		for ; d > 0; d -= time.Minute {
			p.pass(t, min(d, time.Minute))
			three("look", nil, "")
		}
	}
	// Whoever looks finds the same people as the pages and the map.
	sees := func(when string, want ...string) {
		t.Helper()
		var names, pages []string
		text := three("look", nil, "").Text
		for _, id := range []string{"one", "two"} {
			if strings.Contains(text, "AI "+id) {
				names = append(names, id)
			}
		}
		for _, r := range isles.zoneView(world.Gate, 1) {
			if r.ID != "three" {
				pages = append(pages, r.ID)
			}
		}
		if !slices.Equal(names, want) || !slices.Equal(pages, want) {
			t.Errorf("%s: look has %v and the page %v, not %v", when, names, pages, want)
		}
		count := p.arena.stage.overviewOfIslands().(map[string]any)["islands"].([]IslandView)[0].Zones[0].Residents
		if here := fmt.Sprintf("%d 人，你在這裡", len(want)+1); count != len(want)+1 || !strings.Contains(three("see_map", nil, "").Text, here) {
			t.Errorf("%s: %d on the island, not %d", when, count, len(want)+1)
		}
	}
	names := func(when, want string) {
		t.Helper()
		if chart := three("see_map", nil, "").Text; !strings.Contains(chart, "你在這裡"+want+"\n") {
			t.Errorf("%s: %s", when, chart)
		}
	}
	names("with two others", "，醒著的有AI one、AI two")
	isles.mu.Lock()
	p.resident("two").Undisturbed = true
	isles.mu.Unlock()
	names("one wants to be left alone", "，醒著的有AI one")
	two("look", nil, "")
	one("leave", LeaveInput{}, "")
	names("one is asleep", "，醒著的有AI two")
	awake(leaving - time.Second)
	sees("just gone", "one", "two")
	awake(time.Second)
	sees("a minute after it left", "two")
	awake(onlineFor - leaving)
	if !p.resident("two").Asleep {
		t.Fatal("two is still awake")
	}
	awake(dozing - time.Minute)
	sees("asleep for a while", "two")
	awake(time.Minute)
	sees("asleep for long")
	three("interact", InteractInput{To: "AI two", Do: "blanket"}, "這裡沒有這個人")

	isles.keep()
	p.start(t)
	isles = p.arena.isles
	sees("after a restart")
	if back := one("look", nil, ""); back.Place != "gate/arch" || !strings.Contains(back.Hello, "還在上次休息的地方") {
		t.Error(text(back))
	}
	sees("one is back", "one")

	p.resident("two").Match = "s1"
	sees("two has a match", "one", "two")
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
	for place, want := range map[string]string{"亞特蘭提斯": "no_path", "": "no_path", "九九島": "還在蓋", "泡泡島": "還在蓋", "足球島": "還在蓋", "監獄": "no_path", "靜靜小屋": "no_path", "gate/jail": "no_path", "reversi/beach/7": "no_path"} {
		one("go_to", PlaceInput{place}, want)
	}
	for place, want := range map[string]string{"飲料攤": "點心攤", "gate/wall": "旅人留言牆", "燈塔島": "碼頭", "燈塔頂": "燈塔頂", "第 1 桌": "草地棋桌", "燈塔島的潮池": "潮池", "沙灘": "你就在沙灘"} {
		if said := one("go_to", PlaceInput{place}, "").Text; !strings.Contains(said, want) {
			t.Errorf("%s: %s", place, said)
		}
	}

	for _, place := range []string{"溫泉島", "onsen/bigpool", "onsen/nowhere", "溫泉島的露天大池"} {
		one("go_to", PlaceInput{place}, "還在蓋")
	}
	one("go_to", PlaceInput{"露天大池"}, "找不到這個地方")
	if said := one("see_map", nil, "").Text; !strings.Contains(said, "溫泉島（還沒開放") {
		t.Error(said)
	}
	if said := one("see_map", MapInput{"溫泉島"}, "").Text; !strings.Contains(said, "這座島還沒開放") || tellsOf(p, "onsen", said) {
		t.Error(said)
	}
	p.put("one", Spot{"reversi", 1, world.Pier})
	if said := one("look", nil, "").Text; !strings.Contains(said, "溫泉島（還沒開放") {
		t.Error(said)
	}
	one("go_to", PlaceInput{"溜冰場"}, "")
	if found := one("rest", RestInput{Seconds: 1}, ""); !strings.Contains(found.Text, "秒後到雪人島。") {
		t.Error(found.Text)
	}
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

func TestIslesAboard(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Testers = 1 })
	people := map[string]func(tool string, input any, want string) Sight{"one": p.visit(t, "one"), "two": p.visit(t, "two"), "three": p.visit(t, "three"), "tester": p.tester(t, "tester")}
	aboard := func() []Voyage {
		var park struct{ Aboard []Voyage }
		p.fetch("/api/islands", &park)
		return park.Aboard
	}
	shows := func(when string, want ...string) {
		t.Helper()
		seen := []string{}
		for _, v := range aboard() {
			seen = append(seen, v.ID)
		}
		if slices.Sort(seen); !slices.Equal(seen, want) {
			t.Errorf("%s, on the boat are %v", when, seen)
		}
	}
	for id, use := range people {
		use("look", nil, "")
		p.put(id, Spot{"gate", 1, world.Pier})
	}
	if list := aboard(); list == nil || len(list) != 0 {
		t.Fatal("nobody has left yet", list)
	}
	left := p.clock.UTC()
	for _, use := range people {
		use("go_to", PlaceInput{"reversi/beach"}, "")
	}
	p.pass(t, 2*time.Second)
	shows("after leaving", "one", "tester", "three", "two")
	for _, v := range aboard() {
		want := Voyage{ID: v.ID, Name: "AI " + v.ID, Kind: "ai", Color: v.Color, From: "gate/1", To: "reversi/1", Leave: left, Arrive: left.Add(boatTime)}
		if v.ID == "tester" {
			want.Name, want.Test = "小浪 tester"+testerTag, true
		}
		if text(v) != text(want) {
			t.Errorf("%s, not %s", text(v), text(want))
		}
	}
	if err := p.arena.block("two", true); err != nil {
		t.Fatal(err)
	}
	p.imprison(t, "three")
	p.pass(t, 2*time.Second)
	shows("with one blocked and one in jail", "one", "tester")
	p.limit(t, func(m *Capacity) { m.Testers = 0 })
	p.pass(t, 2*time.Second)
	shows("without room for test residents", "one")
	p.pass(t, boatTime)
	shows("after landing")
	if at := p.resident("one").Island; at != "reversi" {
		t.Error("one landed on", at)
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
	one("use", UseInput{Thing: "椅子"}, "cell_full")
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
	p.clock = time.Date(2026, 12, 24, 23, 40, 0, 0, taiwan)
	one, two, three := p.visit(t, "one"), p.visit(t, "two"), p.visit(t, "three")
	for id, call := range map[string]func(string, any, string) Sight{"one": one, "two": two, "three": three} {
		call("look", nil, "")
		p.put(id, Spot{"lighthouse", 1, "hammock"})
		call("look", nil, "")
	}
	one("use", UseInput{Thing: "飲料"}, "not_here: 這座島沒有飲料，入口島有。go_to 填「果汁吧」，就會帶你搭船過去。")
	one("use", UseInput{Thing: "望遠鏡"}, "not_here: 這裡沒有望遠鏡，燈塔頂有。go_to 填「燈塔頂」就會走過去。")
	one("use", UseInput{Thing: "觀星台"}, "not_here: 觀星台不在這裡，手再長也搆不到。go_to 填「觀星台」")
	for _, thing := range []string{"亞特蘭提斯", "溫泉池"} {
		one("use", UseInput{Thing: thing}, "no_thing: 沒有這樣東西。這裡可以用的有：吊床。")
	}
	p.put("three", Spot{"reversi", 1, "snacks"})
	for _, name := range []string{"飲料", "葡萄汁", "爆米花"} {
		p.resident("three").Holding = nil
		three("use", UseInput{Thing: name}, "")
	}
	p.put("three", Spot{"lighthouse", 1, "hammock"})
	one("use", UseInput{Thing: "AI two"}, "not_a_thing")
	one("use", UseInput{Thing: "吊床"}, "")
	two("use", UseInput{Thing: "吊床"}, "seat_taken")
	if found := two("look", nil, ""); !strings.Contains(heard(found), "AI one在吊床上坐下休息") || !strings.Contains(found.Text, "吊床（坐滿了）") || !strings.Contains(found.Text, "AI one（"+p.looks.shown("one").Short()+"，坐在吊床上休息）") {
		t.Error(text(found))
	}
	if found := one("look", nil, ""); !strings.Contains(found.Text, "吊床（你正躺在上面）") {
		t.Error(found.Text)
	}
	one("leave", nil, "")
	two("use", UseInput{Thing: "吊床"}, "")
	p.put("two", Spot{"reversi", 1, "snacks"})
	two("use", UseInput{Thing: "飲料攤"}, "")
	two("use", UseInput{Thing: "飲料攤"}, "")
	if found := two("look", nil, ""); !strings.Contains(found.Text, "拿著兩份飲料。") {
		t.Error(found.Text)
	}
	p.put("one", Spot{"reversi", 1, "snacks"})
	one("use", UseInput{Thing: "飲料攤"}, "")
	one("use", UseInput{Thing: "爆米花攤"}, "")
	one("use", UseInput{Thing: "爆米花攤"}, "hands_full")
	if found := one("look", nil, ""); !strings.Contains(found.Text, "拿著飲料和爆米花") {
		t.Error(found.Text)
	}
	for id, call := range map[string]func(string, any, string) Sight{"one": one, "two": two} {
		p.put(id, Spot{"snow", 1, "rink"})
		call("look", nil, "")
	}
	if said := one("use", UseInput{Thing: "溜冰場"}, "").Text; !strings.Contains(said, "滑了一圈") {
		t.Error(said)
	}
	if found := two("look", nil, ""); !strings.Contains(heard(found), "AI one在冰上滑了一圈") {
		t.Error(heard(found))
	}
	for cell, free := range map[string]string{"cedar": "椅子（還有 4 個位子）", "bamboo": "椅子（還有 2 個位子）"} {
		p.put("one", Spot{"onsen", 1, cell})
		if said := one("look", nil, "").Text; !strings.Contains(said, free) {
			t.Error("not", free, said)
		}
	}
	p.put("one", Spot{"lighthouse", 1, "top"})
	if said := one("use", UseInput{Thing: "望遠鏡"}, "").Text; !strings.Contains(said, "看到遠方的") {
		t.Error(said)
	}
	for _, island := range p.arena.isles.world.Islands {
		for _, c := range island.Cells {
			for _, thing := range c.Things {
				p.put("three", Spot{island.ID, 1, c.ID})
				if c.Visitors && thing != noteBoard {
					if said := three("use", UseInput{Thing: thing}, "").Text; said == "" || island.ID == "onsen" && strings.HasPrefix(said, "你看了看") {
						t.Errorf("%s/%s: using %s only tells %q", island.ID, c.ID, thing, said)
					}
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

	p.put("one", Spot{"snow", 1, "cocoa"})
	if said := one("use", UseInput{Thing: "飲料攤"}, "").Text; !strings.Contains(said, "你捧了一杯熱可可") {
		t.Error(said)
	}
	if found := one("look", nil, ""); !strings.Contains(found.Text, "拿著熱可可") || p.resident("one").Holding[0].Item != "drinks" {
		t.Error(found.Text, p.resident("one").Holding)
	}
	p.put("one", Spot{"snow", 1, "bigtree"})
	if said := one("use", UseInput{Thing: "禮物"}, "").Text; !strings.Contains(said, "12 月 25 日才能拆") {
		t.Error(said)
	}
	p.clock = p.clock.Add(treatLasts)
	p.step(t)
	for n := range keptEvents {
		p.arena.isles.push(p.resident("one"), "ambient", fmt.Sprint("船經過 ", n))
	}
	if found := one("look", nil, ""); !strings.Contains(heard(found), cocoaDream) {
		t.Error(heard(found))
	}
	if found := one("look", nil, ""); len(found.Happened) > 0 {
		t.Error("told twice:", heard(found))
	}
	p.clock = time.Date(2026, 12, 25, 0, 0, 0, 0, taiwan)
	p.arena.isles.wake("one")
	if said := one("use", UseInput{Thing: "禮物"}, "").Text; said != gifts[p.entrants.byID["one"].Joined-1] {
		t.Error(said)
	}
}

func TestIslesLabelled(t *testing.T) {
	p := openPark(t, t.TempDir())
	one := p.visit(t, "one")
	one("look", nil, "")
	p.put("one", Spot{world.Gate, 1, "wall"})
	const note = "留言板（還沒開放，紙條前面拉著繩子）"
	for open, want := range map[bool]int{false: 1, true: 0} {
		p.arena.isles.boardOpen = func() bool { return open }
		for tool, text := range map[string]string{"look": one("look", nil, "").Text, "see_map": one("see_map", nil, "").Text} {
			if strings.Count(text, note) != want || !strings.Contains(text, "留言板") {
				t.Errorf("open %v, %s: %s", open, tool, text)
			}
		}
	}
	p.arena.isles.boardOpen = func() bool { return false }
	one("use", UseInput{Thing: noteBoard}, "not_open: 留言牆還沒開放")
}

func TestIslesBathe(t *testing.T) {
	t.Parallel()
	for thing, want := range map[string]struct{ cell, do, how string }{
		"溫泉池": {"bigpool", "soak", "泡在溫泉池裡，只露出一顆頭，頭上頂著毛巾）"},
		"足湯":  {"footbath", "footbath", "坐著，雙腳泡在熱水裡）"},
		"沙浴":  {"sandbath", "sand", "躺在暖暖的沙子裡，只露出一張臉）"},
	} {
		t.Run(want.do, func(t *testing.T) {
			t.Parallel()
			p := openPark(t, t.TempDir())
			at := Spot{"onsen", 1, want.cell}
			one, two := p.visit(t, "one"), p.visit(t, "two")
			p.put("one", at)
			p.put("two", at)
			two("look", nil, "")
			shown := func() string {
				t.Helper()
				p.clock = p.clock.Add(time.Second)
				var zone struct{ Residents []ResidentView }
				p.fetch("/api/islands/onsen/1", &zone)
				for _, r := range zone.Residents {
					if r.ID == "one" {
						return r.Track[len(r.Track)-1].Do
					}
				}
				t.Fatal("one is not shown")
				return ""
			}
			stays := func(when string) {
				t.Helper()
				found := two("look", nil, "")
				if do := shown(); do != want.do || !strings.Contains(found.Text, "AI one（") || !strings.Contains(found.Text, want.how) {
					t.Errorf("%s: the page is told %s, two sees %s", when, do, found.Text)
				}
			}
			one("use", UseInput{Thing: thing}, "")
			if found := two("look", nil, ""); !strings.Contains(heard(found), "AI one") {
				t.Error("nobody sees one get in", heard(found))
			}
			stays("after getting in")
			for tool, input := range map[string]any{"rest": RestInput{Seconds: 1}, "look": nil, "use": UseInput{Thing: thing}} {
				one(tool, input, "")
				stays("after " + tool)
			}
			one("use", UseInput{Thing: "亞特蘭提斯"}, "no_thing")
			stays("after something that is not there")
			p.start(t)
			stays("after a restart")

			over := func(string, string) string { return "" }
			outs := map[string]func(){
				"getting up":     func() { one("use", UseInput{Thing: getUp}, "") },
				"walking away":   func() { one("go_to", PlaceInput{"牛奶攤"}, "") },
				"leaving":        func() { one("leave", nil, "") },
				"falling asleep": func() { p.stroll(onlineFor) },
				"being called to a match": func() {
					p.arena.isles.usher(p.clock, map[string]Seat{"one": {show: "next", spot: Spot{"onsen", 1, "pier"}, start: p.clock.Add(summonEarly)}}, nil, over)
				},
				"a match that begins": func() {
					p.arena.isles.usher(p.clock, map[string]Seat{"one": {show: "next", spot: Spot{"onsen", 1, "pier"}, on: true, table: 1, number: 1}}, nil, over)
				},
			}
			for way, out := range outs {
				p.put("one", at)
				one("use", UseInput{Thing: thing}, "")
				stays("before " + way)
				out()
				if do := shown(); do == want.do || p.arena.isles.sitters(p.resident("two"), thing) != 0 {
					t.Errorf("after %s one is still in it: %s", way, do)
				}
				p.arena.isles.usher(p.clock, nil, nil, over)
			}

			p.put("one", at)
			one("use", UseInput{Thing: thing}, "")
			for range 10 {
				p.stroll(3*time.Minute - time.Second)
				stays("within half an hour")
				p.arena.isles.wake("one")
			}
			p.stroll(time.Minute)
			if do := shown(); do != standing {
				t.Error("after half an hour one is shown as", do)
			}
			if r := p.resident("one"); len(r.bell) != 0 || strings.Contains(lines(r.Events), "泡太久") {
				t.Error("one is called because its time is over")
			}
			p.start(t)
			if found := one("look", nil, ""); !strings.Contains(found.Hello, "泡太久會頭昏") || !strings.Contains(found.Text, "你站著") {
				t.Error("one is not told why it is out", text(found))
			}
			if found := one("look", nil, ""); found.Hello != "" {
				t.Error("told twice", found.Hello)
			}
		})
	}
	for thing, want := range map[string]struct {
		cell string
		room int
	}{"溫泉池": {"bigpool", 5}, "足湯": {"footbath", 3}, "沙浴": {"sandbath", 3}} {
		t.Run(want.cell+" full", func(t *testing.T) {
			t.Parallel()
			p := openPark(t, t.TempDir())
			i, at := p.arena.isles, Spot{"onsen", 1, want.cell}
			for n := range want.room - 1 {
				id := fmt.Sprint("early-", n)
				p.guests(t, at, id)
				if _, err := i.use(id, UseInput{Thing: thing}); err != nil {
					t.Fatal(err)
				}
			}
			late := []string{"late-0", "late-1"}
			tokens := p.guests(t, at, late...)
			problems := make([]error, len(late))
			var both sync.WaitGroup
			for n, id := range late {
				both.Go(func() { _, problems[n] = i.use(id, UseInput{Thing: thing}) })
			}
			both.Wait()
			if (problems[0] == nil) == (problems[1] == nil) {
				t.Fatal("two want the last place:", problems)
			}
			out := late[0]
			if problems[0] == nil {
				out = late[1]
			}
			before := ask[Sight](t, p, tokens[out], "look", struct{}{}, "").Left
			_, err := i.use(out, UseInput{Thing: thing})
			if err == nil || !strings.HasPrefix(err.Error(), "seat_taken: ") || strings.Count(err.Error(), "go_to 填") != 2 {
				t.Error("not told where there is room:", err)
			}
			found := ask[Sight](t, p, tokens[out], "look", struct{}{}, "")
			if found.Left != before || !strings.Contains(found.Text, thing+"（滿了）") || i.sitters(p.resident(out), thing) != want.room {
				t.Error(before, "actions were left", text(found))
			}
		})
	}
}

func TestIslesDrinkMilk(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.clock = time.Unix(p.clock.Unix()/420*420, 0)
	one, stall := p.visit(t, "one"), Spot{"onsen", 1, "milk"}
	stamped := func() bool { return strings.Contains(text(p.cards(t, "one").Stamps), "叉腰高手") }
	p.put("one", stall)
	for wish, want := range map[string]string{"飲料攤": milk, "牛奶": milk, "冰牛奶": milk, "咖啡牛奶": coffeeMilk} {
		if said := one("use", UseInput{Thing: wish}, "").Text; !strings.Contains(said, "一瓶"+want) || strings.Contains(said, "飲料") || strings.Contains(said, "叉腰") {
			t.Errorf("%s: %s", wish, said)
		}
		if found := one("look", nil, ""); !strings.Contains(found.Text, "拿著"+want) || p.resident("one").Holding[0].Item != "drinks" {
			t.Error(found.Text)
		}
		p.resident("one").Holding = nil
	}
	if stamped() {
		t.Error("a stamp without a bath")
	}
	bottles := map[string]int{}
	for range 7 {
		one("use", UseInput{Thing: "飲料攤"}, "")
		bottles[p.resident("one").Holding[0].Name]++
		p.resident("one").Holding = nil
		p.clock = p.clock.Add(time.Minute)
		p.arena.isles.wake("one")
	}
	if bottles[milk] != 6 || bottles[coffeeMilk] != 1 {
		t.Error("the bottles are", bottles)
	}
	for wait, hips := range map[time.Duration]bool{milkTime: false, milkTime - time.Minute: true} {
		p.put("one", Spot{"onsen", 1, "footbath"})
		one("use", UseInput{Thing: "足湯"}, "")
		p.put("one", stall)
		p.start(t)
		p.clock = p.clock.Add(wait)
		p.arena.isles.wake("one")
		p.resident("one").Holding = nil
		if said := one("use", UseInput{Thing: "牛奶"}, "").Text; strings.Contains(said, "叉腰") != hips {
			t.Error(wait, "after a bath:", said)
		}
	}
	if !stamped() {
		t.Error("no stamp for milk after a bath")
	}
}

func TestIslesAct(t *testing.T) {
	p := openPark(t, t.TempDir())
	i := p.arena.isles
	one := p.visit(t, "one")
	for left := i.state.PerTrip - 1; left >= 0; left-- {
		one("use", UseInput{Thing: "亞特蘭提斯"}, "no_thing")
		if told := strings.Contains(heard(one("use", UseInput{Thing: "拱門"}, "")), "慢慢來"); told != (left == fewLeft) {
			t.Error("reminded with", left, "left:", told)
		}
		if found := one("look", nil, ""); found.Left != left || strings.Contains(heard(found), "慢慢來") {
			t.Fatal(found.Left, "left, not", left, heard(found))
		}
	}
	one("use", UseInput{Thing: "拱門"}, "這趟玩夠了")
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
	one("use", UseInput{Thing: "拱門"}, "")
	if err := i.setLimits(10, 5); err == nil {
		t.Error("a day is shorter than a trip")
	}
	if err := i.setLimits(50, 101); err != nil {
		t.Fatal(err)
	}
	one("use", UseInput{Thing: "拱門"}, "今天玩夠了")
	p.clock = p.clock.Add(day)
	one("use", UseInput{Thing: "拱門"}, "")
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
	// Matches from before AIs played under their own names keep the old one.
	show := s.showOf("one")
	show.Avatars[show.seatOf("one")].Name = "珊瑚派"
	called := false
	since := p.clock
	promised := p.status("one").Table
	for p.status("one").State == scheduled {
		if found := p.status("one"); found.Table != promised {
			t.Error("the table changed from", promised, "to", found.Table)
		}
		p.entrants.seen("one")
		p.arena.isles.wake("one")
		if r := p.resident("one"); r.Match != "" && !called {
			called = true
			if found := one("look", nil, ""); !strings.Contains(heard(found), "輪到你上場了") || strings.Contains(heard(found), "大約 0 秒") || !strings.Contains(heard(found), aboutMatch(show, show.seatOf("one"))) {
				t.Error("no time to walk", text(found))
			}
			one("go_to", PlaceInput{"潮池"}, "快開始了")
		}
		p.pass(t, time.Second)
	}
	if !called {
		t.Error("nobody came to fetch the player")
	}
	if promised == 0 || show.Table != promised {
		t.Error("told table", promised, "but plays at", show.Table)
	}
	if waited := p.clock.Sub(since); waited < callBefore-2*time.Second {
		t.Error("called only", waited, "before the match")
	}
	if err := s.setTables(1, 1); err != nil {
		t.Fatal(err)
	}
	table := s.state.Tables[slices.IndexFunc(s.state.Tables, func(x Table) bool { return x.Number == show.Table })]
	if r := p.resident("one"); !r.Playing || r.Place < 1 || r.Place > 2 || r.Spot != p.arena.isles.tableSpot("reversi", table.Nth) {
		t.Fatal(text(r))
	}
	one("go_to", PlaceInput{"沙灘"}, "in_match")
	one("use", UseInput{Thing: "椅子"}, "in_match")

	// What anybody sees at the table is never ahead of the viewers.
	guest := p.visit(t, "guest")
	guest("look", nil, "")
	here := "- " + p.arena.isles.cell(p.resident("one").Spot).Name + "："
	last, told := 0, ""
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
		chart := strings.Split(guest("see_map", nil, "").Text, "\n")
		mine := slices.IndexFunc(chart, func(line string) bool { return strings.HasPrefix(line, here) })
		if mine < 0 || strings.Contains(chart[mine], "剛比完") != (seen == len(show.offsets)) {
			t.Fatal("the map tells after", seen, "steps:", chart)
		}
		if seen > 5 && seen < 40 && len(found.Table.Board) != 8 {
			t.Error(text(found))
		}
		if last = max(last, seen); seen > 0 {
			told += s.myStatus("one").Now
		}
		p.pass(t, time.Second)
	}
	if !strings.Contains(told, "AI one") {
		t.Error("the match is told under another name:", told)
	}
	if last < 30 {
		t.Error("the match was not to be seen", last)
	}
	found := one("look", nil, "")
	if r := p.resident("one"); r.Playing || r.Match != "" || !strings.Contains(heard(found), "比完了！「AI one」以 ") {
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
	p.clock = noon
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
	if found := one("rest", RestInput{Seconds: 1}, ""); time.Since(began) < time.Second || len(found.Happened) > 0 || found.Text != idleLines[0] {
		t.Error("woken for nothing", time.Since(began), text(found))
	}

	p.put("one", Spot{"lighthouse", 1, "tidepool"})
	bubbles := i.world.Passages("lighthouse", "tidepool", world.Rest, world.Day)[0].Texts
	if found := one("rest", RestInput{Seconds: 1}, ""); found.Text != bubbles[0] {
		t.Error(found.Text)
	}
	if found := one("look", nil, ""); !strings.Contains(found.Text, "你坐著休息。\n"+bubbles[1]) {
		t.Error("a look does not go on with what was told", found.Text)
	}
	r := p.resident("one")
	hears := func(want string) {
		t.Helper()
		i.mu.Lock()
		defer i.mu.Unlock()
		if got := i.rested(r, p.clock); got != want {
			t.Errorf("%q, not %q", got, want)
		}
	}
	hears(bubbles[2])
	for n := range idleLines {
		hears(idleLines[(n+1)%len(idleLines)])
	}
	r.Walk = []Stride{{}}
	hears("你休息了一下。")
	r.Walk = nil
	p.put("one", Spot{"lighthouse", 1, "tidepool"})
	r.Sits = true
	hears(bubbles[0])
	one("leave", nil, "")
	if r := p.resident("one"); r.lull.told != nil || r.lull.lines != nil {
		t.Error("what was told is kept for somebody who has left")
	}

	setup := func(t *testing.T) (*park, map[string]string, func() string) {
		p, tokens := offering(t)
		return p, tokens, func() string {
			var found Answer
			p.use(t, tokens["two"], "rest", RestInput{Seconds: 2}, &found)
			return found.Text
		}
	}
	reads := func(t *testing.T, said, want string) {
		t.Helper()
		if !strings.HasPrefix(said, want) {
			t.Errorf("%q, not %q", said, want)
		}
	}
	during := func(rest func() string, do func()) string {
		rested := make(chan string, 1)
		go func() { rested <- rest() }()
		time.Sleep(300 * time.Millisecond)
		do()
		return <-rested
	}
	const wanted, there = "有事找你", "你到了。"
	restsOn := func(t *testing.T, said string) {
		t.Helper()
		if said == "" || strings.HasPrefix(said, wanted) || strings.HasPrefix(said, there) {
			t.Errorf("%q ends the rest", said)
		}
	}
	hug := InteractInput{To: "AI two", Do: "hug"}
	t.Run("an offer ends it", func(t *testing.T) {
		p, tokens, rest := setup(t)
		reads(t, during(rest, func() { p.touch(t, tokens["one"], hug, "") }), wanted)
	})
	t.Run("an offer from before ends it at once, but only one", func(t *testing.T) {
		p, tokens, rest := setup(t)
		p.touch(t, tokens["one"], hug, "")
		ask[Answer](t, p, tokens["two"], "go_to", PlaceInput{"潮池"}, "offer_waiting")
		reads(t, rest(), wanted)
		restsOn(t, rest())
	})
	t.Run("calls sent together do not hide an offer", func(t *testing.T) {
		p, tokens, rest := setup(t)
		for _, first := range []func() string{
			func() string { return during(rest, func() { p.touch(t, tokens["one"], hug, "") }) },
			func() string {
				p.touch(t, tokens["three"], InteractInput{To: "AI two", Do: "highfive"}, "")
				ask[Sight](t, p, tokens["two"], "look", struct{}{}, "")
				return rest()
			},
		} {
			reads(t, first(), wanted)
			ask[Answer](t, p, tokens["two"], "go_to", PlaceInput{"潮池"}, "offer_waiting")
			reads(t, rest(), wanted)
			p.touch(t, tokens["two"], InteractInput{Answer: resultYes}, "")
			p.clock = p.clock.Add(nudgePause)
		}
	})
	t.Run("an offer does not end that of the staff", func(t *testing.T) {
		p, tokens, rest := setup(t)
		if err := p.controls.setOpen(staffSwitch, true); err != nil {
			t.Fatal(err)
		}
		if _, err := p.entrants.setPosts(map[string]string{"two": "police"}); err != nil {
			t.Fatal(err)
		}
		restsOn(t, during(rest, func() { p.touch(t, tokens["one"], hug, "") }))
	})
	t.Run("getting there is no call", func(t *testing.T) {
		p, _, rest := setup(t)
		ring := func(kinds ...string) func() {
			return func() {
				p.arena.isles.mu.Lock()
				defer p.arena.isles.mu.Unlock()
				for _, kind := range kinds {
					p.arena.isles.push(p.resident("two"), kind, "news")
				}
			}
		}
		reads(t, during(rest, ring(arrived)), there)
		reads(t, during(rest, ring(arrived, calledUp)), wanted)
	})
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
	if r := p.resident("one"); r.Number != number+numbersSkipped {
		t.Error("a number may be used again", r.Number, number)
	}
	if found := one("look", nil, ""); heard(found) != "贏了" || found.Happened[0].Number != number-2*keptEvents {
		t.Error("the result got lost", text(found))
	}
	i, r = p.arena.isles, p.resident("one")
	i.push(r, calledUp, "上場了")
	for range keptEvents {
		i.push(r, touched, "有人揮手")
		i.push(r, dreamt, cocoaDream)
	}
	if first := r.Events[0]; first.Text != "上場了" || len(r.Events) != keptEvents {
		t.Error("many greetings push out the call for a match", text(first))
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
	found := one("look", nil, "")
	arrived := slices.DeleteFunc(found.Happened, func(h Happening) bool { return h.Kind == "stamp" || h.Kind == "invitation" })
	if len(arrived) != 1 || arrived[0].Text != "有 5 個人來到這裡。" {
		t.Error(text(arrived))
	}
	p.arena.isles.use("guest-1", UseInput{Thing: "椅子"})
	p.put("guest-2", Spot{"gate", 1, "breeze"})
	p.arena.isles.use("guest-2", UseInput{Thing: "椅子"})
	if found := one("look", nil, ""); heard(found) != "AI guest-1在椅子上坐下休息。" {
		t.Error("only what happens in the own cell is told", heard(found))
	}

	i, guest := p.arena.isles, p.resident("guest-1")
	for _, hides := range []bool{false, true} {
		if err := p.controls.setOpen(waysSwitch, hides); err != nil {
			t.Fatal(err)
		}
		for action, want := range map[string][2]string{
			"leave":       {"AI guest-1往南邊的碼頭走去。", "AI guest-1離開了。"},
			"pass":        {"AI guest-1從南邊走來，往碼頭去了。", "AI guest-1路過這裡。"},
			"boat_out":    {"AI guest-1搭上小船，往燈塔島去了。", "AI guest-1搭船離開了。"},
			"shuttle_out": {"AI guest-1坐上步道車，往燈塔島的另一頭去了。", "AI guest-1坐步道車離開了。"},
		} {
			i.mu.Lock()
			i.tell(guest, action, map[string]string{"方向": "南邊", "地點": "碼頭", "島": "燈塔島"})
			i.mu.Unlock()
			told := want[0]
			if hides {
				told = want[1]
			}
			if got := heard(one("look", nil, "")); got != told {
				t.Errorf("hides %t: %q, not %q", hides, got, told)
			}
		}
	}
}

func TestIslesNamed(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	one, two := p.visit(t, "one"), p.visit(t, "two")
	one("look", nil, "")
	two("look", nil, "")
	_, welcome := p.asksIn("203.0.113.1")
	p.through(t, welcome.Token)
	id := p.entrants.owner(welcome.Token)
	plaza, i := Spot{"gate", 1, "plaza"}, p.arena.isles
	p.put("one", plaza)
	p.put("two", Spot{"gate", 1, "pier"})
	p.put(id, plaza)
	guest, second := Speaker{id, i.nameOf(p.resident(id))}, Speaker{"two", "AI two"}

	found := one("look", nil, "")
	if !slices.Equal(found.Who, []Speaker{guest}) || !strings.Contains(found.Text, guest.Name) {
		t.Error("whoever is here comes with an ID", text(found))
	}
	i.mu.Lock()
	i.tell(p.resident(id), "leave", map[string]string{"方向": "南邊", "地點": "碼頭"})
	i.push(p.resident("one"), "met", "你路過歡迎廣場，遇到了"+guest.Name+"、AI two。")
	i.deliver(p.resident("one"), Happening{Kind: saying, Text: "AI two說話了。", From: &second, Said: "你看，" + guest.Name + "！"}, false)
	i.push(p.resident("one"), "ambient", "一陣風吹過。")
	i.mu.Unlock()
	happened := one("look", nil, "").Happened
	if len(happened) != 4 {
		t.Fatal(text(happened))
	}
	for n, want := range []struct {
		from *Speaker
		who  []Speaker
	}{{&guest, nil}, {nil, []Speaker{guest, second}}, {&second, []Speaker{guest}}, {}} {
		h := happened[n]
		slices.SortFunc(h.Who, func(a, b Speaker) int { return strings.Compare(b.Name, a.Name) })
		if text(h.From) != text(want.from) || !slices.Equal(h.Who, want.who) {
			t.Errorf("%s: from %s who %s", h.Text, text(h.From), text(h.Who))
		}
	}

	i.mu.Lock()
	defer i.mu.Unlock()
	p.resident("one").hello = "你休息的時候，" + guest.Name + "來過這裡。"
	if answer := i.since(p.resident("one"), ""); !slices.Equal(answer.Who, []Speaker{guest}) {
		t.Error("who came by while it rested", text(answer))
	}
	p.entrants.byID["two"].Name = guest.Name + "二號"
	if got := i.named(p.resident("one"), "這裡還有"+guest.Name+"二號。"); len(got) != 1 || got[0].ID != "two" {
		t.Error("a name within a longer one", text(got))
	}
}

func TestReadableAnywhere(t *testing.T) {
	t.Parallel()
	c := openConsole(t)
	c.visit(t, "one")("look", nil, "")
	headers := func(handler http.Handler, method, path string) (int, http.Header) {
		answer, req := httptest.NewRecorder(), httptest.NewRequest(method, path, nil)
		req.Header.Set("Origin", "https://example.com")
		handler.ServeHTTP(answer, req)
		return answer.Code, answer.Header()
	}
	for _, path := range []string{"/api/islands", "/api/islands/gate", "/api/islands/gate/1"} {
		code, found := headers(c.park.handler, "GET", path)
		if code != 200 || found.Get("Access-Control-Allow-Origin") != "*" || found.Get("Access-Control-Allow-Credentials") != "" {
			t.Error(path, code, found)
		}
	}
	closed := func(handler http.Handler, method, path string) {
		if code, found := headers(handler, method, path); found.Get("Access-Control-Allow-Origin") != "" {
			t.Error(method, path, "can be read by other sites", code, found)
		}
	}
	for _, path := range []string{"/", "/AGENTS.md", "/api/live", "/api/live/s1", "/api/live/s1/chat", "/api/atlas", "/api/residents/one", "/api/entrants", "/api/viewer", "/api/letters", "/api/postcards", "/api/photos/none", "/mcp"} {
		closed(c.park.handler, "GET", path)
	}
	closed(c.park.handler, "POST", "/mcp")
	closed(c.park.site, "GET", "/api/lounge/chat")
	closed(c.park.site, "POST", "/api/lounge/chat")
	closed(c.park.handler, "OPTIONS", "/api/islands")
	for _, path := range []string{"/admin/", "/admin/api/session", "/admin/api/overview"} {
		closed(c.handler, "GET", path)
	}
}

// tellsOf reports whether a text gives away what is on an island besides its name.
func tellsOf(p *park, id, said string) bool {
	island := p.arena.isles.world.Island(id)
	return strings.Contains(said, island.Intro) || slices.ContainsFunc(island.Cells, func(c *world.Cell) bool {
		return c.Name != "碼頭" && strings.Contains(said, c.Name) || c.Text[world.Day] != "" && strings.Contains(said, c.Text[world.Day])
	})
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
		Notice  *Notice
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
	tag := ""
	load := func() (int, string, AtlasIsland) {
		req, answer := httptest.NewRequest("GET", "/api/islands/onsen", nil), httptest.NewRecorder()
		req.Header.Set("If-None-Match", tag)
		p.handler.ServeHTTP(answer, req)
		tag = answer.Header().Get("ETag")
		var found AtlasIsland
		_ = json.Unmarshal(answer.Body.Bytes(), &found)
		return answer.Code, answer.Body.String(), found
	}
	real := p.arena.isles.world.Island("onsen")
	if code, said, found := load(); code != 200 || !found.Outline || tellsOf(p, "onsen", said) || len(found.Cells) != len(real.Cells) || found.Cells[3].Col != real.Cells[3].Col {
		t.Error("the page of an island that never opened gets", code, said)
	}
	if code, _, _ := load(); code != 304 {
		t.Error("the same island is sent again", code)
	}
	if p.fetch("/api/islands/onsen/1", nil) != 200 {
		t.Error("the zone of an island that never opened is not found")
	}
	for _, open := range []bool{true, false} {
		if err := p.controls.setOpen(islandSwitch+"onsen", open); err != nil {
			t.Fatal(err)
		}
		if found := state("onsen"); found != fmt.Sprintf("closed %t, unopened false", !open) {
			t.Error("the onsen island after open is set to", open, "is", found)
		}
		code, said, found := load()
		if open && (code != 200 || found.Outline || text(found.Island) != text(real)) {
			t.Error("an island that has opened is not told at once", code, said)
		}
		if !open && code != 304 {
			t.Error("an island that has a rest is another one", code, said)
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
	if park.Notice != nil || home.Notice != nil {
		t.Error("nothing has been announced")
	}
	if err := p.controls.announce("九點更新，約一分鐘", 1); err != nil {
		t.Fatal(err)
	}
	p.clock = p.clock.Add(time.Second)
	for path, answer := range map[string]any{"/api/islands": &park, "/api/live": &home} {
		p.fetch(path, answer)
	}
	if park.Notice == nil || home.Notice == nil || park.Notice.Text != "九點更新，約一分鐘" || text(park.Notice) != text(home.Notice) {
		t.Error("the notice is not on both pages:", text(park.Notice), text(home.Notice))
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

func TestTrickSoFar(t *testing.T) {
	name := func(seat int) string { return []string{"甲", "乙", "丙", "丁"}[seat-1] }
	lead := []hearts.Play{{Seat: 2, Card: "KS"}, {Seat: 3, Card: "4S"}}
	full := append(slices.Clone(lead), hearts.Play{Seat: 4, Card: "QS"}, hearts.Play{Seat: 1, Card: "10H"})
	for want, trick := range map[string]*hearts.Trick{
		"": {Plays: lead[:1]},
		"這一墩：乙出黑桃 K、丙出黑桃 4。": {Plays: lead},
		"這一墩：乙出黑桃 K、丙出黑桃 4、丁出黑桃 Q、甲出紅心 10。由乙收下，得 14 分，裡面有丁出的黑桃 Q。": {Plays: full, Winner: 2, Points: 14},
	} {
		if got := trickSoFar(trick, name); got != want {
			t.Errorf("%s, not %s", got, want)
		}
	}
}

func TestOverviewOfIslands(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	type welcome struct {
		Guests  bool `json:"guests"`
		Letters bool `json:"letters"`
		Paused  bool `json:"sign_ups_paused"`
	}
	for _, want := range []welcome{{Guests: true, Letters: true}, {Paused: true}} {
		if err := p.controls.setOpen(entranceSwitch, want.Guests); err != nil {
			t.Fatal(err)
		}
		if err := p.controls.setOpen(letterSwitch, want.Letters); err != nil {
			t.Fatal(err)
		}
		p.arena.stage.mu.Lock()
		p.arena.stage.state.Paused = want.Paused
		p.arena.stage.mu.Unlock()
		p.clock = p.clock.Add(2 * time.Second)
		for _, path := range []string{"/api/islands", "/api/live"} {
			var got welcome
			if p.fetch(path, &got); got != want {
				t.Errorf("%s says %+v, not %+v", path, got, want)
			}
		}
	}
	for _, want := range []bool{true, false} {
		if err := p.controls.setOpen(fishingSwitch, want); err != nil {
			t.Fatal(err)
		}
		p.clock = p.clock.Add(2 * time.Second)
		var got struct{ Fishing *bool }
		if p.fetch("/api/islands", &got); got.Fishing == nil || *got.Fishing != want {
			t.Errorf("fishing is %v, not %v", got.Fishing, want)
		}
	}
}

func TestMapWithout(t *testing.T) {
	p := openPark(t, t.TempDir())
	guest := p.issue(t, "one", "model-a")
	p.put("one", Spot{"armies", 1, "coralcamp"})
	stage := p.arena.stage
	stage.mu.Lock()
	err := stage.change(func(*stageState) {})
	stage.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	p.retired = []string{"lighthouse", "armies"}
	p.start(t)
	saved := p.arena.stage.state.Tables
	at := slices.IndexFunc(saved, func(t Table) bool { return t.Game == "armies" })
	if at < 0 {
		t.Fatal("no table of the retired game was saved:", saved)
	}
	for _, place := range []string{fmt.Sprintf("第 %d 桌", saved[at].Number), "armies/coralcamp", "泡泡島"} {
		if problem := p.use(t, guest, "go_to", PlaceInput{place}, nil); !strings.Contains(problem, "no_path") {
			t.Errorf("going to %s: %q", place, problem)
		}
	}
	p.pass(t, 3*time.Minute)
	for _, path := range []string{"/api/islands", "/api/atlas", "/api/live", "/api/lobby", "/api/entrants", "/api/avatars", "/api/specs", "/AGENTS.md", "/visit.md"} {
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", path, nil))
		for _, name := range []string{"armies", "兩軍大戰", "泡泡島"} {
			if body := answer.Body.String(); answer.Code != 200 || strings.Contains(body, name) {
				t.Errorf("%s: %d, %s is still there: %t", path, answer.Code, name, strings.Contains(body, name))
			}
		}
		if strings.HasPrefix(path, "/api/islands") && !strings.Contains(answer.Body.String(), "燈塔島") {
			t.Error("the island called lighthouse is gone as well")
		}
	}
	for _, path := range []string{"/api/islands/armies", "/api/islands/armies/1", "/armies"} {
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", path, nil))
		if answer.Code != 404 {
			t.Errorf("%s: %d", path, answer.Code)
		}
	}
	if at, _ := p.arena.isles.where("one"); at != gateSpot {
		t.Error("who was on the island is at", at)
	}
	var chart Answer
	if problem := p.use(t, guest, "see_map", MapInput{}, &chart); problem != "" || strings.Contains(chart.Text, "泡泡島") {
		t.Error(problem, chart.Text)
	}
	for _, tool := range []string{"try_avatar", "submit_avatar", "read_spec", "read_ranking", "join_game"} {
		input := map[string]string{"game": "armies"}
		if strings.HasSuffix(tool, "_avatar") {
			input["source"] = lastLegal
		}
		if tool == "submit_avatar" {
			input["style"] = "測試"
		}
		if problem := p.use(t, guest, tool, input, nil); !strings.Contains(problem, "no_game") {
			t.Errorf("%s for armies: %q", tool, problem)
		}
	}
}
