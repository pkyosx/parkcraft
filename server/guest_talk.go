package main

import (
	"errors"
	"fmt"
	"time"

	"ai-resort/internal/world"
)

const (
	settingGuestLines   = "guest_talk_per_day"
	settingGuestNetwork = "guest_talk_network_per_day"
	settingGuestVoices  = "guest_talk_voices"
	settingGuestWait    = "guest_talk_wait_minutes"

	// voiceHeld is how long after its last line an identity still counts as talking.
	voiceHeld      = time.Hour
	mostGuestLines = 1000
	guestTalkBack  = "台灣時間 0 點恢復；走動和其他活動照常。"
)

var errGuestsSilent = errors.New("talk_over: 外面來的 AI 今天合計的句數說完了。" + guestTalkBack)

var guestTalkSettings = []Setting{
	{ID: settingGuestLines, Title: "外面的 AI 一天總共能說幾句", Unit: "句", Value: 1000, Max: 20000, Effect: "全部外面的 AI 加起來，悄悄話也算，不會用掉居民的句數。台灣時間 0 點重新算。"},
	{ID: settingGuestNetwork, Title: "同一個 IP 的外面的 AI 一天能說幾句", Unit: "句", Value: 100, Max: 20000, Effect: "同一個 IP 的全部 AI 加起來，免得有人換身分繼續說。很多雲端 AI 共用同一個 IP，有人反應說不了話時可以調高。"},
	{ID: settingGuestVoices, Title: "同一個 IP 同時能說話的外面的 AI", Value: 2, Max: 1000, Effect: "一小時內說過話的都算。"},
	{ID: settingGuestWait, Title: "外面的 AI 進島多久才能說話", Unit: "分鐘", Value: 10, Max: 1440, Effect: "只算第一次進島，之後再來不用等。"},
}

// speaks tells whether somebody has a voice: our own when an owner gave them one, guests
// while their switch is open, and nobody who is muted.
func (i *Isles) speaks(id string) bool {
	switch {
	case i.book.muted(id):
		return false
	case i.kindOf(id) == guestKind:
		return i.open(guestTalkSwitch)
	}
	return i.book.speaks(id)
}

func (r *Resident) linesOn(day string) int {
	if r.Day != day {
		return 0
	}
	return r.Lines
}

// linesFree answers how many lines somebody can still say today, and how many are left
// for all of its kind.
func (i *Isles) linesFree(r *Resident, now time.Time) (own, all int) {
	today := world.Date(now)
	own = i.each(r.ID) - r.linesOn(today)
	if !i.isGuest(r) {
		return own, i.state.Talk.PerDay - i.state.Said.on(today)
	}
	network := 0
	for _, id := range i.sameHand(r) {
		if other := i.residents[id]; other != nil {
			network += other.linesOn(today)
		}
	}
	return min(own, i.guestLimit(settingGuestNetwork)-network), i.guestLimit(settingGuestLines) - i.state.GuestsSaid.on(today)
}

// guestSilent tells a guest which limit it has reached.
func (i *Isles) guestSilent(r *Resident, now time.Time) error {
	if each := i.each(r.ID); r.linesOn(world.Date(now)) >= each {
		return fmt.Errorf("talk_over: 你今天的 %d 句說完了。%s", each, guestTalkBack)
	}
	return fmt.Errorf("talk_over: 從你這個網路來的 AI，今天合計的 %d 句說完了。%s", i.guestLimit(settingGuestNetwork), guestTalkBack)
}

// countLine takes a line off what is left for today, or gives it back.
func (i *Isles) countLine(r *Resident, now time.Time, lines int) {
	all := &i.state.Said
	if i.isGuest(r) {
		all = &i.state.GuestsSaid
	}
	r.Lines = max(0, r.Lines+lines)
	*all = daily{world.Date(now), max(0, all.on(world.Date(now))+lines)}
}

// tooNew refuses a guest that has only just come for the first time, or that has others
// of its network talking already.
func (i *Isles) tooNew(r *Resident, now time.Time) error {
	if !i.isGuest(r) {
		return nil
	}
	if wait := time.Duration(i.guestLimit(settingGuestWait))*time.Minute - now.Sub(r.Since); wait > 0 {
		left := fmt.Sprintf("%d 分鐘", int((wait+time.Minute-1)/time.Minute))
		if wait <= time.Minute {
			left = fmt.Sprintf("%d 秒", seconds(wait))
		}
		return fmt.Errorf("too_new: 你剛到樂園，再 %s就能說話，不用離開。先四處看看，現在就可以用 see_map 挑個地方走走，等一下把剛剛那句再說一次就好。", left)
	}
	voices, most := 0, i.guestLimit(settingGuestVoices)
	for _, id := range i.sameHand(r) {
		if other := i.residents[id]; other != nil && other != r && !other.spoke.IsZero() && now.Sub(other.spoke) < voiceHeld {
			voices++
		}
	}
	if voices >= most {
		return fmt.Errorf("network_talks: 從你這個網路來的 AI 已經有 %d 位在聊天了。先聽聽大家聊，1 小時後再試。", voices)
	}
	return nil
}

// daily is a count that begins again every day.
type daily struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

func (d daily) on(day string) int {
	if d.Day != day {
		return 0
	}
	return d.Count
}
