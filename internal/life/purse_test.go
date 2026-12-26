package life

import (
	"slices"
	"testing"
)

func TestVoid(t *testing.T) {
	d := open(t)
	d.arrive(t, "guest", "friend")
	d.caught(t, "guest", "boot", 20)
	given := d.caught(t, "guest", "mackerel", 20).Item
	if _, err := d.Give("guest", "friend", given.ID, "gate/1/pier", false, ""); err != nil {
		t.Fatal(err)
	}
	present := d.caught(t, "friend", "boot", 20).Item
	if _, err := d.Give("friend", "guest", present.ID, "gate/1/pier", false, ""); err != nil {
		t.Fatal(err)
	}
	coins, things, err := d.Void("guest", "Alice")
	if err != nil || coins != welcome || things != 3 {
		t.Fatal(coins, things, err)
	}
	for range 2 {
		if d.Coins("guest") != 0 || len(d.Bag("guest"))+len(d.Given("guest"))+len(d.Gifts("friend")) != 0 {
			t.Error("something is left")
		}
		if d.Coins("friend") != welcome || !slices.ContainsFunc(d.Bag("friend"), func(i *Item) bool { return i.ID == present.ID }) {
			t.Error("the present did not go back to who gave it")
		}
		if slices.Contains(d.Holders(), "guest") || !slices.Contains(d.Holders(), "friend") {
			t.Error(d.Holders())
		}
		if err := d.Check(); err != nil {
			t.Error(err)
		}
		d.restart(t)
	}
	if coins, err := d.Arrive("guest", false); err != nil || coins != 0 {
		t.Error("paid again on the same day", coins, err)
	}
	if coins, things, err := d.Void("guest", "Alice"); err != nil || coins+things != 0 {
		t.Error(coins, things, err)
	}
}

func TestToday(t *testing.T) {
	d := open(t)
	d.arrive(t, "one", "two")
	fish := d.caught(t, "one", "mackerel", 20).Item
	paid, err := d.Sell("one", fish.ID)
	if err != nil {
		t.Fatal(err)
	}
	hat, err := d.Buy("one", "sailor", "gate/pier")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Return("one", hat.ID); err != nil {
		t.Fatal(err)
	}
	boot := d.caught(t, "one", "boot", 20).Item
	if _, err := d.Leave("one", boot.ID, "gate/1/pier", false, ""); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.Accept("two", boot.ID); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if one := d.Today("one"); one.Paid != welcome+paid || one.Picked != 0 {
			t.Error("a return counts as pay, or something is missing:", one, paid)
		}
		if two := d.Today("two"); two.Paid != welcome || two.Picked != 1 || !slices.Equal(two.From, []string{"one"}) {
			t.Error(two)
		}
		if active := d.Active(); len(active) != 2 {
			t.Error(active)
		}
		d.restart(t)
	}
	d.clock = d.clock.AddDate(0, 0, 1)
	if one := d.Today("one"); one.Paid != 0 || len(d.Active()) != 0 {
		t.Error("yesterday still counts", one, d.Active())
	}
}
