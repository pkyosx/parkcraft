package main

import "log"

type firstNumber struct {
	id string
	n  int
}

// firstNumbers are the settings of a new park that make a visit pleasant. The limits that
// keep one network or all strangers from using up the park start at their usual, lower values.
// A number that must not be above another comes after it.
var firstNumbers = []firstNumber{
	{settingPerDay, 2500}, {settingPerTrip, 1000},
	{settingResidents, 340}, {settingViewers, 800}, {settingGuests, 800}, {settingGuestsHere, 300},
	{settingGuestWait, 1}, {settingDaily, 30}, {settingAtOnce, 4}, {settingTipsEach, 3},
	{"talk_lines", 100}, {"talk_minutes", 120}, {"talk_rest_seconds", 0}, {"talk_again_seconds", 0}, {"talk_burst", 10}, {"talk_pause_ms", 500},
}

// startNumbers sets numbers in a park that has never been open before.
func (c *controls) startNumbers(numbers []firstNumber) {
	if !c.fresh {
		return
	}
	for _, first := range numbers {
		s, err := c.findSetting(first.id)
		if err == nil {
			err = s.check(first.n)
		}
		if err == nil {
			err = s.set(first.n)
		}
		if err != nil {
			log.Printf("the first number of %s was not set: %v", first.id, err)
		}
	}
}
