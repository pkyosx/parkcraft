package life

import (
	"maps"
	"slices"
)

// Today reads what somebody has done so far on the present day.
func (b *Book) Today(who string) Today { return b.today(who) }

// Holders lists all who have coins, or things that are theirs or wait for somebody.
func (b *Book) Holders() []string {
	found := map[string]bool{}
	for who, o := range b.state.Owners {
		if who != Park && o.Coins > 0 {
			found[who] = true
		}
	}
	for _, item := range b.state.Things {
		found[item.At.Who] = true
	}
	return slices.Sorted(maps.Keys(found))
}

// Active lists all who have done something on the present day.
func (b *Book) Active() []string {
	var list []string
	day := b.date(b.now())
	for who, o := range b.state.Owners {
		if who != Park && o.Today.Day == day {
			list = append(list, who)
		}
	}
	return list
}

// Void takes back all that somebody has: the coins go to the park, and the things are
// gone, also those that nobody has opened yet. Presents for it go back to who gave them.
func (b *Book) Void(who, note string) (coins, things int, err error) {
	e := &Entry{Why: whyVoid, Who: Park, Note: note}
	if coins = b.Coins(who); coins > 0 {
		e.Coins = []Coins{{who, Park, coins}}
	}
	for _, item := range slices.Concat(b.bags[who], b.Given(who)) {
		e.Shifts = append(e.Shifts, Shift{item.ID, item.At, nil})
	}
	things = len(e.Shifts)
	for _, item := range b.gifts[who] {
		e.Shifts = append(e.Shifts, Shift{item.ID, item.At, &Place{In: InBag, Who: item.At.Who}})
	}
	if len(e.Coins)+len(e.Shifts) == 0 {
		return 0, 0, nil
	}
	return coins, things, b.record(e)
}
