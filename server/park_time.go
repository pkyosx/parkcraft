package main

import (
	"fmt"
	"slices"
	"time"

	"ai-resort/internal/world"
)

const (
	settingParkDay = "park_day_minutes"
	quickSwitch    = "quick-days"
	realDay        = 24 * 60
	// shortestDay leaves room for all gatherings of a day in the park.
	shortestDay = 4 * 60
	pacesKept   = 20
)

// leastParkDay is shorter only in parks for tests, which may want to see several nights in an hour.
var leastParkDay = shortestDay

// quickStarts are when gatherings start while the park has days of its own, in minutes after
// its midnight. The page and the other gatherings count on the gaps between them.
var quickStarts = map[string]int{lanterns: 1 * 60, snowman: 7 * 60, sunset: 17 * 60, story: 21 * 60}

var errNeverMeet = told("沒有儲存：這個長度的時鐘和現在的不會指著同一個時刻，請換一個數字。")

// quickSpan is as long as dusk when a day in the park lasts four hours.
const quickSpan = 20 * time.Minute

// apartAfterStop is how long the same gathering does not come again after short days were
// stopped at once. Otherwise dusk could come twice in a row, with a present each time.
const apartAfterStop = 2 * time.Hour

// quick tells whether days in the park pass faster than real ones.
func quick(now time.Time) bool { return world.PaceAt(now) != realDay }

// lasts is how long a gathering goes on that starts then.
func (k *gatheringKind) lasts(start time.Time) time.Duration {
	if quick(start) {
		return quickSpan
	}
	return k.span
}

// cutShort tells whether a gathering that began in short days is over because they were
// stopped. One that began before them goes on until its own end.
func cutShort(start, now time.Time) bool {
	return !start.After(now) && quick(start) && !quick(now)
}

// between lists when the gathering starts, from the first time up to the second.
func (k *gatheringKind) between(from, to time.Time) []time.Time {
	var list []time.Time
	for day := world.Midnight(from); day.Before(to); day = day.AddDate(0, 0, 1) {
		for _, minute := range k.starts {
			if start := day.Add(time.Duration(minute) * time.Minute); !start.Before(from) && start.Before(to) && !quick(start) {
				list = append(list, start)
			}
		}
	}
	if minute, known := quickStarts[k.id]; known {
		for start := world.NextAt(from.Add(-1), minute); start.Before(to); start = world.NextAt(start, minute) {
			if quick(start) {
				list = append(list, start)
			}
		}
	}
	slices.SortFunc(list, time.Time.Compare)
	return slices.DeleteFunc(list, func(start time.Time) bool { return !quick(start) && k.justWas(start) })
}

func (k *gatheringKind) justWas(start time.Time) bool {
	minute, known := quickStarts[k.id]
	if !known {
		return false
	}
	last := world.NextAt(start.Add(-apartAfterStop), minute)
	return last.Before(start) && quick(last)
}

// today lists when a gathering starts on the day of the given time. While days in the park pass
// faster, it is those of one such day before and one after.
func (k *gatheringKind) today(now time.Time) []time.Time {
	if quick(now) {
		day := time.Duration(world.PaceAt(now)) * time.Minute
		return k.between(now.Add(-day), now.Add(day))
	}
	start := world.Midnight(now)
	return k.between(start, start.AddDate(0, 0, 1))
}

// Occasion is a gathering on the timetable, in real time.
type Occasion struct {
	Kind       string
	Start, End time.Time
}

// timetable lists what is on the timetable, for those who plan something of their own.
func (h *Holiday) timetable(from, to time.Time) []Occasion {
	var list []Occasion
	for _, k := range h.kinds() {
		for _, start := range k.between(from, to) {
			list = append(list, Occasion{k.id, start, start.Add(k.lasts(start))})
		}
	}
	slices.SortFunc(list, func(a, b Occasion) int { return a.Start.Compare(b.Start) })
	return list
}

func parkHour(now time.Time) string {
	clock := int(world.ParkClock(now) / time.Minute)
	return fmt.Sprintf("%02d:%02d", clock/60, clock%60)
}

// ParkView lets the page go on counting by itself.
type ParkView struct {
	Clock   string `json:"clock"`
	Minutes int    `json:"day_minutes"`
	// Shift is how many minutes after midnight in Taiwan the park has one of its own.
	Shift int `json:"shift_minutes"`
}

func parkView(now time.Time) ParkView {
	minutes := world.PaceAt(now)
	return ParkView{parkHour(now), minutes, int(world.ShiftOf(minutes) / time.Minute)}
}

// comes tells when something comes. The same time of day comes several times a day while days
// pass faster, so it is told as a wait then.
func comes(at, now time.Time) string {
	if !quick(at) {
		return clockTime(at)
	}
	wait := int((at.Sub(now) + time.Minute - 1) / time.Minute)
	switch hours, minutes := wait/60, wait%60; {
	case hours == 0:
		return fmt.Sprintf("再過 %d 分鐘", max(1, minutes))
	case minutes == 0:
		return fmt.Sprintf("再過 %d 小時", hours)
	default:
		return fmt.Sprintf("再過 %d 小時 %d 分鐘", hours, minutes)
	}
}

// ends tells when something on the timetable is over.
func ends(at, now time.Time) string {
	if quick(now) {
		return comes(at, now) + "結束"
	}
	return "到 " + clockTime(at) + " 結束"
}

// planned is the pace that was decided last, though it may still have to begin.
func (s controlsState) planned() world.Pace {
	if n := len(s.Paces); n > 0 {
		return s.Paces[n-1]
	}
	return world.Pace{Minutes: realDay}
}

// plan replaces what has not begun yet. A pace begins when both clocks show the same time, so
// that the sky does not jump, or right now. It answers false when they never do.
func (s *controlsState) plan(now time.Time, minutes int, gently bool) bool {
	paces := slices.DeleteFunc(slices.Clone(s.Paces), func(p world.Pace) bool { return p.Since.After(now) })
	if present := world.PaceAt(now); minutes != present {
		since := now
		if gently {
			if since = world.Meet(now, present, minutes); since.IsZero() {
				return false
			}
		}
		paces = append(paces, world.Pace{Since: since.UTC(), Minutes: minutes})
	}
	s.Paces = paces[max(0, len(paces)-pacesKept):]
	return true
}

// setTime changes the state and lets the park go by it once it is saved. Both happen under one
// lock, or of two changes at once the park could go by the one that the console no longer shows.
func (c *controls) setTime(edit func(*controlsState) bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.state.clone()
	if !edit(&state) {
		return errNeverMeet
	}
	if err := c.keep(state); err != nil {
		return err
	}
	world.SetPaces(state.Paces)
	return nil
}

func (c *controls) setParkDay(minutes int) error {
	if realDay%minutes != 0 {
		return told("沒有儲存：這個數字要能整除 1440，例如 240、360、480、720，樂園每天才會在同樣的時間天亮。")
	}
	return c.setTime(func(state *controlsState) bool {
		if state.Numbers == nil {
			state.Numbers = map[string]int{}
		}
		state.Numbers[settingParkDay] = minutes
		_, off := state.Off[quickSwitch]
		return off || state.plan(c.now(), minutes, true)
	})
}

// setQuick lets days pass faster from the next good moment on, or stops that at once.
func (c *controls) setQuick(open bool) error {
	return c.setTime(func(state *controlsState) bool {
		now := c.now()
		if open {
			minutes, set := state.Numbers[settingParkDay]
			if !set {
				minutes = shortestDay
			}
			delete(state.Off, quickSwitch)
			state.Begun[quickSwitch] = false
			return state.plan(now, minutes, true)
		}
		state.Off[quickSwitch] = now.UTC()
		return state.plan(now, realDay, false)
	})
}

func (c *controls) steerTime() {
	c.addClosed(Switch{ID: quickSwitch, Title: "樂園時間走快", Ready: true, SwitchWords: SwitchWords{[]string{
		"樂園的一天變短，長度照設定「樂園的一天是現實幾分鐘」。天色、聚會和晚上才有的內容跟著變；每日上限、期限、比賽和冷卻都照台灣時間，不受影響。",
		"不會馬上開始，要等樂園和台灣的時鐘剛好指著同一個時刻，天色才不會跳。長度是 240 分鐘時，最久等 4 小時 48 分。",
	}, storesNobody}, Effects: []string{
		"馬上回到和台灣時間一樣，天色可能突然改變，例如從夜晚變成白天。想避免的話不要關閉，改把設定「樂園的一天是現實幾分鐘」調成 1440，會等到合適的時刻才恢復。",
		"正在進行的固定聚會馬上結束，下一場照原本的時刻表。",
	}, isOpen: func() bool { return c.allows(quickSwitch) }, set: c.setQuick})
	c.define(Setting{ID: settingParkDay, Title: "樂園的一天是現實幾分鐘", Unit: "分鐘", Min: leastParkDay, Max: realDay,
		Effect: "開關「樂園時間走快」打開時才有作用。240 是現實 4 小時過一天，1440 是和現實一樣快。只能填能整除 1440 的數字。不會馬上生效：要等新舊兩種時鐘剛好指著同一個時刻。還沒生效以前，改回原本的數字就會取消。",
		read:   func() int { return c.number(settingParkDay, shortestDay) }, set: c.setParkDay,
		tells: func() string {
			c.mu.Lock()
			next := c.state.planned()
			c.mu.Unlock()
			if !next.Since.After(c.now()) {
				return fmt.Sprintf("現在是 %d 分鐘。", next.Minutes)
			}
			return fmt.Sprintf("已排定：台灣時間 %s 起是 %d 分鐘。", next.Since.In(taiwan).Format("1/2 15:04"), next.Minutes)
		}})
}
