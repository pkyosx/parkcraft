package main

import (
	"embed"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"ai-resort/internal/hearts"
	"ai-resort/internal/reversi"
)

//go:embed testdata/moments
var momentRecords embed.FS

// The records are real matches.
func readRecord(t *testing.T, name string) contested {
	t.Helper()
	data, err := momentRecords.ReadFile("testdata/moments/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var head struct{ Game string }
	_ = json.Unmarshal(data, &head)
	if head.Game == "hearts" {
		var record HeartsRecord
		if err := json.Unmarshal(data, &record); err != nil {
			t.Fatal(err)
		}
		return &heartsTable{record: record}
	}
	var match Match
	if err := json.Unmarshal(data, &match); err != nil {
		t.Fatal(err)
	}
	game := reversi.New()
	match.reversi = &game
	return &match
}

func momentsIn(table contested) []*Moment {
	mark(table)
	var list []*Moment
	switch t := table.(type) {
	case *Match:
		for _, event := range t.Events {
			list = append(list, event.Moment)
		}
	case *heartsTable:
		for _, event := range t.record.Events {
			list = append(list, event.Moment)
		}
	}
	return list
}

func TestMoments(t *testing.T) {
	near := func(kind string, seat, count int, lead bool) *Moment {
		return (&Moment{Kind: kind, Seat: seat, Count: count, Lead: lead}).approach()
	}
	told := func(kind string, seat, count int) *Moment { return newMoment(kind, seat, count) }
	for name, want := range map[string]map[int]*Moment{
		"r16-140": {26: near(cornerTaken, 2, 2, false), 31: near(cornerTaken, 1, 5, true), 47: told(cornerTaken, 1, 6), 56: near(manyFlips, 2, 9, true), 60: told(cornerTaken, 2, 4)},
		"r13-103": {28: near(manyFlips, 2, 8, false), 41: near(manyFlips, 1, 8, true), 47: told(cornerTaken, 1, 1), 50: near(cornerTaken, 2, 10, true),
			55: told(manyFlips, 1, 8), 59: told(cornerTaken, 1, 2), 60: told(cornerTaken, 2, 2)},
		"hearts-moon":  {20: near(queenTaken, 1, 16, false), 32: near(moonNear, 1, 20, false), 56: near(moonDone, 1, 26, false)},
		"hearts-close": {35: {Kind: queenOut, Seat: 3, Hold: 1200}, 36: near(queenTaken, 3, 13, false)},
	} {
		found := map[int]*Moment{}
		for at, moment := range momentsIn(readRecord(t, name)) {
			if moment != nil {
				found[at] = moment
			}
		}
		if text(found) != text(want) {
			t.Error(name, text(found))
		}
	}
}

// One close moment is always left for the second half.
func TestMomentsLeft(t *testing.T) {
	corner := &Moment{Kind: cornerTaken, Lead: true}
	for _, c := range []struct {
		at, used int
		want     bool
	}{{10, 0, true}, {29, 1, true}, {30, 2, false}, {31, 2, true}, {60, 2, true}, {60, 3, false}} {
		if corner.deserves(c.at, c.used) != c.want {
			t.Error(c)
		}
	}
}

// A viewer who has seen only the first moves gets the same moments, so none can
// tell how the match goes on.
func TestMomentsKnowOnlyThePast(t *testing.T) {
	for _, name := range []string{"r16-140", "r13-103", "hearts-moon", "hearts-close"} {
		knowOnlyThePast(t, name, momentsIn(readRecord(t, name)), func(seen int) []*Moment {
			part := readRecord(t, name)
			switch t := part.(type) {
			case *Match:
				t.Events = t.Events[:seen]
			case *heartsTable:
				t.record.Events = t.record.Events[:seen]
			}
			return momentsIn(part)
		})
	}
}

// knowOnlyThePast checks any game: upTo marks the match cut off after so many events.
func knowOnlyThePast(t *testing.T, name string, whole []*Moment, upTo func(seen int) []*Moment) {
	t.Helper()
	for seen := 1; seen <= len(whole); seen++ {
		if found := upTo(seen); text(found) != text(whole[:seen]) {
			t.Fatal(name, seen, text(found))
		}
	}
}

func TestMomentMoonBroken(t *testing.T) {
	trick := func(winner, points int, taken perSeat) HeartsEvent {
		return HeartsEvent{Position: HeartsPosition{Trick: &hearts.Trick{Winner: winner, Points: points}, Taken: taken}}
	}
	first, near := heartsMoment(trick(2, 4, perSeat{0, 21, 0, 0}), 0)
	again, near := heartsMoment(trick(2, 1, perSeat{0, 22, 0, 0}), near)
	broken, near := heartsMoment(trick(4, 2, perSeat{0, 22, 0, 2}), near)
	after, _ := heartsMoment(trick(1, 1, perSeat{1, 22, 0, 2}), near)
	if first == nil || first.Kind != moonNear || again != nil || broken == nil || broken.Kind != moonBroken || broken.Seat != 4 || after != nil {
		t.Error(text(first), text(again), text(broken), text(after))
	}
}

// Only the moves after a moment wait longer, so a longer pause tells nothing new.
func TestMomentPause(t *testing.T) {
	place := islands[0]
	match := &Match{Events: make([]Event, 10)}
	plain := place.offsets(match.pauses(place))
	match.Events[4].Moment = newMoment(cornerTaken, 1, 3).approach()
	held := place.offsets(match.pauses(place))
	if !slices.Equal(plain[:5], held[:5]) {
		t.Error("an earlier move changed its time")
	}
	for at := 5; at < 10; at++ {
		if held[at]-plain[at] != momentHold {
			t.Error(at, held[at]-plain[at])
		}
	}
}

// How long a move stays depends only on what viewers have seen by then: cutting a
// match off after any move leaves every earlier time as it was.
func TestPaceTellsNothing(t *testing.T) {
	board := &Match{Events: make([]Event, 61)}
	for at := range board.Events {
		board.Events[at].Opening = at > 0 && at <= 6
		board.Events[at].Position.Scores = [2]int{at, 4}
	}
	table := ordinaryHearts()
	for _, place := range islands {
		times := func(count int) []time.Duration {
			if place.game == "reversi" {
				return place.offsets((&Match{Events: board.Events[:count]}).pauses(place))
			}
			cut := &heartsTable{}
			cut.record.Events = table.record.Events[:count]
			return place.offsets(cut.pauses(place))
		}
		whole := times(57)
		for count := 2; count < 57; count++ {
			if !slices.Equal(times(count), whole[:count]) {
				t.Errorf("%s: the first %d times change with what follows", place.game, count)
			}
		}
	}
	at := islands[0].offsets(board.pauses(islands[0]))
	for _, step := range []struct {
		from int
		stay time.Duration
	}{{2, openingStep}, {7, earlyStep}, {20, earlyStep}, {21, islands[0].step}, {54, islands[0].step}, {55, lastStep}, {59, lastStep}} {
		if stay := at[step.from+1] - at[step.from]; stay != step.stay {
			t.Errorf("move %d stays %v, not %v", step.from, stay, step.stay)
		}
	}
	at = islands[1].offsets(table.pauses(islands[1]))
	if at[1] != at[4] {
		t.Error("the four do not pass at once")
	}
	if at[6]-at[5] != earlyStep || at[22]-at[21] != islands[1].step {
		t.Error("before the first heart every card stays a second, and then longer")
	}
}
