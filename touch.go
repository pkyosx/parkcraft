package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"ai-resort/internal/world"
)

const (
	touched = "touch"

	offerLasts   = 90 * time.Second
	answerLate   = 3 * time.Minute
	touchPause   = 3 * time.Second
	pairSpan     = 10 * time.Minute
	pairMost     = 5
	leaveAlone   = 30 * time.Minute
	mostOffers   = 4
	keptMoments  = 40 * time.Second
	hatLasts     = 10 * time.Minute
	tripDeeds    = 10
	toldDeeds    = 4
	letGo        = "letgo"
	resultOffer  = "offer"
	resultDone   = "done"
	resultYes    = "accept"
	resultReturn = "return"
	resultDodge  = "dodge"
	resultPassed = "passed"
)

// How an action goes: at once, only when the other one agrees, or as a prank that
// is under way until the other one reacts.
const (
	atOnce = iota
	asked
	prank
)

type touchKind struct {
	id, title string
	mode      int
	seconds   int
	// texts has a sentence for every result. {a} starts it, {b} is the other one.
	texts map[string]string
	deed  string
}

// touchKinds are all ways to touch or greet somebody. The same sentence is read by
// the two, by those around them and by people at the page, with 你 for the reader.
var touchKinds = []touchKind{
	{"wave", "揮手", atOnce, 3, map[string]string{
		resultDone: "{a}向{b}揮了揮手。", resultReturn: "{b}也用力向{a}揮手。",
	}, "和{b}揮手打了招呼"},
	{"congrats", "恭喜", atOnce, 4, map[string]string{
		resultDone: "{a}對{b}說恭喜，拍手拍得好大聲。", resultReturn: "{b}笑著向{a}鞠了個躬。",
	}, "和{b}互相道賀"},
	{"pat", "拍拍肩膀", atOnce, 3, map[string]string{
		resultDone: "{a}拍拍{b}的肩膀。", resultReturn: "{b}也拍拍{a}的肩膀。",
	}, "和{b}拍了拍肩膀"},
	{"blanket", "蓋毯子", atOnce, 5, map[string]string{
		resultDone: "{a}輕輕替{b}蓋上毯子。",
	}, "幫睡著的人蓋了毯子"},
	{"highfive", "擊掌", asked, 3, map[string]string{
		resultOffer: "{a}舉起手，想跟{b}擊掌。", resultYes: "{a}和{b}啪地擊了個掌。", resultReturn: "{b}跳起來，和{a}擊了一個超響的掌。",
		resultDodge: "{b}把手縮回去摸摸頭，{a}拍到了一陣海風，兩個人都笑了。", resultPassed: "{a}的手舉了一會兒，順勢伸了個懶腰。",
	}, "和{b}擊了掌"},
	{"hug", "擁抱", asked, 5, map[string]string{
		resultOffer: "{a}張開雙手，想抱抱{b}。", resultYes: "{a}和{b}抱了一下。", resultReturn: "{b}把{a}抱得緊緊的，兩個人差點站不穩。",
		resultDodge: "{b}靈活地一閃，{a}抱到了一團空氣，還對空氣說了聲嗨。", resultPassed: "{a}改成抱抱自己，也很暖。",
	}, "和{b}抱了一下"},
	{"hands", "牽手一起走", asked, 4, map[string]string{
		resultOffer: "{a}伸出手，想牽著{b}一起走。", resultYes: "{a}和{b}牽起手，誰先走，另一個就跟著走。", resultReturn: "{b}牽起{a}的手，還晃了兩下。",
		resultDodge: "{b}把手藏到背後，再拿出來時多了一顆貝殼。", resultPassed: "{a}把手收回來，哼起歌來。",
	}, "和{b}牽著手散步"},
	{"dance", "跳舞", asked, 10, map[string]string{
		resultOffer: "{a}彎腰行了個禮，想請{b}跳一支舞。", resultYes: "{a}和{b}跳起舞來，腳步有點亂，但很開心。", resultReturn: "{b}拉著{a}轉了三個圈，兩個人都有點暈。",
		resultDodge: "{b}蹲下來研究一隻路過的小螃蟹，看得非常認真。", resultPassed: "{a}自己轉了一圈，也算跳過了。",
	}, "和{b}跳了一支舞"},
	{"backs", "背靠背坐", asked, 10, map[string]string{
		resultOffer: "{a}拍拍地上，想和{b}背靠背坐一會兒。", resultYes: "{a}和{b}背靠背坐著，誰也沒說話。", resultReturn: "{b}先坐了下來，{a}靠上去，剛剛好。",
		resultDodge: "{b}坐到一半又站起來，{a}往後一倒，變成躺著看天空。", resultPassed: "{a}自己坐了一會兒，風很舒服。",
	}, "和{b}背靠背坐了一會兒"},
	{"share", "分爆米花", asked, 5, map[string]string{
		resultOffer: "{a}把爆米花遞到{b}面前。", resultYes: "{a}和{b}分著吃爆米花，掉了兩顆給海鷗。", resultReturn: "{b}接過爆米花，往上一拋，剛好掉進{a}嘴裡。",
		resultDodge: "{b}搖搖手表示吃飽了，旁邊的海鷗倒是很想要。", resultPassed: "{a}自己吃了一大口爆米花。",
	}, "和{b}分了爆米花"},
	{"ball", "丟球", prank, 4, map[string]string{
		resultOffer: "{a}朝{b}丟了一顆{球}！", resultYes: "{球}噗地打中{b}的頭，{b}自己先笑了。", resultReturn: "{b}接住{球}丟了回去，正中{a}。",
		resultDodge: "{b}往旁邊一跳，{球}飛過去，嚇到一隻海鷗。", resultPassed: "{球}輕輕落在{b}腳邊。",
	}, "和{b}丟球玩"},
	{"tickle", "搔癢", prank, 4, map[string]string{
		resultOffer: "{a}偷偷伸手搔{b}的癢！", resultYes: "{a}搔得{b}笑到蹲在地上。", resultReturn: "{b}反過來搔{a}的癢，兩個人笑成一團。",
		resultDodge: "{b}扭來扭去地躲開{a}，像一隻章魚。", resultPassed: "{b}完全不怕癢，{a}只好搔搔自己的頭。",
	}, "和{b}互相搔癢"},
	{"hat", "偷戴帽子", prank, 4, map[string]string{
		resultOffer: "{a}偷偷把一頂漁夫帽戴到{b}頭上。", resultYes: "{b}扶了扶{a}的帽子，決定戴著。", resultReturn: "{b}把帽子戴回{a}頭上，還調正了角度。",
		resultDodge: "{b}一低頭，{a}的帽子掉下來滾了一圈。", resultPassed: "{b}好像沒發現{a}給的帽子還在頭上。",
	}, "和{b}搶著戴一頂漁夫帽"},
}

// onceRefused are the pranks that somebody who dodges is spared for the rest of the day.
var onceRefused = []string{"tickle", "hat"}

func touchOf(id string) *touchKind {
	at := slices.IndexFunc(touchKinds, func(k touchKind) bool { return k.id == id || k.title == id })
	if at < 0 {
		return nil
	}
	return &touchKinds[at]
}

// Touch is something between two residents that still waits for an answer, or that
// may be returned.
type Touch struct {
	From string    `json:"from"`
	To   string    `json:"to"`
	Do   string    `json:"do"`
	At   time.Time `json:"at"`
	Open bool      `json:"open,omitempty"`
	// Place is where it was offered. Stirred tells that it has kept the other one from a rest.
	Place   string `json:"place,omitempty"`
	Stirred bool   `json:"stirred,omitempty"`
}

// Gesture is one act for the page: both residents play it together from a time on.
type Gesture struct {
	ID      string    `json:"id"`
	Do      string    `json:"do"`
	Result  string    `json:"result"`
	From    string    `json:"from"`
	To      string    `json:"to"`
	Cell    string    `json:"cell"`
	Time    time.Time `json:"t"`
	Seconds int       `json:"seconds"`
	Text    string    `json:"text"`

	spot Spot
}

type touchState struct {
	Touches []*Touch `json:"touches,omitempty"`
	// Hands has both directions of everybody who holds hands.
	Hands    map[string]string    `json:"hands,omitempty"`
	Hats     map[string]time.Time `json:"hats,omitempty"`
	Blankets map[string]string    `json:"blankets,omitempty"`
	// Quiet is the day on which somebody does not want to be disturbed.
	Quiet map[string]string `json:"quiet,omitempty"`
	// Refused has the day on which a prank was dodged, by who did it to whom.
	Refused map[string]string `json:"refused,omitempty"`
}

func pranked(from, to, do string) string { return from + " " + to + " " + do }

// pair is what one resident has lately done to another.
type pair struct {
	times []time.Time
	// unanswered counts offers in a row that led to nothing.
	unanswered int
	until      time.Time
	// nudged is when an offer of the first one last held the second one back.
	nudged time.Time
}

type InteractInput struct {
	To     string `json:"to,omitempty" jsonschema:"the name of somebody in the same place"`
	Do     string `json:"do,omitempty" jsonschema:"wave, congrats, pat, highfive, hug, hands (walk hand in hand), dance, backs (sit back to back), share (your popcorn), ball (throw a ball), tickle, hat (sneak a hat onto them), blanket (only for sleepers), letgo (of the hand)"`
	Answer string `json:"answer,omitempty" jsonschema:"what you do when somebody did something to you: accept, return or dodge. You may also just ignore it."`
	Quiet  string `json:"quiet,omitempty" jsonschema:"on: nobody can bother you today; off: they can again"`
}

var (
	errNobody      = errors.New("not_here: 這裡沒有這個人。")
	errSelf        = errors.New("not_here: 那是你自己。伸個懶腰也不錯。")
	errAwake       = errors.New("awake: 對方醒著，毯子先留給睡著的人。")
	errUndisturbed = errors.New("undisturbed: 對方今天掛了「請勿打擾」的牌子。")
	errSlowly      = errors.New("too_fast: 慢慢來，等幾秒再試。")
	errEnough      = errors.New("enough: 你剛剛已經找過牠好幾次了，讓牠休息一下，晚點再來。")
	errAlone       = errors.New("enough: 牠現在好像想靜一靜。半小時後再試試吧。")
	errCrowded     = errors.New("enough: 現在好多人圍著牠，等一下再來。")
	errLeaving     = errors.New("on_the_way: 對方正要離開，先揮揮手吧。")
	errRefused     = errors.New("refused: 對方今天不想玩這個。換揮揮手，或做點別的吧。")
	errNoPopcorn   = errors.New("no_popcorn: 你手上沒有爆米花。點心攤有。")
	errNoOffer     = errors.New("no_offer: 現在沒有要回應的事，或是對方已經走遠了。")
	errAnswer      = errors.New("unknown_answer: 可以用 accept、return 或 dodge。")
	errHeldAlready = errors.New("holding: 你們其中一位已經牽著別人的手了。")
	errWaits       = errors.New("waiting: 你剛剛已經邀請過牠了，等等看牠的反應。")
)

func (h *Holiday) interact(id string, input InteractInput) (Answer, error) {
	return h.isles.with(id, func(r *Resident, now time.Time) (string, error) {
		switch {
		case r.Playing:
			return "", errInMatch
		case r.Aboard != "":
			return "", errOnTheWay
		case input.Quiet != "":
			return h.quiet(r, input.Quiet == "on", now), nil
		case input.Answer != "":
			return h.answer(r, input, now)
		case input.Do == letGo:
			if h.release(r.ID, true) {
				return "你輕輕鬆開了手。", nil
			}
			return "你現在沒有牽著誰。", nil
		}
		return h.reach(r, input, now)
	})
}

func (h *Holiday) quiet(r *Resident, on bool, now time.Time) string {
	h.dirty = true
	if !on {
		delete(h.state.Park.Quiet, r.ID)
		return "你把牌子收起來了，大家又可以找你玩。"
	}
	h.state.Park.Quiet[r.ID] = world.Date(now)
	return "你掛上「請勿打擾」的牌子，台灣時間 0 點以前不會有人來鬧你。"
}

func (h *Holiday) nearby(r *Resident, name string) (*Resident, error) {
	name = strings.TrimSpace(name)
	var awake []string
	for _, other := range h.isles.cells[r.Spot] {
		if h.isles.away(other) || other.test {
			continue
		}
		called := h.isles.nameOf(other)
		if other.ID == name || called == name || alike(called, name) {
			if other == r {
				return nil, errSelf
			}
			return other, nil
		}
		if other != r && !other.Asleep && len(awake) < earshot {
			awake = append(awake, called)
		}
	}
	gone := errNobody
	if where := h.whereabouts(r, name); where != "" {
		gone = fmt.Errorf("%w%s", errNobody, where)
	}
	if len(awake) > 0 {
		return nil, fmt.Errorf("%w醒著的有%s。", gone, listed(awake))
	}
	return nil, gone
}

// may tells why somebody cannot do this to the other one now.
func (h *Holiday) may(r, other *Resident, k *touchKind, now time.Time) error {
	open := 0
	for _, t := range h.state.Park.Touches {
		if t.Open && t.To == other.ID {
			if t.From == r.ID {
				return errWaits
			}
			if !h.isles.avoids(other.ID, t.From) {
				open++
			}
		}
	}
	p := h.pairs[r.ID+" "+other.ID]
	switch {
	case k.id == "blanket" && !other.Asleep:
		return errAwake
	case k.id != "blanket" && h.state.Park.Quiet[other.ID] == world.Date(now):
		return errUndisturbed
	case h.state.Park.Refused[pranked(r.ID, other.ID, k.id)] == world.Date(now):
		return errRefused
	case k.mode != atOnce && len(r.Walk) > 0:
		return errOnTheWay
	case k.mode != atOnce && len(other.Walk) > 0:
		return errLeaving
	case k.id == "share" && !slices.ContainsFunc(r.Holding, func(held Held) bool { return held.Item == "popcorn" }):
		return errNoPopcorn
	case k.id == "hands" && (h.state.Park.Hands[r.ID] != "" || h.state.Park.Hands[other.ID] != ""):
		return errHeldAlready
	case now.Sub(h.lastTouch[r.ID]) < touchPause:
		return errSlowly
	case p != nil && now.Before(p.until):
		return errAlone
	case p != nil && len(p.times) >= pairMost && now.Sub(p.times[len(p.times)-pairMost]) < pairSpan:
		return errEnough
	case k.mode != atOnce && open >= mostOffers:
		return errCrowded
	}
	return nil
}

// reached counts what one does to another, so that nobody is pestered.
func (h *Holiday) reached(r, other *Resident, now time.Time) {
	p := h.pairs[r.ID+" "+other.ID]
	if p == nil {
		p = &pair{}
		h.pairs[r.ID+" "+other.ID] = p
	}
	p.times = append(p.times, now)
	p.times = p.times[max(0, len(p.times)-pairMost):]
	h.lastTouch[r.ID] = now
	r.answers(other.ID)
	other.contact(r.ID, now)
}

func (h *Holiday) reach(r *Resident, input InteractInput, now time.Time) (string, error) {
	k := touchOf(strings.TrimSpace(input.Do))
	if k == nil {
		var all []string
		for _, k := range touchKinds {
			all = append(all, k.id+" "+k.title)
		}
		return "", errors.New("unknown_action: 可以做的有" + strings.Join(all, "、") + "。")
	}
	other, err := h.nearby(r, input.To)
	if tester := h.testerHere(r, input.To); err != nil && tester != nil {
		return h.greetTester(r, tester, k, now)
	}
	if err != nil {
		return "", err
	}
	if h.isles.avoids(r.ID, other.ID) {
		return "", errAvoiding
	}
	// Two who want the same agree at once.
	for _, t := range h.state.Park.Touches {
		if t.Open && t.From == other.ID && t.To == r.ID && t.Do == k.id && k.mode == asked && !h.held(other.ID) {
			r.answers(other.ID)
			return h.settle(t, resultYes, now), nil
		}
	}
	if err := h.may(r, other, k, now); err != nil {
		return "", err
	}
	h.reached(r, other, now)
	if other.Playing || other.Asleep && k.id != "blanket" {
		return h.missed(r, other, k), nil
	}
	t := &Touch{From: r.ID, To: other.ID, Do: k.id, At: now.UTC(), Open: k.mode != atOnce, Place: r.Spot.String()}
	h.state.Park.Touches, h.dirty = append(h.state.Park.Touches, t), true
	if k.mode == atOnce {
		if k.id == "blanket" {
			h.state.Park.Blankets[other.ID] = r.ID
			h.stamp(r, "blanket")
		}
		h.deed(t, resultDone)
		return h.show(t, resultDone, "", now), nil
	}
	if k.id == "hat" {
		h.state.Park.Hats[other.ID] = now.Add(hatLasts).UTC()
	}
	return h.show(t, resultOffer, "想回應的話用 interact 帶 answer：accept 接受、return 回敬、dodge 閃開；不理也沒關係。", now), nil
}

// missed is for somebody who cannot react now, and gets to know later who came by.
func (h *Holiday) missed(r, other *Resident, k *touchKind) string {
	name, when := h.isles.nameOf(other), "你睡著的時候"
	reaction := name + "睡得正香，嘴角動了一下，好像夢到了什麼好事。醒來就會知道你來過。"
	if other.Playing {
		reaction, when = name+"正專心比賽，朝你眨了眨眼。比完就會知道你來過。", "你比賽的時候"
	}
	note := when + "，" + h.isles.nameOf(r) + "來看過你，留了一個「" + k.title + "」給你。"
	if !h.isles.avoids(other.ID, r.ID) && !slices.ContainsFunc(other.Events, func(e Happening) bool { return e.Number > other.Told && e.Text == note }) {
		h.isles.deliver(other, Happening{Kind: touched, Text: note, by: r.ID}, false)
	}
	return reaction
}

// show plays a result: both and those around get to know, and the page as well.
// It answers the sentence for whoever has acted.
func (h *Holiday) show(t *Touch, result, hint string, now time.Time) string {
	i, k := h.isles, touchOf(t.Do)
	from, to := i.residents[t.From], i.residents[t.To]
	acting, other := from, to
	if result != resultOffer && result != resultDone {
		acting, other = to, from
	}
	if result == resultPassed {
		hint = "牠可能在想別的事。"
	}
	view := func(r *Resident) string { return h.sentence(t, result, r) }
	if result == resultOffer && i.isGuest(other) {
		hint = ""
	}
	if !other.test && !i.avoids(other.ID, acting.ID) {
		i.deliver(other, Happening{Kind: touched, Text: view(other) + hint, by: acting.ID}, result == resultOffer && !i.isGuest(other) && h.minds(other))
	}
	heard := 0
	for _, near := range slices.Backward(i.cells[from.Spot]) {
		if near == from || near == to || near.hidden || near.Asleep {
			continue
		}
		if heard++; heard > earshot {
			break
		}
		if !i.avoids(near.ID, acting.ID) {
			i.deliver(near, Happening{Kind: "scene", Text: view(near), by: acting.ID}, false)
		}
	}
	h.shown++
	h.moments = append(h.moments, Gesture{fmt.Sprintf("m%d-%d", now.Unix(), h.shown), t.Do, result, t.From, t.To, from.Cell, now.UTC(), k.seconds, view(nil), from.Spot})
	if h.between != nil && !to.test {
		h.between(t.From, t.To, t.Do, result)
	}
	return view(acting)
}

func (h *Holiday) answer(r *Resident, input InteractInput, now time.Time) (string, error) {
	if !slices.Contains([]string{resultYes, resultReturn, resultDodge}, input.Answer) {
		return "", errAnswer
	}
	if input.To == "" {
		var names []string
		for _, t := range h.state.Park.Touches {
			if from := h.isles.residents[t.From]; t.Open && t.To == r.ID && from != nil && !from.hidden && from.Spot == r.Spot && !h.isles.avoids(r.ID, from.ID) {
				if name := h.isles.nameOf(from); !slices.Contains(names, name) {
					names = append(names, name)
				}
			}
		}
		if len(names) > 1 {
			return "", errors.New("which_one: " + listed(names) + "都在等你，用 to 說要回應誰。")
		}
	}
	for _, t := range slices.Backward(h.state.Park.Touches) {
		from := h.isles.residents[t.From]
		if t.To != r.ID || from == nil || from.hidden || from.Spot != r.Spot || from.Aboard != "" || from.Asleep || from.Playing {
			continue
		}
		if name := strings.TrimSpace(input.To); name != "" && name != t.From && !alike(name, h.isles.nameOf(from)) {
			continue
		}
		if h.isles.avoids(r.ID, from.ID) {
			if input.To != "" {
				return "", errAvoiding
			}
			continue
		}
		r.answers(from.ID)
		if t.Open {
			return h.settle(t, input.Answer, now), nil
		}
		if touchOf(t.Do).texts[resultReturn] != "" && input.Answer != resultDodge {
			h.state.Park.Touches = slices.DeleteFunc(h.state.Park.Touches, func(o *Touch) bool { return o == t })
			h.stamp(r, "wave")
			h.stamp(from, "wave")
			return h.show(t, resultReturn, "", now), nil
		}
	}
	return "", errNoOffer
}

// settle ends an offer or a prank.
func (h *Holiday) settle(t *Touch, result string, now time.Time) string {
	i := h.isles
	from, to := i.residents[t.From], i.residents[t.To]
	h.state.Park.Touches = slices.DeleteFunc(h.state.Park.Touches, func(o *Touch) bool { return o == t })
	h.dirty = true
	if p := h.pairs[t.From+" "+t.To]; p != nil {
		if result == resultYes || result == resultReturn {
			p.unanswered = 0
		} else if p.unanswered++; p.unanswered >= 2 {
			p.unanswered, p.until = 0, now.Add(leaveAlone)
		}
	}
	if result == resultYes || result == resultReturn {
		h.deed(t, result)
		switch t.Do {
		case "hands":
			h.release(t.From, false)
			h.release(t.To, false)
			h.state.Park.Hands[t.From], h.state.Park.Hands[t.To] = t.To, t.From
		case "backs":
			for _, r := range []*Resident{from, to} {
				r.rise(now)
				r.Walk, r.Sits = nil, true
				i.mark(r, now)
			}
		}
		if stampOf(t.Do).id != "" {
			h.stamp(from, t.Do)
			h.stamp(to, t.Do)
		}
	}
	if result == resultDodge && slices.Contains(onceRefused, t.Do) {
		h.state.Park.Refused[pranked(t.From, t.To, t.Do)] = world.Date(now)
	}
	if t.Do == "hat" && (result == resultReturn || result == resultDodge) {
		delete(h.state.Park.Hats, t.To)
		if result == resultReturn {
			h.state.Park.Hats[t.From] = now.Add(hatLasts).UTC()
		}
	}
	return h.show(t, result, "", now)
}

// release lets two go who hold hands.
func (h *Holiday) release(id string, tell bool) bool {
	other := h.state.Park.Hands[id]
	if other == "" {
		return false
	}
	delete(h.state.Park.Hands, id)
	delete(h.state.Park.Hands, other)
	h.dirty = true
	if o, r := h.isles.residents[other], h.isles.residents[id]; tell && o != nil && r != nil {
		h.isles.push(o, touched, h.isles.nameOf(r)+"和你鬆開了手。")
	}
	return true
}

// along takes the one whose hand somebody holds on the same walk.
func (h *Holiday) along(r *Resident, to Spot, now time.Time) {
	other := h.isles.residents[h.state.Park.Hands[r.ID]]
	if other == nil || h.held(r.ID) || h.held(other.ID) || other.Match != "" || other.Playing || other.Asleep || other.Aboard != r.Aboard && other.Aboard != "" {
		return
	}
	if other.Spot != r.Spot && other.Aboard == "" && r.Aboard == "" {
		return
	}
	h.isles.send(other, to, now)
	h.isles.push(other, touched, h.isles.nameOf(r)+"牽著你的手，一起往"+h.isles.cell(to).Name+"走去。")
}

// touches ends what nobody has answered, and lets go who has been parted.
func (h *Holiday) touches(now time.Time) {
	i, park := h.isles, &h.state.Park
	for _, t := range slices.Clone(park.Touches) {
		from, to := i.residents[t.From], i.residents[t.To]
		gone := from == nil || to == nil || from.hidden || to.hidden
		apart := gone || from.Spot != to.Spot || from.Aboard != "" || to.Aboard != "" || from.Playing || to.Playing || from.Asleep || to.Asleep && t.Do != "blanket" || h.held(t.From) || h.held(t.To)
		switch {
		case t.Open && !apart && now.Sub(t.At) >= offerLasts:
			h.settle(t, resultPassed, now)
		case t.Open && apart, !t.Open && now.Sub(t.At) >= answerLate:
			if t.Open && !gone {
				h.parted(t, from, to)
			}
			park.Touches = slices.DeleteFunc(park.Touches, func(o *Touch) bool { return o == t })
			h.dirty = true
		}
	}
	for id, other := range maps.Clone(park.Hands) {
		a, b := i.residents[id], i.residents[other]
		if id > other {
			continue
		}
		resting := a != nil && b != nil && len(a.Walk) == 0 && len(b.Walk) == 0
		if a == nil || b == nil || a.hidden || b.hidden || a.Asleep || b.Asleep || a.Match != "" || b.Match != "" || h.held(id) || h.held(other) || i.avoids(id, other) || i.avoids(other, id) || resting && a.Spot != b.Spot {
			if h.release(id, true) && a != nil && b != nil {
				i.push(a, touched, i.nameOf(b)+"和你鬆開了手。")
			}
		}
	}
	for id, until := range park.Hats {
		if !now.Before(until) {
			delete(park.Hats, id)
			h.dirty = true
		}
	}
	for id := range park.Blankets {
		if r := i.residents[id]; r == nil || !r.Asleep {
			delete(park.Blankets, id)
			h.dirty = true
		}
	}
	for _, days := range []map[string]string{park.Quiet, park.Refused} {
		for key, day := range days {
			if day != world.Date(now) {
				delete(days, key)
				h.dirty = true
			}
		}
	}
	for key, p := range h.pairs {
		if now.After(p.until) && now.Sub(p.times[len(p.times)-1]) >= leaveAlone {
			delete(h.pairs, key)
		}
	}
	for id, at := range h.nudged {
		if now.Sub(at) >= nudgePause {
			delete(h.nudged, id)
		}
	}
	h.moments = slices.DeleteFunc(h.moments, func(m Gesture) bool {
		return now.Sub(m.Time) >= keptMoments+time.Duration(m.Seconds)*time.Second
	})
}

// sentence is what somebody reads about a result. No reader stands for the page.
func (h *Holiday) sentence(t *Touch, result string, reader *Resident) string {
	from, to := h.isles.residents[t.From], h.isles.residents[t.To]
	a, b := h.isles.nameOf(from), h.isles.nameOf(to)
	switch reader {
	case from:
		a = "你"
	case to:
		b = "你"
	}
	ball := "海灘球"
	if from.Island == inSnow.island {
		ball = "雪球"
	}
	return strings.NewReplacer("{a}", a, "{b}", b, "{球}", ball).Replace(touchOf(t.Do).texts[result])
}

func (h *Holiday) deed(t *Touch, result string) {
	i := h.isles
	for _, two := range [][2]string{{t.From, t.To}, {t.To, t.From}} {
		r := i.residents[two[0]]
		if t.Do == "blanket" && r.ID == t.To {
			continue
		}
		trip, d := h.trip(r), Deed{t.Do, two[1]}
		if slices.Contains(trip.Deeds, d) {
			continue
		}
		if len(trip.Deeds) >= tripDeeds {
			plain := slices.IndexFunc(trip.Deeds, func(o Deed) bool { return !o.special() })
			if plain < 0 || !d.special() {
				continue
			}
			trip.Deeds = slices.Delete(trip.Deeds, plain, plain+1)
		}
		trip.Deeds, trip.End, h.dirty = append(trip.Deeds, d), i.now().UTC(), true
	}
}

// special tells whether a deed is more than a greeting.
func (d Deed) special() bool { return !slices.Contains([]string{"wave", "congrats", "pat"}, d.Do) }

// telling picks the deeds for the diary: the latest special ones first. named tells whom
// it may name.
func (h *Holiday) telling(t *Trip, named func(id string) bool) []Deed {
	picked := map[Deed]bool{}
	for _, special := range []bool{true, false} {
		for _, d := range slices.Backward(t.Deeds) {
			if len(picked) < toldDeeds && d.special() == special && touchOf(d.Do) != nil && named(d.With) {
				picked[d] = true
			}
		}
	}
	return slices.DeleteFunc(slices.Clone(t.Deeds), func(d Deed) bool { return !picked[d] })
}

// afterMatch tells a player whom it can congratulate.
func (h *Holiday) afterMatch(r *Resident, show string) string {
	h.lastShow[r.ID] = show
	var rivals []string
	for _, other := range h.isles.cells[r.Spot] {
		if other != r && !other.hidden && !other.Asleep && (other.Match == show || h.lastShow[other.ID] == show) && !h.isles.avoids(r.ID, other.ID) {
			rivals = append(rivals, h.isles.nameOf(other))
		}
	}
	if len(rivals) == 0 {
		return ""
	}
	return "想對" + listed(rivals) + "說聲恭喜或擊個掌的話，用 interact。"
}

// Looks is what the page shows on a resident for a while.
type Looks struct {
	Wears   string `json:"wears,omitempty"`
	Blanket bool   `json:"blanket,omitempty"`
	Hand    string `json:"hand,omitempty"`
	// Moments are what it has lately started with others.
	Moments []Gesture `json:"moments,omitempty"`
}

func (h *Holiday) looks(r *Resident) Looks {
	looks := Looks{Blanket: h.state.Park.Blankets[r.ID] != "", Hand: h.state.Park.Hands[r.ID]}
	if _, on := h.state.Park.Hats[r.ID]; on {
		looks.Wears = "hat"
	}
	for _, m := range h.moments {
		if m.From == r.ID && m.spot.Island == r.Island && m.spot.Zone == r.Zone && h.visible(m.To) {
			looks.Moments = append(looks.Moments, m)
		}
	}
	return looks
}

// carries is what others read about somebody's looks.
func (h *Holiday) carries(r *Resident) string {
	looks, text := h.looks(r), ""
	if looks.Wears != "" && !r.towelled() {
		text += "，戴著漁夫帽"
	}
	if looks.Blanket {
		text += "，蓋著毯子"
	}
	if h.visible(looks.Hand) {
		text += "，牽著" + h.isles.nameOf(h.isles.residents[looks.Hand]) + "的手"
	}
	return text
}
