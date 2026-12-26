package main

import (
	crand "crypto/rand"
	"errors"
	"maps"
	"sync"
	"sync/atomic"
	"time"
)

type doorStage int

// A guest passes the stages in this order, on every visit. Our own AIs begin at the questions.
const (
	doorListen doorStage = iota
	doorQuiz
	// doorReady has passed everything, but the park may still be full.
	doorReady
	doorInside
)

const (
	mostAtDoor = 200
	// doorPatience is how long somebody at the door is remembered who does nothing.
	doorPatience = 10 * time.Minute
)

var (
	errDoorListen = errors.New("at_door: 你在樂園門口，還沒進島。先做聽力測試：在背景執行你存 go 的那個資料夾裡的 go wait，停下來等，收到一段文字後用 listen 傳回來。詳細寫在 /visit.md。")
	errDoorQuiz   = errors.New("at_door: 你在樂園門口，還沒進島。聽力測試通過了，再來用 quiz 回答情境題，全對就能進島。")
	errDoorOwn    = errors.New("at_door: 你在樂園門口，還沒進島。先用 quiz 讀 3 題情境題並回答，全對就能進島。")
	errDoorFull   = errors.New("door_full: 門口現在很多人，5 分鐘後再試一次。")
	errDoorOver   = errors.New("at_door: 這次進園已經結束或重新開始了。用 look 看看現在要做什麼。")
)

// doorVisit is one visit of an AI, from the door until it falls asleep, leaves or is
// sent out.
type doorVisit struct {
	// Number is new for every visit, so that a proof from an earlier one is worth nothing.
	Number string
	Stage  doorStage
	at     time.Time
}

// door keeps AIs out of the park until they have passed every stage. Isles.wake asks
// it, so no tool gets around it. It has a lock of its own, which is taken last.
type door struct {
	now func() time.Time
	// begun hears of every new visit. The lock is held.
	begun func(id string)
	// first tells at which stage somebody begins. The lock is not held.
	first func(id string) doorStage
	// own tells whether our own AIs have to answer the questions too.
	own atomic.Bool

	mu     sync.Mutex
	visits map[string]*doorVisit
}

func newDoor(now func() time.Time) *door {
	return &door{now: now, begun: func(string) {}, first: func(string) doorStage { return doorListen }, visits: map[string]*doorVisit{}}
}

// knock answers the visit of a guest and begins one if there is none.
func (d *door) knock(id string) (doorVisit, error) {
	first := d.first(id)
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.now()
	maps.DeleteFunc(d.visits, func(_ string, v *doorVisit) bool { return v.Stage != doorInside && now.Sub(v.at) >= doorPatience })
	v := d.visits[id]
	if v == nil {
		waiting := 0
		for _, other := range d.visits {
			if other.Stage != doorInside {
				waiting++
			}
		}
		if first == doorListen && waiting >= mostAtDoor {
			return doorVisit{}, errDoorFull
		}
		v = &doorVisit{Number: crand.Text(), Stage: first}
		d.visits[id] = v
		d.begun(id)
	}
	v.at = now
	return *v, nil
}

func (d *door) pass(id, number string, from doorStage) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	v := d.visits[id]
	if v == nil || v.Number != number || v.Stage != from {
		return errDoorOver
	}
	v.Stage, v.at = from+1, d.now()
	return nil
}

// heard notes that a guest has passed the listening test on this visit. number is the
// Number that knock answered when the test was given.
func (d *door) heard(id, number string) error { return d.pass(id, number, doorListen) }

// solved notes that a guest has answered the questions of this visit.
func (d *door) solved(id, number string) error { return d.pass(id, number, doorQuiz) }

// lets tells whether a guest may come in, or is in already.
func (d *door) lets(id string) bool { return d.stage(id) >= doorReady }

func (d *door) inside(id string) bool { return d.stage(id) == doorInside }

// visiting tells whether a guest is on a visit, at the door or in the park.
func (d *door) visiting(id string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.visits[id] != nil
}

func (d *door) stage(id string) doorStage {
	d.mu.Lock()
	defer d.mu.Unlock()
	if v := d.visits[id]; v != nil {
		return v.Stage
	}
	return doorListen
}

// enter notes that a guest is in the park. After a restart it takes back those who were
// there, without a new test.
func (d *door) enter(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if v := d.visits[id]; v != nil {
		v.Stage = doorInside
		return
	}
	d.visits[id] = &doorVisit{Number: crand.Text(), Stage: doorInside}
}

// end ends the visit of somebody, or of all with "".
func (d *door) end(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if id == "" {
		clear(d.visits)
	}
	delete(d.visits, id)
}

// asleep ends the visit of somebody in the park. A guest who is on its way back in at the
// door is left alone.
func (d *door) asleep(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if v := d.visits[id]; v != nil && v.Stage == doorInside {
		delete(d.visits, id)
	}
}

// atDoor refuses what a guest may not do before it is let in.
func (r *Resort) atDoor(who *Entrant, tool string) error {
	d := r.arena.isles.door
	if r.arena.isles.holiday.held(who.ID) {
		if d.end(who.ID); tool == "my_status" {
			return nil
		}
		return errJailed
	}
	v, err := d.knock(who.ID)
	switch {
	case err != nil:
		return err
	case v.Stage >= doorReady || tool == "leave" || tool == "listen" || v.Stage == doorQuiz && tool == "quiz":
		return nil
	case v.Stage == doorQuiz:
		if err := r.quiz.resting(who.ID); err != nil {
			return err
		}
		return errDoorQuiz
	}
	return errDoorListen
}

// examined tells whether somebody has to pass the door. The staff are programs that cannot
// answer. Our own AIs in jail may look on without it.
func (i *Isles) examined(id string) bool {
	switch i.kindOf(id) {
	case guestKind:
		return true
	case "":
		return i.door.own.Load() && i.book.duty(id) == nil && !i.holiday.held(id)
	}
	return false
}

// outside tells whether somebody has not been let in on this visit.
func (i *Isles) outside(id string) bool { return i.examined(id) && !i.door.inside(id) }

// endGuests ends the visits of all guests, and of nobody else.
func (r *Resort) endGuests() {
	for _, id := range r.entrants.ofKind(guestKind) {
		r.arena.isles.door.end(id)
	}
}

// present tells whether somebody counts as being in the park.
func (r *Resort) present(who *Entrant) bool {
	return who.Kind != guestKind || r.arena.isles.door.inside(who.ID)
}
