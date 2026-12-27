package main

import (
	"math/rand/v2"
	"slices"
	"time"

	"ai-resort/internal/world"
)

// lull is how far a resident has got with what there is to tell of its cell.
type lull struct {
	// walkedIn is set until the resident looks around for the first time.
	walkedIn bool
	period   string
	told     []*world.Passage
	// lines are left of the passage that was told last.
	lines []string
}

// idleLines are for a rest where there is nothing (more) to tell.
var idleLines = []string{
	"你又待了一會兒，什麼也沒發生，剛剛好。",
	"你發了一會兒呆。回過神來，海還在。",
	"你沒有要趕去哪裡，風也沒有。",
	"你又休息了一下。時間走得很慢，沒有人催你。",
}

// next goes on with the passage that has begun, or draws one that has not been told
// yet. It answers nothing once all have been told. draw answers a random number below
// the given one.
func (l *lull) next(usable []*world.Passage, period string, draw func(int) int) string {
	if l.period != period {
		l.period, l.told, l.lines = period, nil, nil
	}
	if len(l.lines) == 0 {
		fresh := without(usable, l.told)
		if len(fresh) == 0 {
			return ""
		}
		p := choose(fresh, draw)
		l.told, l.lines = append(l.told, p), p.Texts
	}
	line := l.lines[0]
	l.lines = l.lines[1:]
	return line
}

func without(list, told []*world.Passage) []*world.Passage {
	return slices.DeleteFunc(slices.Clone(list), func(p *world.Passage) bool { return slices.Contains(told, p) })
}

// choose prefers what fits only right after an event.
func choose(list []*world.Passage, draw func(int) int) *world.Passage {
	if now := slices.DeleteFunc(slices.Clone(list), func(p *world.Passage) bool { return p.After == "" }); len(now) > 0 {
		list = now
	}
	return list[draw(len(list))]
}

// usable lists what can be told where a resident is right now.
func (i *Isles) usable(r *Resident, action, period string, now time.Time) []*world.Passage {
	return slices.DeleteFunc(i.world.Passages(r.Island, r.Cell, action, period), func(p *world.Passage) bool {
		return p.After != "" && !slices.ContainsFunc(i.passing, func(e Passing) bool {
			return e.ID == p.After && now.Sub(e.At) < time.Minute && (e.Island == "" || e.Island == r.Island) && (len(e.Cells) == 0 || slices.Contains(e.Cells, r.Cell))
		})
	})
}

func (r *Resident) rests() bool {
	return r.Sits && !r.Playing && !r.Asleep && r.Aboard == "" && len(r.Walk) == 0
}

func (i *Isles) restLine(r *Resident, now time.Time) string {
	if !r.rests() {
		return ""
	}
	r.lull.walkedIn = false
	period := world.Sky(now)
	return r.lull.next(i.usable(r, world.Rest, period, now), period, rand.IntN)
}

func (i *Isles) rested(r *Resident, now time.Time) string {
	if !r.rests() {
		return "你休息了一下。"
	}
	if line := i.restLine(r, now); line != "" {
		return line
	}
	line := idleLines[r.idled%len(idleLines)]
	r.idled++
	return line
}

// glimpse is what a look around adds to the description of the cell.
func (i *Isles) glimpse(r *Resident, now time.Time) string {
	if r.rests() || !r.lull.walkedIn {
		return i.restLine(r, now)
	}
	r.lull.walkedIn = false
	if list := i.usable(r, world.Stroll, world.Sky(now), now); len(list) > 0 {
		return choose(list, rand.IntN).Texts[0]
	}
	return ""
}
