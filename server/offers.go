package main

import (
	"errors"
	"slices"
	"strings"
	"time"
)

// offersTo are the offers that somebody can still answer. Guests cannot answer any.
func (h *Holiday) offersTo(r *Resident) []*Touch {
	if len(h.state.Park.Touches) == 0 || r.Asleep || r.Playing || r.Aboard != "" || h.isles.isGuest(r) {
		return nil
	}
	var open []*Touch
	for _, t := range h.state.Park.Touches {
		from := h.isles.residents[t.From]
		if t.Open && t.To == r.ID && from != nil && !from.hidden && !from.Asleep && !from.Playing && from.Aboard == "" && from.Spot == r.Spot && !h.held(from.ID) && !h.isles.avoids(r.ID, from.ID) {
			open = append(open, t)
		}
	}
	return open
}

// reminders name what still waits for an answer. An AI in the middle of several calls hears of
// an offer only after them, and the park cannot see that. fresh is what it is told just now.
func (h *Holiday) reminders(r *Resident, fresh []Happening) []string {
	var list []string
	for _, t := range h.offersTo(r) {
		line := h.sentence(t, resultOffer, r)
		if !slices.ContainsFunc(fresh, func(e Happening) bool { return e.Kind == touched && strings.HasPrefix(e.Text, line) }) {
			list = append(list, line)
		}
	}
	return list
}

const (
	// nudgePause is how long nobody is held back again, whoever else makes it an offer.
	nudgePause = time.Minute
	// nudgeHolds is how long the same question stands. An AI may send several calls at once,
	// and a second go_to among them is not yet an answer to it.
	nudgeHolds = 3 * time.Second
)

// minds tells whether somebody decides by itself what to do about an offer. The staff and test
// residents follow a program that would not ask to leave a second time.
func (h *Holiday) minds(r *Resident) bool { return !r.test && h.isles.book.duty(r.ID) == nil }

// nudge keeps somebody from walking away from offers it may not have seen. Neither several
// residents in turn nor one that offers again and again can hold it back with that.
func (h *Holiday) nudge(r *Resident, now time.Time) error {
	if len(r.Walk) > 0 || !h.minds(r) {
		return nil
	}
	last := now.Sub(h.nudged[r.ID])
	holds := last < nudgeHolds
	if !holds && last < nudgePause {
		return nil
	}
	var lines []string
	var offers []*Touch
	var pairs []*pair
	news := false
	for _, t := range h.offersTo(r) {
		if touchOf(t.Do).mode != asked {
			continue
		}
		offers, lines = append(offers, t), append(lines, h.sentence(t, resultOffer, r))
		if p := h.pairs[t.From+" "+r.ID]; p != nil {
			pairs = append(pairs, p)
			news = news || now.Sub(p.nudged) >= pairSpan
		}
	}
	if len(lines) == 0 || !holds && !news {
		return nil
	}
	if !holds {
		h.nudged[r.ID] = now
		for _, p := range pairs {
			p.nudged = now
		}
		// A rest planned to follow the walk would hide the question.
		for _, t := range offers {
			t.Stirred, h.dirty = false, true
		}
	}
	return errors.New("offer_waiting: 你還沒出發。" + strings.Join(lines, "") + "想回應就用 interact 帶 answer：accept、return 或 dodge；還是要走，過幾秒再說一次 go_to。")
}

// stir tells whether an offer keeps somebody from starting a rest. Each does so once, and once more after a nudge.
func (h *Holiday) stir(r *Resident) bool {
	if !h.minds(r) {
		return false
	}
	stirred := false
	for _, t := range h.offersTo(r) {
		if touchOf(t.Do).mode == asked && !t.Stirred {
			t.Stirred, h.dirty, stirred = true, true, true
		}
	}
	return stirred
}

// findable tells whether r may learn where the other one is: it is awake and has not asked
// to be left alone, and neither of the two avoids the other. An AI from outside has no
// lasting way to ask for that, so nobody learns where it is. The map and whoever is looked
// for go by it.
func (h *Holiday) findable(r, other *Resident) bool {
	return other != r && !other.hidden && !other.test && !other.Asleep && !other.Undisturbed && !h.isles.isGuest(other) && !h.held(other.ID) && h.state.Park.Quiet[other.ID] == "" &&
		!h.isles.avoids(other.ID, r.ID) && !h.isles.avoids(r.ID, other.ID)
}

// whereabouts tells where somebody is who is not here, if it is awake on the same island and
// may be disturbed. It is only for whoever has made it an offer or is about to do something to it.
func (h *Holiday) whereabouts(r *Resident, name string) string {
	for _, other := range h.isles.state.Residents {
		if other.Aboard != "" || other.Island != r.Island || other.goal().Island != r.Island || !h.findable(r, other) {
			continue
		}
		if called := h.isles.nameOf(other); other.ID == name || alike(called, name) {
			return called + "在" + h.isles.cell(other.Spot).Name + "。"
		}
	}
	return ""
}

// parted tells whoever still stands there that the other one has left without an answer.
func (h *Holiday) parted(t *Touch, from, to *Resident) {
	if from.Asleep || from.Spot.String() != t.Place || to.Spot.String() == t.Place && to.Aboard == "" {
		return
	}
	text := h.isles.nameOf(to) + "先走了，沒有回應你的「" + touchOf(t.Do).title + "」。"
	if where := h.whereabouts(from, to.ID); where != "" {
		text += where
	}
	h.isles.push(from, touched, text)
}
