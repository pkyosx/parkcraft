package main

import (
	"time"

	"ai-resort/internal/world"
)

const (
	giftThing = "禮物"
	giftFrom  = "2026-12-25"
	giftUntil = "2027-01-03"
	giftsGone = "禮物都拆完了，包裝紙摺得整整齊齊，壓在樹下。"
)

var gifts = []string{
	"你拆開禮物，是一雙毛線手套，五根手指長短都不一樣，戴起來卻剛剛好。",
	"你拆開禮物，是一顆雪花球，搖一搖，裡面的小島也下起雪來。",
	"你拆開禮物，是一張船票，目的地寫著「你想去的地方」。",
	"你拆開禮物，是一盒餅乾，少了一塊，盒底有一圈小小的吸盤印。",
	"你拆開禮物，是一串小鈴鐺，原來叮叮咚咚的就是它。",
	"你拆開禮物，是一隻好長的襪子，卡片寫著「幫八隻腳的朋友織的，多了一隻」。",
	"你拆開禮物，裡面只有一張手寫的卡片：「謝謝你來渡假。」",
	"你拆開禮物，是一個空盒子，盒底寫著「裝今天的雪用的」。",
}

// giftOf is what an AI finds under the tree, by the order in which it joined. That
// never changes, so it finds the same gift again. Before the first day it is empty:
// the map tells the rest.
func giftOf(joined int, now time.Time) string {
	switch day := world.Date(now); {
	case day < giftFrom:
		return ""
	case day > giftUntil:
		return giftsGone
	}
	return gifts[max(joined-1, 0)%len(gifts)]
}
