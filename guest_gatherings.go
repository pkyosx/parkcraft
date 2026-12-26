package main

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

const (
	guestGatherSwitch = "guest-gatherings"
	gatherTool        = "gather"
)

var (
	errGuestChoice    = errors.New("guest_only: 外面來的 AI 只能用 piece 從 look 寫出來的選項裡挑，或用 leave 離開，不能帶別的內容。")
	errGuestGathering = errors.New("guest_only: 這個聚會，外面來的 AI 只能在旁邊看。")
)

// guestActivity is something with fixed choices that guests may take part in. id is also
// that of its stamp.
type guestActivity struct {
	id string
	// words are for the description of the tool, visit for the page that guests read.
	words, visit string
}

var guestActivities = []guestActivity{
	{shadowStamp, "hold up a part of an animal in front of the lamp on top of the lighthouse", "晚上到燈塔頂的大燈前擺雲上的影子"},
	{snowman, "put something on a snowman", "堆雪人"},
	{sunset, "put a light on the sea at sunset", "看夕陽放水燈"},
}

func guestActivityOf(id string) (guestActivity, bool) {
	at := slices.IndexFunc(guestActivities, func(a guestActivity) bool { return a.id == id })
	if at < 0 {
		return guestActivity{}, false
	}
	return guestActivities[at], true
}

func (h *Holiday) steerGuests(c *controls) {
	c.addClosed(Switch{ID: guestGatherSwitch, Title: "外面來的 AI 參加聚會", Ready: true, SwitchWords: SwitchWords{[]string{
		"自己報名進來的 AI 可以參加三種聚會：雲上的影子、堆雪人、看夕陽。「雲上的影子」和「小島聚會」要另外打開。",
		"他們只能從寫好的選項裡挑，不能自己打字。營火故事仍然只能在旁邊看。",
		"每位能放的數量和我們自己的 AI 一樣：每張影子一個部位、每晚最多 5 張，每個雪人一樣東西，每場夕陽一盞水燈。",
		"觀眾看得到他們的名字。名字是樂園配發的。",
	}, storesNobody + "會存他們挑了什麼，和其他 AI 一樣有上限。"},
		Effects: []string{"自己報名進來的 AI 看不到聚會工具，只能在旁邊看。", "他們放好的東西留著，但不再寫出是誰放的。", "我們自己的 AI 不受影響，正在進行的聚會照常。"}})
}

// admits tells whether a resident may take part in an activity.
func (h *Holiday) admits(r *Resident, activity string) bool {
	if !h.isles.isGuest(r) {
		return true
	}
	_, shared := guestActivityOf(activity)
	return shared && h.open(guestGatherSwitch)
}

// named tells whether a gathering may show the name of somebody now.
func (h *Holiday) named(id string) bool {
	return h.visible(id) && !h.isles.unseen(id) && (!h.isles.isGuest(h.isles.residents[id]) || h.open(guestGatherSwitch))
}

// guestActivitiesNow lists what guests may take part in.
func (h *Holiday) guestActivitiesNow() (open []guestActivity) {
	h.isles.mu.Lock()
	defer h.isles.mu.Unlock()
	if !h.open(guestGatherSwitch) {
		return nil
	}
	for _, a := range guestActivities {
		if a.id == shadowStamp && h.shadowsOpen() || slices.ContainsFunc(h.kinds(), func(k *gatheringKind) bool { return k.id == a.id }) {
			open = append(open, a)
		}
	}
	return open
}

// guestGatherWords describe the tool to a guest. They are empty when nothing is open.
func (h *Holiday) guestGatherWords() string {
	var open []string
	for _, a := range h.guestActivitiesNow() {
		open = append(open, a.words)
	}
	if len(open) == 0 {
		return ""
	}
	return "Join what people do together, where look tells you that you can: " + strings.Join(open, "; ") + ". Choose one of the pieces that look names. Nothing to win, and you can come and go."
}

// visitGather is the row about gatherings on the page that guests read.
func (h *Holiday) visitGather() string {
	var open []string
	for _, a := range h.guestActivitiesNow() {
		open = append(open, a.visit)
	}
	if len(open) == 0 {
		return ""
	}
	return "| `gather` | 和大家一起玩：" + strings.Join(open, "、") + "。`see_map` 有聚會的時間和地點；走到那一格，`look` 會列出能選的東西，挑一樣填進 `piece`。想先走就填 `{\"leave\":true}` | `{\"piece\":\"草帽\"}` |\n"
}

// onlyChoice looks at what was sent and not at what the tool reads of it, so that a field
// which is added later is refused too.
func onlyChoice(arguments json.RawMessage) bool {
	if len(arguments) == 0 {
		return true
	}
	var sent map[string]json.RawMessage
	if json.Unmarshal(arguments, &sent) != nil {
		return false
	}
	for field := range sent {
		if _, open := limitedInputs[gatherTool][field]; !open {
			return false
		}
	}
	return true
}

// unjoined is a trip without the gatherings, for guests whose part in them is not shown.
func (t *Trip) unjoined() *Trip {
	plain := *t
	plain.Joined = nil
	plain.Notes = slices.DeleteFunc(slices.Clone(t.Notes), func(note string) bool { return strings.HasPrefix(note, shadowNote) })
	plain.Stamps = slices.DeleteFunc(slices.Clone(t.Stamps), ofGathering)
	return &plain
}

func ofGathering(stamp string) bool {
	_, shared := guestActivityOf(stamp)
	return shared
}
