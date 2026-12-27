package main

import (
	"errors"
	"time"
)

// testerTag is what viewers and AIs read behind the name of a test resident.
const testerTag = "（測試居民）"

const (
	settingTesters = "most_testers"
	mostTesters    = 20

	testerCalls = .5
	testerBurst = 10

	// makeRoom is how long test residents stay away once AIs needed the park.
	makeRoom = 2 * time.Minute
)

var (
	errTesterTool = errors.New("not_for_testers: 測試居民只能逛逛、坐下和拿飲料。")
	errTesterAway = errors.New("testers_away: 測試居民現在先離開樂園，晚點再來。")
)

// shown is the name as others read it.
func (e *Entrant) shown() string {
	if e.Kind == testerKind {
		return e.Name + testerTag
	}
	return e.Name
}

// testersWanted is how many test residents may be here now: none while AIs could
// need the room.
func (i *Isles) testersWanted(now time.Time) int {
	most := i.capacity.limits()
	waiting := false
	for _, w := range i.state.Line {
		waiting = waiting || now.Sub(w.Asked) < linePatience
	}
	if waiting || i.capacity.busy() || nearlyTaken(i.awake(), most.Residents) {
		i.crowded = now
	}
	if !i.crowded.IsZero() && now.Sub(i.crowded) < makeRoom {
		return 0
	}
	return most.Testers
}

func (i *Isles) testers() int {
	count := 0
	for _, r := range i.state.Residents {
		if r.test && !r.hidden {
			count++
		}
	}
	return count
}

// admitTester lets a test resident in. It never stands in the line of the AIs.
func (i *Isles) admitTester(now time.Time) error {
	if i.testers() >= i.testersWanted(now) {
		return errTesterAway
	}
	return nil
}

// tidyTesters takes those out of sight who are too many or have fallen asleep, so
// that nobody is left behind when their program ends.
func (i *Isles) tidyTesters(now time.Time) {
	left := i.testersWanted(now)
	for _, r := range i.state.Residents {
		if !r.test || r.hidden {
			continue
		}
		if !r.Asleep && left > 0 {
			left--
			continue
		}
		r.hidden, r.Asleep, r.Holding = true, true, nil
		if r.Aboard == "" {
			r.Walk, r.Sits, r.Seat = nil, false, ""
		}
		i.mark(r, now)
		r.ring(true)
	}
}
