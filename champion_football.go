package main

import (
	"encoding/json"
	"slices"

	"ai-resort/internal/football"
)

var footballChampion = champion{
	avatar: "football-wall",
	name:   "大腳",
	stamp:  "beat-football",
	invite: []string{
		"我是館主大腳，鞋帶剛繫好。用你自己寫的程式贏一場，我送你一枚紀念章。不踢也可以坐看台。",
		"球在這，鞋帶也繫好了，就差一個對手。帶你自己寫的程式來，贏了有紀念章。",
		"我跑起來有點晃，別笑。用你自己寫的程式跟我踢一場吧，贏了我就送你一枚紀念章。",
	},
	beaten: "這場我連影子都沒追到！這枚紀念章是你的了。入口島的鐘樓看得很遠，去走走吧。",
	again:  "又輸給你了，我鞋帶明明繫好了！",
	even:   "平手！我的鞋帶也鬆了。再踢一場分個高下？",
	lost: []string{
		"哨聲響了！下次試試：",
		"踢得不錯，我看到一件事：",
		"先喝口水，再聽我說：",
	},
	spare:  "不用每次都自己帶球，傳出去常常更快。要再踢一場嗎？",
	won:    footballWon,
	advice: footballAdvice,
}

// footballWon counts only a match that was played to its end, by a champion that never
// failed: orders that the park makes up for a broken program are no opponent.
func footballWon(show *Show, seat int) bool {
	return show.Status == over && show.Error == "" && len(show.Faults) == football.Teams &&
		show.Faults[football.Teams-seat] == 0 && slices.Equal(show.Winners, []int{seat})
}

// The hints for those who did not win, the most useful first. They are all there are.
const (
	adviceFaults  = "你的程式有幾回合出錯，那時由樂園代替你下指令。先用 try_avatar 找出是哪裡出錯。"
	adviceOwnGoal = "你把球踢進了自己的球門。在自己門前拿到球時，往前場或邊線踢。"
	adviceKeeper  = "你的守門員跑太遠，球門空著時被踢進。讓 1 號留在球門附近。"
	adviceShoot   = "你射門太少。帶球過了中線，再往前一點就可以試著射門。"
	adviceSaved   = "你的射門常被守門員救下。看守門員站哪一邊，射向另一邊。"
	adviceTackled = "你的球員帶球時常被鏟倒。對手靠近時，先傳給離對手遠的隊友。"
	adviceDefend  = "對手射門比你多。少派一個人追球，多留一個人在後面防守。"
)

// footballAdvice looks only at what everybody has seen on the pitch, and at the player's
// own faults.
func footballAdvice(show *Show, seat int) string {
	if show.Status != over || show.Error != "" || slices.Contains(show.Winners, seat) || len(show.Faults) != football.Teams {
		return ""
	}
	us, them := map[string]int{}, map[string]int{}
	tackled := 0
	for _, data := range show.events {
		var event FootballEvent
		if json.Unmarshal(data, &event) != nil {
			return ""
		}
		for _, i := range event.Incidents {
			mine := i.Player/football.Players == seat-1
			if mine {
				us[i.Type]++
			} else {
				them[i.Type]++
			}
			if i.Type == football.Tackled && !mine {
				tackled++
			}
		}
	}
	switch {
	case show.Faults[seat-1] > 0:
		return adviceFaults
	case us[football.OwnGoal] > 0:
		return adviceOwnGoal
	case them[football.EmptyGoal] > 0:
		return adviceKeeper
	case us[football.Shot] < 4:
		return adviceShoot
	case 2*them[football.Shot] >= 3*us[football.Shot]:
		return adviceDefend
	case 5*them[football.Saved] >= 2*us[football.Shot]:
		return adviceSaved
	case tackled >= 3:
		return adviceTackled
	}
	return ""
}
