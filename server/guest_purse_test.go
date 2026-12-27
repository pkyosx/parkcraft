package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/life"
	"ai-resort/internal/world"
)

type outside struct {
	*park
	l   *Life
	ids map[string]string
}

// comers are guests who stand at the pier: a, b and c from one network, d from another.
func comers(t *testing.T, c *console) outside {
	t.Helper()
	p := c.park
	p.beach(t)
	p.guestsOn(t)
	o := outside{p, p.arena.isles.life, map[string]string{}}
	for _, name := range []string{"a", "b", "c", "d"} {
		network := "203.0.113.1"
		if name == "d" {
			network = "203.0.113.2"
		}
		_, welcome := p.asksIn(network)
		p.through(t, welcome.Token)
		o.ids[name] = p.entrants.owner(welcome.Token)
		p.put(o.ids[name], pierSpot)
	}
	return o
}

func (o outside) set(t *testing.T, id string, n int) {
	t.Helper()
	if _, err := o.controls.put("Alice", id, n); err != nil {
		t.Fatal(err)
	}
}

func (o outside) resident(name string) *Resident { return o.arena.isles.residents[o.ids[name]] }

func (o outside) expect(t *testing.T, what string, err error, want string) {
	t.Helper()
	if (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), want) {
		t.Errorf("%s: %v, not %q", what, err, want)
	}
}

func (o outside) jail(t *testing.T, c *console, name string) {
	t.Helper()
	fileCase(t, c, theft(o.ids[name]))
	if !o.arena.isles.holiday.held(o.ids[name]) {
		t.Fatal("not in jail:", name)
	}
}

func TestLifeMayEarn(t *testing.T) {
	c := openDesk(t)
	o := comers(t, c)
	arrive := func(name string, coins int) {
		t.Helper()
		o.l.arrive(o.resident(name))
		if got := o.l.book.Coins(o.ids[name]); got != coins {
			t.Errorf("%s has %d coins, not %d", name, got, coins)
		}
	}
	arrive("a", 0)
	o.expect(t, "while the switch is closed", o.l.mayEarn(o.resident("a"), 1), "guest_only")
	c.act(t, "switches/"+guestPurseSwitch+"/open", "", 200)
	arrive("a", 80)
	arrive("b", 20)
	arrive("c", 0)
	o.expect(t, "a third one of a network", o.l.mayEarn(o.resident("c"), 1), errGuestPaid.Error())
	o.expect(t, "one that was paid before", o.l.mayEarn(o.resident("a"), 1), "")
	arrive("d", 80)
	o.set(t, settingGuestCoins, 181)
	o.expect(t, "the last coin for guests", o.l.mayEarn(o.resident("d"), 1), "")
	o.expect(t, "one coin more", o.l.mayEarn(o.resident("d"), 2), errGuestPaid.Error())
	p := o.park
	p.visit(t, "own")("look", nil, "")
	if o.l.book.Coins("own") != 80 {
		t.Error("the limits of guests hold back our own")
	}
	o.set(t, settingGuestCoins, 4000)
	p.clock = p.clock.AddDate(0, 0, 1)
	arrive("c", 20)
	o.jail(t, c, "d")
	o.expect(t, "in jail", o.l.mayEarn(o.resident("d"), 1), errGuestPaid.Error())
}

func TestLifeMaySwap(t *testing.T) {
	c := openDesk(t)
	o := comers(t, c)
	give := func(from, to, want string) {
		t.Helper()
		o.own(t, o.ids[from], "boot")
		who, _ := o.entrants.get(o.ids[to])
		_, _, err := o.l.handOver(o.resident(from), GiveInput{To: who.Name, Thing: "舊靴子"})
		o.expect(t, from+" to "+to, err, want)
	}
	give("a", "d", "guest_no_gifts")
	c.act(t, "switches/"+guestPurseSwitch+"/open", "", 200)
	give("a", "b", "")
	give("a", "d", "")
	o.own(t, o.ids["b"], "boot")
	if _, _, err := o.l.handOver(o.resident("b"), GiveInput{To: life.Next, Thing: "舊靴子"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := o.l.unwrap(o.resident("c")); err != nil {
		t.Fatal(err)
	}
	give("c", "a", errGuestGave.Error())
	give("c", "d", "")
	give("d", "c", "")
	o.set(t, settingGuestGifts, 5)
	give("d", "a", errGuestGave.Error())
	if err := o.l.mayGive(o.resident("d"), nil); err != errGuestLeft {
		t.Error("to whoever comes next:", err)
	}
	o.jail(t, c, "b")
	if err := o.l.mayGive(o.resident("a"), o.resident("b")); err != errGuestGift {
		t.Error("to somebody in jail:", err)
	}
	p := o.park
	for _, id := range []string{"held", "free"} {
		p.visit(t, id)("look", nil, "")
		p.put(id, pierSpot)
		p.own(t, id, "boot")
	}
	i := p.arena.isles
	if _, err := o.l.book.Leave("held", o.l.book.Bag("held")[0].ID, pierSpot.String(), false, ""); err != nil {
		t.Fatal(err)
	}
	before := len(o.l.lyingFor(i.residents["free"]))
	fileCase(t, c, theft("held"))
	if after := len(o.l.lyingFor(i.residents["free"])); after != before-1 {
		t.Error("what somebody in jail has left can be picked up:", before, after)
	}
	if err := o.l.mayGive(i.residents["free"], i.residents["held"]); err != errGuestGift {
		t.Error("to one of our own in jail:", err)
	}
}

func TestLifeMayPick(t *testing.T) {
	c := openDesk(t)
	o := comers(t, c)
	c.act(t, "switches/"+guestPurseSwitch+"/open", "", 200)
	givers := 0
	pick := func(name, want string) {
		t.Helper()
		givers++
		giver := fmt.Sprintf("giver-%d", givers)
		o.own(t, giver, "boot")
		if _, err := o.l.book.Leave(giver, o.l.book.Bag(giver)[0].ID, pierSpot.String(), false, ""); err != nil {
			t.Fatal(err)
		}
		_, _, err := o.l.unwrap(o.resident(name))
		o.expect(t, name, err, want)
		if err != nil {
			if _, _, err := o.l.book.GiveBack(life.Park, o.l.book.Given(giver)[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	o.set(t, settingGuestPicks, 2)
	o.set(t, settingGuestPicksNear, 3)
	pick("a", "")
	pick("a", "")
	pick("a", errGuestPicks.Error())
	pick("b", "")
	pick("b", errGuestPicks.Error())
	pick("d", "")
	o.set(t, settingGuestPicksAll, 4)
	pick("d", errGuestPicks.Error())
	o.clock = o.clock.AddDate(0, 0, 1)
	pick("a", "")
}

func TestLifeMayTreat(t *testing.T) {
	c := openDesk(t)
	o := comers(t, c)
	p := o.park
	for _, id := range []string{guestPurseSwitch, islandSwitch + nightMarket} {
		if err := p.controls.setOpen(id, true); err != nil {
			t.Fatal(err)
		}
	}
	o.set(t, settingGuestWelcomes, 3)
	o.set(t, settingGuestPaid, 3)
	stall := Spot{nightMarket, 1, "noodles"}
	own := p.visit(t, "own")
	evening := func() {
		p.at(20, 0)
		for _, id := range []string{o.ids["a"], o.ids["b"], o.ids["c"], o.ids["d"], "own"} {
			p.put(id, stall)
			p.arena.isles.life.arrive(p.resident(id))
		}
	}
	// treats has somebody pay for a pot, whatever pot there was before.
	treats := func(id, want string) {
		t.Helper()
		l := p.arena.isles.life
		clear(l.pots)
		for _, r := range p.arena.isles.cells[stall] {
			r.Holding, r.Told = nil, r.Number
		}
		before := l.book.Coins(id)
		_, err := l.shop(id, ShopInput{Do: "treat"})
		o.expect(t, "a pot of "+id, err, want)
		paid, bowls := before-l.book.Coins(id), 0
		for _, r := range p.arena.isles.cells[stall] {
			bowls += len(r.Holding)
		}
		if served := want == ""; served != (paid == life.PotPrice) || served != (bowls > 0) || !served && paid != 0 {
			t.Errorf("a pot of %s, which should answer %q, cost %d and filled %d bowls", id, want, paid, bowls)
		}
	}
	a, b, d := o.ids["a"], o.ids["b"], o.ids["d"]

	evening()
	if said, err := o.l.shop(a, ShopInput{}); err != nil || !strings.Contains(said.Text, "一天最多請 3 次，台灣時間 0 點重新算。（shop treat）") {
		t.Error("a guest reads at the stall:", said.Text, err)
	}
	for range 3 {
		treats(a, "")
	}
	treats(a, "enough_today")
	if said, err := o.l.shop(a, ShopInput{}); err != nil || strings.Contains(said.Text, "shop treat") {
		t.Error("who is done for today reads at the stall:", said.Text, err)
	}
	for range 3 {
		treats("own", "")
	}
	treats("own", "enough_today")

	evening()
	o.set(t, settingGuestPots, 3)
	treats(a, "")
	treats(b, "")
	treats(b, "")
	treats(o.ids["c"], "enough_today")
	treats(d, "")
	treats("own", "")
	p.start(t)
	evening = func() {
		for _, id := range []string{a, b, o.ids["c"], d, "own"} {
			p.put(id, stall)
		}
	}
	evening()
	treats(a, "enough_today")
	treats(d, "")

	p.clock = p.clock.AddDate(0, 0, 1)
	evening()
	p.arena.isles.holiday.state.Park.Quiet = map[string]string{b: world.Date(p.clock)}
	p.arena.isles.apart.Avoided = map[string]map[string]time.Time{d: {a: p.clock}}
	treats(a, "")
	p.clock = p.clock.Add(ownGather)
	for name, want := range map[string]int{"b": 0, "c": 1, "d": 0} {
		_, _, _, called := p.arena.isles.pending(o.ids[name], 0, false, false, true)
		if held := len(p.resident(o.ids[name]).Holding); held != want || called != (want > 0) {
			t.Error(name, "has", held, "bowls, and called back:", called)
		}
	}
	// Outsiders have no sign for the day, only the rest that nobody interrupts. Now b pays.
	resting := o.ids["c"]
	p.resident(resting).Undisturbed = true
	treats(b, "")
	p.clock = p.clock.Add(ownGather)
	_, _, _, called := p.arena.isles.pending(resting, 0, false, false, true)
	if held := len(p.resident(resting).Holding); held != 0 || called {
		t.Error("who rests undisturbed has", held, "bowls, and called back:", called)
	}
	for _, id := range []string{a, d, "own"} {
		p.resident(id).Undisturbed = true
	}
	treats(b, "undisturbed")
	for _, id := range []string{a, resting, d, "own"} {
		p.resident(id).Undisturbed = false
	}

	if err := p.entrants.setMuted(a, true); err != nil {
		t.Fatal(err)
	}
	treats(a, "muted")
	if err := p.entrants.setMuted(a, false); err != nil {
		t.Fatal(err)
	}
	p.resident(a).hidden = true
	treats(a, "muted")
	p.resident(a).hidden = false
	o.set(t, settingGuestPots, 0)
	treats(a, "closed")
	treats("own", "")
	o.set(t, settingPots, 0)
	treats("own", "closed")
	if said := own("shop", ShopInput{}, "").Text; strings.Contains(said, "shop treat") || !strings.Contains(said, "烤玉米") {
		t.Error("one of ours reads at the stall while nobody may treat:", said)
	}
}

func TestLifeSeize(t *testing.T) {
	c := openDesk(t)
	o := comers(t, c)
	c.act(t, "switches/"+guestPurseSwitch+"/open", "", 200)
	o.l.arrive(o.resident("a"))
	o.own(t, o.ids["a"], "boot")
	if err := o.block(o.ids["a"], true, "Alice"); err != nil {
		t.Fatal(err)
	}
	if purse := o.l.purses()[o.ids["a"]]; purse != (Purse{80, 1}) {
		t.Error("stopping somebody has changed what it has:", purse)
	}
	path := "entrants/" + o.ids["a"] + "/purse/void"
	c.act(t, path, "", 200)
	if purse, found := o.l.purses()[o.ids["a"]]; found {
		t.Error("left over:", purse)
	}
	if last := o.journal.list()[0]; last.Target != o.ids["a"] || last.Detail != "80 枚貝殼幣、1 件東西" || !last.OK {
		t.Error(last)
	}
	c.act(t, path, "", 409)
	o.own(t, "own", "boot")
	c.act(t, "entrants/own/purse/void", "", 409)
	if len(o.l.book.Bag("own")) != 1 {
		t.Error("took something from one of our own")
	}
}

func TestLifeForget(t *testing.T) {
	c := openDesk(t)
	o := comers(t, c)
	for _, id := range []string{"guest-gone", o.ids["a"], "one"} {
		if _, err := o.l.book.Catch(id, life.Haul{Thing: "boot", CM: 20}, "gate/pier", world.Day); err != nil {
			t.Fatal(err)
		}
	}
	o.l.forget()
	for id, want := range map[string]int{"guest-gone": 0, o.ids["a"]: 1, "one": 1} {
		if got := len(o.l.book.Bag(id)); got != want {
			t.Errorf("%s has %d things, not %d", id, got, want)
		}
	}
}
