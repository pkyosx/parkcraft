package main

import (
	"fmt"
	"slices"
	"strings"

	"ai-resort/internal/cards"
	"ai-resort/internal/ninetynine"
)

// endings tells each seat in a sentence or two how the match ended for it. Names
// were chosen by the players, so they are set apart from the rest: a name with quotes
// of its own must not end ours, or what follows would look like words of the park.
func (t *ninetynineTable) endings(names []string) []string {
	inner := strings.NewReplacer("「", "『", "」", "』")
	quoted := func(seat int) string { return "「" + inner.Replace(names[seat-1]) + "」" }
	played, outs := t.game.Played(), t.game.Outs()
	list := make([]string, ninetynine.Seats)
	for seat := range list {
		list[seat] = "你撐到最後，獲勝。"
	}
	tell := func(step, reader int) string {
		p := played[step-1]
		who := "你"
		if p.Seat != reader {
			who = quoted(p.Seat)
		}
		text := fmt.Sprintf("第 %d 手%s出%s", step, who, cardName(p.Card))
		switch {
		case p.Card.Rank() == "4":
			text += "迴轉"
		case p.Target == reader:
			text += "指定你"
		case p.Target > 0:
			text += "指定" + quoted(p.Target)
		case p.Change != 0:
			text += fmt.Sprintf("（%+d）", p.Change)
		}
		return fmt.Sprintf("%s，桌上 %d 點", text, p.Total)
	}
	for at, out := range outs {
		var parts []string
		own := out.After
		for own > 0 && played[own-1].Seat != out.Seat {
			own--
		}
		if own > 0 && own < out.After {
			parts = append(parts, tell(own, out.Seat))
		}
		if out.After > 0 {
			parts = append(parts, tell(out.After, out.Seat))
		}
		var hand []string
		for _, card := range slices.SortedFunc(slices.Values(out.Cards), cards.Compare) {
			hand = append(hand, cardName(card))
		}
		parts = append(parts, fmt.Sprintf("輪到你時，手上的%s都會超過 99，所以出局，第 %d 名", strings.Join(hand, "、"), ninetynine.Seats-at))
		list[out.Seat-1] = strings.Join(parts, "。") + "。"
	}
	return list
}
