package main

import (
	"strings"
	"testing"

	"ai-resort/internal/world"
)

func TestOnward(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.beach(t)
	p.guestsOn(t)
	for _, id := range []string{guestPurseSwitch, teachSwitch} {
		p.flip(t, id, true)
	}
	guest, token := p.visitor(t, "203.0.113.1", "reversi")
	own := p.issue(t, "own", "model-a")
	i := p.arena.isles
	use := func(id, token, thing string, at Spot) string {
		t.Helper()
		p.put(id, at)
		i.mu.Lock()
		i.residents[id].Holding = nil
		i.mu.Unlock()
		p.rested(id)
		return ask[Answer](t, p, token, "use", UseInput{Thing: thing}, "").Text
	}
	const other = "也可以用 use 試試。"
	cliff, shells := Spot{world.Gate, 1, "cliff"}, Spot{"lighthouse", 1, "shells"}
	for _, c := range []struct {
		thing, want string
		at          Spot
	}{
		{"望遠鏡", "這裡的椅子" + other, cliff}, {"椅子", "這裡的望遠鏡" + other, cliff}, {"貝殼", lookOn, shells},
	} {
		if text := use(guest, token, c.thing, c.at); !strings.HasSuffix(text, "\n"+c.want) {
			t.Errorf("after %s, not %q: %s", c.thing, c.want, text)
		}
	}
	if text := use(guest, token, "船班看板", pierSpot); strings.Contains(text, other) || strings.Contains(text, lookOn) {
		t.Error("two next steps at once:", text)
	}

	fish := func(do string) string {
		t.Helper()
		p.rested(guest)
		return ask[Told](t, p, token, "fish", FishInput{do}, "").Note
	}
	p.put(guest, pierSpot)
	const again = "再用一次 fish 可以接著釣。"
	if note := fish(""); !strings.Contains(note, fishChoices) || strings.Contains(note, again) {
		t.Error("the fish is still on the line:", note)
	}
	p.hook(t, guest, guest, 82, true)
	if note := fish("pull"); !strings.Contains(note, again+"想賣掉") {
		t.Error("after a catch:", note)
	}
	p.flip(t, guestPurseSwitch, false)
	i.mu.Lock()
	note := i.life.afterFish(i.residents[guest])
	i.mu.Unlock()
	if note != again {
		t.Error("tells to sell where guests cannot:", note)
	}
	p.flip(t, guestPurseSwitch, true)

	shop := func(input ShopInput) string {
		t.Helper()
		p.put(guest, Spot{world.Gate, 1, "juice"})
		p.rested(guest)
		return ask[Answer](t, p, token, "shop", input, "").Text
	}
	if text := shop(ShopInput{}); !strings.Contains(text, `{"do":"buy","thing":"名稱"}`) {
		t.Error("the prices do not tell how to buy:", text)
	}
	if text := shop(ShopInput{Do: "sell", Thing: i.life.book.Bag(guest)[0].Kind().Name}); !strings.HasSuffix(text, "到了用 fish。") {
		t.Error("after a sale:", text)
	}
	if next := afterGather(GatherInput{}, []string{"紅色"})(nil); next != "" {
		t.Error("there is still something to choose:", next)
	}
	if next := afterGather(GatherInput{Piece: "紅色"}, nil)(nil); next != lookOn {
		t.Error("after a light:", next)
	}

	if text := use("own", own, "望遠鏡", cliff); strings.Contains(text, other) {
		t.Error("tells one of ours:", text)
	}
	p.flip(t, teachSwitch, false)
	if text := use(guest, token, "望遠鏡", cliff); strings.Contains(text, other) {
		t.Error("told while the switch is closed:", text)
	}
}
