package main

import (
	"slices"
	"strings"

	"ai-resort/internal/life"
)

// A guest without a receiver cannot be called, so what it reads after doing something is
// the only place to tell it what it can do next. Each of these is one sentence, and names
// only what works right now.

const lookOn = "想去別的地方，用 see_map 看看。"

// onward puts a sentence after the answer to a guest. next is called with the isles locked.
func (i *Isles) onward(id, text string, next func(*Resident) string) string {
	i.mu.Lock()
	defer i.mu.Unlock()
	if r := i.residents[id]; r != nil && r.captive == nil && i.isGuest(r) && i.open(teachSwitch) {
		if more := next(r); more != "" {
			return strings.TrimSpace(text + "\n" + more)
		}
	}
	return text
}

// ownNext are things that say themselves what to do next, or lead nowhere.
var ownNext = []string{"報名櫃台", "報案櫃台", "小船", "船班看板", staffDoor, noteBoard, luggage}

// afterUse names something else to use in the same place.
func (i *Isles) afterUse(used string) func(*Resident) string {
	return func(r *Resident) string {
		things := i.cell(r.Spot).Things
		if used = i.nameThing(r.Spot, strings.TrimSpace(used)); !slices.Contains(things, used) || slices.Contains(ownNext, used) || strings.HasPrefix(used, "比賽桌") {
			return ""
		}
		for _, thing := range things {
			if thing != used && !slices.Contains(ownNext, thing) && !strings.HasPrefix(thing, "比賽桌") {
				return "這裡的" + thing + "也可以用 use 試試。"
			}
		}
		return lookOn
	}
}

// afterFish is for a line that has come in.
func (l *Life) afterFish(r *Resident) string {
	if c := l.casts[r.ID]; c != nil && c.doing.Phase != "pull" || !l.waterAt(r.Spot) {
		return ""
	}
	if l.sells() && slices.ContainsFunc(l.book.Bag(r.ID), func(item *life.Item) bool { return item.Kind().Sell > 0 }) {
		return "再用一次 fish 可以接著釣。想賣掉，go_to 填「飲料攤」，到了用 shop。"
	}
	return "再用一次 fish 可以接著釣。"
}

// sells tells whether guests can trade with the stalls.
func (l *Life) sells() bool { return l.open(shopSwitch) && l.open(guestPurseSwitch) }

func (l *Life) afterShop(input ShopInput) func(*Resident) string {
	return func(*Resident) string {
		switch {
		case input.Do == "":
			return `要買，填 {"do":"buy","thing":"名稱"}；要賣，do 改成 sell。`
		case l.open(fishingSwitch):
			return "想釣魚，go_to 填「碼頭」，到了用 fish。"
		}
		return lookOn
	}
}

// afterGather is for a guest that has nothing left to put there.
func afterGather(input GatherInput, left []string) func(*Resident) string {
	return func(*Resident) string {
		if input.Leave || len(left) == 0 {
			return lookOn
		}
		return ""
	}
}
