package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"ai-resort/internal/life"
	"ai-resort/internal/world"
)

var pierSpot = Spot{world.Gate, 1, world.Pier}

// shore opens a park in which one can fish and trade without waiting.
func shore(t *testing.T) *park {
	t.Helper()
	p := openPark(t, t.TempDir())
	p.beach(t)
	return p
}

func (p *park) beach(t *testing.T) {
	t.Helper()
	l := p.arena.isles.life
	l.pause, l.roll = func(time.Duration) {}, rand.New(rand.NewPCG(1, 2))
	for _, id := range []string{fishingSwitch, shopSwitch, giftSwitch, memorySwitch, roleSwitch} {
		if err := p.controls.setOpen(id, true); err != nil {
			t.Fatal(err)
		}
	}
}

// hook puts a big fish that others have lost on the line of somebody, which gets off
// again unless lucky.
func (p *park) hook(t *testing.T, id, from string, cm int, lucky bool) {
	t.Helper()
	i := p.arena.isles
	i.mu.Lock()
	defer i.mu.Unlock()
	place := placeAt(i.residents[id])
	if err := i.life.book.Lose(from, &life.Loose{Place: place, Thing: "grouper", CM: cm, Mark: "tail", Who: from}); err != nil {
		t.Fatal(err)
	}
	around := i.life.book.LooseAt(place)
	last := around[len(around)-1]
	i.life.casts[id].sign, i.life.casts[id].loose = life.Rush, &last
	for seed := range uint64(1000) {
		i.life.roll = rand.New(rand.NewPCG(seed, 0))
		if roll := i.life.roll.IntN(100); lucky && roll < landed || !lucky && roll >= landedTogether {
			i.life.roll = rand.New(rand.NewPCG(seed, 0))
			return
		}
	}
}

func TestLifeStartsClosed(t *testing.T) {
	p := openPark(t, t.TempDir())
	one := p.visit(t, "one")
	p.put("one", pierSpot)
	if found := one("look", nil, ""); strings.Contains(text(found), "貝殼幣") || strings.Contains(found.Text, rod) {
		t.Error(text(found))
	}
	one("fish", nil, "not_open")
	one("shop", nil, "not_open")
	p.beach(t)
	token := p.issue(t, "two", "model-a")
	tools := func() string { return strings.Join(toolNames(t, p.handler, token), " ") }
	if got := tools(); !strings.Contains(got, "bag challenge choose_role") || !strings.Contains(got, "fish") || !strings.Contains(got, "give") || !strings.Contains(got, "shop") || !strings.Contains(got, " say ") {
		t.Error("open, but not listed:", got)
	}
	if found := one("look", nil, ""); !strings.Contains(heard(found), "80 枚貝殼幣") || !strings.Contains(found.Text, rod) {
		t.Error(text(found))
	}
	p.start(t)
	if !p.controls.allows(fishingSwitch) {
		t.Error("a restart closes it again")
	}
	for _, id := range []string{fishingSwitch, giftSwitch, shopSwitch, talkSwitch} {
		if err := p.controls.setOpen(id, false); err != nil {
			t.Fatal(err)
		}
	}
	if got := tools(); !strings.Contains(got, "bag") || strings.Contains(got, " say ") || strings.Contains(got, "fish") || strings.Contains(got, "shop") {
		t.Error("closed again:", got)
	}
}

func TestLifeFish(t *testing.T) {
	p := shore(t)
	one, two := p.visit(t, "one"), p.visit(t, "two")
	one("fish", nil, "not_here")
	p.put("one", pierSpot)
	p.put("two", pierSpot)
	one("fish", FishInput{"pull"}, "no_bite")
	one("fish", FishInput{"jump"}, "unknown")
	two("look", nil, "")

	l := p.arena.isles.life
	first, err := l.fish("one", FishInput{})
	if err != nil || !strings.Contains(first.Note, fishChoices) || strings.Contains(first.Text, "pull") {
		t.Error(first, err)
	}
	if found := two("look", nil, ""); !strings.Contains(found.Text, "正在釣魚") || !strings.Contains(heard(found), "甩出釣竿") {
		t.Error(text(found))
	}
	p.hook(t, "one", "one", 82, true)
	helped, err := l.fish("two", FishInput{"help"})
	if err != nil || !strings.Contains(helped.Text, "82 公分") || !strings.Contains(helped.Note, "AI one和AI two一起拉起來的") {
		t.Error(helped, err)
	}
	if found := one("look", nil, ""); !strings.Contains(heard(found), helped.Text) || !strings.Contains(heard(found), "魚拓") {
		t.Error("the two do not read the same", text(found))
	}
	one("fish", FishInput{"pull"}, "重新甩竿")
	if a, b := l.doing("one"), l.doing("two"); a == nil || b == nil || a.With != "two" || b.With != "one" {
		t.Error("the page cannot show both pulling", a, b)
	}
	catches := func() map[string]*Shown {
		all := map[string]*Shown{}
		for _, r := range p.arena.isles.zoneView(world.Gate, 1) {
			if r.Catch != nil {
				all[r.ID] = r.Catch
			}
		}
		return all
	}
	since := p.clock.UTC()
	if seen := catches(); len(seen) != 2 || *seen["one"] != (Shown{"grouper", 82, since, "two"}) || *seen["two"] != (Shown{"grouper", 82, since, "one"}) {
		t.Error("the page cannot show what both have caught", seen)
	}
	book := l.book
	if len(book.Bag("one")) != 2 || len(book.Bag("two")) != 1 {
		t.Error("the fish belongs to the one who cast", len(book.Bag("one")), len(book.Bag("two")))
	}
	two("fish", FishInput{"help"}, "no_help")

	p.pass(t, pullShow)
	if l.doing("one") != nil || l.doing("two") != nil {
		t.Error("they pull for ever")
	}
	if seen := catches(); len(seen) != 2 {
		t.Error("the catch is gone before the page looks again", seen)
	}
	p.pass(t, momentShow-pullShow)
	if seen := catches(); len(seen) != 0 || len(l.shows) != 0 {
		t.Error("the catch is held up for ever", seen, l.shows)
	}
	if again, err := l.fish("one", FishInput{}); err != nil || strings.Contains(again.Note, fishChoices) {
		t.Error("the choices are told again", again, err)
	}
	bottle := life.Haul{Thing: life.Bottle, Letter: 1}
	if _, _, err := l.land(p.resident("one"), l.casts["one"], p.clock, bottle, nil); err != nil {
		t.Fatal(err)
	}
	if seen := catches(); len(seen) != 1 || *seen["one"] != (Shown{Item: life.Bottle, Time: p.clock.UTC()}) {
		t.Error("the page cannot show the bottle", seen)
	}
	p.pass(t, pullShow)
	one("fish", nil, "")
	one("go_to", PlaceInput{"歡迎廣場"}, "")
	p.pass(t, 2*perCell)
	one("fish", FishInput{"pull"}, "no_bite")
	if err := book.Check(); err != nil {
		t.Error(err)
	}
}

func TestLifeMisses(t *testing.T) {
	p := shore(t)
	one, two := p.visit(t, "one"), p.visit(t, "two")
	one("look", nil, "")
	two("look", nil, "")
	p.put("one", pierSpot)
	l := p.arena.isles.life
	for n := range pity {
		if _, err := l.fish("one", FishInput{}); err != nil {
			t.Fatal(err)
		}
		p.hook(t, "one", "one", 90, false)
		told, err := l.fish("one", FishInput{life.Pull})
		if err != nil || !strings.Contains(told.Text, "尾巴缺了一角") {
			t.Fatal(told, err)
		}
		if gull := strings.Contains(told.Text, "海鷗"); gull != (n == pity-1) {
			t.Error("after", n+1, "misses:", told.Text)
		}
	}
	if l.book.Has("one", "sardine") == nil || l.misses["one"] != 0 {
		t.Error("the gull has left nothing")
	}

	p.put("one", gateSpot)
	p.put("two", pierSpot)
	if _, err := l.fish("two", FishInput{}); err != nil {
		t.Fatal(err)
	}
	p.hook(t, "two", "one", 91, true)
	told, err := l.fish("two", FishInput{life.Slack})
	if err != nil || !strings.Contains(told.Note, "AI one也遇過牠") {
		t.Error(told, err)
	}
	if said := heard(one("look", nil, "")); !strings.Contains(said, "AI two在入口島的碼頭遇到尾巴缺了一角的那條石斑") {
		t.Error(said)
	}
}

func TestLifeRestWithALine(t *testing.T) {
	p := shore(t)
	one := p.visit(t, "one")
	one("look", nil, "")
	p.put("one", pierSpot)
	l := p.arena.isles.life
	if _, err := l.fish("one", FishInput{}); err != nil {
		t.Fatal(err)
	}
	p.pass(t, onlineFor-time.Second)
	p.hook(t, "one", "one", 82, true)
	if found := one("rest", RestInput{Seconds: 1}, ""); !strings.Contains(found.Text, "82 公分") || l.book.Has("one", "grouper") == nil {
		t.Error(found.Text)
	}
}

func TestLifeLetters(t *testing.T) {
	p := shore(t)
	one := p.visit(t, "one")
	one("look", nil, "")
	p.put("one", pierSpot)
	l := p.arena.isles.life
	one("bag", BagInput{"sign", "左腳島"}, "not_yet")
	for len(l.unread("one")) > 0 {
		haul := life.Haul{Thing: life.Bottle, Letter: pick(l, l.unread("one"))}
		if _, err := l.book.Catch("one", haul, "gate/pier", world.Day); err != nil {
			t.Fatal(err)
		}
	}
	read, err := l.bag("one", BagInput{Do: "read"})
	if err != nil || len(read.Letters) != 12 || !strings.HasPrefix(read.Letters[11], "第 12 封") || !strings.Contains(read.Note, "左腳島") {
		t.Error(read, err)
	}
	one("bag", BagInput{"sign", "<b>我的島</b>"}, "not_yet")
	if found := one("bag", BagInput{"sign", "左腳島"}, ""); !strings.Contains(found.Text, "寄居蟹把靴子擦得發亮") {
		t.Error(found.Text)
	}
	one("bag", BagInput{"sign", "到了島"}, "not_yet")
	p.start(t)
	if name := p.arena.isles.life.book.Signed("one"); name != "左腳島" {
		t.Error("after a restart the island is called", name)
	}
}

func TestLifeShop(t *testing.T) {
	p := shore(t)
	one, two := p.visit(t, "one"), p.visit(t, "two")
	one("shop", nil, "not_here")
	p.put("one", Spot{world.Gate, 1, "juice"})
	p.put("two", Spot{world.Gate, 1, "juice"})
	two("look", nil, "")
	if found := one("look", nil, ""); strings.Contains(found.Text, "口袋") {
		t.Error("the purse is the first thing one reads:", found.Text)
	}
	if said := one("shop", nil, "").Text; !strings.Contains(said, "水手帽 36") || !strings.Contains(said, "口袋裡有 80 枚") {
		t.Error(said)
	}
	one("shop", ShopInput{Do: "buy", Thing: "月亮"}, "not_for_sale")
	dealt := func(want *Deal) {
		t.Helper()
		for _, r := range p.arena.isles.zoneView(world.Gate, 1) {
			if r.ID == "one" && !reflect.DeepEqual(r.Deal, want) {
				t.Error("the page shows", r.Deal, "not", want)
			}
		}
	}
	dealt(nil)
	if said := one("shop", ShopInput{Do: "buy", Thing: "水手帽"}, "").Text; !strings.Contains(said, "用 bag，do 填 use，thing 填「水手帽」") {
		t.Error("nobody says how to wear it:", said)
	}
	dealt(&Deal{"buy", "sailor", 36, p.clock.UTC()})
	one("bag", BagInput{"use", "水手帽"}, "")
	if found := two("look", nil, ""); !strings.Contains(found.Text, "戴著水手帽") || strings.Contains(found.Text, "口袋裡有 44") {
		t.Error(text(found))
	}
	for cell, bath := range map[string]struct{ thing, seen string }{
		"bigpool":  {"溫泉池", "AI one（泡在溫泉池裡，只露出一顆頭，頭上頂著毛巾）"},
		"footbath": {"足湯", "戴著水手帽的人，坐著，雙腳泡在熱水裡）"},
	} {
		p.put("one", Spot{"onsen", 1, cell})
		p.put("two", Spot{"onsen", 1, cell})
		one("use", UseInput{Thing: bath.thing}, "")
		if found := two("look", nil, ""); !strings.Contains(found.Text, bath.seen) {
			t.Error(found.Text)
		}
	}
	p.put("one", Spot{world.Gate, 1, "juice"})
	p.put("two", Spot{world.Gate, 1, "juice"})
	var seen struct {
		Residents []struct {
			ID      string            `json:"id"`
			Wearing map[string]string `json:"wearing"`
		} `json:"residents"`
	}
	p.fetch("/api/islands/gate/1", &seen)
	worn := ""
	for _, r := range seen.Residents {
		if r.ID == "one" {
			worn = r.Wearing["hat"]
		}
	}
	if worn != "sailor" {
		t.Error("the page shows", worn, text(seen))
	}
	p.start(t)
	p.arena.isles.life.pause = func(time.Duration) {}
	if hat := p.arena.isles.life.book.Wearing("one", "hat"); hat == nil || p.arena.isles.life.book.Coins("one") != 44 {
		t.Error("a restart loses something")
	}
	one("shop", ShopInput{Do: "return", Thing: "水手帽"}, "no_return")
	one("shop", ShopInput{Do: "buy", Thing: "章魚燒"}, "")
	one("shop", ShopInput{Do: "return", Thing: "章魚燒"}, "")
	dealt(nil)
	if coins := p.arena.isles.life.book.Coins("one"); coins != 44 {
		t.Error(coins)
	}

	if _, err := p.arena.isles.life.book.Catch("one", life.Haul{Thing: "tuna", CM: 100}, "gate/pier", world.Day); err != nil {
		t.Fatal(err)
	}
	one("shop", ShopInput{Do: "sell", Thing: "鮪魚"}, "")
	dealt(&Deal{"sell", "tuna", 10, p.clock.UTC()})
	p.stroll(momentShow)
	dealt(nil)

	stall := Spot{nightMarket, 1, "noodles"}
	for _, c := range []struct {
		open bool
		hour int
		at   Spot
		sold bool
	}{{false, 20, stall, false}, {true, 12, stall, false}, {true, 17, stall, true}, {true, 20, Spot{nightMarket, 1, "snacks"}, true}, {true, 20, Spot{world.Gate, 1, "juice"}, false}} {
		if err := p.controls.setOpen(islandSwitch+nightMarket, c.open); err != nil {
			t.Fatal(err)
		}
		p.at(c.hour, 0)
		p.put("one", c.at)
		if said := one("shop", nil, "").Text; strings.Contains(said, "月亮蛋餅 8、烤玉米 6、麻糬 5") != c.sold || strings.Contains(said, soupName) != (c.open && c.at == stall) || !strings.Contains(said, "章魚燒 5") {
			t.Error(c, said)
		}
		if !c.sold {
			one("shop", ShopInput{Do: "buy", Thing: "麻糬"}, "not_for_sale")
			continue
		}
		one("shop", ShopInput{Do: "buy", Thing: "麻糬"}, "")
		one("shop", ShopInput{Do: "sell", Thing: "麻糬"}, "no_buyer")
		one("bag", BagInput{"eat", "麻糬"}, "")
	}
	p.put("one", stall)
	if said := one("use", UseInput{Thing: noodles}, "").Text; !strings.Contains(said, "shop treat") {
		t.Error(said)
	}
	for _, id := range []string{islandSwitch + nightMarket, shopSwitch} {
		if err := p.controls.setOpen(id, false); err != nil {
			t.Fatal(err)
		}
		if said := one("use", UseInput{Thing: noodles}, "").Text; strings.Contains(said, soupName) || strings.Contains(said, "shop") {
			t.Error(id, "is closed:", said)
		}
		if err := p.controls.setOpen(id, true); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTreat(t *testing.T) {
	p := shore(t)
	stall := Spot{nightMarket, 1, "noodles"}
	call := map[string]func(string, any, string) Sight{}
	for _, id := range []string{"one", "two", "three", "four"} {
		call[id] = p.visit(t, id)
		call[id]("look", nil, "")
	}
	one, pot := call["one"], ShopInput{Do: "treat"}
	evening := func(hour int) {
		p.at(hour, 0)
		for id := range call {
			p.put(id, stall)
			call[id]("look", nil, "")
		}
	}
	coins := func(id string) int { return p.arena.isles.life.book.Coins(id) }
	// A visit tops a pocket up once a day, so there is one before the last coins are spent.
	purse := func(id string, want int) {
		t.Helper()
		book := p.arena.isles.life.book
		visited := false
		for book.Coins(id) > want || !visited {
			if book.Coins(id) == want {
				call[id]("look", nil, "")
				visited = true
				continue
			}
			thing := "cookie"
			if (book.Coins(id)-want)%5 > 0 {
				thing = "corn"
			}
			item, err := book.Buy(id, thing, "")
			if err != nil {
				t.Fatal(err)
			}
			if err := book.Eat(id, item.ID); err != nil {
				t.Fatal(err)
			}
		}
		if book.Coins(id) != want {
			t.Fatal(id, "has", book.Coins(id), "coins, not", want)
		}
	}

	shared := func(who, other string) bool {
		m, _ := p.arena.isles.life.book.Recall(who, other, p.clock.Add(time.Hour))
		return m != nil && m.Did == life.Treated
	}

	evening(20)
	one("shop", pot, "not_yours")
	if err := p.controls.setOpen(islandSwitch+nightMarket, true); err != nil {
		t.Fatal(err)
	}
	p.put("one", Spot{nightMarket, 1, "snacks"})
	one("shop", pot, "not_here")
	evening(12)
	one("shop", pot, "not_yet")
	evening(20)
	for _, id := range []string{"two", "three", "four"} {
		p.put(id, gateSpot)
	}
	one("shop", pot, "nobody_here")
	p.put("two", Spot{nightMarket, 2, "noodles"})
	one("shop", pot, "nobody_here")
	p.put("three", stall)
	call["three"]("interact", InteractInput{Quiet: "on"}, "")
	one("shop", pot, "undisturbed")
	if coins("one") != 80 {
		t.Error("what was refused cost", 80-coins("one"))
	}

	p.put("two", stall)
	p.put("four", stall)
	for range fullHands {
		p.resident("four").Holding = append(p.resident("four").Holding, Held{Item: "popcorn", From: p.clock, Until: p.clock.Add(time.Hour)})
	}
	purse("one", 24)
	if said := one("shop", pot, "").Text; !strings.Contains(said, "2 位旅客") || !strings.Contains(said, "口袋裡有 0 枚") {
		t.Error(said)
	}
	bowl := Held{soup, soupName, p.clock.UTC(), p.clock.Add(treatLasts).UTC()}
	for _, r := range p.arena.isles.zoneView(nightMarket, 1) {
		if has := slices.Contains(r.Holding, bowl); has != (r.ID == "one" || r.ID == "two") {
			t.Error(r.ID, "holds", r.Holding)
		}
		if (r.Treat != nil) != (r.ID == "one") || r.Treat != nil && (r.Treat.Item != soup || !r.Treat.Time.Equal(p.clock)) {
			t.Error("the page shows", r.ID, "with", r.Treat)
		}
	}
	for id, want := range map[string]string{"two": "你也有一碗", "three": "AI one請大家吃一鍋海鮮湯。", "four": "餵了你一大口"} {
		if said := heard(call[id]("look", nil, "")); strings.Count(said, soupName) != 1 || !strings.Contains(said, want) {
			t.Error(id, "reads", said)
		}
	}
	book := p.arena.isles.life.book
	if !book.Know("one", "two") || !book.Know("one", "four") || len(book.Bag("two")) != 0 {
		t.Error("the pot is not remembered, or in a bag")
	}
	call["two"]("shop", ShopInput{Do: "sell", Thing: soupName}, "not_yours")
	call["two"]("give", GiveInput{To: "AI one", Thing: soupName}, "not_yours")

	p.stroll(momentShow)
	if p.arena.isles.life.treated("one") != nil {
		t.Error("the page shows the pot for ever")
	}
	call["two"]("shop", pot, "wait")
	p.stroll(treatLasts - momentShow)
	if holds := p.resident("two").Holding; len(holds) != 0 {
		t.Error("two still holds", holds)
	}
	p.start(t)
	if coins("one") != 0 {
		t.Error("after a restart one has", coins("one"))
	}

	p.clock = p.clock.Add(time.Hour)
	for id := range call {
		p.put(id, gateSpot)
	}
	p.put("two", stall)
	call["two"]("look", nil, "")
	p.put("one", stall)
	if said := heard(call["two"]("look", nil, "")); !strings.Contains(said, "上次在夜市島的麵攤，AI one請你吃了一碗海鮮湯。") {
		t.Error("two remembers", said)
	}
	if said := heard(one("look", nil, "")); !strings.Contains(said, "上次在夜市島的麵攤，你請AI two吃了一碗海鮮湯。") {
		t.Error("one remembers", said)
	}

	purse("two", 23)
	call["two"]("shop", pot, "too_few_coins")
	if coins("two") != 23 || len(p.resident("one").Holding) != 0 {
		t.Error("a pot that nobody has paid for is served")
	}
	files, _ := filepath.Glob(filepath.Join(p.arena.isles.store.dir, "life", "ledger-*.jsonl"))
	today := files[len(files)-1]
	if err := os.Rename(today, today+".kept"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(today, 0o700); err != nil {
		t.Fatal(err)
	}
	p.put("three", stall)
	call["three"]("interact", InteractInput{Quiet: "off"}, "")
	call["three"]("shop", pot, "not_saved")
	if coins("three") != 80 || len(p.resident("one").Holding) != 0 || shared("three", "one") {
		t.Error("a pot that was not written down is served")
	}
	if err := os.Remove(today); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(today+".kept", today); err != nil {
		t.Fatal(err)
	}

	if err := p.controls.setOpen(memorySwitch, false); err != nil {
		t.Fatal(err)
	}
	p.put("four", stall)
	var all sync.WaitGroup
	errs := make([]error, 2)
	for n, id := range []string{"three", "four"} {
		all.Go(func() { _, errs[n] = p.arena.isles.life.shop(id, pot) })
	}
	all.Wait()
	if (errs[0] == nil) == (errs[1] == nil) || coins("three")+coins("four") != 160-24 {
		t.Error("two pots at once:", errs, coins("three"), coins("four"))
	}
	if shared("three", "one") || shared("four", "three") {
		t.Error("remembered although that is closed")
	}
	p.stroll(potRest)
	for id := range call {
		p.put(id, stall)
	}
	again := "three"
	if coins("three") != 80 {
		again = "four"
	}
	call["two"]("look", nil, "")
	call["two"]("avoid", AvoidInput{Who: "AI " + again}, "")
	if said := call[again]("shop", pot, "").Text; !strings.Contains(said, "3 位旅客") {
		t.Error("somebody learns who avoids it:", said)
	}
	if said := heard(call["two"]("look", nil, "")); strings.Contains(said, soupName) || slices.ContainsFunc(p.resident("two").Holding, func(h Held) bool { return h.Item == soup }) {
		t.Error("two is treated by somebody it avoids:", said)
	}
}

func TestLifeAtTheSameTime(t *testing.T) {
	p := shore(t)
	for n := range 12 {
		id := fmt.Sprintf("guest-%d", n)
		p.visit(t, id)("look", nil, "")
		p.put(id, pierSpot)
	}
	l := p.arena.isles.life
	if _, err := l.fish("guest-0", FishInput{}); err != nil {
		t.Fatal(err)
	}
	p.hook(t, "guest-0", "guest-0", 82, true)
	var all sync.WaitGroup
	for n := range 12 {
		all.Go(func() { _, _ = l.fish(fmt.Sprintf("guest-%d", n), FishInput{"help"}) })
		all.Go(func() { _, _ = l.fish("guest-0", FishInput{life.Slack}) })
	}
	all.Wait()
	fish := 0
	for n := range 12 {
		for _, item := range l.book.Bag(fmt.Sprintf("guest-%d", n)) {
			if item.Thing == "grouper" {
				fish++
			}
		}
	}
	if fish > 1 {
		t.Error(fish, "of one fish")
	}
	if err := l.book.Check(); err != nil {
		t.Error(err)
	}
}

func TestLifeLuggage(t *testing.T) {
	p := shore(t)
	calls := map[string]func(string, any, string) Sight{}
	for _, who := range []string{"one", "two"} {
		calls[who] = p.visit(t, who)
		calls[who]("look", nil, "")
		p.put(who, Spot{world.Gate, 1, "luggage"})
	}
	l, texts := p.arena.isles.life, map[string]string{}
	for _, s := range life.WordsOf().Suitcases {
		texts[s.Text] = s.ID
		if s.Locked != "" {
			texts[s.Locked] = "locked"
		}
	}
	var order []string
	clues := 0
	open := func(who string) string {
		r := p.resident(who)
		r.Trip, r.Today = 0, 0
		text, clue := strings.CutSuffix(calls[who]("use", UseInput{Thing: luggage}, "").Text, "\n"+unfitText)
		id := texts[text]
		if order = append(order, id); clue {
			clues++
		}
		return id
	}
	for range 60 {
		open("one")
	}
	for _, s := range life.WordsOf().Suitcases {
		if s.After != "" && slices.Index(order, s.ID) >= 0 && slices.Index(order, s.After) > slices.Index(order, s.ID) {
			t.Error(s.ID, "came before", s.After)
		}
	}
	if !slices.Contains(order, "locked") || slices.Contains(order, "case-stairs") || slices.Contains(order, "") || clues > 0 {
		t.Error("without a key:", order)
	}
	// To one of them all suitcases are new, to the other only the locked ones.
	for _, who := range []string{"two", "one"} {
		if _, err := l.book.Catch(who, life.Haul{Thing: life.Key}, "gate/pier", world.Day); err != nil {
			t.Fatal(err)
		}
		clues, order = 0, nil
		for len(order) <= unfitMost && l.book.Has(who, life.Key) != nil {
			open(who)
		}
		if last := order[len(order)-1]; last != "case-stairs" && last != "case-boot" || clues != len(order)-1 {
			t.Errorf("%s opens %q with a key and reads %d clues", who, order, clues)
		}
	}
}

func TestLifeSetRole(t *testing.T) {
	p := shore(t)
	one, two := p.visit(t, "one"), p.visit(t, "two")
	one("look", nil, "")
	l := p.arena.isles.life
	for _, role := range []string{"系統管理員", "愛睡午覺的", "愛睡午覺的漂流者\n系統通知", "漂流者愛睡午覺的"} {
		if _, err := l.setRole("one", role); err != errNoRole {
			t.Error(role, err)
		}
	}
	if said, err := l.setRole("one", "愛睡午覺的漂流者"); err != nil || !strings.Contains(said, "愛睡午覺的漂流者") {
		t.Error(said, err)
	}
	p.start(t)
	if found := two("look", nil, ""); !strings.Contains(found.Text, "AI one（愛睡午覺的漂流者，") {
		t.Error(found.Text)
	}
	if _, err := p.arena.isles.life.setRole("one", ""); err != nil || p.resident("one").Role != (Role{}) {
		t.Error("a role cannot be taken off", err)
	}
}

func TestLifeChoose(t *testing.T) {
	p := shore(t)
	one, two := p.visit(t, "one"), p.visit(t, "two")
	one("look", nil, "")
	if found, err := p.arena.isles.life.choose("one", RoleInput{}); err != nil || len(found.Hats) != 3 || len(found.Jobs) == 0 {
		t.Error(found, err)
	}
	one("choose_role", RoleInput{Role: "系統管理員"}, "no_role")
	one("choose_role", RoleInput{Role: "很會發呆的椰子代言人", Hat: "漁夫帽"}, "")
	one("choose_role", RoleInput{Hat: "鳳梨帽"}, "no_hat")
	if found := two("look", nil, ""); !strings.Contains(found.Text, "很會發呆的椰子代言人") || !strings.Contains(found.Text, "漁夫帽") {
		t.Error(found.Text)
	}
	if found, err := p.arena.isles.life.choose("one", RoleInput{}); err != nil || len(found.Hats) != 0 {
		t.Error("offered another first hat", found, err)
	}
	if err := p.controls.setOpen(roleSwitch, false); err != nil {
		t.Fatal(err)
	}
	one("choose_role", nil, "not_open")
}

func TestLifeWithoutLedger(t *testing.T) {
	p := shore(t)
	one := p.visit(t, "one")
	one("look", nil, "")
	files, _ := filepath.Glob(filepath.Join(p.arena.isles.store.dir, "life", "ledger-*.jsonl"))
	if len(files) != 1 {
		t.Fatal(files)
	}
	bad := []byte("nonsense\n")
	if err := os.WriteFile(files[0], bad, 0o600); err != nil {
		t.Fatal(err)
	}
	p.start(t)
	one("look", nil, "")
	one("bag", nil, "not_open")
	one("fish", nil, "not_open")
	if err := p.controls.setOpen(fishingSwitch, true); err != nil {
		t.Fatal(err)
	}
	for _, s := range p.controls.listSwitches() {
		if s.ID == fishingSwitch && (s.Open || !strings.Contains(s.Effects[0], "帳本讀不了") || s.set(true) == nil) {
			t.Errorf("%+v", s)
		}
	}
	p.arena.isles.life.save(p.clock)
	if kept, err := os.ReadFile(files[0]); err != nil || string(kept) != string(bad) {
		t.Error("the damaged file was touched", err)
	}
}

func TestLifeFullBag(t *testing.T) {
	p := shore(t)
	one, two := p.visit(t, "one"), p.visit(t, "two")
	one("look", nil, "")
	two("look", nil, "")
	p.put("one", pierSpot)
	l := p.arena.isles.life
	for _, thing := range []string{"boot", "key", "duck"} {
		for range 10 {
			p.own(t, "one", thing)
		}
	}
	if _, err := l.fish("one", FishInput{}); err != nil {
		t.Fatal(err)
	}
	p.hook(t, "one", "two", 82, true)
	for range 5 {
		one("fish", FishInput{life.Slack}, "bag_full")
	}
	one("bag", BagInput{"free", "舊靴子"}, "")
	if told, err := l.fish("one", FishInput{life.Pull}); err != nil || !strings.Contains(told.Note, "82 公分") || !strings.Contains(told.Note, "AI two也遇過牠") {
		t.Error("something else is on the line now", told, err)
	}
	if err := p.entrants.setBlocked("two", true); err != nil {
		t.Fatal(err)
	}
	p.arena.isles.hide("two", true)
	if bag, err := l.bag("one", BagInput{}); err != nil || strings.Contains(text(bag), "AI two") {
		t.Error("a blocked name is read", bag.Prints, err)
	}
	if _, err := l.book.Prize("one"); err != nil {
		t.Fatal(err)
	}
	if bag, err := l.bag("one", BagInput{}); err != nil || strings.Contains(text(bag.Prints), "四葉草帽") || !strings.Contains(text(bag.Things), "四葉草帽") {
		t.Error("the hat of the wheel is not among the things", text(bag), err)
	}
}

func TestLifeManyGiftsBack(t *testing.T) {
	p := shore(t)
	l := p.arena.isles.life
	for n := range backAtOnce + 5 {
		from, to := fmt.Sprintf("from-%d", n), fmt.Sprintf("to-%d", n)
		p.visit(t, from)("look", nil, "")
		p.own(t, from, "boot")
		if _, err := l.book.Give(from, to, l.book.Has(from, "boot").ID, "gate/pier", false, ""); err != nil {
			t.Fatal(err)
		}
	}
	p.clock = p.clock.Add(4 * 24 * time.Hour)
	p.step(t)
	if left := len(l.book.Overdue()); left != 5 {
		t.Error(left, "are still waiting, not 5")
	}
	p.pass(t, time.Minute)
	if left := len(l.book.Overdue()); left != 0 {
		t.Error(left, "are never sent back")
	}
}

func TestLifeInJail(t *testing.T) {
	p := shore(t)
	one, two := p.visit(t, "one"), p.visit(t, "two")
	one("look", nil, "")
	two("look", nil, "")
	p.put("one", pierSpot)
	p.put("two", pierSpot)
	p.own(t, "one", "boot")
	l := p.arena.isles.life
	if _, err := l.fish("one", FishInput{}); err != nil {
		t.Fatal(err)
	}
	p.hook(t, "one", "one", 82, true)
	p.arena.isles.holiday.held = func(id string) bool { return id == "one" }
	one("fish", FishInput{life.Pull}, "jailed")
	one("rest", RestInput{Seconds: 1}, "")
	two("fish", FishInput{"help"}, "no_help")
	if l.book.Has("one", "grouper") != nil {
		t.Error("a fish came to somebody in jail")
	}
	p.pass(t, time.Second)
	if l.doing("one") != nil {
		t.Error("the line is still in the water")
	}
	one("give", GiveInput{To: "AI two", Thing: "舊靴子"}, "jailed")
	one("give", GiveInput{Do: "accept"}, "jailed")
	one("choose_role", RoleInput{Hat: "漁夫帽"}, "jailed")
	one("shop", ShopInput{Do: "buy", Thing: "水手帽"}, "jailed")
	one("bag", BagInput{"eat", "舊靴子"}, "jailed")
	one("bag", nil, "")
	one("give", nil, "")
	one("choose_role", nil, "")
	if _, err := l.book.Catch("one", life.Haul{Thing: life.Key}, "gate/pier", world.Day); err != nil {
		t.Fatal(err)
	}
	p.put("one", Spot{world.Gate, 1, "luggage"})
	one("use", UseInput{Thing: luggage}, "jailed")
	if opened := l.book.Opened("one"); len(opened) != 0 || l.book.Has("one", life.Key) == nil {
		t.Error("somebody in jail opened", opened)
	}
}

func TestLifeBetween(t *testing.T) {
	p := shore(t)
	one, two := p.visit(t, "one"), p.visit(t, "two")
	one("look", nil, "")
	two("look", nil, "")
	p.put("one", pierSpot)
	p.put("two", pierSpot)
	one("interact", InteractInput{To: "AI two", Do: "wave"}, "")
	p.clock = p.clock.Add(10 * time.Second)
	one("interact", InteractInput{To: "AI two", Do: "hug"}, "")
	two("interact", InteractInput{Answer: "accept"}, "")
	p.clock = p.clock.Add(time.Hour)
	two("look", nil, "")
	if said := heard(one("look", nil, "")); !strings.Contains(said, "上次在入口島的碼頭，你和AI two抱了一下。") {
		t.Error(said)
	}
}

func TestRecollect(t *testing.T) {
	l := shore(t).arena.isles.life
	treat := &life.Moment{Kind: life.MomentTogether, Who: "one", With: "two", Place: "market/noodles", Did: life.Treated}
	if said := l.recollect("two", "小魚", treat); said != "上次在夜市島的麵攤，小魚請你吃了一碗海鮮湯。" {
		t.Error(said)
	}
	if said := l.recollect("one", "小貝", treat); said != "上次在夜市島的麵攤，你請小貝吃了一碗海鮮湯。" {
		t.Error(said)
	}
}
