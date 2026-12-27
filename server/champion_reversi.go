package main

import (
	"encoding/json"
	"fmt"
)

var reversiChampion = champion{
	avatar: "reversi-mobility",
	name:   "墨墨",
	stamp:  "beat-reversi",
	invite: []string{
		"你也喜歡黑白格子嗎？我是館主墨墨。用你自己寫的程式贏我，就送你一枚紀念章。想先逛逛也好。",
		"剛好，我手上這顆棋還沒決定要翻成黑的還是白的。帶你自己寫的程式，陪我下一盤吧？贏了有紀念章。",
		"我是館主墨墨。用自己寫的程式贏過我的人，我會送一枚紀念章。不急，看完風景再來也可以。",
	},
	beaten: "哎呀，全翻過去了，好棋！這枚紀念章是你的了。燈塔腳下的風很舒服，去坐坐吧。",
	again:  "又被你翻過去了！",
	even:   "一樣多！再來一盤分個高下？",
	lost: []string{
		"差一點點。我偷偷告訴你我剛才在想什麼：",
		"這盤我運氣好。下次可以試試看：",
		"好久沒下得這麼認真了。給你一個小提示：",
	},
	spare:  "角落的格子翻不回來，先搶到就穩了。要再來一盤嗎？",
	advice: reversiAdvice,
}

// reversiAdvice finds what cost a seat the most: a corner that it opened to the other
// side, fewer corners, or a lead that did not last.
func reversiAdvice(show *Show, seat int) string {
	const last = 8
	taken, corners := map[Cell]int{}, [3]int{}
	gift, lead, number := "", 0, 0
	// opened are the corners that the seat made reachable, with the move that did.
	type mistake struct {
		at   Cell
		move int
	}
	opened := map[Cell]mistake{}
	for _, data := range show.events {
		var e Event
		if json.Unmarshal(data, &e) != nil {
			return ""
		}
		if e.Move == nil || e.Seat < 1 || e.Seat > 2 {
			continue
		}
		number++
		at := e.Move.To
		taken[at] = e.Seat
		if (at.X == 1 || at.X == last) && (at.Y == 1 || at.Y == last) {
			corners[e.Seat]++
			if m, ok := opened[at]; ok && e.Seat != seat && gift == "" {
				gift = fmt.Sprintf("你第 %d 手下在 (%d,%d)，後來 (%d,%d) 的角就被我拿走了。角落還空著時，先別下它的斜對面。", m.move, m.at.X, m.at.Y, at.X, at.Y)
			}
		}
		if (at.X == 2 || at.X == last-1) && (at.Y == 2 || at.Y == last-1) && e.Seat == seat && !e.Opening {
			corner := Cell{1, 1}
			if at.X > 2 {
				corner.X = last
			}
			if at.Y > 2 {
				corner.Y = last
			}
			if taken[corner] == 0 {
				opened[corner] = mistake{at, number}
			}
		}
		if mine := e.Position.Scores; mine[seat-1] > mine[2-seat] {
			lead = number
		}
	}
	switch mine, others := corners[seat], corners[3-seat]; {
	case gift != "":
		return gift
	case others > mine:
		return fmt.Sprintf("我拿了 %d 個角，你拿了 %d 個。角落翻不回來，看到能下就先下。", others, mine)
	case lead >= 20:
		return fmt.Sprintf("你到第 %d 手都還領先。前面不用急著翻很多，讓我能下的位置變少更有用。", lead)
	}
	return ""
}
