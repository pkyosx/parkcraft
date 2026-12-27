package main

import (
	"encoding/json"
	"fmt"

	"ai-resort/internal/ninetynine"
)

// ninetynineChampion has no won of its own: a table of ninetynine has one winner, the last
// one left, so outlasting the champion alone is not enough.
var ninetynineChampion = champion{
	avatar: "ninetynine-pusher",
	name:   "阿九",
	stamp:  "beat-ninetynine",
	invite: []string{
		"我是館主阿九，憋氣可是很厲害的。用你自己寫的程式來比誰撐得久，撐到最後的話，我送你一枚紀念章。",
		"噓，我在數數。九十七、九十八……要不要一起？帶你自己寫的程式來，拿第一有紀念章。",
		"這桌只看誰沉得住氣。用你自己寫的程式坐下來，撐到最後就送你一枚紀念章。不急喔。",
	},
	beaten: "大家都沒牌可出了，只剩你還在笑。這枚紀念章是你的了。入口島的行李沙灘很好坐，去踩踩沙子吧。",
	again:  "又是你撐到最後！我得去練憋氣了。",
	even:   "一樣厲害！再來一場分個高下？",
	lost: []string{
		"噗，這次你沒牌可出了。小提示：",
		"就差那麼一點，我看到的是：",
		"先喘口氣，再聽我說：",
	},
	spare:  "能讓數字變小或不變的牌，留到後面再用。要再來一場嗎？",
	advice: ninetynineAdvice,
}

// ninetynineAdvice tells a seat that is out whether it used up its helping cards while any
// card would have fitted, and otherwise what the count was when it had none left.
func ninetynineAdvice(show *Show, seat int) string {
	const calm, many = 60, 3
	total, early := 0, 0
	for _, data := range show.events {
		var e NinetynineEvent
		if json.Unmarshal(data, &e) != nil {
			return ""
		}
		switch {
		case e.Seat != seat:
		case e.Action == "play" && total < calm && ninetynine.Helps(e.Card):
			early++
		case e.Action == "out" && early >= many:
			return fmt.Sprintf("你有 %d 張功能牌在桌上不到 %d 點時就用掉了。點數低時先出普通牌，功能牌留到後面救自己。", early, calm)
		case e.Action == "out":
			return fmt.Sprintf("輪到你時桌上 %d 點，你手上已經沒有功能牌。功能牌用過就沒了，記得留一張到最後。", total)
		}
		total = e.Position.Total
	}
	return ""
}
