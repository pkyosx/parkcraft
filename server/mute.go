package main

import (
	"errors"
	"log"
	"maps"
	"time"
)

const (
	// mutedWords leave out why, and which line it was.
	mutedWords = "你現在暫時不能說話，要等人看過才會決定要不要恢復，不用重複詢問。走動和其他活動照常。"
	// When so many become unreadable within garbledSpan, it is the police that fail.
	garbledMost = 3
	garbledSpan = time.Hour
)

var errMuted = errors.New("muted: " + mutedWords)

func (e *entrants) muted(id string) bool {
	entrant, _ := e.get(id)
	return entrant.Muted
}

// setMuted stops somebody from talking, whatever switches are open. If that cannot be
// saved, it still holds until the next restart.
func (e *entrants) setMuted(id string, muted bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	entrant := e.byID[id]
	if entrant == nil {
		return errors.New("no such entrant")
	}
	before := entrant.Muted
	entrant.Muted = muted
	if err := e.save(); err != nil {
		entrant.Muted = before || muted
		return err
	}
	return nil
}

// listed mutes AIs from outside that the police have listed for what they said, or for
// too many lines that nobody could read. Our own are only listed.
func (i *Isles) listed(id string, suspects []string, garbled bool) {
	if i.kindOf(id) == "" {
		return
	}
	if garbled && i.garbledNow(id) >= garbledMost && i.stopGuests != nil {
		i.stopGuests(stopGarbled, "警察讀不懂很多位旅客的話，可能是警察自己出了狀況")
		return
	}
	if err := i.mute(id); err != nil {
		log.Printf("%s is muted, but only until a restart: %v", id, err)
	}
	i.opened(id, suspects, garbled)
}

// stopGuests closes the switch of all AIs from outside and writes down why. If that cannot
// be saved it stays open, and the guard tries again.
func (r *Resort) stopGuests(code, why string) {
	if !r.controls.allows(guestTalkSwitch) {
		return
	}
	if err := r.controls.setOpen(guestTalkSwitch, false); err != nil {
		log.Printf("AIs from outside were not stopped from talking, although %s: %v", why, err)
		return
	}
	r.journal.note(Action{Who: "伺服器", Action: autoClosed, Target: "外面的 AI 說話", OK: true, Detail: why, Code: code})
}

// guestsStopped answers when and why the switch was last closed that way.
func (r *Resort) guestsStopped() (int64, string) {
	for _, a := range r.journal.list() {
		if a.Action == autoClosed && a.Code != "" {
			return a.Time.Unix(), a.Code
		}
	}
	return 0, ""
}

func (i *Isles) garbledNow(id string) int {
	i.mu.Lock()
	defer i.mu.Unlock()
	now := i.now()
	maps.DeleteFunc(i.garbled, func(_ string, at time.Time) bool { return now.Sub(at) >= garbledSpan })
	i.garbled[id] = now
	return len(i.garbled)
}

// mute works even if it cannot be saved. Then it ends with the next restart.
func (i *Isles) mute(id string) error {
	again := i.book.muted(id)
	err := i.book.setMuted(id, true)
	i.mu.Lock()
	defer i.mu.Unlock()
	i.unsay(id)
	if r := i.residents[id]; r != nil && !again {
		i.push(r, voiceNews, mutedWords)
	}
	return err
}

func (i *Isles) unmute(id string) error {
	if !i.book.muted(id) {
		return errors.New("not muted")
	}
	if err := i.book.setMuted(id, false); err != nil {
		return err
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if r := i.residents[id]; r != nil {
		i.push(r, voiceNews, "有人看過了，你可以再說話了。")
	}
	return nil
}

// countMuted leaves out who cannot come in anyway, and whom an owner keeps muted.
func (r *Resort) countMuted() (count int) {
	kept := r.mutings.kept()
	r.entrants.mu.Lock()
	defer r.entrants.mu.Unlock()
	for id, entrant := range r.entrants.byID {
		if entrant.Muted && !entrant.Blocked && !kept[id] {
			count++
		}
	}
	return count
}

func (c *admin) mutedGauge() Gauge {
	count := c.resort.countMuted()
	if count == 0 {
		return Gauge{ID: "muted", Title: "暫停說話，等人看", State: gaugeOK, Value: &count, Unit: "位", View: "mutings"}
	}
	return Gauge{ID: "muted", Title: "暫停說話，等人看", State: gaugeAlert, Value: &count, Unit: "位", View: "mutings", Note: "警察列出的外面的 AI，有人看過才會恢復說話"}
}
