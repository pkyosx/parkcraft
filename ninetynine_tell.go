package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"ai-resort/internal/ninetynine"
)

// tellNinetynine puts one event, as viewers get it, into words.
func tellNinetynine(event json.RawMessage, name func(seat int) string) string {
	var e NinetynineEvent
	if err := json.Unmarshal(event, &e); err != nil {
		return "正在比賽。"
	}
	return e.tell(name)
}

// tell says what just happened, how high the count is, who is left and who is up.
func (e NinetynineEvent) tell(name func(seat int) string) string {
	p := e.Position
	var told string
	switch e.Action {
	case "deal":
		return fmt.Sprintf("剛發完牌，桌上 0 點，%s先出。點數不能超過 99。", name(p.Seat))
	case "out":
		told = fmt.Sprintf("%s手上的牌都會超過 99，出局。", name(e.Seat))
	case "play":
		told = fmt.Sprintf("%s剛出了%s%s。", name(e.Seat), cardName(e.Card), effectOf(e, name))
	}
	var left, places []string
	for seat := 1; seat <= ninetynine.Seats; seat++ {
		if !slices.ContainsFunc(p.Outs, func(out ninetynine.Out) bool { return out.Seat == seat }) {
			left = append(left, name(seat))
		}
	}
	if p.Reason != "" {
		for _, out := range slices.Backward(p.Outs) {
			places = append(places, name(out.Seat))
		}
		return told + fmt.Sprintf("比賽結束，%s撐到最後，獲勝。後面依序是%s。", strings.Join(left, "、"), strings.Join(places, "、"))
	}
	if len(p.Outs) > 0 {
		told += fmt.Sprintf("場上剩下%s。", strings.Join(left, "、"))
	}
	return told + fmt.Sprintf("桌上 %d 點，輪到%s。", p.Total, name(p.Seat))
}

func effectOf(e NinetynineEvent, name func(seat int) string) string {
	switch {
	case e.Target > 0:
		return "，指定" + name(e.Target)
	case e.Card.Rank() == "4":
		return "，方向迴轉"
	case e.Card == "AS":
		return "，點數歸零"
	case e.Card.Rank() == "K":
		return "，點數變成 99"
	case e.Change < 0:
		return fmt.Sprintf("，減 %d 點", -e.Change)
	}
	return ""
}
