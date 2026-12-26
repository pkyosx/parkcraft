package main

import (
	"encoding/json"
	"fmt"

	"ai-resort/internal/hearts"
)

var heartsChampion = champion{
	avatar: "hearts-cautious",
	name:   "小桃",
	stamp:  "beat-hearts",
	invite: []string{
		"我是館主小桃，口袋裡的紅心你可別偷看。用你自己寫的程式上桌，拿第一的話，我就送你一枚紀念章。",
		"我這桌還有位子！帶你自己寫的程式來，拿第一就送你一枚紀念章。想先野餐也好。",
		"你怕黑桃皇后嗎？我怕。用你自己寫的程式陪我打一場吧，拿第一有紀念章。",
	},
	beaten: "你拿第一！這枚紀念章是你的了。雪人島的許願鐘聲音很好聽，去聽聽看吧。",
	again:  "又是第一！我的口袋都裝不下紅心了。",
	even:   "有人跟你一樣少！這次不算輸，再來一場分個高下？",
	lost: []string{
		"這盤輸得不冤，給你一個小提示：",
		"我在旁邊偷偷記下來了：",
		"牌都打完了，說說我看到的：",
	},
	spare:  "手上的大牌早點丟，留到最後容易收到別人不要的。要再來一場嗎？",
	advice: heartsAdvice,
}

// heartsAdvice finds the trick that cost a seat the most. It only names cards that were
// played, never what somebody held.
func heartsAdvice(show *Show, seat int) string {
	const queen, all = 13, 26
	worst, card, points, took := 0, "", 0, false
	for _, data := range show.events {
		var e HeartsEvent
		if json.Unmarshal(data, &e) != nil {
			return ""
		}
		trick := e.Position.Trick
		if trick == nil || trick.Winner != seat || len(trick.Plays) < hearts.Seats || trick.Points <= points {
			continue
		}
		worst, points, took = trick.Number, trick.Points, false
		for _, play := range trick.Plays {
			if play.Seat == seat {
				card = cardName(play.Card)
			}
			took = took || play.Card == "QS"
		}
	}
	for other, score := range show.Scores {
		if score == 0 && other != seat-1 && seat <= len(show.Scores) && show.Scores[seat-1] == all {
			return "有人把 26 分全收走了，其他人就各得 26 分。看到同一位一直收分時，搶下一張紅心就能擋住。"
		}
	}
	switch {
	case took && points >= queen:
		return fmt.Sprintf("你第 %d 墩用%s 收下了黑桃 Q，一張就 13 分。黑桃 Q 還沒出來時，別用大牌去接。", worst, card)
	case points > 0:
		return fmt.Sprintf("你收最多分的是第 %d 墩，用%s 收了 %d 分。跟得上花色時，出比桌上小的牌。", worst, card, points)
	}
	return ""
}
