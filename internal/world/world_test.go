package world

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func load(t *testing.T) *World {
	t.Helper()
	w, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestLoad(t *testing.T) {
	w := load(t)
	if w.Island("reversi").Cell("lawntable").Table() != 1 || w.Island("lighthouse").Desk() {
		t.Error("tables or desks are not where they should be")
	}
	for name, change := range map[string]struct{ old, new, problem string }{
		"no way":     {`"南": "wall"`, `"南": "plaza"`, "gate/breeze: 南"},
		"short text": {"海風把木棧道吹得暖暖的，欄杆上停著一隻假裝沒看你的海鷗。", "海風。", "gate/breeze day"},
		"direction":  {"欄杆上停著一隻假裝沒看你的海鷗", "東邊停著一隻海鷗", "names a direction"},
		"no time":    {`"dusk"`, `"evening"`, "gate/breeze dusk"},
		"same name":  {`"name": "鐘樓"`, `"name": "大拱門"`, "gate/belltower"},
		"no table":   {`"比賽桌 2"`, `"比賽桌 1"`, "two tables 1"},
		"table gap":  {`"比賽桌 3"`, `"比賽桌 4"`, "tables counted from 1"},
		"no picture": {`"sit":`, `"dance":`, "action dance has a text but no picture"},
		"no such cell": {`"gate": [
     "breeze",`, `"gate": [
     "bridge",`, "ambient octopus"},
		"no such scope": {`"scope": "park"`, `"scope": "sky"`, "ambient fireworks"},
		"never":         {`"per_day": 1`, `"per_day": 0`, "ambient fireworks"},
		"not ready yet": {`"status": "open"`, `"status": "soon"`, "coming_soon"},

		"line in no cell":        {`"cell": "gate/cliff"`, `"cell": "gate/cave"`, `nobody can be in "gate/cave"`},
		"line in jail":           {`"cell": "gate/cliff"`, `"cell": "gate/jail"`, `nobody can be in "gate/jail"`},
		"line too short":         {"雲長出尾巴了。它的影子慢慢游過海面，游過城堡。", "雲。", "cliff-cloudwhale: a text has"},
		"line of no action":      {`"action": "stroll"`, `"action": "dance"`, "the action is rest or stroll"},
		"line at no time":        {`"dusk",`, `"dawn",`, "line of cliff-hammer: periods are day, dusk or night"},
		"line after nothing":     {`"after_ambient": "shower"`, `"after_ambient": "snow"`, `no ambient "snow"`},
		"gap in a sequence":      {`"order": 2`, `"order": 3`, "cliff-cloudwhale: after 1 comes 2, not 3"},
		"sequence across cells":  {`"cell": "gate/cliff"`, `"cell": "gate/pier"`, "cliff-cloudwhale: a sequence is for resting and has the same cell"},
		"art need without notes": {`"needs_art": false`, `"needs_art": true`, "cliff-hammer: a line that needs art"},
	} {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(string(data)+string(lineData), change.old) {
				t.Fatal("the map or the lines have changed; choose another example")
			}
			changed := func(source []byte) []byte { return []byte(strings.Replace(string(source), change.old, change.new, 1)) }
			_, err := parse(changed(data), changed(lineData))
			if err == nil || !strings.Contains(err.Error(), change.problem) {
				t.Errorf("%v does not tell %q", err, change.problem)
			}
		})
	}
}

func TestWorldPassages(t *testing.T) {
	w := load(t)
	count := func(cell, action, period string) int { return len(w.Passages("lighthouse", cell, action, period)) }
	if count("tidepool", Rest, Day) != 1 || count("tidepool", Rest, Night) != 1 || count("base", Stroll, Night) != 1 || count("signup", Rest, Day) != 0 {
		t.Error("lines are told without their pictures, or not where they should be")
	}
	t.Cleanup(func() { clear(Drawn) })
	Drawn["tidepool-crab"], Drawn["lighthouse/base stroll"] = true, true
	if count("tidepool", Rest, Day) != 2 || count("tidepool", Rest, Night) != 1 || count("base", Stroll, Night) != 2 {
		t.Error("lines are not told although their pictures are there")
	}
	if _, err := Load(); err != nil {
		t.Error(err)
	}
	Drawn["tidepool-crabs"] = true
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "tidepool-crabs") {
		t.Error("a name without a passage is let through:", err)
	}
}

func TestIslandWay(t *testing.T) {
	w := load(t)
	names := func(cells []*Cell) (list []string) {
		for _, c := range cells {
			list = append(list, c.ID)
		}
		return list
	}
	if way := names(w.Island("reversi").Way("pier", "snacks")); len(way) != 4 || way[3] != "snacks" {
		t.Error(way)
	}
	if way := w.Island("gate").Way("plaza", Jail); way != nil {
		t.Error("somebody can walk into jail", names(way))
	}
	if way := w.Island("gate").Way("plaza", "plaza"); len(way) != 0 {
		t.Error(names(way))
	}
}

func TestIslandExits(t *testing.T) {
	w := load(t)
	for _, island := range w.Islands {
		for _, c := range island.Cells {
			for _, exit := range island.Exits(c) {
				if back := island.Exits(exit.Cell); !slices.ContainsFunc(back, func(e Exit) bool { return e.Cell == c }) {
					t.Errorf("no way back from %s to %s on %s", exit.Cell.ID, c.ID, island.ID)
				}
			}
		}
	}
}

func TestSky(t *testing.T) {
	for hour, want := range map[int]string{5: Night, 6: Day, 16: Day, 17: Dusk, 18: Dusk, 19: Night, 23: Night} {
		if got := Sky(time.Date(2026, 12, 24, hour, 30, 0, 0, parkTime)); got != want {
			t.Errorf("%d:30 is %s, not %s", hour, got, want)
		}
	}
}

func TestSetEvening(t *testing.T) {
	t.Cleanup(func() { SetEvening(nil) })
	at := func(day, hour, minute int) time.Time { return time.Date(2026, 12, day, hour, minute, 0, 0, parkTime) }
	SetEvening(&Evening{Since: at(25, 10, 0), From: 13*60 + 50, Until: 16*60 + 30})
	for _, row := range []struct {
		at   time.Time
		want string
	}{
		{at(24, 14, 0), Day}, {at(25, 13, 39), Day}, {at(25, 13, 40), Dusk}, {at(25, 13, 50), Night}, {at(25, 16, 29), Night},
		{at(25, 16, 30), Day}, {at(25, 17, 0), Dusk}, {at(25, 19, 0), Night}, {at(26, 14, 0), Night},
	} {
		if got := Sky(row.at); got != row.want {
			t.Errorf("%s is %s, not %s", row.at, got, row.want)
		}
	}
	if from, until, dark := EveningOf(at(25, 9, 0)); !dark || !from.Equal(at(25, 13, 50)) || !until.Equal(at(25, 16, 30)) {
		t.Error("the early night is from", from, "until", until, dark)
	}
	if _, _, dark := EveningOf(at(24, 14, 0)); dark {
		t.Error("the day before had an early night")
	}
	SetEvening(nil)
	if got := Sky(at(25, 14, 0)); got != Day {
		t.Error("without one it is", got)
	}
}

// taiwan answers a time on Boxing Day.
func taiwan(hour, minute int) time.Time { return time.Date(2026, 12, 26, hour, minute, 0, 0, parkTime) }

func setPaces(t *testing.T, list ...Pace) {
	SetPaces(list)
	t.Cleanup(func() { SetPaces(nil) })
}

func TestSetPaces(t *testing.T) {
	setPaces(t, Pace{taiwan(12, 0), 240}, Pace{taiwan(16, 48), wholeDay})
	for _, row := range []struct {
		at      time.Time
		minutes int
		clock   time.Duration
		sky     string
	}{
		{taiwan(1, 0), wholeDay, time.Hour, Night},
		{taiwan(11, 59), wholeDay, 11*time.Hour + 59*time.Minute, Day},
		{taiwan(12, 0), 240, 12 * time.Hour, Day},
		{taiwan(12, 50), 240, 17 * time.Hour, Dusk},
		{taiwan(13, 10), 240, 19 * time.Hour, Night},
		{taiwan(14, 0), 240, 0, Night},
		{taiwan(15, 0), 240, 6 * time.Hour, Day},
		{taiwan(16, 47), 240, 16*time.Hour + 42*time.Minute, Day},
		{taiwan(16, 48), wholeDay, 16*time.Hour + 48*time.Minute, Day},
		{taiwan(21, 0), wholeDay, 21 * time.Hour, Night},
	} {
		if minutes, clock, sky := PaceAt(row.at), ParkClock(row.at), Sky(row.at); minutes != row.minutes || clock != row.clock || sky != row.sky {
			t.Error(Clock(row.at), "is", minutes, clock, sky)
		}
		if date := Date(row.at); date != "2026-12-26" {
			t.Error("the date in Taiwan became", date)
		}
	}
}

func TestNextAt(t *testing.T) {
	setPaces(t, Pace{taiwan(12, 0), 240}, Pace{taiwan(16, 48), wholeDay})
	for _, row := range []struct {
		after  time.Time
		minute int
		want   time.Time
	}{
		{taiwan(8, 0), 9 * 60, taiwan(9, 0)},
		{taiwan(8, 0), 17 * 60, taiwan(12, 50)},
		{taiwan(8, 0), 12 * 60, taiwan(12, 0)},
		{taiwan(12, 50), 17 * 60, taiwan(17, 0)},
		{taiwan(12, 49), 17 * 60, taiwan(12, 50)},
		{taiwan(13, 0), 0, taiwan(14, 0)},
		{taiwan(16, 40), 21 * 60, taiwan(21, 0)},
		{taiwan(23, 0), 21 * 60, taiwan(21, 0).AddDate(0, 0, 1)},
	} {
		if got := NextAt(row.after, row.minute); !got.Equal(row.want) {
			t.Error("after", Clock(row.after), "minute", row.minute, "comes at", Clock(got))
		}
	}
}

func TestMeet(t *testing.T) {
	for _, pair := range [][2]int{{wholeDay, 240}, {240, wholeDay}} {
		at := taiwan(0, 0)
		for _, want := range []time.Time{taiwan(2, 24), taiwan(7, 12), taiwan(12, 0), taiwan(16, 48), taiwan(21, 36)} {
			if at = Meet(at, pair[0], pair[1]); !at.Equal(want) {
				t.Error("from", pair[0], "to", pair[1], "at", Clock(at), "not", Clock(want))
			}
		}
	}
	for minutes := 240; minutes <= wholeDay; minutes++ {
		if wholeDay%minutes == 0 && (Meet(taiwan(0, 0), minutes, wholeDay).IsZero() || Meet(taiwan(0, 0), minutes, 240).IsZero()) {
			t.Error(minutes, "never meets")
		}
	}
	if at := Meet(taiwan(0, 0), 144, wholeDay); !at.IsZero() {
		t.Error("days of 144 minutes meet at", Clock(at))
	}
}

func TestAmbientNext(t *testing.T) {
	w := load(t)
	now := time.Date(2026, 12, 24, 20, 0, 0, 0, parkTime)
	for _, a := range w.Ambient {
		for _, draw := range []func(int) int{func(int) int { return 0 }, func(n int) int { return n - 1 }} {
			next := a.Next(now, draw)
			if wait := next.Sub(now); a.PerDay == 0 && (wait < time.Duration(a.Every[0])*time.Minute || wait > time.Duration(a.Every[1])*time.Minute) {
				t.Error(a.ID, "after", wait)
			}
			if a.PerDay == 1 && (!slices.Contains(a.Periods, Sky(next)) || next.In(parkTime).Day() != 25) {
				t.Error(a.ID, "at", next)
			}
		}
	}
}

func TestWorldTell(t *testing.T) {
	w := load(t)
	who := map[string]string{"名字": "小浪", "方向": "北邊", "地點": "花園", "物品": "椅子上", "桌號": "3", "人數": "5", "島": "燈塔島"}
	for action := range w.Actions {
		if told := w.Tell(action, who); strings.ContainsAny(told, "{}") || told == "" {
			t.Errorf("%s: %q", action, told)
		}
	}
	for _, action := range []string{"leave_untold", "pass_untold", "boat_out_untold", "shuttle_out_untold"} {
		if told := w.Tell(action, who); strings.Contains(told, "花園") || strings.Contains(told, "燈塔島") || strings.Contains(told, "北邊") {
			t.Errorf("%s tells where: %q", action, told)
		}
	}
	if told := w.Tell("leave", who); told != "小浪往北邊的花園走去。" {
		t.Error(told)
	}
}
