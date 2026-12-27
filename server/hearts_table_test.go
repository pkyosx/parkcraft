package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/hearts"
)

var (
	guests  = []string{"one", "two", "three", "four"}
	cardRef = regexp.MustCompile(`"((?:10|[2-9JQKA])[CDSH])"`)
)

func shownCards(t *testing.T, value any) []hearts.Card {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var found []hearts.Card
	for _, match := range cardRef.FindAllSubmatch(data, -1) {
		found = append(found, hearts.Card(match[1]))
	}
	return found
}

func seatedHearts(t *testing.T) (*Resort, *time.Time, string) {
	t.Helper()
	r, now := newResort(), time.Unix(1000, 0)
	r.now = func() time.Time { return now }
	opened, err := r.open(guests[0], "hearts")
	if err != nil {
		t.Fatal(err)
	}
	id := opened.(HeartsView).Match.ID
	for _, guest := range guests[1:] {
		if _, err := r.join(guest, id); err != nil {
			t.Fatal(err)
		}
	}
	return r, &now, id
}

func heartsView(t *testing.T, r *Resort, actor, id string) HeartsView {
	t.Helper()
	v, err := r.view(actor, id)
	if err != nil {
		t.Fatal(err)
	}
	return v.(HeartsView)
}

func checkVisibility(t *testing.T, r *Resort, id string) {
	t.Helper()
	replay, err := r.replay(id)
	if err != nil {
		t.Fatal(err)
	}
	var played []hearts.Card
	for _, event := range replay.(HeartsRecord).Events {
		if event.Card != "" {
			played = append(played, event.Card)
		}
	}
	within := func(who string, value any, allowed []hearts.Card) {
		for _, card := range shownCards(t, value) {
			if !slices.Contains(allowed, card) {
				t.Fatalf("%s can see %s after %d plays", who, card, len(played))
			}
		}
	}
	table := r.matches[id].(*heartsTable)
	refused := func(seat int) (cards []hearts.Card) {
		for _, event := range table.record.Events {
			if seat == 0 || event.Seat == seat {
				cards = append(cards, shownCards(t, event.Rejected)...)
			}
		}
		return cards
	}
	if table.record.Position.Reason != "" {
		played = append(played, refused(0)...)
	}
	within("replay", replay, played)
	within("lobby", r.listing(), played)
	within("spectator", heartsView(t, r, "visitor", id), played)
	for i, guest := range guests {
		v := heartsView(t, r, guest, id)
		if v.You != i+1 || !slices.Equal(v.Hand, table.hand.Cards(i+1)) {
			t.Fatalf("%s did not get their own hand", guest)
		}
		within(guest, v, slices.Concat(played, v.Hand, table.hand.Sent(i+1), table.hand.Received(i+1), refused(i+1)))
	}
}

func finishHearts(t *testing.T, r *Resort, id string) {
	t.Helper()
	checkVisibility(t, r, id)
	for _, guest := range guests {
		hand := heartsView(t, r, guest, id).Hand
		if _, err := r.passCards(guest, PassInput{Match: id, Cards: hand[:3]}); err != nil {
			t.Fatal(err)
		}
		checkVisibility(t, r, id)
	}
	for turn := 1; turn <= 52; turn++ {
		seat := heartsView(t, r, "", id).Match.Position.Seat
		v := heartsView(t, r, guests[seat-1], id)
		if _, err := r.playCard(guests[seat-1], CardInput{Match: id, Turn: turn, Card: v.Legal[0]}); err != nil {
			t.Fatal(err)
		}
		checkVisibility(t, r, id)
	}
}

func TestResortPlayCard(t *testing.T) {
	r, _, id := seatedHearts(t)
	if _, err := r.join("five", id); err == nil {
		t.Fatal("a fifth player should be rejected")
	}
	if _, err := r.playCard("one", CardInput{Match: id, Card: "2C"}); err == nil {
		t.Fatal("cards cannot be played before the pass")
	}
	if _, err := r.passCards("visitor", PassInput{Match: id}); err == nil {
		t.Fatal("a spectator cannot act")
	}
	finishHearts(t, r, id)
	replay, _ := r.replay(id)
	for who, value := range map[string]any{"replay": replay, "lobby": r.listing(), "spectator": heartsView(t, r, "visitor", id), "player": heartsView(t, r, "one", id)} {
		if data, _ := json.Marshal(value); strings.Contains(string(data), `"hands"`) {
			t.Error(who, "tells the hands of a table that was no show")
		}
	}
	record := replay.(HeartsRecord)
	p := record.Position
	if p.Phase != "complete" || p.Reason != "score" || p.Scores == nil || len(p.Winners) == 0 || !p.Deadline.IsZero() {
		t.Fatalf("the hand did not end with a score: %+v", p)
	}
	total := 0
	for _, score := range p.Scores {
		total += score
	}
	if total != 26 && total != 78 {
		t.Fatalf("scores add up to %d", total)
	}
	if len(record.Events) != 57 || record.Events[0].Action != "deal" || record.Events[5].Position.Turn != 2 {
		t.Fatalf("the replay should hold the deal, 4 passes and 52 plays, got %d events", len(record.Events))
	}
	if v := heartsView(t, r, "one", id); len(v.Tricks) != 13 {
		t.Fatalf("got %d tricks", len(v.Tricks))
	}
}

func TestHeartsTableExpire(t *testing.T) {
	t.Run("one player running out of time only loses their own choices", func(t *testing.T) {
		r, now, id := seatedHearts(t)
		*now = now.Add(29 * time.Second)
		for _, guest := range guests[:3] {
			if _, err := r.passCards(guest, PassInput{Match: id, Cards: heartsView(t, r, guest, id).Hand[:3]}); err != nil {
				t.Fatal(err)
			}
		}
		*now = now.Add(time.Second)
		hand := heartsView(t, r, "four", id).Hand
		if _, err := r.passCards("four", PassInput{Match: id, Cards: hand[:3]}); err == nil {
			t.Fatal("a pass at the shared deadline should be rejected")
		}
		p := heartsView(t, r, "", id).Match.Position
		slow := p.Seat
		if p.Phase != "playing" || p.Clocks != [4]int64{140000, 140000, 140000, 140000} || !p.Deadline.Equal(now.Add(140*time.Second)) {
			t.Fatalf("play should start with four full clocks: %+v", p)
		}
		*now = now.Add(100 * time.Second)
		if _, err := r.playCard(guests[slow-1], CardInput{Match: id, Turn: 1, Card: "2C"}); err != nil {
			t.Fatal(err)
		}
		for {
			p = heartsView(t, r, "", id).Match.Position
			if p.Reason != "" {
				break
			}
			if p.Seat == slow {
				if p.Clocks[slow-1] != 40000 {
					t.Fatalf("only the player's own turns should use their clock: %+v", p.Clocks)
				}
				*now = now.Add(40 * time.Second)
				checkVisibility(t, r, id)
				continue
			}
			*now = now.Add(time.Second)
			card := heartsView(t, r, guests[p.Seat-1], id).Legal[0]
			if _, err := r.playCard(guests[p.Seat-1], CardInput{Match: id, Turn: p.Turn, Card: card}); err != nil {
				t.Fatal(err)
			}
		}
		for seat, left := range p.Clocks {
			want := int64(127000)
			if seat+1 == slow {
				want = 0
			}
			if left != want {
				t.Fatalf("clocks = %v, want seat %d at %d", p.Clocks, seat+1, want)
			}
		}
		if !slices.Equal(p.Timeouts, []Timeout{{4, 0}, {slow, p.Timeouts[1].Turn}}) || p.Timeouts[1].Turn < 5 {
			t.Fatalf("timeouts = %+v", p.Timeouts)
		}
		replay, _ := r.replay(id)
		for i, event := range replay.(HeartsRecord).Events {
			want := i == 4 || event.Action == "play" && event.Seat == slow && i > 5
			if event.Auto != want || (event.Fault == outOfTime) != want {
				t.Fatalf("event %d: auto = %t, want %t: %+v", i, event.Auto, want, event)
			}
		}
	})

	t.Run("a table where nobody acts finishes within ten minutes", func(t *testing.T) {
		r, now, id := seatedHearts(t)
		start := *now
		for !now.After(start.Add(589 * time.Second)) {
			checkVisibility(t, r, id)
			*now = now.Add(time.Second)
		}
		replay, _ := r.replay(id)
		record := replay.(HeartsRecord)
		last := record.Events[len(record.Events)-1]
		if len(record.Position.Timeouts) != 8 {
			t.Fatalf("all four seats should be marked for passing and playing: %+v", record.Position.Timeouts)
		}
		if record.Position.Phase != "complete" || len(record.Events) != 57 || last.At.Sub(start) > 590*time.Second {
			t.Fatalf("finished after %v in phase %s", last.At.Sub(start), record.Position.Phase)
		}
	})

	t.Run("a late check produces the same dates as a prompt one", func(t *testing.T) {
		r, now, id := seatedHearts(t)
		start := *now
		*now = now.Add(time.Hour)
		p := heartsView(t, r, "", id).Match.Position
		replay, _ := r.replay(id)
		events := replay.(HeartsRecord).Events
		if p.Phase != "complete" || events[5].At.Sub(start) != 170*time.Second || events[56].At.Sub(start) > 590*time.Second {
			t.Fatalf("first card at %v, last at %v", events[5].At.Sub(start), events[56].At.Sub(start))
		}
	})
}

func TestResortRestore(t *testing.T) {
	r, _, id := seatedHearts(t)
	finishHearts(t, r, id)
	strategy := Strategy{"Points", []string{"score"}}
	board, err := r.simulate("lighthouse", strategy, strategy)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := Listing{Games: r.listing().Games}
	for _, match := range []string{id, board.Match.ID} {
		replay, err := r.replay(match)
		if err != nil {
			t.Fatal(err)
		}
		snapshot.Matches = append(snapshot.Matches, replay)
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	restored := newResort()
	if err := restored.restore(path); err != nil {
		t.Fatal(err)
	}
	for i, match := range []string{id, board.Match.ID} {
		replay, err := restored.replay(match)
		if err != nil {
			t.Fatal(err)
		}
		want, _ := json.Marshal(snapshot.Matches[i])
		got, _ := json.Marshal(replay)
		if string(got) != string(want) {
			t.Fatalf("replay changed after restoring:\n%s\n%s", got, want)
		}
		if _, err := restored.view("one", match); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := restored.open("one", "hearts"); err != nil {
		t.Fatal(err)
	}
	oldRules := starter()
	oldRules.Goal = "old goal"
	past := newMatch("OLD", "lighthouse", 1, oldRules)
	past.start(time.Unix(1000, 0))
	past.expire(time.Unix(5000, 0))
	data, err = json.Marshal(Listing{
		Games: []Release{
			{ID: "lighthouse", Version: 1, Author: "platform", Rules: oldRules},
			{ID: "garden", Version: 3, Author: "someone", Rules: oldRules},
		},
		Matches: []any{past},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	upgraded := newResort()
	if err := upgraded.restore(path); err != nil {
		t.Fatal(err)
	}
	replay, err := upgraded.replay("OLD")
	if err != nil {
		t.Fatal(err)
	}
	if upgraded.games["lighthouse"].Rules.(Rules).Goal != starter().Goal || upgraded.games["garden"].Rules.(Rules).Goal != "old goal" || replay.(Match).Rules.Goal != "old goal" {
		t.Fatal("restoring should refresh built-in rules only and leave past matches as played")
	}
	older := []byte(`{"games":[],"matches":[]}`)
	if err := os.WriteFile(path, older, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := restored.restore(path); err != nil || len(restored.listing().Games) != len(newResort().games) {
		t.Fatalf("a snapshot without hearts should keep the built-in games: %v", err)
	}
}

func TestHeartsTableRecordFor(t *testing.T) {
	r, _, id := seatedHearts(t)
	hand := heartsView(t, r, "one", id).Hand
	if _, err := r.passCards("one", PassInput{Match: id, Cards: hand[:2]}); err == nil {
		t.Fatal("two cards were passed")
	}
	if _, err := r.passCards("one", PassInput{Match: id, Cards: []hearts.Card{hand[0], hand[0], hand[1]}}); err == nil {
		t.Fatal("a repeated card was passed")
	}
	for _, guest := range guests {
		if _, err := r.passCards(guest, PassInput{Match: id, Cards: heartsView(t, r, guest, id).Hand[:3]}); err != nil {
			t.Fatal(err)
		}
	}
	first := func(actor string) Turn { return heartsView(t, r, actor, id).Match.Events[1].Turn }
	for _, actor := range []string{"", "visitor", "two"} {
		if got := first(actor); got.Refusals != 2 || got.Rejected != nil || got.Detail != nil {
			t.Errorf("%q sees %+v during play", actor, got)
		}
	}
	if own := first("one"); len(own.Rejected) != 2 || own.Rejected[0].Reason != "必須傳三張牌" || own.Rejected[1].Reason != "不能重複傳同一張牌" {
		t.Errorf("the player sees %+v", own)
	}
	checkVisibility(t, r, id)
	for {
		p := heartsView(t, r, "", id).Match.Position
		if p.Reason != "" {
			break
		}
		if _, err := r.playCard(guests[p.Seat-1], CardInput{Match: id, Turn: p.Turn, Card: "2C"}); err != nil {
			legal := heartsView(t, r, guests[p.Seat-1], id).Legal
			if _, err := r.playCard(guests[p.Seat-1], CardInput{Match: id, Turn: p.Turn, Card: legal[0]}); err != nil {
				t.Fatal(err)
			}
		}
		checkVisibility(t, r, id)
	}
	if got := first(""); len(got.Rejected) != 2 {
		t.Errorf("the finished replay shows %+v", got)
	}
}

func TestHeartsRulesDecide(t *testing.T) {
	// won lists who took each trick.
	tricks := func(won ...int) (list []hearts.Trick) {
		for i, seat := range won {
			list = append(list, hearts.Trick{Number: i + 1, Winner: seat})
		}
		return list
	}
	var before HeartsRules
	if err := json.Unmarshal([]byte(`{"title":"傷心小棧","seats":4,"pass_seconds":30,"clock_seconds":140}`), &before); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		rules   HeartsRules
		scores  perSeat
		tricks  []hearts.Trick
		winners []int
		tie     *HeartsTie
	}{
		"nobody ties":              {heartsRules(), perSeat{2, 5, 9, 10}, tricks(2, 2, 3, 4), []int{1}, nil},
		"more tricks win":          {heartsRules(), perSeat{2, 12, 2, 10}, tricks(3, 1, 3, 3, 2), []int{3}, &HeartsTie{[]int{1, 3}, []int{1, 3}}},
		"as many tricks":           {heartsRules(), perSeat{2, 12, 2, 10}, tricks(3, 1, 2), []int{1, 3}, &HeartsTie{[]int{1, 3}, []int{1, 1}}},
		"two of three lead":        {heartsRules(), perSeat{0, 0, 0, 26}, tricks(1, 2, 2, 3, 3), []int{2, 3}, &HeartsTie{[]int{1, 2, 3}, []int{1, 2, 2}}},
		"one took everything":      {heartsRules(), perSeat{26, 26, 0, 26}, tricks(1, 1, 3), []int{3}, nil},
		"a match from before it":   {before, perSeat{2, 12, 2, 10}, tricks(3, 1, 3, 3, 2), []int{1, 3}, nil},
		"others may still be tied": {heartsRules(), perSeat{1, 5, 5, 15}, tricks(2, 2, 3), []int{1}, nil},
	} {
		winners, tie := c.rules.decide(c.scores, c.tricks)
		if !slices.Equal(winners, c.winners) || text(tie) != text(c.tie) {
			t.Errorf("%s: %v %s, not %v %s", name, winners, text(tie), c.winners, text(c.tie))
		}
	}
}
