package life

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

type desk struct {
	*Book
	dir   string
	clock time.Time
}

func open(t *testing.T) *desk {
	t.Helper()
	d := &desk{dir: t.TempDir(), clock: time.Date(2026, 12, 24, 4, 0, 0, 0, time.UTC)}
	d.restart(t)
	return d
}

func (d *desk) restart(t *testing.T) {
	t.Helper()
	b, err := Open(d.dir, func() time.Time { return d.clock }, func(at time.Time) string { return at.Format(time.DateOnly) })
	if err != nil {
		t.Fatal(err)
	}
	d.Book = b
}

func (d *desk) arrive(t *testing.T, who ...string) {
	t.Helper()
	for _, id := range who {
		if _, err := d.Arrive(id, false); err != nil {
			t.Fatal(err)
		}
	}
}

func (d *desk) caught(t *testing.T, who, thing string, cm int, helpers ...string) Caught {
	t.Helper()
	c, err := d.Catch(who, Haul{Thing: thing, CM: cm}, "gate/pier", "dusk", helpers...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// fill lets each of them put all they may into the jar, on two days.
func (d *desk) fill(t *testing.T, who ...string) {
	t.Helper()
	for range 2 {
		for _, id := range who {
			if put, err := d.Chip(id, Fireworks, chipsADay); err != nil || put != chipsADay {
				t.Fatal(id, put, err)
			}
		}
		d.clock = d.clock.Add(24 * time.Hour)
	}
}

func (d *desk) ledger() string {
	files, _ := filepath.Glob(filepath.Join(d.dir, "ledger-*.jsonl"))
	return files[len(files)-1]
}

// same tells whether a restart finds exactly what was there before.
func (d *desk) same(t *testing.T) {
	t.Helper()
	before, jar, broken := d.state, d.Jar(Fireworks), d.Broken(Fireworks)
	d.restart(t)
	if !reflect.DeepEqual(before, d.state) {
		t.Errorf("after a restart:\n%+v\nnot\n%+v", d.state, before)
	}
	if now := d.Jar(Fireworks); !reflect.DeepEqual(jar, now) || d.Broken(Fireworks) != broken {
		t.Errorf("after a restart the jar is %+v, not %+v, and broken by %d, not %d", now, jar, d.Broken(Fireworks), broken)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func refused(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("%v, not %v", err, want)
	}
}

func TestOpen(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b")
	d.caught(t, "a", "grouper", 82, "b")
	d.same(t)
	must(t, d.Save())
	d.caught(t, "a", "grouper", 90)
	d.same(t)

	whole := d.state.N
	line, err := os.ReadFile(d.ledger())
	must(t, err)
	must(t, os.WriteFile(d.ledger(), append(line, `{"n":99,"why":"wel`...), 0o600))
	d.restart(t)
	if d.state.N != whole {
		t.Error("half a line counts:", d.state.N, "not", whole)
	}
	d.arrive(t, "c")
	d.same(t)

	must(t, os.WriteFile(d.ledger(), append([]byte("nonsense\n"), line...), 0o600))
	if _, err := Open(d.dir, time.Now, func(time.Time) string { return "" }); err == nil {
		t.Error("a damaged ledger is used")
	}
}

func TestArrive(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "a")
	if d.Coins("a") != welcome {
		t.Fatal(d.Coins("a"))
	}
	for _, thing := range []string{"sailor", "pineapple", "cookie"} {
		_, err := d.Buy("a", thing, "")
		must(t, err)
	}
	d.arrive(t, "a")
	if d.Coins("a") != 15 {
		t.Error("the day of the welcome gift brings more:", d.Coins("a"))
	}
	d.clock = d.clock.Add(24 * time.Hour)
	d.arrive(t, "a", "a")
	if d.Coins("a") != 35 {
		t.Error(d.Coins("a"), "not 35")
	}
	d.clock = d.clock.Add(30 * 24 * time.Hour)
	d.arrive(t, "a")
	if d.Coins("a") != topUpTo {
		t.Error("days away add up:", d.Coins("a"))
	}
}

func TestSell(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b")
	var paid []int
	for {
		fish := d.caught(t, "a", "tuna", 100)
		got, err := d.Sell("a", fish.Item.ID)
		if err != nil {
			refused(t, err, errPaidEnough)
			break
		}
		paid = append(paid, got)
	}
	if want := []int{10, 10, 10, 10, 5, 5, 5, 5}; !reflect.DeepEqual(paid, want) || d.Coins("a") != welcome+dayPay {
		t.Error(paid, d.Coins("a"))
	}
	fish := d.Bag("a")[0]
	for _, item := range d.Bag("a") {
		if item.Thing == "tuna" {
			fish = item
		}
	}
	_, err := d.Sell("b", fish.ID)
	refused(t, err, ErrNotYours)
	d.clock = d.clock.Add(24 * time.Hour)
	_, err = d.Sell("a", fish.ID)
	must(t, err)
	_, err = d.Sell("a", fish.ID)
	refused(t, err, ErrNotYours)

	d.owner("a").Coins, d.owner(Park).Coins = pocket, -pocket-welcome
	_, err = d.Sell("a", d.caught(t, "a", "tuna", 100).Item.ID)
	refused(t, err, errPocketFull)
	for _, item := range d.Bag("a") {
		if item.Thing == Print {
			_, err = d.Sell("a", item.ID)
			refused(t, err, errKeepsake)
		}
	}
	_, err = d.Sell("a", d.caught(t, "a", "boot", 0).Item.ID)
	refused(t, err, errNoBuyer)
}

func TestBuy(t *testing.T) {
	d := open(t)
	d.arrive(t, "a")
	hat, err := d.Buy("a", "crab", "")
	must(t, err)
	_, err = d.Buy("a", "crab", "")
	refused(t, err, errShort)
	_, err = d.Buy("a", "moon", "")
	refused(t, err, errNoSale)
	if d.Coins("a") != 20 || len(d.Bag("a")) != 1 {
		t.Error("what was refused has changed something")
	}
	back, err := d.Return("a", hat.ID)
	must(t, err)
	_, err = d.Return("a", hat.ID)
	refused(t, err, ErrNotYours)
	if back != 60 || d.Coins("a") != welcome || d.today("a").Earned != 0 {
		t.Error(back, d.Coins("a"))
	}
	worn, err := d.Buy("a", "fisher", "")
	must(t, err)
	_, err = d.Wear("a", worn.ID)
	must(t, err)
	_, err = d.Return("a", worn.ID)
	refused(t, err, errNoReturn)
	for range sameMost {
		_, err = d.Buy("a", "cookie", "")
		must(t, err)
	}
	_, err = d.Buy("a", "cookie", "")
	refused(t, err, errBagFull)
	d.clock = d.clock.Add(24 * time.Hour)
	_, err = d.Return("a", d.Bag("a")[0].ID)
	refused(t, err, errNoReturn)
	corn, err := d.Buy("a", "corn", "market/noodles")
	must(t, err)
	_, err = d.Sell("a", corn.ID)
	refused(t, err, errNoBuyer)
	must(t, d.Eat("a", corn.ID))
	if d.Coins("a") != 6 {
		t.Error(d.Coins("a"), "coins are left, not 6")
	}
	d.same(t)
}

func TestTreat(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b", "c")
	n := d.state.N
	must(t, d.Treat("a", "market/noodles", "b", "c"))
	if d.state.N != n+1 || d.Coins("a") != welcome-24 || !d.Know("a", "b") || !d.Know("c", "a") || d.Know("b", "c") {
		t.Error("one pot made", d.state.N-n, "entries and left", d.Coins("a"), "coins")
	}
	must(t, d.Treat("a", "market/noodles", "b"))
	if kept := len(d.state.Pairs["a|b"].Moments); kept != 1 {
		t.Error("a pot a day counts", kept, "times")
	}
	must(t, d.Treat("a", "market/noodles"))
	refused(t, d.Treat("a", "market/noodles", "b"), errShort)
	d.same(t)
	_, err := d.Undo(n+1, "owner", "")
	must(t, err)
	if d.Coins("a") != welcome-48 {
		t.Error(d.Coins("a"), "coins after a pot was paid back")
	}
	must(t, d.Check())
}

func TestWear(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b")
	hat, err := d.Buy("a", "sailor", "")
	must(t, err)
	slot, err := d.Wear("a", hat.ID)
	must(t, err)
	d.same(t)
	if slot != "hat" || d.Wearing("a", "hat").Thing != "sailor" {
		t.Fatal(slot, d.Wearing("a", "hat"))
	}
	_, err = d.Give("a", "b", hat.ID, "gate/pier", false, "")
	must(t, err)
	if d.Wearing("a", "hat") != nil {
		t.Error("what is given away is still worn")
	}
	_, _, err = d.Accept("b", hat.ID)
	must(t, err)
	_, err = d.Wear("b", hat.ID)
	must(t, err)
	must(t, d.TakeOff("b", "hat"))
	if d.Wearing("b", "hat") != nil {
		t.Error("still worn")
	}
	must(t, d.Check())
}

func TestCatch(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b")
	first := d.caught(t, "a", "grouper", 82, "b")
	if !first.First || first.Prints["a"].CM != 82 || first.Prints["b"].From.With[0] != "b" || d.Wearing("a", Hand).ID != first.Item.ID {
		t.Errorf("%+v", first)
	}
	if again := d.caught(t, "a", "grouper", 60); again.First || len(again.Prints) != 0 {
		t.Errorf("%+v", again)
	}
	if best := d.caught(t, "a", "grouper", 90); best.First || len(best.Prints) != 1 {
		t.Errorf("%+v", best)
	}
	prints := 0
	for _, item := range d.Bag("a") {
		if item.Thing == Print {
			prints++
		}
	}
	if prints != 1 {
		t.Error(prints, "prints of one fish")
	}
	must(t, d.Check())
}

func TestLose(t *testing.T) {
	d := open(t)
	for cm := range looseMost + 1 {
		must(t, d.Lose("a", &Loose{Place: "gate/pier", Thing: "tuna", CM: 100 + cm, Mark: "tail", Who: "a"}))
	}
	must(t, d.Lose("a", nil))
	d.same(t)
	around := d.LooseAt("gate/pier")
	if len(around) != looseMost || around[0].CM != 101 || d.state.Owners["a"].Did[whyAway] != looseMost+2 {
		t.Fatalf("%+v %+v", around, d.state.Owners["a"])
	}
	haul := Haul{Thing: "tuna", CM: around[0].CM, Loose: around[0].N}
	caught, err := d.Catch("b", haul, "gate/pier", "day")
	must(t, err)
	if caught.Item.From.Missed != "a" || caught.Prints["b"].From.Missed != "a" || len(d.LooseAt("gate/pier")) != looseMost-1 {
		t.Errorf("%+v", caught.Item)
	}
	_, err = d.Catch("c", haul, "gate/pier", "day")
	refused(t, err, errMoved)
	if m, err := d.Recall("a", "b", d.clock.Add(time.Second)); err != nil || m == nil || m.Kind != MomentLoose || m.Who != "b" {
		t.Error(m, err)
	}
	must(t, d.Save())
	d.same(t)
	must(t, d.Check())
}

func TestHat(t *testing.T) {
	d := open(t)
	_, err := d.Hat("a", "螃蟹帽")
	refused(t, err, errNoHat)
	hat, err := d.Hat("a", "漁夫帽")
	must(t, err)
	if d.Wearing("a", "hat").ID != hat.ID || d.Coins("a") != 0 {
		t.Error("the hat is not on, or cost something")
	}
	_, err = d.Return("a", hat.ID)
	refused(t, err, errNoReturn)
	d.same(t)
	_, err = d.Hat("a", "鳳梨帽")
	refused(t, err, errNoHat)
}

func TestOpenLuggage(t *testing.T) {
	d := open(t)
	d.arrive(t, "a")
	refused(t, d.Book.Open("a", "stairs", true), ErrNotYours)
	d.caught(t, "a", Key, 0)
	must(t, d.Book.Open("a", "stairs", true))
	must(t, d.Book.Open("a", "crab", false))
	must(t, d.Book.Open("a", "crab", false))
	if len(d.Opened("a")) != 2 || d.Has("a", Key) != nil {
		t.Error(d.Opened("a"), "or the key is still there")
	}
	d.same(t)
}

func TestCatchBottle(t *testing.T) {
	d := open(t)
	d.arrive(t, "a")
	for _, n := range []int{7, 2, 7} {
		if _, err := d.Catch("a", Haul{Thing: Bottle, Letter: n}, "gate/pier", "day"); err != nil {
			t.Fatal(err)
		}
	}
	if got := d.Letters("a"); !reflect.DeepEqual(got, []int{7, 2}) || len(d.Bag("a")) != 0 {
		t.Error(got, len(d.Bag("a")))
	}
	d.same(t)
}

func TestGive(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b", "c", "e", "f")
	give := func(from, to, thing string) (*Item, error) {
		return d.Give(from, to, d.caught(t, from, thing, 20).Item.ID, "gate/pier", false, "")
	}
	boot, err := give("a", "b", "boot")
	must(t, err)
	_, err = d.Sell("a", boot.ID)
	refused(t, err, ErrNotYours)
	_, err = give("a", "b", "boot")
	refused(t, err, errGiveAgain)
	_, err = give("a", "a", "boot")
	refused(t, err, errGiveSelf)
	_, _, err = d.Accept("c", boot.ID)
	refused(t, err, errGiftGone)
	d.same(t)
	got, _, err := d.Accept("b", boot.ID)
	must(t, err)
	if len(got.Past) != 1 || got.Past[0] != (Holder{"a", "2026-12-24", InGift}) {
		t.Errorf("%+v", got.Past)
	}
	_, _, err = d.Accept("b", boot.ID)
	refused(t, err, errGiftGone)
	_, _, err = d.GiveBack("a", boot.ID)
	refused(t, err, errGiftGone)
	for _, item := range d.Bag("a") {
		if item.Thing == Print {
			_, err = d.Give("a", "c", item.ID, "gate/pier", false, "")
			refused(t, err, errKeepsake)
		}
	}
	_, err = give("a", "c", "mackerel")
	must(t, err)
	_, err = give("a", "e", "mackerel")
	must(t, err)
	_, err = give("a", "f", "mackerel")
	refused(t, err, errGiveMost)

	d.clock = d.clock.Add(giftWaits)
	late := d.Overdue()
	if len(late) != 2 {
		t.Fatal(len(late), "gifts are overdue")
	}
	for _, item := range late {
		_, _, err = d.GiveBack(Park, item.ID)
		must(t, err)
	}
	if len(d.Gifts("c")) != 0 || d.Coins("a") != welcome {
		t.Error("gifts still wait")
	}
	must(t, d.Check())
}

func TestGiveMost(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b")
	hat, err := d.Buy("a", "crab", "")
	must(t, err)
	_, err = d.Give("a", "b", hat.ID, "gate/pier", false, "")
	refused(t, err, errTooDear)
	_, err = d.Leave("a", hat.ID, "gate/pier", false, "")
	refused(t, err, errTooDear)
	days := 0
	for ; days < 10; days++ {
		if _, err = d.Give("a", "b", d.caught(t, "a", "tuna", 100).Item.ID, "gate/pier", false, ""); err != nil {
			break
		}
		for _, item := range d.Gifts("b") {
			_, _, err = d.Accept("b", item.ID)
			must(t, err)
		}
		d.clock = d.clock.Add(24 * time.Hour)
	}
	if refused(t, err, errGiveWeek); days != sentAWeek/20 {
		t.Error("gave for", days, "days")
	}
	d.same(t)
	d.clock = d.clock.Add(24 * time.Hour)
	_, err = d.Give("a", "b", d.Has("a", "tuna").ID, "gate/pier", false, "")
	must(t, err)

	// Nobody gets money back for what another one has bought.
	cookie, err := d.Buy("b", "cookie", "")
	must(t, err)
	_, err = d.Give("b", "a", cookie.ID, "gate/pier", false, "")
	must(t, err)
	_, _, err = d.Accept("a", cookie.ID)
	must(t, err)
	_, err = d.Return("a", cookie.ID)
	refused(t, err, errNoReturn)
}

func TestGiveToOneByMany(t *testing.T) {
	d := &desk{clock: time.Date(2026, 12, 24, 4, 0, 0, 0, time.UTC)}
	d.restart(t)
	d.arrive(t, "boss")
	for day := range 30 {
		for n := range 20 {
			who := fmt.Sprintf("helper-%d", n)
			d.arrive(t, who)
			for _, item := range d.Bag(who) {
				if item.Thing == "tuna" {
					must(t, d.LetGo(who, item.ID))
					break
				}
			}
			fish := d.caught(t, who, "tuna", 100)
			_, _ = d.Give(who, "boss", fish.Item.ID, "gate/pier", false, "")
		}
		got := 0
		for len(d.Gifts("boss")) > 0 {
			item, _, err := d.Accept("boss", d.Gifts("boss")[0].ID)
			must(t, err)
			got += item.Kind().Value()
			if _, err := d.Sell("boss", item.ID); err != nil {
				must(t, d.LetGo("boss", item.ID))
			}
		}
		if got > gotADay {
			t.Fatal("got", got, "on day", day)
		}
		d.clock = d.clock.Add(24 * time.Hour)
	}
	if d.Coins("boss") > pocket {
		t.Error(d.Coins("boss"))
	}
}

func TestRecordThatCannotBeWritten(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b", "c")
	d.fill(t, "a", "b", "c")
	fish := d.caught(t, "a", "tuna", 100).Item
	coins, jar := d.Coins("a"), d.Jar(Fireworks)
	kept := d.ledger() + ".kept"
	must(t, os.Rename(d.ledger(), kept))
	must(t, os.Mkdir(strings.TrimSuffix(kept, ".kept"), 0o700))
	n := d.state.N
	_, sold := d.Sell("a", fish.ID)
	_, bought := d.Buy("a", "cookie", "")
	_, given := d.Give("a", "b", fish.ID, "gate/pier", true, "")
	treated := d.Treat("a", "market/noodles", "b")
	_, rewarded := d.Reward("a", Gathering, "g1", 5)
	_, won := d.Prize("a")
	_, paid := d.Pay("a", Flight, 10, "")
	_, broken := d.Break(Fireworks)
	for _, err := range []error{sold, bought, given, treated, rewarded, won, paid, broken} {
		refused(t, err, ErrNotWritten)
		if strings.Contains(err.Error(), d.dir) {
			t.Error("the answer tells where the files are:", err)
		}
	}
	if d.state.N != n || d.Coins("a") != coins || len(d.Bag("a")) != 2 || len(d.Gifts("b")) != 0 || !reflect.DeepEqual(d.Jar(Fireworks), jar) || d.Broken(Fireworks) != 0 || d.Know("a", "b") {
		t.Error("something has changed")
	}
	must(t, os.Remove(strings.TrimSuffix(kept, ".kept")))
	must(t, os.Rename(kept, strings.TrimSuffix(kept, ".kept")))
	_, err := d.Sell("a", fish.ID)
	must(t, err)
	_, err = d.Reward("a", Gathering, "g1", 5)
	must(t, err)
	_, err = d.Prize("a")
	must(t, err)
	d.same(t)
}

// play does something with coins that has nothing to do with things in the bag.
func (d *desk) play(rng *rand.Rand, who string) error {
	var err error
	switch rng.IntN(9) {
	case 0:
		_, err = d.Reward(who, Wheel, "", 3+rng.IntN(13))
	case 1:
		_, err = d.Reward(who, Gathering, fmt.Sprintf("g%d", rng.IntN(100)), 5)
	case 2:
		_, err = d.Prize(who)
	case 3:
		_, err = d.Pay(who, Flight, 1+rng.IntN(10), "")
	case 4, 5:
		_, err = d.Chip(who, Fireworks, 1+rng.IntN(30))
	case 6:
		if _, err = d.Break(Fireworks); err != nil {
			_, err = d.PourBack(Fireworks)
		}
	case 7:
		err = d.Refund(d.Broken(Fireworks))
	case 8:
		var paid []Payment
		if paid, err = d.Payments(Flight, d.clock.Add(-time.Hour)); len(paid) > 0 {
			err = d.Refund(paid[0].N)
		}
	}
	return err
}

func TestAnythingInAnyOrder(t *testing.T) {
	d := open(t)
	rng := rand.New(rand.NewPCG(1, 2))
	people := []string{"a", "b", "c", "e"}
	some := func(list []*Item) string {
		if len(list) == 0 {
			return "t0"
		}
		return list[rng.IntN(len(list))].ID
	}
	stuff := slices.DeleteFunc(slices.Clone(things), func(t *Thing) bool { return t.Kind == Keepsake })
	steps := 10000
	if testing.Short() {
		steps = 1000
	}
	worked := 0
	for step := range steps {
		who, other := people[rng.IntN(4)], people[rng.IntN(4)]
		thing := stuff[rng.IntN(len(stuff))]
		var err error
		switch rng.IntN(22) {
		case 0:
			_, err = d.Arrive(who, false)
		case 1, 2, 3:
			var helpers []string
			if other != who {
				helpers = []string{other}
			}
			_, err = d.Catch(who, Haul{Thing: thing.ID, CM: 1 + rng.IntN(200)}, "gate/pier", "day", helpers...)
		case 4:
			_, err = d.Sell(who, some(d.Bag(other)))
		case 5:
			_, err = d.Buy(who, thing.ID, "")
		case 6:
			_, err = d.Return(who, some(d.Bag(who)))
		case 7:
			err = d.Eat(who, some(d.Bag(who)))
		case 8:
			_, err = d.Give(who, other, some(d.Bag(who)), "gate/pier", rng.IntN(2) == 0, "")
		case 9:
			waiting := d.Gifts(other)
			if rng.IntN(2) == 0 {
				waiting = d.LeftAt("gate/pier")
			}
			_, _, err = d.Accept(who, some(waiting))
		case 10:
			_, _, err = d.GiveBack(who, some(d.Gifts(other)))
		case 11:
			_, err = d.Wear(who, some(d.Bag(who)))
		case 12:
			err = d.LetGo(who, some(d.Bag(who)))
		case 13:
			_, err = d.Leave(who, some(d.Bag(who)), "gate/pier", rng.IntN(2) == 0, "")
		case 14:
			_, err = d.Recall(who, other, d.clock)
		case 15:
			err = d.Lose(who, &Loose{Place: "gate/pier", Thing: "tuna", CM: 100, Mark: "tail", Who: who})
		case 16:
			if around := d.LooseAt("gate/pier"); len(around) > 0 {
				_, err = d.Catch(who, Haul{Thing: "tuna", CM: 100, Loose: around[0].N}, "gate/pier", "day")
			}
		case 17:
			_, err = d.Hat(who, "漁夫帽")
		case 18:
			if other != who {
				err = d.Treat(who, "market/noodles", other)
			}
		case 19, 20, 21:
			err = d.play(rng, who)
		}
		if err == nil {
			worked++
		}
		if d.clock = d.clock.Add(time.Duration(rng.IntN(600)) * time.Second); rng.IntN(steps/20) == 0 {
			must(t, d.Save())
		}
		if err := d.Check(); err != nil {
			t.Fatal(step, err)
		}
		jar, sum := d.Jar(Fireworks), 0
		for _, s := range jar.Shares {
			sum += s.Coins
		}
		if sum != jar.Coins {
			t.Fatal(step, "the shares do not add up to the jar:", jar)
		}
	}
	if worked < steps/4 {
		t.Error("only", worked, "steps did something")
	}
	d.same(t)
}

func TestLeave(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b", "c")
	boot := d.caught(t, "a", "boot", 0).Item
	_, err := d.Leave("a", boot.ID, "gate/pier", true, "card-pair")
	must(t, err)
	d.same(t)
	_, _, err = d.Accept("a", boot.ID)
	refused(t, err, errOwnGift)
	_, err = d.Leave("a", d.caught(t, "a", "boot", 0).Item.ID, "gate/cliff", false, "")
	refused(t, err, errLeaveAgain)
	d.clock = d.clock.Add(24 * time.Hour)
	_, err = d.Leave("a", d.caught(t, "a", "boot", 0).Item.ID, "gate/cliff", false, "")
	refused(t, err, errLeftOne)
	item, was, err := d.Accept("b", boot.ID)
	must(t, err)
	if item.At.Who != "b" || was.Who != "a" || was.Card != "card-pair" || len(d.LeftAt("gate/pier")) != 0 {
		t.Error(item, was)
	}
	_, _, err = d.Accept("c", boot.ID)
	refused(t, err, errGiftGone)
	if m, err := d.Recall("a", "b", d.clock.Add(time.Second)); err != nil || m == nil || m.Kind != MomentFound || m.With != "b" {
		t.Error(m, err)
	}

	_, err = d.Leave("a", d.Has("a", "boot").ID, "gate/cliff", true, "")
	must(t, err)
	coins := d.Coins("a")
	d.clock = d.clock.Add(giftWaits)
	_, _, err = d.GiveBack(Park, d.Overdue()[0].ID)
	must(t, err)
	if d.Has("a", "boot") == nil || d.Coins("a") != coins {
		t.Error("the present is not back, or cost something")
	}
	d.same(t)
}

func TestRecall(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b")
	must(t, d.Together("a", "b", "", "gate/arch"))
	for cm := range 10 {
		d.clock = d.clock.Add(time.Hour)
		d.caught(t, "a", "tuna", 100+cm, "b")
		must(t, d.LetGo("a", d.Has("a", "tuna").ID))
	}
	moments := d.state.Pairs["a|b"].Moments
	if len(moments) != momentsMost || moments[0].Kind != MomentMet || moments[momentsMost-1].CM != 109 {
		t.Fatalf("%+v", moments)
	}
	recall := func(who, other string) int {
		d.clock = d.clock.Add(time.Hour)
		m, err := d.Recall(who, other, d.clock)
		must(t, err)
		if m == nil {
			return 0
		}
		return m.CM
	}
	if first, second, theirs := recall("a", "b"), recall("a", "b"), recall("b", "a"); first != 109 || second != 108 || theirs != 109 {
		t.Error("told", first, second, theirs)
	}
	if m, err := d.Recall("a", "b", d.clock.Add(-time.Hour)); err != nil || m != nil {
		t.Error("told twice at one meeting", m, err)
	}
	d.same(t)
	for range momentsMost {
		recall("a", "b")
	}
	n := d.state.N
	if recall("a", "b") != 0 || recall("a", "c") != 0 || d.state.N != n {
		t.Error("the same is told again, or something about a stranger")
	}
}

func TestUndo(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b")
	hat, err := d.Buy("a", "fisher", "")
	must(t, err)
	bought := d.state.N
	n, err := d.Undo(bought, "owner", "買錯了")
	must(t, err)
	if d.Coins("a") != welcome || len(d.Bag("a")) != 0 || n != d.state.N {
		t.Error(d.Coins("a"), len(d.Bag("a")), n)
	}
	_, err = d.Undo(bought, "owner", "again")
	refused(t, err, ErrUndone)
	_, err = d.Undo(n, "owner", "the other way")
	refused(t, err, ErrCannot)
	_, err = d.Undo(999, "owner", "")
	refused(t, err, ErrNoEntry)

	hat, err = d.Buy("a", "fisher", "")
	must(t, err)
	bought = d.state.N
	_, err = d.Give("a", "b", hat.ID, "gate/pier", false, "")
	must(t, err)
	_, _, err = d.Accept("b", hat.ID)
	must(t, err)
	_, err = d.Undo(bought, "owner", "")
	refused(t, err, errMoved)
	if d.Has("b", "fisher") == nil || d.Coins("a") != welcome-18 {
		t.Error("half of it was undone")
	}
	d.same(t)

	list, err := d.Entries("b", 0, 2)
	must(t, err)
	if len(list) != 2 || list[0].Why != whyAccept || list[1].Why != whyGive {
		t.Errorf("%+v", list)
	}
	if more, err := d.Entries(hat.ID, list[1].N, 10); err != nil || len(more) != 1 || more[0].N != bought {
		t.Errorf("%+v %v", more, err)
	}
	if sum, err := d.Day("2026-12-24"); err != nil || sum.Issued != 2*welcome+18 || sum.Spent != 36 || sum.Held != 2*welcome-18 {
		t.Errorf("%+v %v", sum, err)
	}

	_, err = d.Undo(0, "owner", "")
	refused(t, err, ErrNoEntry)
	_, err = d.Chip("a", Fireworks, 20)
	must(t, err)
	_, err = d.Undo(d.state.N, "owner", "")
	must(t, err)
	if jar := d.Jar(Fireworks); jar.Coins != 0 || len(jar.Shares) != 0 {
		t.Errorf("coins that were taken back are still in the jar: %+v", jar)
	}
	d.arrive(t, "c", "e")
	d.fill(t, "b", "c", "e")
	full := d.Jar(Fireworks)
	n, err = d.Break(Fireworks)
	must(t, err)
	_, err = d.Undo(n, "owner", "")
	must(t, err)
	if jar := d.Jar(Fireworks); !reflect.DeepEqual(jar, full) || d.Broken(Fireworks) != 0 {
		t.Errorf("%+v, not %+v", jar, full)
	}
	refused(t, d.Refund(n), ErrUndone)
	d.same(t)
}

func TestTogetherOnlyFriends(t *testing.T) {
	d := open(t)
	friend := func(n int) string { return fmt.Sprintf("b%d", n) }
	for n := range knownMost {
		must(t, d.Together("a", friend(n), "hug", "gate/pier"))
	}
	must(t, d.Together("a", "stranger", "", "gate/pier"))
	must(t, d.Together("stranger", "a", "", "gate/pier"))
	if !d.Know("a", friend(0)) || d.Know("a", "stranger") {
		t.Error("a friend is forgotten for somebody only met:", d.state.Owners["a"].Known)
	}
	must(t, d.Together("stranger", "other", "", "gate/pier"))
	if !d.Know("stranger", "other") {
		t.Error("whoever has room does not know whom it met")
	}
	must(t, d.Together("a", "stranger", "hug", "gate/pier"))
	if !d.Know("a", "stranger") || d.Know("a", friend(0)) || !d.Know("a", friend(1)) {
		t.Error("a new friend does not take the place of the oldest:", d.state.Owners["a"].Known)
	}
	d.same(t)
}

func TestTogether(t *testing.T) {
	d := open(t)
	d.arrive(t, "a")
	d.caught(t, "a", "tuna", 100, "friend")
	for n := range knownMost + 5 {
		must(t, d.Together("a", fmt.Sprintf("b%d", n), "", "gate/pier"))
	}
	known := d.state.Owners["a"].Known
	if len(known) != knownMost || len(d.state.Pairs) != knownMost || !d.Know("a", "friend") || d.Know("a", "b0") || !d.Know("a", fmt.Sprintf("b%d", knownMost+4)) {
		t.Error(len(d.state.Pairs), "pairs,", known)
	}
	for range 3 {
		must(t, d.Together("a", "friend", "hug", "gate/pier"))
	}
	if n := len(d.state.Pairs["a|friend"].Moments); n != 2 {
		t.Error("a hug a day counts", n-1, "times")
	}
	if len(d.state.Owners["b0"].Known) != 0 {
		t.Error("only one of the two has forgotten")
	}
	d.same(t)
}

func TestBarred(t *testing.T) {
	d := open(t)
	d.arrive(t, "guest")
	n, err := d.Pay("guest", Flight, 10, "")
	must(t, err)
	d.Barred = func(who string) bool { return who == "guest" }
	entries := d.state.N
	_, rewarded := d.Reward("guest", Gathering, "g1", 5)
	_, won := d.Prize("guest")
	_, paid := d.Pay("guest", Flight, 10, "")
	_, put := d.Chip("guest", Fireworks, 10)
	for _, err := range []error{d.CanSpin("guest"), rewarded, won, paid, put} {
		refused(t, err, errBarred)
	}
	if d.state.N != entries {
		t.Error("something was written down")
	}
	must(t, d.Refund(n))
	d.arrive(t, "a")
	if d.Coins("guest") != welcome || d.Coins("a") != welcome {
		t.Error(d.Coins("guest"), d.Coins("a"))
	}
}

func TestCanSpin(t *testing.T) {
	d := open(t)
	d.arrive(t, "a")
	n := d.state.N
	d.owner("a").Coins, d.owner(Park).Coins = pocket-wheelMost+1, -pocket+wheelMost-1
	for range 50 {
		refused(t, d.CanSpin("a"), errPocketFull)
		_, err := d.Reward("a", Wheel, "", 3)
		refused(t, err, errPocketFull)
		_, err = d.Prize("a")
		refused(t, err, errPocketFull)
	}
	if d.Has("a", Clover) != nil || d.state.N != n {
		t.Error("a full pocket brings the hat, or something was written down")
	}
	d.owner("a").Coins, d.owner(Park).Coins = pocket-wheelMost, -pocket+wheelMost
	must(t, d.CanSpin("a"))
	if got, err := d.Reward("a", Wheel, "", wheelMost); err != nil || got != wheelMost || d.Coins("a") != pocket {
		t.Error(got, err, d.Coins("a"))
	}
	refused(t, d.CanSpin("a"), errBonusMost)
	d.clock = d.clock.Add(24 * time.Hour)
	refused(t, d.CanSpin("a"), errPocketFull)
	must(t, d.Check())
}

func TestReward(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b")
	reward := func(who string, why Bonus, key string, amount, want int) {
		t.Helper()
		if got, err := d.Reward(who, why, key, amount); err != nil || got != want {
			t.Error(who, "gets", got, err, "not", want)
		}
	}
	not := func(why Bonus, key string, amount int, want error) {
		t.Helper()
		_, err := d.Reward("a", why, key, amount)
		refused(t, err, want)
	}
	not(Wheel, "", 0, errAmount)
	not(Gathering, "", 5, errNoKey)
	not("else", "", 5, errBonusMost)
	reward("a", Wheel, "", 15, 15)
	not(Wheel, "", 3, errBonusMost)
	_, err := d.Prize("a")
	refused(t, err, errBonusMost)
	reward("a", Gathering, "g1", 5, 5)
	not(Gathering, "g1", 5, errGivenOnce)
	reward("a", Gathering, "g2", 5, 5)
	reward("a", Gathering, "g3", 6, 5)
	reward("b", Gathering, "g1", 5, 5)
	for range 5 {
		reward("b", Tidy, "", 1, 1)
	}
	_, err = d.Reward("b", Tidy, "", 1)
	refused(t, err, errBonusMost)
	reward("a", Tidy, "", 1, 0)
	if d.Coins("a") != welcome+bonusMost || d.today("a").Earned != 0 {
		t.Error(d.Coins("a"), "coins, of which count as earned", d.today("a").Earned)
	}
	for range 2 {
		d.same(t)
		not(Wheel, "", 3, errBonusMost)
		not(Gathering, "g3", 5, errGivenOnce)
		not(Gathering, "g4", 5, errBonusMost)
		must(t, d.Save())
	}

	d.clock = d.clock.Add(24 * time.Hour)
	not(Gathering, "g1", 5, errGivenOnce)
	d.restart(t)
	not(Gathering, "g1", 5, errGivenOnce)
	reward("a", Gathering, "g4", 40, bonusMost)
	reward("a", Wheel, "", 5, 0)
	not(Wheel, "", 5, errBonusMost)
	if d.Coins("a") != welcome+2*bonusMost {
		t.Error(d.Coins("a"))
	}
	d.same(t)

	d.clock = d.clock.Add(24 * time.Hour)
	d.owner("a").Coins, d.owner(Park).Coins = pocket-4, -pocket+4-d.Coins("b")
	not(Gathering, "g5", 5, errPocketFull)
	reward("a", Gathering, "g5", 4, 4)
	must(t, d.Check())
}

func TestPrize(t *testing.T) {
	d := open(t)
	d.arrive(t, "a")
	for _, thing := range []string{"boot", "key", "duck"} {
		for range sameMost {
			d.caught(t, "a", thing, 0)
		}
	}
	hat, err := d.Prize("a")
	must(t, err)
	if hat.Thing != Clover || hat.Paid != 0 || d.Coins("a") != welcome || len(d.Bag("a")) != bagMost+1 {
		t.Errorf("%+v", hat)
	}
	_, err = d.Return("a", hat.ID)
	refused(t, err, errNoReturn)
	_, err = d.Sell("a", hat.ID)
	refused(t, err, errKeepsake)
	_, err = d.Give("a", "b", hat.ID, "gate/pier", false, "")
	refused(t, err, errKeepsake)
	refused(t, d.LetGo("a", hat.ID), errKeepsake)
	if slot, err := d.Wear("a", hat.ID); err != nil || slot != "hat" {
		t.Error(slot, err)
	}
	_, err = d.Reward("a", Wheel, "", 10)
	refused(t, err, errBonusMost)
	for _, thing := range []string{Clover, "ring_shell", "ring_pearl", "ring_coral"} {
		_, err = d.Buy("a", thing, "")
		refused(t, err, errNoSale)
	}
	d.same(t)
	must(t, d.Save())
	d.same(t)

	d.clock = d.clock.Add(24 * time.Hour)
	_, err = d.Prize("a")
	refused(t, err, errHasClover)
	if got, err := d.Reward("a", Wheel, "", 10); err != nil || got != 10 {
		t.Error("no coins in place of a second hat:", got, err)
	}
	must(t, d.Check())
}

func TestPay(t *testing.T) {
	d := open(t)
	d.arrive(t, "a")
	n, err := d.Pay("a", Flight, 50, "isle-2/beach, b")
	must(t, err)
	if n != d.state.N || d.Coins("a") != welcome-50 {
		t.Error(n, d.Coins("a"))
	}
	for _, note := range []string{strings.Repeat("a", 101), "Beach", "沙灘", "a\nb", "a.b"} {
		_, err = d.Pay("a", Flight, 1, note)
		refused(t, err, errNote)
	}
	_, err = d.Pay("a", Flight, 0, "")
	refused(t, err, errAmount)
	_, err = d.Pay("a", Fare(Wheel), 1, "")
	refused(t, err, errNoFare)
	_, err = d.Pay("a", Flight, 31, "")
	refused(t, err, errShort)
	_, err = d.Pay("a", Flight, 30, strings.Repeat("a", 100))
	must(t, err)
	if d.Coins("a") != 0 {
		t.Error(d.Coins("a"), "coins are left")
	}
	d.same(t)
}

func TestRefund(t *testing.T) {
	for _, dir := range []string{t.TempDir(), ""} {
		d := &desk{dir: dir, clock: time.Date(2026, 12, 24, 4, 0, 0, 0, time.UTC)}
		d.restart(t)
		d.arrive(t, "a", "b", "c")
		n, err := d.Pay("a", Flight, 50, "")
		must(t, err)
		d.stuck = errors.New("full")
		if dir != "" {
			refused(t, d.Refund(n), ErrNotWritten)
		}
		d.stuck = nil
		must(t, d.Refund(n))
		refused(t, d.Refund(n), ErrUndone)
		if dir != "" {
			d.same(t)
			must(t, d.Save())
			d.same(t)
		}
		refused(t, d.Refund(n), ErrUndone)
		refused(t, d.Refund(d.state.N), ErrCannot)
		refused(t, d.Refund(0), ErrNoEntry)
		refused(t, d.Refund(999), ErrNoEntry)
		if d.Coins("a") != welcome {
			t.Error(d.Coins("a"), "coins after a refund")
		}

		d.fill(t, "a", "b", "c")
		full := d.Jar(Fireworks)
		n, err = d.Break(Fireworks)
		must(t, err)
		must(t, d.Refund(n))
		refused(t, d.Refund(n), ErrUndone)
		if jar := d.Jar(Fireworks); !reflect.DeepEqual(jar, full) {
			t.Errorf("%+v, not %+v", jar, full)
		}

		n, err = d.Pay("a", Flight, 40, "")
		must(t, err)
		d.owner("a").Coins, d.owner(Park).Coins = pocket, d.Coins(Park)-pocket
		must(t, d.Refund(n))
		if d.Coins("a") != pocket+40 || d.today("a").Earned != 0 {
			t.Error("a full pocket gets", d.Coins("a")-pocket, "back")
		}
		must(t, d.Check())
	}

	d := open(t)
	d.arrive(t, "a")
	_, err := d.Buy("a", "cookie", "")
	must(t, err)
	_, err = d.Sell("a", d.caught(t, "a", "tuna", 100).Item.ID)
	must(t, err)
	_, err = d.Give("a", "b", d.caught(t, "a", "boot", 0).Item.ID, "gate/pier", false, "")
	must(t, err)
	_, err = d.Reward("a", Gathering, "g1", 5)
	must(t, err)
	_, err = d.Prize("a")
	must(t, err)
	_, err = d.Chip("a", Fireworks, 5)
	must(t, err)
	last := d.state.N
	for n := range last {
		refused(t, d.Refund(n+1), ErrCannot)
	}
	if d.state.N != last {
		t.Error("something was written down")
	}
}

func TestPayments(t *testing.T) {
	for _, dir := range []string{t.TempDir(), ""} {
		d := &desk{dir: dir, clock: time.Date(2026, 12, 24, 4, 0, 0, 0, time.UTC)}
		d.restart(t)
		d.arrive(t, "a")
		start := d.clock
		first, err := d.Pay("a", Flight, 10, "beach")
		must(t, err)
		d.clock = d.clock.Add(24 * time.Hour)
		second, err := d.Pay("a", Flight, 20, "")
		must(t, err)
		must(t, d.Refund(second))
		want := []Payment{{second, d.clock, "a", 20, "", true}, {first, start, "a", 10, "beach", false}}
		for since, list := range map[time.Time][]Payment{start: want, start.Add(time.Second): want[:1], d.clock: want[:1], d.clock.Add(time.Second): nil} {
			if got, err := d.Payments(Flight, since); err != nil || !reflect.DeepEqual(got, list) {
				t.Errorf("since %v: %+v %v", since, got, err)
			}
		}
	}
}

func TestChip(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b", "c", "e")
	start := d.clock
	chip := func(who string, amount, want int) {
		t.Helper()
		if put, err := d.Chip(who, Fireworks, amount); err != nil || put != want {
			t.Error(who, "puts in", put, err, "not", want)
		}
	}
	not := func(who string, amount int, want error) {
		t.Helper()
		_, err := d.Chip(who, Fireworks, amount)
		refused(t, err, want)
	}
	not("a", 0, errAmount)
	not("poor", 5, errShort)
	_, err := d.Chip("a", "else", 5)
	refused(t, err, errJarFull)
	chip("a", 25, 20)
	not("a", 1, errJarToday)
	d.clock = d.clock.Add(24 * time.Hour)
	chip("a", 19, 19)
	chip("a", 5, 1)
	must(t, d.Save())
	d.same(t)
	d.clock = d.clock.Add(24 * time.Hour)
	not("a", 1, errJarRound)
	chip("b", 20, 20)
	chip("c", 20, 20)
	d.same(t)
	not("b", 1, errJarToday)
	d.clock = d.clock.Add(24 * time.Hour)
	chip("b", 20, 20)
	chip("c", 15, 15)
	if d.Jar(Fireworks).Full() {
		t.Error("full with", d.Jar(Fireworks).Coins)
	}
	chip("e", 20, 5)
	not("e", 1, errJarFull)
	jar := d.Jar(Fireworks)
	if want := []Share{{"a", 40}, {"b", 40}, {"c", 35}, {"e", 5}}; !jar.Full() || jar.Coins != jar.Goal || !reflect.DeepEqual(jar.Shares, want) || !jar.Due.Equal(start.Add(jarWaits)) {
		t.Errorf("%+v", jar)
	}
	if d.Coins("a") != 40 || d.Coins("e") != 75 {
		t.Error(d.Coins("a"), d.Coins("e"))
	}
	d.same(t)
	must(t, d.Save())
	d.same(t)
}

func TestBreak(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b", "c", "e", "f", "g")
	chip := func(who string, amount int) {
		t.Helper()
		_, err := d.Chip(who, Fireworks, amount)
		must(t, err)
	}
	smash := func() int {
		t.Helper()
		n, err := d.Break(Fireworks)
		must(t, err)
		if n != d.state.N || d.Broken(Fireworks) != n || d.Jar(Fireworks).Coins != 0 || len(d.Jar(Fireworks).Shares) != 0 {
			t.Errorf("%d %d %+v", n, d.Broken(Fireworks), d.Jar(Fireworks))
		}
		return n
	}
	d.fill(t, "a", "b")
	chip("c", 20)
	d.clock = d.clock.Add(24 * time.Hour)
	chip("c", 19)
	_, err := d.Break(Fireworks)
	refused(t, err, errJarNotFull)
	chip("c", 1)
	full := d.Jar(Fireworks)
	n := smash()
	_, err = d.Break(Fireworks)
	refused(t, err, errJarNotFull)
	d.same(t)
	must(t, d.Save())
	d.same(t)

	must(t, d.Refund(n))
	if !reflect.DeepEqual(d.Jar(Fireworks), full) || d.Broken(Fireworks) != 0 {
		t.Errorf("%+v, not %+v, broken by %d", d.Jar(Fireworks), full, d.Broken(Fireworks))
	}
	d.same(t)
	d.clock = d.clock.Add(jarWaits)
	_, err = d.PourBack(Fireworks)
	refused(t, err, errJarNotDue)

	n = smash()
	chip("a", 20)
	must(t, d.Refund(n))
	if jar := d.Jar(Fireworks); jar.Coins != 140 || jar.of("a") != 60 || jar.of("b") != 40 {
		t.Errorf("coins of the next round are lost: %+v", jar)
	}
	d.same(t)
	n = smash()
	d.fill(t, "e", "f", "g")
	must(t, d.Refund(smash()))
	if d.Broken(Fireworks) != n {
		t.Error("broken by", d.Broken(Fireworks), "not", n)
	}
	if d.Coins("a") != 20 || d.Coins("b") != 40 || d.Coins("e") != 40 {
		t.Error(d.Coins("a"), d.Coins("b"), d.Coins("e"))
	}
	must(t, d.Save())
	d.same(t)
}

func TestPourBack(t *testing.T) {
	d := open(t)
	d.arrive(t, "a", "b")
	_, err := d.PourBack(Fireworks)
	refused(t, err, errJarNotDue)
	start := d.clock
	chip := func(who string, amount int) error {
		_, err := d.Chip(who, Fireworks, amount)
		return err
	}
	must(t, chip("a", 20))
	d.clock = d.clock.Add(24 * time.Hour)
	must(t, chip("b", 5))
	must(t, d.Save())
	must(t, chip("a", 3))
	d.same(t)
	d.clock = start.Add(jarWaits - time.Second)
	_, err = d.PourBack(Fireworks)
	refused(t, err, errJarNotDue)

	d.clock = start.Add(jarWaits)
	d.stuck = errors.New("full")
	_, err = d.PourBack(Fireworks)
	refused(t, err, ErrNotWritten)
	refused(t, chip("a", 1), ErrNotWritten)
	if d.Jar(Fireworks).Coins != 28 || d.Coins("a") != welcome-23 {
		t.Error("something has changed")
	}
	d.stuck = nil
	n := d.state.N
	back, err := d.PourBack(Fireworks)
	must(t, err)
	if want := []Share{{"a", 23}, {"b", 5}}; !reflect.DeepEqual(back, want) || d.state.N != n+1 || d.Coins("a") != welcome || d.Coins("b") != welcome {
		t.Error(back, d.Coins("a"), d.Coins("b"))
	}
	if jar := d.Jar(Fireworks); jar.Coins != 0 || len(jar.Shares) != 0 || !jar.Due.IsZero() {
		t.Errorf("%+v", jar)
	}
	_, err = d.PourBack(Fireworks)
	refused(t, err, errJarNotDue)
	d.same(t)
	must(t, d.Save())
	d.same(t)
	must(t, chip("a", 1))
	if due := d.Jar(Fireworks).Due; !due.Equal(d.clock.Add(jarWaits)) {
		t.Error("the next round is due", due)
	}
	must(t, d.Check())
}

func TestRecord(t *testing.T) {
	d := open(t)
	d.arrive(t, "a")
	must(t, d.record(&Entry{Why: "wheel", Who: "a", Counts: map[string]int{"wheel": 1, "bonus": 5}}))
	must(t, d.record(&Entry{Why: "wheel", Who: "a", Counts: map[string]int{"bonus": 3}}))
	if done := d.today("a").Done; done["wheel"] != 1 || done["bonus"] != 8 {
		t.Error("what was done today:", done)
	}
	d.same(t)
	d.clock = d.clock.Add(24 * time.Hour)
	if done := d.today("a").Done; len(done) != 0 {
		t.Error("the next day begins with", done)
	}
}
