package main

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

func TestStageSetFill(t *testing.T) {
	p := openPark(t, t.TempDir())
	for _, wrong := range []int{leastFill - 1, mostFill + 1} {
		if p.putSetting("owner", settingFill, wrong) == nil {
			t.Error(wrong, "accepted")
		}
	}
	p.enter(t, "one", "reversi")
	p.pass(t, 10*time.Second)
	// Whoever waits already is served by the new number.
	if err := p.putSetting("owner", settingFill, 40); err != nil {
		t.Fatal(err)
	}
	p.start(t)
	s := p.arena.stage
	if found := p.status("one"); found.State != offline && found.State != inQueue || !found.Fill.Equal(found.Since.Add(40*time.Second)) {
		t.Fatal("the setting did not survive a restart", text(found))
	}
	p.pass(t, 25*time.Second)
	if s.showOf("one") != nil {
		t.Fatal("our avatar came too early")
	}
	p.pass(t, 10*time.Second)
	if s.showOf("one") == nil {
		t.Fatal("our avatar did not come in time")
	}
}

func TestStageForesee(t *testing.T) {
	const alone = usualFill*time.Second + callBefore
	for _, game := range []string{"reversi", "hearts", "ninetynine"} {
		p := openPark(t, t.TempDir())
		p.open(t, game)
		p.pass(t, (usualNotice+20)*time.Second)
		p.enter(t, "guest", game)
		joined, told := p.clock, *p.status("guest").Starts
		p.wait(t, "guest", playing)
		waited := p.clock.Sub(joined)
		t.Log(game, "alone", waited)
		if (waited-alone).Abs() > 5*time.Second || told.Sub(joined.Add(alone)).Abs() > 5*time.Second {
			t.Error(game, "alone waits", waited, "and is told", told.Sub(joined))
		}
	}

	p := openPark(t, t.TempDir())
	s := p.arena.stage
	// An exhibition is on, and another one would be announced after it.
	p.pass(t, (usualNotice+20)*time.Second)
	if s.on[1] == nil || s.on[1].Status != playing {
		t.Fatal("no exhibition is on")
	}
	p.enter(t, "one", "reversi")
	told := *p.status("one").Starts
	p.wait(t, "one", playing)
	if late := s.showOf("one").Start.Sub(told); late.Abs() > 15*time.Second {
		t.Error("the match starts", late, "after the time that was told")
	}
	p.wait(t, "one", idle)

	// Two can play next; the third is not promised anything.
	for _, id := range []string{"two", "three", "four"} {
		p.enter(t, id, "reversi")
	}
	for id, want := range map[string]bool{"two": true, "three": true, "four": false} {
		if found := p.status(id); (found.Starts != nil) != want || (found.Wait != nil) != want {
			t.Error(id, text(found))
		}
	}
	if err := p.controls.setOpen(islandSwitch+"reversi", false); err != nil {
		t.Fatal(err)
	}
	if found := p.status("two"); found.Starts != nil || found.Wait != nil {
		t.Error("a closed island promises a match", text(found))
	}
}

func TestStageVacant(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	show := p.announced(t)
	if err := p.controls.setOpen(islandSwitch+show.Game.ID, false); err != nil {
		t.Fatal(err)
	}
	p.pass(t, 5*time.Minute)
	if show.Status != calledOff {
		t.Error("the exhibition of a closed island is", show.Status)
	}
	for _, other := range append(s.waiting(), s.active...) {
		if other.Game.ID == show.Game.ID {
			t.Error("a closed island shows", other.ID)
		}
	}
	if err := p.controls.setOpen(islandSwitch+show.Game.ID, true); err != nil {
		t.Fatal(err)
	}
	p.pass(t, (usualNotice+10)*time.Second)
	if on := s.onAir(show.Game.ID); on == nil || on.Kind != exhibition {
		t.Error("nothing is on after the island has opened again")
	}
}

// showing is what plays on the tables of a game.
func (s *Stage) onAir(game string) *Show {
	for _, show := range s.active {
		if show.Game.ID == game && show.Status == playing {
			return show
		}
	}
	return nil
}

func TestStageNear(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	release, _ := s.release("reversi")
	house := p.arena.houseScripts(release)
	// 1135, 1443, 1538 and 1884, from the first official matches.
	for level, want := range map[float64][]string{
		1500: {"reversi-mobility reversi-scout", "reversi-corner reversi-search"},
		1900: {"reversi-search", "reversi-scout", "reversi-mobility", "reversi-corner"},
		900:  {"reversi-corner", "reversi-mobility", "reversi-scout", "reversi-search"},
	} {
		first := map[string]bool{}
		for range 60 {
			picked := s.near("reversi", house, level, len(house))
			first[picked[0].ID] = true
			at := 0
			for _, group := range want {
				names := strings.Fields(group)
				for range names {
					if !slices.Contains(names, picked[at].ID) {
						t.Fatalf("near %v place %d goes to %s, not one of %s", level, at+1, picked[at].ID, group)
					}
					at++
				}
			}
		}
		if len(first) != len(strings.Fields(want[0])) {
			t.Error("near", level, "always the same comes first", text(first))
		}
	}

	// The rating counts at the time of the draw.
	s.boards["reversi"].of(AvatarRef{ID: "one-reversi"}).rating = 1900
	p.enter(t, "one", "reversi")
	p.wait(t, "one", scheduled)
	if show := s.showOf("one"); show.Avatars[1-show.seatOf("one")].ID != "reversi-search" {
		t.Error("a strong player meets", text(show.Avatars))
	}
}

func TestStageLineup(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	s.perm = rand.New(rand.NewPCG(1, 2)).Perm
	release, _ := s.release("reversi")
	even := 0
	for turn := range 40 {
		refs := s.lineup(release)
		if len(refs) != 2 || refs[0].ID == refs[1].ID {
			t.Fatal(text(refs))
		}
		boss := slices.ContainsFunc(refs, isBoss)
		if turn%4 == 1 && !boss {
			t.Error("the strongest does not play in turn", turn)
		}
		if turn%2 == 0 && !boss && !slices.ContainsFunc(refs, func(ref AvatarRef) bool { return ref.ID == "reversi-corner" }) {
			even++
		}
	}
	if even < 18 {
		t.Error("only", even, "of 20 exhibitions are between equals")
	}
	// There are hardly more avatars than seats: all of them and the yardstick take turns.
	release, _ = s.release("hearts")
	shown := map[string]int{}
	pool := len(s.arena.houseScripts(release)) + 1
	for range 2 * pool {
		refs := s.lineup(release)
		if len(refs) != 4 {
			t.Fatal(text(refs))
		}
		for _, ref := range refs {
			shown[ref.ID]++
		}
	}
	if len(shown) != pool || shown["hearts-random"] == 0 || slices.Min(slices.Collect(maps.Values(shown))) != 8 || slices.Max(slices.Collect(maps.Values(shown))) != 8 {
		t.Error("the seats are not shared out evenly", shown)
	}
	// Three avatars fill the ten seats of two teams.
	release, _ = s.release(armiesKind)
	filled := map[string]int{}
	for _, ref := range s.lineup(release) {
		filled[ref.ID]++
	}
	if len(filled) != 3 || filled["armies-guard"]+filled["armies-rush"]+filled["armies-sniper"] != seatsOf(release) || slices.Min(slices.Collect(maps.Values(filled))) < 3 {
		t.Error("the teams are", filled)
	}
	ranking, err := s.ranking("reversi")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ranking.Standings {
		if e.Boss != (e.ID == "reversi-search") {
			t.Error(e.ID, "is the strongest:", e.Boss)
		}
	}
}

func TestStageDrawing(t *testing.T) {
	s := &Stage{state: stageState{matchmaking: matchmaking{Fill: usualFill}}}
	start := time.Now()
	at := func(seconds ...int) (since []time.Time) {
		for _, n := range seconds {
			since = append(since, start.Add(time.Duration(n)*time.Second))
		}
		return since
	}
	for name, c := range map[string]struct {
		since []time.Time
		seats int
		full  bool
		want  int
	}{
		"one waits for the whole time":              {at(0), 4, false, usualFill},
		"two play soon":                             {at(0, 10), 4, false, 70},
		"somebody new starts the short wait again":  {at(0, 10, 20), 4, false, 80},
		"never longer than one alone":               {at(0, 80), 4, false, usualFill},
		"a full table waits as briefly":             {at(0, 10), 2, true, 40},
		"new players do not keep a full table back": {at(0, 5, 30, 60), 2, true, 65},
	} {
		draw, fill := s.drawing(c.since, c.seats)
		if (draw != nil) != c.full || (fill != nil) == c.full {
			t.Fatal(name, draw, fill)
		}
		if !c.full {
			draw = fill
		}
		if got := draw.Sub(start); got != time.Duration(c.want)*time.Second {
			t.Errorf("%s: after %v, not %d s", name, got, c.want)
		}
	}
}

func TestStageQueues(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	p.enter(t, "one", "hearts")
	p.enter(t, "two", "hearts")
	want := []OpenQueue{{Game: "hearts", Players: []string{"AI one", "AI two"}, Missing: 2}}
	for _, id := range []string{"one", "three"} {
		if id == "three" {
			p.issue(t, id, "model")
		}
		if found := s.myStatus(id).Queues; text(found) != text(want) {
			t.Error(id, "sees", text(found))
		}
	}
	if err := p.controls.setOpen(islandSwitch+"hearts", false); err != nil {
		t.Fatal(err)
	}
	if found := s.myStatus("three").Queues; found != nil {
		t.Error("a closed island invites players", text(found))
	}
}

func TestAdviceFor(t *testing.T) {
	const wander = "可以先去逛，開賽前會帶你回來。"
	for wait, want := range map[int]string{
		150: "大約 2 分半，" + wander,
		121: "大約 2 分半，" + wander,
		120: "大約 2 分鐘，" + wander,
		90:  "大約 1 分半，" + wander,
		60:  "大約 1 分鐘，" + wander,
		59:  "快開賽了，會帶你到桌邊。",
	} {
		if got := adviceFor(&wait, slot{}); got != want {
			t.Errorf("%d seconds: %s", wait, got)
		}
		if got := adviceFor(&wait, slot{after: &Show{}}); got != "現在能開的比賽桌都滿了，要等一場打完。"+wander {
			t.Error("behind another match:", got)
		}
	}
	if got := adviceFor(nil, slot{}); got != "前面還有人先上場，要多等一場。"+wander {
		t.Error("far back in the queue:", got)
	}
}

func TestIslesPastimes(t *testing.T) {
	p := shore(t)
	one := p.visit(t, "one")
	one("look", nil, "")
	p.put("one", deskOf("reversi"))
	i := p.arena.isles
	table := i.tableSpot("reversi", 1)
	way := func(from, to Spot) time.Duration {
		return time.Duration(len(i.world.Island("reversi").Way(from.Cell, to.Cell))) * perCell
	}
	pier := Spot{"reversi", 1, world.Pier}
	enough := way(deskOf("reversi"), pier) + fishingTakes + way(pier, table) + summonEarly
	if got := i.pastimes("one", "reversi", enough); !strings.Contains(got, "去碼頭釣一竿（走過去 7 秒）") {
		t.Error("nothing to do while waiting:", got)
	}
	if got := i.pastimes("one", "reversi", enough-time.Second); strings.Contains(got, "釣一竿") {
		t.Error("the player would miss the start:", got)
	}
	if got := i.pastimes("one", "reversi", summonEarly); got != "" {
		t.Error("there is no time for anything:", got)
	}
	p.put("one", pier)
	if got := i.pastimes("one", "reversi", time.Hour); !strings.Contains(got, "在這裡釣一竿") {
		t.Error(got)
	}
	if err := p.controls.setOpen(fishingSwitch, false); err != nil {
		t.Fatal(err)
	}
	if got := i.pastimes("one", "reversi", time.Hour); strings.Contains(got, "釣一竿") {
		t.Error("nobody can fish now:", got)
	}
}

func TestStageProspects(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	place := islands[0]
	on := &Show{ID: "s1", Kind: liveShow, Status: playing, Game: Release{ID: place.game, Kind: "reversi"}, offsets: []time.Duration{time.Hour}, Start: p.clock.Add(-time.Minute)}
	mine := &Show{ID: "s9", Kind: liveShow, Status: scheduled, Game: on.Game, Created: p.clock.Add(-time.Hour), Avatars: []AvatarRef{{ID: "one-reversi", Author: AuthorRef{ID: "one"}}}}
	s.on, s.active = map[int]*Show{1: on}, []*Show{mine}
	// The table is taken, but entrants get another one.
	if found := p.status("one"); found.Behind != "" || found.Wait == nil || *found.Wait != 0 || found.Table < 2 || found.Watch != fmt.Sprintf("/reversi?table=%d", found.Table) {
		t.Error("no other table opens", text(found))
	}
	// The first table is taken for longer than usual, but another one is empty.
	on.Start, mine.Created = p.clock.Add(-place.usual-time.Second), p.clock.Add(30*time.Second-callBefore)
	if found := p.status("one"); found.Behind != "" || found.Wait == nil || *found.Wait != 30 || !strings.HasPrefix(found.Advice, "快開賽了，會帶你到桌邊。一場大約 2 分鐘，比完前不能走開。你是") {
		t.Error("an empty table does not count", text(found))
	}
	// The first table should be free in time, but only an empty one is certain. It stays the same, also when
	// others come and when the first table is free after all.
	mine.booked, on.Start = 0, p.clock.Add(20*time.Second-place.usual-resultHold)
	told := p.status("one")
	if told.Table < 2 || told.Watch != fmt.Sprintf("/reversi?table=%d", told.Table) {
		t.Error("told a table that is still in use", text(told))
	}
	other := &Show{ID: "s8", Kind: liveShow, Status: scheduled, Game: on.Game, Created: mine.Created.Add(-time.Second)}
	s.active = []*Show{other, mine}
	for _, taken := range []map[int]*Show{{1: on}, {}} {
		s.on = taken
		if found := p.status("one"); found.Table != told.Table || found.Watch != told.Watch {
			t.Error("the table changed", text(found))
		}
		if plan := s.plan(p.clock, false); plan[mine].table != told.Table || plan[other].table == told.Table {
			t.Error("another table than was told", plan[mine], plan[other])
		}
	}
	// While all tables are in use nobody can tell which one it will be.
	s.on, s.active, mine.booked = map[int]*Show{}, []*Show{mine}, 0
	for _, table := range s.tablesFor(mine) {
		s.on[table.Number] = on
	}
	if found := p.status("one"); found.Table != 0 || found.Watch != "/reversi" || found.Starts == nil {
		t.Error("told a table that is still in use", text(found))
	}
	s.on, mine.Created = map[int]*Show{1: on}, p.clock.Add(-time.Hour)
	// Now as many matches are on as the park can show.
	for i := range mostOnAir {
		s.on[100+i] = on
	}
	on.Table = 100
	for name, c := range map[string]struct {
		played time.Duration
		counts bool
		says   string
	}{
		"in time":       {time.Minute, true, "/reversi?table=100, on for 1 minutes"},
		"late":          {place.usual + time.Second, false, "longer than usual, so nobody"},
		"late for long": {30 * time.Minute, false, "longer than usual"},
	} {
		on.Start = p.clock.Add(-c.played)
		found := p.status("one")
		if (found.Wait != nil) != c.counts || (found.Starts != nil) != c.counts || !strings.Contains(found.Behind, c.says) || !strings.HasPrefix(found.Advice, "現在能開的比賽桌都滿了，要等一場打完。") {
			t.Error(name, text(found))
		}
	}
	// Nothing is in the way any more.
	on.Status, on.Ended = over, p.clock.Add(-time.Hour)
	if found := p.status("one"); found.Behind != "" || found.Wait == nil {
		t.Error(text(found))
	}
}
