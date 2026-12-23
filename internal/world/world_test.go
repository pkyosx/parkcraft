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
	} {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(string(data), change.old) {
				t.Fatal("the map has changed; choose another example")
			}
			_, err := parse([]byte(strings.Replace(string(data), change.old, change.new, 1)))
			if err == nil || !strings.Contains(err.Error(), change.problem) {
				t.Errorf("%v does not tell %q", err, change.problem)
			}
		})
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
	who := map[string]string{"名字": "小浪", "方向": "北邊", "地點": "花園", "物品": "椅子上", "化身": "珊瑚派", "桌號": "3", "人數": "5", "島": "燈塔島"}
	for action := range w.Actions {
		if told := w.Tell(action, who); strings.ContainsAny(told, "{}") || told == "" {
			t.Errorf("%s: %q", action, told)
		}
	}
	if told := w.Tell("leave", who); told != "小浪往北邊的花園走去。" {
		t.Error(told)
	}
}
