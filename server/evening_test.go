package main

import (
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

func TestSetEvening(t *testing.T) {
	c := openDesk(t)
	t.Cleanup(func() { world.SetEvening(nil) })
	c.at(14, 0)
	c.signIn(t)
	expect := func(when, want string) {
		t.Helper()
		if live := c.live(t); world.Sky(c.clock) != want || live.Sky != want {
			t.Errorf("%s it is %s, and %s on the page, not %s", when, world.Sky(c.clock), live.Sky, want)
		}
	}
	put := func(id string, n int, refused string) {
		t.Helper()
		if _, err := c.controls.put("Alice", id, n); refused == "" && err != nil || refused != "" && (err == nil || !strings.Contains(err.Error(), refused)) {
			t.Errorf("%s %d: %v, not %q", id, n, err, refused)
		}
	}
	expect("at first", world.Day)
	put(settingDark, 1400, "")
	expect("with a new time but closed", world.Day)
	c.act(t, "switches/"+eveningSwitch+"/open", "", 200)
	expect("switched on", world.Night)
	put(settingDark, 1410, "")
	expect("ten minutes before", world.Dusk)
	put(settingDark, 1375, "小於 60")
	put(settingDark, 1630, "要早於")
	put(settingLight, 1405, "要早於")
	put(settingDark, 1350, "")
	c.start(t)
	expect("after a restart", world.Night)
	c.clock = c.clock.Add(150 * time.Minute)
	expect("at half past four", world.Day)
	put(settingLight, 1900, "")
	expect("with a later end", world.Night)
	c.signIn(t)
	c.act(t, "switches/"+eveningSwitch+"/close", "", 200)
	expect("switched off", world.Day)
	c.start(t)
	expect("off after a restart", world.Day)
}
