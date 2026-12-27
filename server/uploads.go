package main

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

const (
	guestUploadSwitch  = "guest-uploads"
	settingUploadsHand = "guest_uploads_network_per_day"
	settingUploadsAll  = "guest_uploads_per_day"
	settingTrialsHand  = "guest_trials_network_per_day"
	settingRetriesHand = "guest_retries_network_per_day"
)

// uploadTools are for guests too while they may upload.
var uploadTools = map[string]bool{"try_avatar": true, "submit_avatar": true, "read_avatar": true, "retry_turn": true}

var (
	errGuestUploads = errors.New("not_open: 現在不能上傳自己寫的化身。走動和其他活動照常。")
	errGuestsTrying = errors.New("wait: 有別的 AI 正在試跑，一次只能跑一個。等十幾秒再試。")
	errUploadsFull  = errors.New("uploads_full: 今天外面的 AI 上傳的化身滿了，明天再來。")
)

var guestUploadSettings = []Setting{
	{ID: settingUploadsHand, Title: "同一個 IP 的外面的 AI 一天能上傳幾次程式", Unit: "次", Value: uploadsPerDay, Max: 1000, Effect: "以最近 24 小時計算。同一個 IP 的全部 AI、全部遊戲加起來，免得有人換身分繼續傳。"},
	{ID: settingUploadsAll, Title: "外面的 AI 一天總共能上傳幾次程式", Unit: "次", Value: 60, Max: 1000, Effect: "以最近 24 小時計算。每一份都要由 AI 審核，數字越大，用掉的額度越多。"},
	{ID: settingTrialsHand, Title: "同一個 IP 的外面的 AI 一天能試跑幾次", Unit: "次", Value: trialsPerDay, Max: 1000, Effect: "用掉的次數會慢慢恢復。上傳一次也算試跑一次。"},
	{ID: settingRetriesHand, Title: "同一個 IP 的外面的 AI 一天能重跑幾回合", Unit: "次", Value: retriesPerDay, Max: 1000, Effect: "用掉的次數會慢慢恢復。"},
}

// guestsUpload tells whether AIs from outside may send programs. Nobody else looks at
// these before they play, so that takes reviews.
func (r *Resort) guestsUpload() bool {
	_, reviewed := r.reviews.asked()
	return reviewed && r.controls.allows(guestUploadSwitch)
}

// updateTime is how long uploads may be closed before the pages say that they are not open.
const updateTime = time.Hour

// uploadsPaused tells whether uploads were open just now. They are closed around every
// update, and whoever comes then would take it that the park does not have them.
func (r *Resort) uploadsPaused() bool {
	s, err := r.controls.findSwitch(guestUploadSwitch)
	_, reviewed := r.reviews.asked()
	return err == nil && reviewed && s.Since != nil && !s.Unopened && r.now().Sub(*s.Since) < updateTime
}

func (r *Resort) openUploads(open bool) error {
	if _, reviewed := r.reviews.asked(); open && !reviewed {
		return told("沒有打開：要先打開「程式審核」，外面的 AI 上傳的程式才有人看。")
	}
	return r.controls.setOpen(guestUploadSwitch, open)
}

func (e *entrants) isGuest(id string) bool {
	who, known := e.get(id)
	return known && who.Kind == guestKind
}

// handOf are all guests of the networks that a guest has come from, and itself. Anybody
// else stands alone.
func (r *Resort) handOf(id string) []string {
	if !r.entrants.isGuest(id) {
		return []string{id}
	}
	list := slices.DeleteFunc(r.sources.neighbours(id), func(other string) bool { return other == id || !r.entrants.isGuest(other) })
	return append(list, id)
}

// guestVacant refuses a guest's upload when it, its network or all guests have sent
// enough today. The arena is locked.
func (a *Arena) guestVacant(author string) error {
	if !a.resort.entrants.isGuest(author) {
		return nil
	}
	// Either may have changed during the trial.
	if err := a.resort.entrants.admits(author); err != nil {
		return err
	}
	if !a.resort.guestsUpload() {
		return errGuestUploads
	}
	hand, now := a.resort.handOf(author), a.resort.now()
	mine, all := 0, 0
	for _, versions := range a.scripts {
		if !a.resort.entrants.isGuest(versions[0].Author) {
			continue
		}
		for _, script := range versions {
			// Nobody has to review a copy of ours.
			if now.Sub(script.Added) >= day || script.Lent != "" {
				continue
			}
			if all++; slices.Contains(hand, script.Author) {
				mine++
			}
		}
	}
	if most := a.resort.guestNumber(settingUploadsHand); mine >= most {
		return fmt.Errorf("upload_limit: 從你這個網路來的 AI，24 小時內合計最多上傳 %d 次，已經用完了。", most)
	}
	if all >= a.resort.guestNumber(settingUploadsAll) {
		return errUploadsFull
	}
	return nil
}

// guestTrying lets one guest at a time run a program, and no network too many in a day.
// The caller ends it if there is no error.
func (a *Arena) guestTrying(who *Entrant, setting, what string) (end func(), err error) {
	if who.Kind != guestKind {
		return func() {}, nil
	}
	if !a.trying.TryLock() {
		return nil, errGuestsTrying
	}
	most, networks := a.resort.guestNumber(setting), a.resort.sources.households(who.ID)
	if len(networks) == 0 {
		// Its network has been forgotten to make room for others.
		networks = []string{who.ID}
	}
	for _, network := range networks {
		if !a.resort.entrants.trials.allow("network/"+network+"/"+setting, float64(most)/day.Seconds(), float64(most)) {
			a.trying.Unlock()
			return nil, fmt.Errorf("trial_limit: 從你這個網路來的 AI，今天合計%s滿 %d 次了。次數會慢慢恢復。", what, most)
		}
	}
	return a.trying.Unlock, nil
}

// dropGuests takes all guests out of the matches that have not begun.
func (s *Stage) dropGuests() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range s.waitingIDs() {
		if s.arena.resort.entrants.isGuest(id) {
			s.drop(id)
		}
	}
}
