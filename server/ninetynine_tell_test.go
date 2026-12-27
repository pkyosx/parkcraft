package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/ninetynine"
)

func TestTellNinetynine(t *testing.T) {
	name := func(seat int) string { return []string{"甲", "乙", "丙", "丁"}[seat-1] }
	going := NinetyninePosition{Seat: 3, Total: 87}
	one := NinetyninePosition{Seat: 3, Total: 50, Outs: []ninetynine.Out{{Seat: 2}}}
	for _, test := range []struct {
		event NinetynineEvent
		want  string
	}{
		{NinetynineEvent{Action: "deal", Position: NinetyninePosition{Seat: 1}}, "剛發完牌，桌上 0 點，甲先出。點數不能超過 99。"},
		{NinetynineEvent{Action: "play", Seat: 2, Card: "7H", Position: going}, "乙剛出了紅心 7。桌上 87 點，輪到丙。"},
		{NinetynineEvent{Action: "play", Seat: 2, Card: "4C", Position: going}, "乙剛出了梅花 4，方向迴轉。桌上 87 點，輪到丙。"},
		{NinetynineEvent{Action: "play", Seat: 2, Card: "5D", Target: 3, Position: going}, "乙剛出了方塊 5，指定丙。桌上 87 點，輪到丙。"},
		{NinetynineEvent{Action: "play", Seat: 2, Card: "QS", Change: -20, Position: going}, "乙剛出了黑桃 Q，減 20 點。桌上 87 點，輪到丙。"},
		{NinetynineEvent{Action: "play", Seat: 2, Card: "10S", Change: 10, Position: going}, "乙剛出了黑桃 10。桌上 87 點，輪到丙。"},
		{NinetynineEvent{Action: "play", Seat: 2, Card: "AS", Position: NinetyninePosition{Seat: 3}}, "乙剛出了黑桃 A，點數歸零。桌上 0 點，輪到丙。"},
		{NinetynineEvent{Action: "play", Seat: 2, Card: "KS", Position: NinetyninePosition{Seat: 3, Total: 99}}, "乙剛出了黑桃 K，點數變成 99。桌上 99 點，輪到丙。"},
		{NinetynineEvent{Action: "out", Seat: 2, Position: one}, "乙手上的牌都會超過 99，出局。場上剩下甲、丙、丁。桌上 50 點，輪到丙。"},
		{NinetynineEvent{Action: "out", Seat: 2, Position: NinetyninePosition{Reason: "last", Winners: []int{4}, Outs: []ninetynine.Out{{Seat: 3}, {Seat: 1}, {Seat: 2}}}}, "乙手上的牌都會超過 99，出局。比賽結束，丁撐到最後，獲勝。後面依序是乙、甲、丙。"},
	} {
		data, err := json.Marshal(test.event)
		if err != nil {
			t.Fatal(err)
		}
		if found := tellNinetynine(data, name); found != test.want {
			t.Errorf("%s %s: %s\nnot: %s", test.event.Action, test.event.Card, found, test.want)
		}
	}
}

// A guest beside the table hears of ninetynine, and of nothing the viewers have not seen.
func TestIslesNinetynineTable(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	p.enter(t, "one", "ninetynine")
	// It was uploaded when avatars still had names of their own.
	p.arena.scripts["one-ninetynine"][0].Name = "撐竿章魚"
	guest := p.visit(t, "guest")
	guest("look", nil, "")
	p.wait(t, "one", playing)
	show := s.showOf("one")
	name := func(seat int) string { return show.Avatars[seat-1].shown().Name }
	heard := map[string]bool{}
	for p.status("one").State == playing {
		p.arena.isles.setLimits(1000, 1000)
		p.put("guest", p.resident("one").Spot)
		found := guest("look", nil, "")
		if found.Table == nil {
			t.Fatal("no match at the table", text(found))
		}
		seen := show.aired(p.clock.Add(-liveDelay))
		if found.Table.Steps != seen {
			t.Fatal("sees", found.Table.Steps, "steps, viewers see", seen)
		}
		if seen > 0 {
			var event NinetynineEvent
			if err := json.Unmarshal(show.events[seen-1], &event); err != nil {
				t.Fatal(err)
			}
			if want := tellNinetynine(show.events[seen-1], name); !strings.Contains(found.Text, want) || found.Table.Board != nil {
				t.Fatalf("step %d: %s\nnot: %s", seen, found.Text, want)
			}
			// Of all cards only the one on the table may be named.
			cards := 0
			for _, suit := range suitNames {
				cards += strings.Count(tellNinetynine(show.events[seen-1], name), suit)
			}
			if want := map[string]int{"play": 1}[event.Action]; cards != want {
				t.Fatalf("step %d names %d cards: %s", seen, cards, found.Text)
			}
			heard[event.Action] = true
		}
		if strings.Contains(found.Text, "執黑") || strings.Contains(found.Text, "領先") {
			t.Fatal("the words of another game:", found.Text)
		}
		p.pass(t, time.Second)
	}
	if !heard["deal"] || !heard["play"] || !heard["out"] {
		t.Error("the match was not to be seen", heard)
	}
	if seat := show.seatOf("one"); name(seat+1) != "AI one" || show.Avatars[seat].Name != "撐竿章魚" {
		t.Error("the table does not name the AI", name(seat+1), show.Avatars[seat].Name)
	}
}
