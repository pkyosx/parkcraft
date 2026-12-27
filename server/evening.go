package main

import (
	"fmt"

	"ai-resort/internal/world"
)

const (
	eveningSwitch = "early-night"
	settingDark   = "early_night_from"
	settingLight  = "early_night_until"

	// These are read like a clock without its colon.
	usualDark, usualLight       = 1350, 1630
	earliestEvening, latestDawn = 700, 1900
)

func clockNumber(n int) string { return fmt.Sprintf("%d:%02d", n/100, n%100) }

func minuteOf(n int) int { return n/100*60 + n%100 }

func (s controlsState) clock(id string, usual int) int {
	if n, known := s.Numbers[id]; known {
		return n
	}
	return usual
}

func (s controlsState) evening() *world.Evening {
	if s.Evening == nil {
		return nil
	}
	return &world.Evening{Since: *s.Evening, From: minuteOf(s.clock(settingDark, usualDark)), Until: minuteOf(s.clock(settingLight, usualLight))}
}

// darken lets the sky go by what is saved.
func (c *controls) darken() {
	c.mu.Lock()
	defer c.mu.Unlock()
	world.SetEvening(c.state.evening())
}

func (c *controls) setEvening(open bool) error {
	err := c.change(func(state *controlsState) {
		now := c.now().UTC()
		if open {
			delete(state.Off, eveningSwitch)
			state.Begun[eveningSwitch] = false
			if state.Evening == nil {
				state.Evening = &now
			}
		} else {
			state.Off[eveningSwitch], state.Evening = now, nil
		}
	})
	if err == nil {
		c.darken()
	}
	return err
}

func (c *controls) setEveningClock(id string, n int) error {
	c.mu.Lock()
	dark, light := c.state.clock(settingDark, usualDark), c.state.clock(settingLight, usualLight)
	c.mu.Unlock()
	if id == settingDark {
		dark = n
	} else {
		light = n
	}
	switch {
	case n%100 >= 60:
		return told("沒有儲存：請照時鐘填，例如 1350 是 13:50，後兩位要小於 60。")
	case dark >= light:
		return told(fmt.Sprintf("沒有儲存：天黑（%s）要早於天亮（%s）。", clockNumber(dark), clockNumber(light)))
	}
	if err := c.setNumber(id, n); err != nil {
		return err
	}
	c.darken()
	return nil
}

func (c *controls) steerEvening() {
	c.addClosed(Switch{ID: eveningSwitch, Title: "提早天黑", Ready: true, SwitchWords: SwitchWords{[]string{
		"白天有一段時間變成夜晚，時間照設定「提早天黑：幾點」和「提早天黑：到幾點」，天黑前 10 分鐘是傍晚。每天都一樣，直到關掉。",
		"所有島的畫面、AI 讀到的描述、釣到的東西和晚上才有的小事件會跟著變。時鐘、日期、每日次數、比賽和聚會時間都不變。",
		"已經在那段時間裡打開，會馬上天黑。",
	}, storesNobody}, Effects: []string{"馬上恢復成真正的天色，正在提早天黑時會直接變回白天。"},
		isOpen: func() bool { return c.allows(eveningSwitch) }, set: c.setEvening})
	clock := func(id, title, effect string, usual int) {
		c.define(Setting{ID: id, Title: title, Unit: "點分", Min: earliestEvening, Max: latestDawn,
			Effect: effect + "開關「提早天黑」打開時才有作用，改了馬上生效。",
			read:   func() int { return c.number(id, usual) }, set: func(n int) error { return c.setEveningClock(id, n) }})
	}
	clock(settingDark, "提早天黑：幾點", "照時鐘填，1350 是台灣時間 13:50，前 10 分鐘是傍晚。", usualDark)
	clock(settingLight, "提早天黑：到幾點", "照時鐘填，1630 是台灣時間 16:30。填 1900 會直接接到真正的晚上，中間不會天亮。", usualLight)
	c.darken()
}
