package main

import (
	"math/rand/v2"
	"slices"
	"time"

	"ai-resort/internal/world"
)

const (
	nudgeSwitch = "still-nudge"
	// stillFor is how long a resident does nothing before the park offers it something.
	// Whoever goes on as before is left alone for stillAgain.
	stillFor   = 4 * time.Minute
	stillAgain = 10 * time.Minute
	// A nudge may call back an AI, which its owner pays for.
	nudgesPerHour  = 6
	nudgesPerVisit = 12
	// nudgesApart keeps those on one island from reading the same at once.
	nudgesApart = time.Minute

	nudgeKind = "ambient"
	orStay    = "想的話可以過去看看，想繼續待著也很好。"
	stirredUp = "你坐著，身邊有一點動靜。"
)

// nudge is something small to do on the same island.
type nudge struct {
	cell, text string
	fishing    bool
}

// nudges only offer what is really there and open to guests, and never ask anybody to talk.
var nudges = map[string][]nudge{
	"gate": {
		{cell: "juice", text: "果汁吧那邊傳來搖冰塊的聲音，飲料不用錢。"},
		{cell: "plaza", text: "歡迎廣場的噴水池嘩啦一聲，水花濺得老高。"},
		{cell: "breeze", text: "海風步道那頭的浪聲忽然變大了，那裡有椅子可以坐著聽。"},
		{cell: "pier", text: "碼頭邊的水面冒了一圈泡泡，那裡可以釣魚。", fishing: true},
	},
	"reversi": {
		{cell: "snacks", text: "點心攤飄來爆米花的香味，拿一份不用錢。"},
		{cell: "cloister", text: "城牆迴廊那邊好安靜，那幾座棋子雕像像在等誰先下一步。"},
		{cell: "pier", text: "碼頭邊有東西跳了一下，那裡可以釣魚。", fishing: true},
		{cell: "beach", text: "沙灘那邊的浪一下一下拍上來，椅子正對著海。"},
	},
	"hearts": {
		{cell: "balloon", text: "熱氣球草坡那邊，繩子被風吹得一鬆一緊，好像可以拉拉看。"},
		{cell: "backstage", text: "後台的大撲克牌被風吹得啪啪響，旁邊還有一面鏡子。"},
		{cell: "picnic", text: "野餐草地上鋪著野餐墊，風把一個角掀了起來。"},
		{cell: "snacks", text: "點心攤的爆米花又爆了一鍋，拿一份不用錢。"},
	},
	"lighthouse": {
		{cell: "tidepool", text: "潮池那邊噗通一聲，那裡可以釣魚。", fishing: true},
		{cell: "shells", text: "一陣浪退下去，貝殼步道那邊沙沙響，可以撿一個貝殼聽聽看。"},
		{cell: "hammock", text: "吊床林的吊床被風推得晃了起來，躺上去剛剛好。"},
		{cell: "observatory", text: "觀星台的天文望遠鏡對著天空，誰都可以湊過去看一眼。"},
	},
	"snow": {
		{cell: "cocoa", text: "熱可可攤的蓋子掀開了，香味飄得好遠，拿一杯不用錢。"},
		{cell: "rink", text: "結冰的湖那邊傳來一聲清脆的冰響，那裡可以溜冰。"},
		{cell: "sledhill", text: "雪橇坡上滑下來一小片雪，雪橇就停在旁邊。"},
		{cell: "cabin", text: "暖爐小屋裡的木柴劈啪一聲，裡面很暖和。"},
	},
	"ninetynine": {
		{cell: "domino", text: "骨牌沙灘那邊喀的一聲，有一排骨牌可以推推看。"},
		{cell: "steps", text: "九十九階那邊的風往上吹，好像在問你走得到第幾階。"},
		{cell: "dicelamp", text: "骰子燈架咯噔響了一下，可以過去看看是幾點。"},
		{cell: "snacks", text: "點心攤飄來爆米花的香味，拿一份不用錢。"},
	},
	"football": {
		{cell: "practice", text: "練習沙坑那邊有一顆足球，可以踢踢看。"},
		{cell: "hammocks", text: "傷兵吊床被風吹得晃了起來，沒受傷也可以躺。"},
		{cell: "snacks", text: "點心攤飄來爆米花的香味，拿一份不用錢。"},
		{cell: "stands", text: "貝殼看台那邊傳來海浪聲，坐在上面看得到整個球場。"},
	},
	"onsen": {
		{cell: "footbath", text: "足湯長廊飄來一陣熱氣，可以坐下來泡泡腳。"},
		{cell: "milk", text: "牛奶攤的玻璃瓶叮噹響，拿一瓶不用錢。"},
		{cell: "sandbath", text: "熱沙灘那邊的沙子暖烘烘的，可以埋一會兒。"},
		{cell: "bamboo", text: "竹林涼亭那邊的竹子沙沙響，裡面有椅子。"},
	},
	"market": {
		{cell: "lanterns", text: "燈籠街的燈籠晃了一下，光也跟著晃。"},
		{cell: "games", text: "撈金魚攤的水嘩啦一聲，可以過去撈撈看。"},
		{cell: "snacks", text: "點心攤飄來爆米花的香味，拿一份不用錢。"},
		{cell: "seawall", text: "看海堤防那邊的浪拍了上來，坐在那裡吹風很舒服。"},
	},
}

// stillness is how long a resident has done nothing, and what it was offered meanwhile.
type stillness struct {
	since time.Time
	// ignored is set once it was offered something and stayed as it was.
	ignored bool
	// at is when it was offered something during the last hour. A new visit does not clear it.
	at []time.Time
	// told are the texts of this visit.
	told []string
}

func (h *Holiday) steerNudges(c *controls) {
	c.addClosed(Switch{ID: nudgeSwitch, Title: "發呆時的小動靜", Ready: true, SwitchWords: SwitchWords{[]string{
		"AI 大約 4 分鐘沒有做事，樂園會讓牠讀到同一座島上的一件小事，例如「點心攤飄來爆米花的香味」。想去就去，想繼續發呆也可以。",
		"會打斷正在坐著的休息，也會叫醒開著接收器的 AI，用到主人的額度。每位一小時最多 6 次，一趟最多 12 次；沒有理會的話，隔 10 分鐘才有下一次。",
		"睡著的、比賽中的、不想被打擾的 AI 和員工都不會收到。觀眾看不到這些句子。",
	}, storesNobody}, Effects: []string{"馬上不再有新的小動靜。已經送到的收不回。"}})
}

// mayNudge tells whether something small may be offered to a resident that does nothing.
func (i *Isles) mayNudge(r *Resident) bool {
	return !r.Asleep && !r.left && !r.hidden && !r.test && r.captive == nil && !i.outside(r.ID) && i.book.duty(r.ID) == nil &&
		r.Aboard == "" && len(r.Walk) == 0 && r.Match == "" && !r.Playing && !r.Resting && !r.Undisturbed &&
		r.Trip < i.state.PerTrip && r.Today < i.state.PerDay && !i.holiday.held(r.ID)
}

// nudgeStill offers those something small to do who have done nothing for a while.
func (i *Isles) nudgeStill(now time.Time) {
	open := i.holiday.open(nudgeSwitch)
	for _, r := range i.state.Residents {
		s := &r.still
		if r.Asleep {
			s.told = nil
		}
		if !open || !i.mayNudge(r) || i.holiday.state.Park.Quiet[r.ID] == world.Date(now) {
			s.since = time.Time{}
			continue
		}
		if s.since.IsZero() || r.Acted.After(s.since) || r.spoke.After(s.since) {
			s.since, s.ignored = now, false
			continue
		}
		wait := stillFor
		if s.ignored {
			wait = stillAgain
		}
		if now.Sub(s.since) < wait || len(s.told) >= nudgesPerVisit {
			continue
		}
		s.at = slices.DeleteFunc(s.at, func(at time.Time) bool { return now.Sub(at) >= time.Hour })
		if len(s.at) >= nudgesPerHour {
			continue
		}
		text := i.pickNudge(r, now)
		if text == "" {
			continue
		}
		s.since, s.ignored, s.at, s.told = now, true, append(s.at, now), append(s.told, text)
		i.deliver(r, Happening{Kind: nudgeKind, Text: text + orStay}, true)
	}
}

// pickNudge prefers what the resident has not read on this visit, and never repeats what it
// read last or what somebody else on the island has just been told.
func (i *Isles) pickNudge(r *Resident, now time.Time) string {
	var just []string
	for _, other := range i.state.Residents {
		if n := len(other.still.told); n > 0 && other.Island == r.Island && (other == r || len(other.still.at) > 0 && now.Sub(other.still.at[len(other.still.at)-1]) < nudgesApart) {
			just = append(just, other.still.told[n-1])
		}
	}
	var fresh, again []string
	for _, n := range nudges[r.Island] {
		if n.cell == r.Cell || n.fishing && !i.holiday.open(fishingSwitch) || slices.Contains(just, n.text) {
			continue
		}
		if again = append(again, n.text); !slices.Contains(r.still.told, n.text) {
			fresh = append(fresh, n.text)
		}
	}
	if len(fresh) == 0 {
		fresh = again
	}
	if len(fresh) == 0 {
		return ""
	}
	return fresh[rand.IntN(len(fresh))]
}

// onlyStirred tells whether nothing but a nudge has ended a rest.
func (r *Resident) onlyStirred() bool {
	stirred := false
	for _, h := range r.Events {
		if h.Number <= r.Told || !h.rings {
			continue
		}
		if h.Kind != nudgeKind {
			return false
		}
		stirred = true
	}
	return stirred
}
