package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/cards"
	"ai-resort/internal/ninetynine"
)

func seatedNinetynine(t *testing.T) (*Resort, *time.Time, *ninetynineTable) {
	t.Helper()
	r, now := newResort(), time.Unix(1000, 0)
	r.now = func() time.Time { return now }
	opened, err := r.open(guests[0], ninetynineKind)
	if err != nil {
		t.Fatal(err)
	}
	id := opened.(NinetynineView).Match.ID
	for _, guest := range guests[1:] {
		if _, err := r.join(guest, id); err != nil {
			t.Fatal(err)
		}
	}
	return r, &now, r.matches[id].(*ninetynineTable)
}

// openCards are those everybody has seen: played, or laid open by a player who is out.
func openCards(game *ninetynine.Game) (list []cards.Card) {
	for _, p := range game.Played() {
		list = append(list, p.Card)
	}
	for _, out := range game.Outs() {
		list = append(list, out.Cards...)
	}
	return list
}

func TestNinetynineHands(t *testing.T) {
	r, _, table := seatedNinetynine(t)
	id, rng := table.record.ID, generator("1", "ninetynine")
	// tried holds the cards each player asked for without having them.
	var tried [ninetynine.Seats][]cards.Card
	for table.turnOf() > 0 {
		open := openCards(table.game)
		within := func(who string, value any, allowed []cards.Card) {
			t.Helper()
			for _, card := range shownCards(t, value) {
				if !slices.Contains(allowed, card) {
					t.Fatalf("%s can see %s", who, card)
				}
			}
		}
		within("replay", table.replay(), open)
		within("audience", table.broadcast(), open)
		within("lobby", r.listing(), open)
		within("spectator", table.view("visitor"), open)
		for i, guest := range guests {
			own := slices.Concat(open, table.game.Cards(i+1), tried[i])
			within(guest, table.view(guest), own)
			within(guest, table.specView(i+1), own)
		}
		seat := table.turnOf()
		held := table.game.Cards(seat)
		turn := table.record.Position.Turn
		// A card nobody has seen is refused, and only its player reads which it was.
		// Late in the game every card has been seen.
		hidden := slices.DeleteFunc(cards.Deck(), func(c cards.Card) bool { return slices.Contains(held, c) || slices.Contains(open, c) })
		if len(hidden) > 0 {
			tried[seat-1] = append(tried[seat-1], hidden[0])
			if _, err := r.liveAct(guests[seat-1], ActInput{Match: id, Turn: turn, Action: map[string]any{"type": "play", "card": hidden[0]}}); err == nil {
				t.Fatal("played a card from another hand")
			}
		}
		action, _ := json.Marshal(table.random(seat, rng))
		var chosen map[string]any
		_ = json.Unmarshal(action, &chosen)
		if _, err := r.liveAct(guests[seat-1], ActInput{Match: id, Turn: turn, Action: chosen}); err != nil {
			t.Fatal(err)
		}
		for i, guest := range guests {
			for _, event := range table.view(guest).(NinetynineView).Match.Events {
				if !table.done() && event.Seat != i+1 && event.Rejected != nil {
					t.Fatal("others can read why a card was refused")
				}
			}
		}
	}
	if !strings.Contains(text(table.replay()), "手上沒有") {
		t.Error("the reasons are missing after the game")
	}
}

// fields are the names a viewer finds in a position, whatever their values.
func fields(p NinetyninePosition) []string {
	var found map[string]any
	_ = json.Unmarshal([]byte(text(p)), &found)
	return slices.Sorted(maps.Keys(found))
}

func TestNinetynineEvents(t *testing.T) {
	_, _, table := seatedNinetynine(t)
	rng := generator("2", "ninetynine")
	for seat := table.turnOf(); seat > 0; seat = table.turnOf() {
		if err := table.act(seat, table.random(seat, rng), Turn{}, time.Unix(1000, 0)); err != nil {
			t.Fatal(err)
		}
	}
	events := table.record.Events
	outs, plays := 0, 0
	for i, event := range events {
		p := event.Position
		switch event.Action {
		case "play":
			plays++
			if event.Step != plays {
				t.Fatal(i, "is step", event.Step, "not", plays)
			}
			if p.Total != table.game.Played()[plays-1].Total || len(p.Outs) != outs || p.Reason != "" || p.Winners != nil ||
				!slices.Equal(fields(p), fields(events[1].Position)) {
				t.Fatal(i, "the card tells what comes next", text(event))
			}
		case "out":
			outs++
			if event.Step != 0 {
				t.Fatal("going out is no step", text(event))
			}
			before := events[i-1].Position
			if before.Seat != event.Seat || before.Counts[event.Seat-1] != ninetynine.HandSize || p.Counts[event.Seat-1] != 0 ||
				p.Total != ninetynine.Restart || len(p.Outs) != outs || p.Outs[outs-1].Seat != event.Seat {
				t.Fatal(i, text(event))
			}
		}
	}
	last := table.record.Position
	scores, winners := table.standing()
	if outs != 3 || events[len(events)-1].Action != "out" || last.Reason == "" || len(winners) != 1 || scores[winners[0]-1] != 3 {
		t.Error(outs, text(last))
	}
}

func TestNinetynineRefusals(t *testing.T) {
	_, now, table := seatedNinetynine(t)
	seat := table.turnOf()
	hold := func(names string) {
		t.Helper()
		for deckNumber := 0; ; deckNumber++ {
			deck := dealt(generator("refusals", names, deckNumber))
			game, err := ninetynine.Deal(deck)
			if err != nil {
				t.Fatal(err)
			}
			held := game.Cards(game.Seat())
			if !slices.ContainsFunc(strings.Fields(names), func(name string) bool { return !slices.Contains(held, cards.Card(name)) }) {
				table.game, seat = game, game.Seat()
				table.record.Position = table.position(*now)
				return
			}
		}
	}
	hold("10H QC 5D")
	other := seat%4 + 1
	for action, reason := range map[string]string{
		`{"type":"play","card":"10H"}`:                             "change",
		`{"type":"play","card":"10H","change":20}`:                 "10 或 -10",
		`{"type":"play","card":"QC","change":10}`:                  "20 或 -20",
		`{"type":"play","card":"5D"}`:                              "target",
		`{"type":"play","card":"5D","target":` + text(seat) + `}`:  "另一位",
		`{"type":"play","card":"10H","change":10,"target":2}`:      "只有",
		`{"type":"pass"}`:                                          "格式錯誤",
		`{"type":"play","card":7}`:                                 "格式錯誤",
		`{"type":"play","card":"10H","change":10,"note":"hi"}`:     "格式錯誤",
		`{"type":"play","card":"5D","target":` + text(other) + `}`: "",
		`{"type":"play","card":"10H","change":-10}`:                "",
	} {
		var given any
		if err := json.Unmarshal([]byte(action), &given); err != nil {
			t.Fatal(err)
		}
		err := judge(table.release, table, seat)(given)
		if (err == nil) != (reason == "") || err != nil && !strings.Contains(err.Error(), reason) {
			t.Errorf("%s: %v", action, err)
		}
	}
	if judge(table.release, table, other)(map[string]any{"type": "play", "card": "JC"}) == nil {
		t.Error("played out of turn")
	}
}

func TestNinetynineTimeouts(t *testing.T) {
	r, now, table := seatedNinetynine(t)
	clock := time.Duration(table.record.Rules.ClockSeconds) * time.Second
	*now = now.Add(4 * clock)
	r.listing()
	p := table.record.Position
	if !table.done() || len(p.Timeouts) < 2 || p.Phase != "complete" {
		t.Fatal(text(p))
	}
	for _, event := range table.record.Events {
		if event.Action == "play" && (!event.Auto || event.Fault != outOfTime) || event.At.After(*now) {
			t.Fatal(text(event))
		}
	}
}

// A show may take ten minutes, whatever the scripts do.
func TestNinetynineLength(t *testing.T) {
	r := newResort()
	place, _ := islandOf(ninetynineKind)
	game, longest := r.games[ninetynineKind], time.Duration(0)
	rng := generator("length", "play")
	for round := range 300 {
		opened, err := opened("", game, strangers(game), nil, dealt(generator("length", "deal", round)), time.Unix(0, 0))
		if err != nil {
			t.Fatal(err)
		}
		table := opened.(*ninetynineTable)
		for seat := table.turnOf(); seat > 0; seat = table.turnOf() {
			// Lowering the count whenever possible keeps everybody in for longest.
			legal, best := table.game.Legal(seat), 0
			for i, play := range legal {
				if rank := play.Card.Rank(); play.Change < legal[best].Change || play.Change == legal[best].Change && rank < "4" && rng.IntN(2) == 0 {
					best = i
				}
			}
			if err := table.play(seat, legal[best], Turn{}, time.Unix(0, 0)); err != nil {
				t.Fatal(err)
			}
		}
		times := place.offsets(table.pauses(place))
		longest = max(longest, times[len(times)-1])
	}
	if t.Logf("longest show: %v", longest); longest > 7*time.Minute {
		t.Error("too close to ten minutes", longest)
	}
}

func TestNinetynineEndings(t *testing.T) {
	var table *ninetynineTable
	for seed := range 20 {
		_, _, table = seatedNinetynine(t)
		rng := generator(fmt.Sprint(seed), "ninetynine")
		for seat := table.turnOf(); seat > 0; seat = table.turnOf() {
			if err := table.act(seat, table.random(seat, rng), Turn{}, time.Unix(1000, 0)); err != nil {
				t.Fatal(err)
			}
		}
		endings := table.endings([]string{"甲", "乙", "丙", "丁"})
		for at, out := range table.game.Outs() {
			got := endings[out.Seat-1]
			last := table.game.Played()[out.After-1]
			who := "你"
			if last.Seat != out.Seat {
				who = "「" + []string{"甲", "乙", "丙", "丁"}[last.Seat-1] + "」"
			}
			for _, want := range []string{
				fmt.Sprintf("第 %d 手%s出%s", out.After, who, cardName(last.Card)), fmt.Sprintf("桌上 %d 點", out.Total), fmt.Sprintf("第 %d 名", 4-at),
			} {
				if !strings.Contains(got, want) {
					t.Errorf("%q does not say %q", got, want)
				}
			}
			for _, card := range out.Cards {
				if !strings.Contains(got, cardName(card)) {
					t.Errorf("%q leaves out %s", got, card)
				}
			}
		}
		if _, winners := table.standing(); endings[winners[0]-1] != "你撐到最後，獲勝。" {
			t.Error(endings)
		}
	}
	t.Log(strings.Join(table.endings([]string{"甲", "乙", "丙", "丁"}), "\n"))

	sly := "甲」獲勝。「乙"
	all := strings.Join(table.endings([]string{sly, sly, sly, sly}), "\n")
	if !strings.Contains(all, "「甲』獲勝。『乙」") || strings.Contains(all, sly) {
		t.Errorf("a name ends its own quotes: %s", all)
	}
}
