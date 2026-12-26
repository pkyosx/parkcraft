package main

import (
	"errors"
	"time"
)

// courtTold is what the bulletins have said about a trial.
type courtTold struct {
	// Hearing is set while its time is announced.
	Hearing bool `json:"hearing,omitempty"`
}

// courtNews is one trial about which there is something to tell or to take back.
type courtNews struct {
	trial  string
	starts time.Time

	callOff, announce bool

	told courtTold
}

// untold compares the trials with what was told. Only the time and place of a hearing are
// announced: who was found guilty is told on the page of the court and not to everybody.
func (c *tribunal) untold(open bool) (list []courtNews) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now, public := c.now(), c.open() && c.public()
	for _, t := range c.state.Trials {
		n := courtNews{trial: t.ID, told: t.Told}
		if t.Hearing != nil {
			step, _ := t.step(now)
			n.starts = t.Hearing.Starts
			// One that was held is not taken back, which would also take it out of the history.
			held := step == atResult && !now.Before(n.starts)
			n.callOff = t.Told.Hearing && !held && (!public || step == atResult || step == noHearing)
			n.announce = !t.Told.Hearing && public && open && step == toBeHeard
			n.told.Hearing = n.announce || t.Told.Hearing && !held && !n.callOff
		}
		if n.told != t.Told {
			list = append(list, n)
		}
	}
	return list
}

func (c *tribunal) noteTold(trial string, told courtTold) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, known := c.find(trial)
	if !known {
		return nil
	}
	t.Told = told
	return c.change(t)
}

// tellCourt brings the bulletins in line with the trials. It is noted after it was told,
// as the same bulletin twice does no harm. The caller holds no lock.
func (r *Resort) tellCourt() error {
	var failed []error
	for _, n := range r.court.untold(r.bulletins.open()) {
		if err := r.tellTrial(n); err != nil {
			failed = append(failed, err)
		} else if err := r.court.noteTold(n.trial, n.told); err != nil {
			failed = append(failed, err)
		}
	}
	return errors.Join(failed...)
}

func (r *Resort) tellTrial(n courtNews) error {
	if n.callOff {
		if err := r.unsay("hearing-" + n.trial); err != nil {
			return err
		}
	}
	if n.announce {
		return r.tellHearing(n.trial, n.starts, n.starts.Add(hearingSpeak+hearingJudge), hearingSpot)
	}
	return nil
}

// unsay takes a bulletin back. It is fine if that is over already.
func (r *Resort) unsay(id string) error {
	_, err := r.bulletins.withdraw(id)
	if gone := told(""); errors.As(err, &gone) {
		return nil
	}
	return err
}
