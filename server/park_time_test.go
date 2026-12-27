package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ai-resort/internal/life"
	"ai-resort/internal/world"
)

// None of these tests runs beside others, because the whole program has one pace.

func (p *park) pace(t *testing.T, minutes int) {
	t.Helper()
	t.Cleanup(func() { world.SetPaces(nil) })
	if err := errors.Join(p.controls.setParkDay(minutes), p.controls.setQuick(true)); err != nil {
		t.Fatal(err)
	}
}

func hours(list []time.Time) (told []string) {
	for _, at := range list {
		told = append(told, clockTime(at))
	}
	return told
}

func TestSetParkDay(t *testing.T) {
	p := openPark(t, t.TempDir())
	t.Cleanup(func() { world.SetPaces(nil) })
	p.at(16, 0)
	put := func(value int, want string) {
		t.Helper()
		if _, err := p.controls.put("Alice", settingParkDay, value); want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%d: %v, not %q", value, err, want)
		}
	}
	shown := func() string {
		s, _ := p.controls.findSetting(settingParkDay)
		return s.Effect
	}
	put(250, "整除 1440")
	put(180, "240 到 1440")
	put(480, "")
	if len(p.controls.state.Paces) != 0 {
		t.Error("the number alone changes the pace", text(p.controls.state.Paces))
	}
	put(240, "")
	p.pace(t, 240)
	if quick(p.clock) || quick(p.clock.Add(47*time.Minute)) || !quick(p.clock.Add(48*time.Minute)) || !strings.Contains(shown(), "16:48 起是 240 分鐘") {
		t.Error("the pace does not begin at 16:48", shown())
	}
	put(realDay, "")
	if quick(p.clock.Add(48*time.Minute)) || len(p.controls.state.Paces) != 0 {
		t.Error("a pace that was taken back still comes", text(p.controls.state.Paces))
	}
	put(240, "")
	p.at(12, 0)
	put(480, "")
	if next := p.controls.state.planned(); !next.Since.Equal(world.Meet(p.clock, 240, 480)) || next.Minutes != 480 {
		t.Error("from 240 to 480 at", clockTime(next.Since))
	}
	for n := range pacesKept + 5 {
		p.clock = p.clock.AddDate(0, 0, 2)
		p.pace(t, []int{240, 360}[n%2])
	}
	if n := len(p.controls.state.Paces); n != pacesKept {
		t.Error(n, "paces are kept")
	}
	world.SetPaces(nil)
	if newControls(p.arena.store, p.now); world.PaceAt(p.clock.AddDate(0, 0, 2)) == realDay {
		t.Error("the pace is forgotten after a restart")
	}
}

func TestSetQuick(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(16, 0)
	p.pace(t, 240)
	p.clock = p.clock.Add(95 * time.Minute)
	fire := Spot{"lighthouse", 1, "campfire"}
	tokens := p.guests(t, fire, "one", "two")
	ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{}, "")
	h := p.arena.isles.holiday
	if len(h.state.Park.Running) != 1 {
		t.Fatal("no story at 17:35", text(h.state.Park))
	}
	id := h.state.Park.Running[0].ID
	if err := p.controls.setQuick(false); err != nil {
		t.Fatal(err)
	}
	p.stroll(time.Second)
	if quick(p.clock) || parkHour(p.clock) != clockTime(p.clock) || p.controls.allows(quickSwitch) {
		t.Error("the park is still ahead at", parkHour(p.clock))
	}
	if park := h.state.Park; len(park.Running) != 0 || len(park.Past) != 1 || park.Past[0].ID != id {
		t.Error("the story did not end once", text(park.Running), text(park.Past))
	}
	h.isles.mu.Lock()
	for zone := range 3 {
		if _, _, on := h.at(Spot{fire.Island, zone + 1, fire.Cell}, p.clock); on {
			t.Error("the story goes on in zone", zone+1)
		}
	}
	h.isles.mu.Unlock()
	p.start(t)
	if quick(p.clock) || quick(p.clock.AddDate(0, 0, 1)) || p.controls.allows(quickSwitch) {
		t.Error("days pass faster again after a restart")
	}
}

func TestSetQuickTwice(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(16, 30)
	p.guests(t, gateSpot, "one")
	p.pace(t, 240)
	invited := func() (count int) {
		for _, e := range p.resident("one").Events {
			if e.Kind == "invitation" && strings.Contains(e.Text, "夕陽") {
				count++
			}
		}
		return count
	}
	until := func(hour, minute int) {
		for end := time.Date(p.clock.In(taiwan).Year(), p.clock.In(taiwan).Month(), p.clock.In(taiwan).Day(), hour, minute, 0, 0, taiwan); p.clock.Before(end); p.clock = p.clock.Add(20 * time.Second) {
			p.arena.isles.wake("one")
			p.stroll(0)
		}
	}
	until(17, 12)
	if invited() != 1 {
		t.Fatal("invited", invited(), "times to the sunset at 16:50")
	}
	for range 2 {
		if err := p.controls.setQuick(false); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(p.controls.state.Paces); n != 2 {
		t.Error(n, "paces after stopping twice", text(p.controls.state.Paces))
	}
	until(18, 0)
	if invited() != 1 {
		t.Error("invited again to a sunset right after the last one")
	}
	if starts := hours(gatheringOf(sunset, "").today(p.clock.AddDate(0, 0, 1))); !slices.Equal(starts, []string{"17:30"}) {
		t.Error("the day after, sunsets are at", starts)
	}
	if err := errors.Join(p.controls.setQuick(true), p.controls.setQuick(false), p.controls.setQuick(true)); err != nil {
		t.Fatal(err)
	}
	next := p.controls.state.planned()
	if n := len(p.controls.state.Paces); n != 3 || next.Minutes != 240 || clockTime(next.Since) != "21:36" || quick(p.clock) {
		t.Error("planned again:", text(p.controls.state.Paces))
	}
}

// Two changes at once would leave the park with the pace of the first if a change were let go of
// before the park goes by it. So whoever gets the lock next has to find both the same.
func TestSetQuickAndParkDayAtOnce(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(16, 0)
	t.Cleanup(func() { world.SetPaces(nil) })
	c, later := p.controls, p.clock.AddDate(0, 0, 3)
	var done atomic.Bool
	var apart atomic.Int32
	var looking, changing sync.WaitGroup
	for range 2 {
		looking.Go(func() {
			for !done.Load() {
				if !c.mu.TryLock() {
					continue
				}
				if world.PaceAt(later) != c.state.planned().Minutes {
					apart.Add(1)
				}
				c.mu.Unlock()
			}
		})
	}
	for _, change := range []func(n int) error{func(n int) error { return c.setQuick(n%2 == 0) }, func(n int) error { return c.setParkDay(240 * (1 + n%2)) }} {
		changing.Go(func() {
			for n := range 300 {
				if err := change(n); err != nil {
					t.Error(err)
				}
			}
		})
	}
	changing.Wait()
	done.Store(true)
	looking.Wait()
	if n := apart.Load(); n > 0 {
		t.Error("the console and the park differed", n, "times")
	}
	if err := c.setQuick(false); err != nil || world.PaceAt(later) != realDay || c.allows(quickSwitch) {
		t.Error("stopped, but a day lasts", world.PaceAt(later), err)
	}
}

func TestGatheringKindBetween(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(0, 0)
	day := p.clock
	world.SetPaces([]world.Pace{{Since: day.Add(16*time.Hour + 48*time.Minute), Minutes: 240}})
	t.Cleanup(func() { world.SetPaces(nil) })
	fire := gatheringOf(story, "")
	slow, fast := gatheringOf(snowman, "").between(day, day.Add(16*time.Hour+48*time.Minute)), fire.between(day.Add(16*time.Hour+48*time.Minute), day.AddDate(0, 0, 2))
	if len(slow) != len(gatheringOf(snowman, "").starts) {
		t.Error("before the change snowmen start at", hours(slow))
	}
	if want := []string{"17:30", "21:30", "01:30", "05:30", "09:30", "13:30", "17:30", "21:30"}; !slices.Equal(hours(fast), want) {
		t.Error("after the change stories start at", hours(fast))
	}
	next := day.AddDate(0, 0, 1)
	list := p.arena.isles.holiday.timetable(next, next.AddDate(0, 0, 1))
	if len(list) != 18 {
		t.Error(len(list), "gatherings a day", text(list))
	}
	for n, o := range list {
		if o.Kind == sunset && (world.Sky(o.Start) != world.Dusk || world.Sky(o.End.Add(-time.Second)) != world.Dusk) {
			t.Error("a sunset outside of dusk", text(o))
		}
		if n > 0 && o.Start.Sub(list[n-1].End) < 20*time.Minute {
			t.Error("no time to walk before", text(o))
		}
	}
}

func TestLanternsWhileDaysPassFaster(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(16, 0)
	p.pace(t, 240)
	next := world.Midnight(p.clock).AddDate(0, 0, 1)
	for open, count := range map[bool]int{false: 0, true: 6} {
		if err := p.controls.setOpen(islandSwitch+nightMarket, open); err != nil {
			t.Fatal(err)
		}
		list, lit := p.arena.isles.holiday.timetable(next, next.AddDate(0, 0, 1)), 0
		for n, o := range list {
			if o.Kind == lanterns {
				lit++
				if world.Sky(o.Start) != world.Night || world.Sky(o.End.Add(-time.Second)) != world.Night {
					t.Error("lanterns by daylight", text(o))
				}
			}
			if n > 0 && o.Start.Sub(list[n-1].End) < 20*time.Minute {
				t.Error("no time to walk before", text(o))
			}
		}
		if lit != count || len(list) != 18+count {
			t.Errorf("the market is open: %t, and there are %d gatherings a day, %d with lanterns", open, len(list), lit)
		}
	}
}

func TestHolidayLanternsWhileDaysPassFaster(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(16, 0)
	p.pace(t, 240)
	if err := p.controls.setOpen(islandSwitch+nightMarket, true); err != nil {
		t.Fatal(err)
	}
	p.at(18, 6)
	tokens := p.guests(t, Spot{nightMarket, 1, "lanterns"}, "one")
	p.stroll(0)
	if events := text(p.resident("one").Events); !strings.Contains(events, "再過 4 分鐘 一起點燈籠") {
		t.Error("not invited", events)
	}
	p.at(18, 11)
	p.stroll(0)
	if lit := ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Piece: "貓"}, ""); !strings.Contains(lit.Text, "你點亮了一盞貓燈籠") {
		t.Error(lit.Text)
	}
	if found := p.gatherings(t).Running; len(found) != 1 || found[0].Kind != lanterns {
		t.Error("lanterns are not on", text(found))
	}
}

func TestHolidayGatherWhileDaysPassFaster(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(16, 40)
	p.guests(t, gateSpot, "one")
	p.pace(t, 240)
	day := world.Date(p.clock)
	h, seen := p.arena.isles.holiday, map[string]int{}
	r := p.resident("one")
	r.Day, r.Today = day, 7
	for world.Date(p.clock) == day {
		p.arena.isles.wake("one")
		p.stroll(time.Second)
		p.clock = p.clock.Add(29 * time.Second)
		for _, e := range r.Events {
			if e.Kind == "invitation" && !strings.Contains(e.Text, "現在") {
				seen[e.Time.UTC().Format(time.RFC3339)+e.Text]++
			}
		}
		if now := h.isles.now(); world.Date(now) == day {
			if r.renew(now); r.Today != 7 {
				t.Fatal("the day began anew at", clockTime(now))
			}
		}
	}
	// 16:50 sunset, 17:30 story, 19:10 snowman, 20:50 sunset, 21:30 story, 23:10 snowman.
	if len(seen) != 6 {
		t.Error("invited", len(seen), "times", text(seen))
	}
	if r.renew(p.clock); r.Today != 0 {
		t.Error("a new day in Taiwan does not count anew")
	}
}

func TestHolidayPlansWhileDaysPassFaster(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(8, 0)
	token := p.issue(t, "one", "model-a")
	p.pace(t, 240)
	p.clock = p.clock.Add(4*time.Hour + 40*time.Minute)
	found := ask[Answer](t, p, token, "see_map", MapInput{}, "")
	for _, want := range []string{"樂園現在 16:00（台灣時間 12:40）", "一起看夕陽（入口島的觀海崖，再過 10 分鐘）", "營火故事接龍（燈塔島的營火沙灘，再過 50 分鐘）", "再過 2 小時 30 分鐘"} {
		if !strings.Contains(found.Text, want) {
			t.Error("not", want, found.Text)
		}
	}
}

// Limits of a day and terms have to go by Taiwan, or they would be worth six times as much.
func TestLimitsWhileDaysPassFaster(t *testing.T) {
	p := shore(t)
	p.at(16, 30)
	tokens := p.guests(t, meadow, "one", "two", "held")
	p.pace(t, 240)
	p.clock = p.clock.Add(20 * time.Minute)
	i, book := p.arena.isles, p.arena.isles.life.book
	one := p.resident("one")
	one.renew(p.clock)
	one.Today, one.Lines, i.state.Said.Day, i.state.Said.Count = 9, 8, world.Date(p.clock), 7
	p.touch(t, tokens["two"], InteractInput{Quiet: "on"}, "")
	_, _ = book.Arrive("one", false)
	for range 2 {
		if _, err := book.Buy("one", "sailor", "gate/juice"); err != nil {
			t.Fatal(err)
		}
	}
	give := func() error {
		t.Helper()
		found, err := book.Catch("two", life.Haul{Thing: "boot", CM: 20}, "gate/pier", world.Day)
		if err != nil {
			t.Fatal(err)
		}
		_, err = book.Give("two", "one", found.Item.ID, "gate/pier", false, "")
		return err
	}
	if err := give(); err != nil {
		t.Fatal(err)
	}
	term := p.clock.Add(10 * time.Hour)
	if _, err := p.cases.open(Case{Subject: Party{aiKind, "held", "AI held"}, Origin: "scan", Rule: "override", Charge: "x", Reason: "x", Judge: "x", Evidence: []Utterance{{ID: "u1"}}, Until: term}, nil); err != nil {
		t.Fatal(err)
	}
	day, nights, before := world.Date(p.clock), 0, world.ParkClock(p.clock)
	for ; world.Date(p.clock) == day; p.clock = p.clock.Add(time.Minute) {
		if clock := world.ParkClock(p.clock); clock < before {
			nights++
			if err := give(); err == nil || !strings.Contains(err.Error(), "enough_today") {
				t.Error("one more present at", clockTime(p.clock), err)
			}
		}
		before = world.ParkClock(p.clock)
		one.renew(p.clock)
		if said := i.state.Said.on(world.Date(p.clock)); one.Today != 9 || one.Lines != 8 || said != 7 {
			t.Fatal("counted anew at", clockTime(p.clock), one.Today, one.Lines, said)
		}
		if given, err := book.Arrive("one", false); given != 0 || err != nil {
			t.Fatal(given, "coins more at", clockTime(p.clock), err)
		}
	}
	if nights != 2 {
		t.Fatal(nights, "midnights in the park")
	}
	// Waking up is an arrival, too, so this has to be before midnight.
	p.clock = p.clock.Add(-2 * time.Minute)
	p.put("one", meadow)
	p.put("two", meadow)
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "wave"}, "undisturbed")
	p.clock = p.clock.Add(3 * time.Minute)
	if one.renew(p.clock); one.Today != 0 || one.Lines != 0 || i.state.Said.on(world.Date(p.clock)) != 0 {
		t.Error("a new day in Taiwan does not count anew", one.Today, one.Lines)
	}
	if given, _ := book.Arrive("one", false); given == 0 {
		t.Error("no coins on a new day in Taiwan")
	}
	if err := give(); err != nil {
		t.Error("no present on a new day in Taiwan", err)
	}
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "wave"}, "")
	for _, row := range []struct {
		at   time.Time
		held bool
	}{{term.Add(-time.Minute), true}, {term.Add(time.Minute), false}} {
		if p.clock = row.at; p.cases.held(aiKind, "held") != row.held {
			t.Error("held at", clockTime(p.clock), !row.held)
		}
	}
}

// Pages of the diary cost a check of the model each, so they go by Taiwan as well.
func TestDiaryWhileDaysPassFaster(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(16, 30)
	p.judge(textPassed)
	token := p.issue(t, "one", "model-a")
	p.pace(t, 240)
	p.clock = p.clock.Add(20 * time.Minute)
	for n := range diaryPerDay {
		ask[DiaryAnswer](t, p, token, "diary", DiaryInput{fmt.Sprintf("第 %d 次改寫", n+1)}, "")
	}
	day, nights, before := world.Date(p.clock), 0, world.ParkClock(p.clock)
	for ; world.Date(p.clock) == day; p.clock = p.clock.Add(time.Minute) {
		clock := world.ParkClock(p.clock)
		if clock < before {
			nights++
			ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"樂園的新一天"}, "diary_full")
			ask[Answer](t, p, token, "leave", LeaveInput{Diary: "樂園的新一天"}, "diary_full")
		}
		before = clock
	}
	if nights != 2 {
		t.Fatal(nights, "midnights in the park")
	}
	p.clock = p.clock.Add(-2 * time.Minute)
	ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"台灣的 23:58"}, "diary_full")
	p.clock = p.clock.Add(3 * time.Minute)
	ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"台灣的新一天"}, "")
}

func TestPatrolsWhileDaysPassFaster(t *testing.T) {
	w := openWatch(t)
	w.at(16, 30)
	w.pace(t, 240)
	w.later(20 * time.Minute)
	unread := func(want int) {
		t.Helper()
		id := w.say(t, "one", patrolPlace, "讀不懂")
		w.later(roundEvery)
		work := w.visit(t)
		w.ask(t, "result", with(readAll(work.Batch), "unread", id), nil, 200)
		if got := w.patrols.state.Unread["one"]; got != want {
			t.Error(got, "unread lines at", clockTime(w.clock), "not", want)
		}
		var again ScanWork
		w.ask(t, "next", askNow, &again, 200)
		w.ask(t, "result", readAll(again.Batch), nil, 200)
	}
	unread(1)

	w.say(t, "one", patrolPlace, "早安")
	w.later(roundEvery - time.Second)
	w.idle(t)
	w.later(idleLook)
	r := w.round(t)
	w.later(roundLease)
	w.ask(t, "visit", map[string]string{"round": r.Round, "place": patrolPlace}, nil, 409)
	w.later(roundEvery)
	work := w.visit(t)
	w.later(scanLease - time.Second)
	w.ask(t, "result", readAll(work.Batch), nil, 200)

	before := world.Date(w.clock)
	w.later(4 * time.Hour)
	if world.Date(w.clock) != before {
		t.Fatal("midnight in Taiwan is over at", clockTime(w.clock))
	}
	unread(2)
	w.later(4 * time.Hour)
	unread(1)
}

func TestSetQuickFromConsole(t *testing.T) {
	c := openDesk(t)
	t.Cleanup(func() { world.SetPaces(nil) })
	const open, stop = "switches/" + quickSwitch + "/open", "switches/" + quickSwitch + "/close"
	c.act(t, open, "", 200)
	c.act(t, stop, "", 200)
	if refused := c.act(t, stop, "", 409); !strings.Contains(refused, "已經是這個狀態") {
		t.Error("stopping twice:", refused)
	}
	c.act(t, open, "", 200)
	if next := c.Resort.controls.state.planned(); next.Minutes != 240 {
		t.Error("planned:", text(next))
	}
	var record struct{ Log []Action }
	c.get(t, "log", &record)
	var told []string
	for _, a := range slices.Backward(record.Log) {
		if a.Target == "樂園時間走快" {
			told = append(told, fmt.Sprintf("%s %s %v", a.Who, a.Action, a.OK))
		}
	}
	if want := []string{"Alice 開放 true", "Alice 關閉 true", "Alice 關閉 false", "Alice 開放 true"}; !slices.Equal(told, want) {
		t.Error("the record says", told)
	}
}

func TestPartOfDayWhileDaysPassFaster(t *testing.T) {
	world.SetPaces([]world.Pace{{Since: time.Date(2026, 12, 26, 12, 0, 0, 0, taiwan), Minutes: 240}})
	t.Cleanup(func() { world.SetPaces(nil) })
	for clock, want := range map[[2]int]string{{11, 0}: "中午", {12, 30}: "下午", {12, 55}: "傍晚", {13, 30}: "晚上", {14, 10}: "深夜", {15, 10}: "早上"} {
		if got := partOfDay(time.Date(2026, 12, 26, clock[0], clock[1], 0, 0, taiwan)); got != want {
			t.Errorf("a photo of %v was taken at %s, not %s", clock, got, want)
		}
	}
}

func TestLampLitWhileDaysPassFaster(t *testing.T) {
	at := func(hour, minute int) time.Time { return time.Date(2026, 12, 26, hour, minute, 0, 0, taiwan) }
	world.SetPaces([]world.Pace{{Since: at(12, 0), Minutes: 240}})
	t.Cleanup(func() { world.SetPaces(nil); world.SetEvening(nil) })
	for _, row := range []struct {
		evening   bool
		at, until time.Time
	}{
		{false, at(12, 59), time.Time{}}, {false, at(13, 0), at(15, 0)}, {false, at(14, 59), at(15, 0)}, {false, at(15, 0), time.Time{}}, {false, at(17, 30), at(19, 0)},
		{true, at(15, 59), time.Time{}}, {true, at(16, 0), at(16, 30)}, {true, at(16, 30), time.Time{}}, {true, at(13, 0), at(15, 0)},
	} {
		world.SetEvening(nil)
		if row.evening {
			world.SetEvening(&world.Evening{Since: at(12, 0), From: 16 * 60, Until: 16*60 + 30})
		}
		if until, lit := lampLit(row.at); lit == row.until.IsZero() || !until.Equal(row.until) {
			t.Errorf("at %s the lamp is on: %t, until %s, not %s", clockTime(row.at), lit, clockTime(until), clockTime(row.until))
		}
	}
}

func TestShadowsWhileDaysPassFaster(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(8, 0)
	p.cloudOn(t)
	p.pace(t, 240)
	p.at(16, 0)
	h := p.arena.isles.holiday
	if got := h.shadowPlan(p.clock); len(got) != 1 || !strings.Contains(got[0], "再過 1 小時開始") {
		t.Error("before the lamp is on the map says", got)
	}
	p.at(18, 0)
	if got := h.shadowPlan(p.clock); len(got) != 1 || !strings.Contains(got[0], "正在進行，再過 1 小時結束") {
		t.Error("while the lamp is on the map says", got)
	}
}

func TestForetellWhileDaysPassFaster(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(8, 0)
	p.pace(t, 240)
	p.at(12, 51)
	h, found := p.arena.isles.holiday, 0
	for _, b := range h.foretell(p.clock) {
		if b.Starts.Before(p.clock) {
			found++
			if b.Ends.Sub(b.Starts) != quickSpan {
				t.Error("the bulletin of", b.Text, "says it lasts", b.Ends.Sub(b.Starts))
			}
		}
	}
	if found == 0 {
		t.Error("nothing is told about the sunset at 12:50")
	}
	p.at(13, 11)
	for _, b := range h.foretell(p.clock) {
		if b.Starts.Before(p.clock) {
			t.Error("it is over, and still told:", b.Text, clockTime(b.Starts))
		}
	}
}

func TestComeBackWhileDaysPassFaster(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(8, 0)
	p.pace(t, 240)
	p.at(13, 20)
	// The next story of the timetable starts at 13:30.
	if err := p.arena.isles.holiday.comeBack(p.clock); err == nil || !strings.Contains(err.Error(), "時間表上的下一個故事再過 10 分鐘開始，") {
		t.Error("told to come back:", err)
	}
}

// An early night is what the owners asked for, so it goes before the clock of the park.
func TestSkyOfAnEarlyNightWhileDaysPassFaster(t *testing.T) {
	at := func(hour, minute int) time.Time { return time.Date(2026, 12, 26, hour, minute, 0, 0, taiwan) }
	world.SetPaces([]world.Pace{{Since: at(12, 0), Minutes: 240}})
	world.SetEvening(&world.Evening{Since: at(12, 0), From: 16 * 60, Until: 16*60 + 30})
	t.Cleanup(func() { world.SetPaces(nil); world.SetEvening(nil) })
	for clock, want := range map[[2]int]string{{12, 30}: world.Day, {13, 30}: world.Night, {15, 30}: world.Day, {15, 55}: world.Dusk, {16, 0}: world.Night, {16, 30}: world.Day, {16, 55}: world.Dusk} {
		if got := world.Sky(at(clock[0], clock[1])); got != want {
			t.Errorf("at %v it is %s, not %s", clock, got, want)
		}
	}
}

// What three did together stays, though many nights begin afterwards and the server starts anew.
func TestScenesStayWhileDaysPassFaster(t *testing.T) {
	p := openScenes(t)
	p.write(`{` + partsFile + `,"things":[
		{"id":"spool","together":true,"home":{"at":"gate/plaza","state":"here","text":"線軸在這裡。"},
			"settled":[{"id":"kite-2","at":"lighthouse/pier","state":"here","text":"這裡也綁著一隻小風箏。"}]}]}`)
	k := &keepsakePark{park: p.park, t: t, file: filepath.Join(t.TempDir(), "keepsake.json")}
	k.write(keepsakeFile)
	k.arena.isles.keepsakes.use(k.file)
	k.turn(true)
	p.turn(partSwitch, true)
	p.at(20, 0)
	for n, id := range []string{"aa", "bb", "cc"} {
		use := p.visit(t, id)
		p.clock = p.clock.Add(2 * time.Second)
		p.put(id, partsAt[n].at)
		use("use", partsAt[n].with, "")
	}
	tick := func() {
		p.clock = p.clock.Add(2 * time.Second)
		p.arena.isles.mu.Lock()
		defer p.arena.isles.mu.Unlock()
		p.arena.isles.tick(p.clock)
	}
	stays := func(when string) {
		t.Helper()
		if !p.arena.isles.scenes.concluded() || len(p.arena.isles.scenes.trios.finished()) != 1 {
			t.Error(when, "it is not completed any more")
		}
		p.sees(when, "lighthouse here")
		k.reads("木牌上寫著：AI aa、AI bb、AI cc。")
		for _, id := range []string{"aa", "bb", "cc"} {
			k.has(id, "甲物")
		}
	}
	tick()
	stays("at once")
	p.pace(t, 240)
	nights, before := 0, world.Sky(p.clock)
	for until := p.clock.Add(26 * time.Hour); p.clock.Before(until); p.clock = p.clock.Add(10 * time.Minute) {
		if sky := world.Sky(p.clock); sky != before {
			if before = sky; sky == world.Night {
				nights++
				tick()
				stays(fmt.Sprint("in night ", nights))
			}
		}
	}
	if nights < 5 {
		t.Error("only", nights, "nights")
	}
	p.arena.isles.keep()
	p.start(t)
	p.begin()
	p.arena.isles.keepsakes.use(k.file)
	if !quick(p.clock) {
		t.Error("the pace is lost with a restart")
	}
	tick()
	stays("after a restart")
	if err := p.controls.setQuick(false); err != nil {
		t.Fatal(err)
	}
	tick()
	stays("in real time again")
}

// The story of 21:30 is on when short days begin at 21:36.
func TestHolidayStoryWhenDaysGetFaster(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(20, 0)
	p.pace(t, 240)
	h, k := p.arena.isles.holiday, gatheringOf(story, "")
	told := func() (list []string) {
		for _, b := range h.foretell(p.clock) {
			if b.Cell == k.cell && !b.Starts.After(p.clock) {
				list = append(list, clockTime(b.Starts)+" to "+clockTime(b.Ends))
			}
		}
		return list
	}
	for _, row := range []struct {
		hour, minute int
		on           bool
	}{{21, 31, true}, {21, 35, true}, {21, 36, true}, {21, 49, true}, {21, 50, false}} {
		p.at(row.hour, row.minute)
		start, on := h.current(k, p.clock)
		if on != row.on || on && clockTime(start) != "21:30" {
			t.Errorf("at %02d:%02d the story is on: %t, since %s", row.hour, row.minute, on, clockTime(start))
		}
		if got := told(); len(got) != map[bool]int{true: 1}[row.on] || row.on && got[0] != "21:30 to 21:50" {
			t.Errorf("at %02d:%02d the bulletins tell of %v", row.hour, row.minute, got)
		}
	}
}

func TestHolidayInvitesOnceAroundAChange(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(21, 20)
	p.guests(t, gateSpot, "one")
	p.pace(t, 240)
	r, seen := p.resident("one"), map[string]bool{}
	for p.clock.Before(time.Date(2030, 1, 1, 0, 0, 0, 0, taiwan)) && clockTime(p.clock) != "22:00" {
		p.arena.isles.wake("one")
		p.stroll(time.Second)
		p.clock = p.clock.Add(19 * time.Second)
		for _, e := range r.Events {
			if e.Kind == "invitation" {
				seen[e.Time.UTC().Format(time.RFC3339)+e.Text] = true
			}
		}
	}
	stories := 0
	for text := range seen {
		if strings.Contains(text, "營火") && !strings.Contains(text, "現在") {
			stories++
		}
	}
	if !quick(p.clock) || stories > 1 {
		t.Error("invited to the story", stories, "times", text(seen))
	}
}

func TestTalkReportsWhileDaysPassFaster(t *testing.T) {
	clock := time.Date(2026, 12, 28, 9, 50, 0, 0, taiwan)
	world.SetPaces([]world.Pace{{Since: clock.Add(-day), Minutes: 240}})
	t.Cleanup(func() { world.SetPaces(nil) })
	b := newTalkReports(&store{dir: t.TempDir()}, func() time.Time { return clock })
	b.numbered = func(key string) (string, error) { return "source:" + key, nil }
	file := func(about string) string {
		return b.file(TalkReport{By: "one", About: about, Reason: "scary"}, false, "", func() []Utterance { return []Utterance{{ID: "m1"}} })
	}
	for n := range reportsEach {
		if refused := file(fmt.Sprint("bad-", n)); refused != "" {
			t.Fatal(refused)
		}
	}
	// The park has a midnight at 10:00, 14:00, 18:00 and 22:00.
	for hour := 10; hour < 24; hour += 4 {
		clock = time.Date(2026, 12, 28, hour, 10, 0, 0, taiwan)
		if refused := file("another"); refused != reportNoOwn {
			t.Errorf("after the midnight of the park at %d:00 it is told %q", hour, refused)
		}
	}
	clock = time.Date(2026, 12, 29, 0, 10, 0, 0, taiwan)
	if refused := file("another"); refused != "" {
		t.Error("on a new day in Taiwan it is told", refused)
	}
}
