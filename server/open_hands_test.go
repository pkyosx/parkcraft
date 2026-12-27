package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/hearts"
)

// Hands are for viewers of a show that is on or over, and for nobody else.
func TestStageOpenHands(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	token := p.enter(t, "one", "hearts")
	p.wait(t, "one", scheduled)
	show := s.showOf("one")
	for range 40 {
		if show.ready {
			break
		}
		p.pass(t, time.Second)
	}
	if !show.ready {
		t.Fatal("the match is not played before the show")
	}
	private := func(when string) {
		t.Helper()
		for _, path := range []string{"/api/live", "/api/lobby", "/api/runs"} {
			var body json.RawMessage
			if p.fetch(path, &body); strings.Contains(string(body), `"hands"`) {
				t.Error(when, path, "tells the hands")
			}
		}
	}
	if private("before the show"); p.fetch("/api/live/"+show.ID, nil) != 404 {
		t.Error("the show can be read before it starts")
	}
	p.wait(t, "one", playing)
	private("during the show")

	type event struct {
		Action string
		Seat   int
		Card   hearts.Card
		Hands  *hands
	}
	var aired []event
	for p.clock.Before(show.end().Add(liveDelay + 2*time.Second)) {
		var part struct{ Events []event }
		p.fetch(fmt.Sprintf("/api/live/%s?from=%d", show.ID, len(aired)), &part)
		for i, event := range part.Events {
			if at := len(aired) + i; event.Hands != nil && p.clock.Before(show.Start.Add(show.offsets[at])) {
				t.Error("hands are out before move", at)
			}
		}
		aired = append(aired, part.Events...)
		p.pass(t, time.Second)
	}
	check := func(when string, events []event) {
		t.Helper()
		if len(events) != 57 {
			t.Fatal(when, len(events))
		}
		var held [hearts.Seats][]hearts.Card
		for i, event := range events {
			if (event.Hands != nil) != (i == 0 || i == hearts.Seats) {
				t.Fatal(when, "hands with move", i)
			}
			if event.Hands != nil {
				var all []hearts.Card
				for seat, cards := range event.Hands {
					if i > 0 {
						before := (seat + hearts.Seats - 1) % hearts.Seats
						for _, card := range cards {
							if !slices.Contains(held[seat], card) && !slices.Contains(held[before], card) {
								t.Error(when, card, "came from nowhere")
							}
						}
						if kept := slices.DeleteFunc(slices.Clone(cards), func(c hearts.Card) bool { return !slices.Contains(held[seat], c) }); len(kept) != hearts.HandSize-hearts.PassSize {
							t.Error(when, "seat", seat+1, "kept", len(kept))
						}
					}
					all = append(all, cards...)
				}
				if slices.Sort(all); len(slices.Compact(all)) != 52 || len(event.Hands[0]) != hearts.HandSize {
					t.Fatal(when, "not a full deck")
				}
				held = *event.Hands
			}
			if event.Action == "play" {
				at := slices.Index(held[event.Seat-1], event.Card)
				if at < 0 {
					t.Fatal(when, "seat", event.Seat, "plays a card it does not hold")
				}
				held[event.Seat-1] = slices.Delete(slices.Clone(held[event.Seat-1]), at, at+1)
			}
		}
	}
	check("on air", aired)
	var replay struct{ Events []event }
	p.fetch("/api/matches/"+show.ID, &replay)
	check("in the replay", replay.Events)

	// The script saw its own cards at the time. Hands worked out later are the same.
	seat := show.seatOf("one") + 1
	held, moves := *aired[0].Hands, 0
	for i, event := range aired[1:] {
		if event.Seat == seat {
			var raw json.RawMessage
			if problem := p.use(t, token, "read_turns", TurnsInput{Match: show.ID, Seat: seat, Step: i + 1}, &raw); problem != "" || strings.Contains(string(raw), `"hands"`) {
				t.Fatal("what a script gets to see tells the hands", problem)
			}
			var report struct {
				Turns []struct {
					View struct{ State struct{ Hand []hearts.Card } }
				}
			}
			if err := json.Unmarshal(raw, &report); err != nil || len(report.Turns) != 1 || !slices.Equal(report.Turns[0].View.State.Hand, held[seat-1]) {
				t.Fatal("move", i+1, "shows", held[seat-1], "but the script held", text(report), err)
			}
			moves++
		}
		if event.Hands != nil {
			held = *event.Hands
		}
		if event.Action == "play" {
			held[event.Seat-1] = slices.DeleteFunc(slices.Clone(held[event.Seat-1]), func(card hearts.Card) bool { return card == event.Card })
		}
	}
	if moves != 14 {
		t.Error("compared", moves, "moves")
	}

	// Only the log is on file, as for every show from before hands were shown.
	files, err := os.ReadFile(filepath.Join(p.dir, "live", "logs", show.ID+".json"))
	if err != nil || strings.Contains(string(files), `"hands"`) {
		t.Error("the log on file is not as before", err)
	}
	p.start(t)
	var again struct{ Events []event }
	if p.fetch("/api/matches/"+show.ID, &again); text(again) != text(replay) {
		t.Error("the replay is another one after a restart")
	}
}

func TestOpenHandsWaitForTheEnd(t *testing.T) {
	hand, err := hearts.Deal(shuffledDeck())
	if err != nil {
		t.Fatal(err)
	}
	table := &heartsTable{hand: hand}
	if list := table.shown([]HeartsEvent{{Action: "deal"}}); len(list) != 1 || list[0].Hands != nil {
		t.Error("an unfinished table tells the hands")
	}
}
