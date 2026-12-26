package main

import (
	"encoding/json"
	"errors"
	"slices"
	"time"

	"ai-resort/internal/armies"
	"ai-resort/internal/avatar"
	"ai-resort/internal/cards"
	"ai-resort/internal/hearts"
	"ai-resort/internal/ninetynine"
	"ai-resort/internal/reversi"
)

// gameKind is what the server has to know about a kind of game before there is a
// table. Everything about a match in progress is up to the table.
type gameKind struct {
	seats int
	// team is how many neighbouring seats win and lose together. Line-ups can be
	// arranged for 2 or 4 sides only.
	team int
	// lowWins ranks a run by the average score instead of the win rate, and lets
	// the lower score win a live match.
	lowWins bool
	// scripted games are too fast for players who answer over MCP.
	scripted bool
	// steps is what a script may use in a turn, if that is not the usual number.
	// Every run and show keeps the limits it was played with.
	steps int
	rules func(json.RawMessage) (any, error)
	// table ignores the deck in games without cards.
	table  func(id string, game Release, deck []cards.Card) (contested, error)
	stored func(record []byte) (table, error)
	// tell puts an event into words for somebody at the table, who may know no more
	// than viewers do.
	tell func(event json.RawMessage, name func(seat int) string) string
	// sides are the names of the teams, which stand for the players at a table.
	// Without them the players are listed.
	sides []string
}

var errRules = errors.New("the rules do not belong to this kind of game")

var gameKinds = map[string]gameKind{
	boardKind:    boards,
	reversiKind:  boards,
	footballKind: footballs,
	heartsKind: {
		seats: hearts.Seats, team: 1, lowWins: true, rules: rulesFor[HeartsRules],
		table: func(id string, game Release, deck []cards.Card) (contested, error) {
			rules, ok := game.Rules.(HeartsRules)
			if !ok {
				return nil, errRules
			}
			return newHeartsTable(id, game, rules, deck), nil
		},
		stored: func(record []byte) (table, error) {
			t := &heartsTable{}
			return t, json.Unmarshal(record, &t.record)
		},
	},
	ninetynineKind: {
		seats: ninetynine.Seats, team: 1, rules: rulesFor[NinetynineRules],
		table: func(id string, game Release, deck []cards.Card) (contested, error) {
			rules, ok := game.Rules.(NinetynineRules)
			if !ok {
				return nil, errRules
			}
			return newNinetynineTable(id, game, rules, deck), nil
		},
		stored: func(record []byte) (table, error) {
			t := &ninetynineTable{}
			return t, json.Unmarshal(record, &t.record)
		},
		tell: tellNinetynine,
	},
	armiesKind: {
		seats: armies.Seats, team: armies.TeamSize, rules: rulesFor[ArmiesRules],
		table: func(id string, game Release, deck []cards.Card) (contested, error) {
			rules, ok := game.Rules.(ArmiesRules)
			if !ok {
				return nil, errRules
			}
			// The deck is the only chance a match has, so its top card places the flags.
			return newArmiesTable(id, game, rules, slices.Index(cards.Deck(), deck[0])), nil
		},
		stored: func(record []byte) (table, error) {
			t := &armiesTable{}
			return t, json.Unmarshal(record, &t.record)
		},
		tell: tellArmies, sides: armyNames[:],
	},
}

var boards = gameKind{
	seats: 2, team: 1,
	rules: func(raw json.RawMessage) (any, error) {
		rules, err := rulesFor[Rules](raw)
		if err != nil {
			return nil, err
		}
		return rules, rules.(Rules).validate()
	},
	table: func(id string, game Release, _ []cards.Card) (contested, error) {
		rules, ok := game.Rules.(Rules)
		if !ok {
			return nil, errRules
		}
		m := newMatch(id, game.ID, game.Version, rules)
		m.release = game
		return m, nil
	},
	stored: func(record []byte) (table, error) {
		m := &Match{}
		return m, json.Unmarshal(record, m)
	},
}

func rulesFor[R any](raw json.RawMessage) (any, error) {
	var rules R
	err := json.Unmarshal(raw, &rules)
	return rules, err
}

// kindOf treats a release without a kind as a board game, as old ones have none.
func kindOf(kind string) gameKind {
	if known, ok := gameKinds[kind]; ok {
		return known
	}
	return boards
}

func limitsOf(game Release) avatar.Limits {
	limits := avatar.DefaultLimits
	if steps := kindOf(game.Kind).steps; steps > 0 {
		limits.Steps = steps
	}
	return limits
}

func seatsOf(game Release) int { return kindOf(game.Kind).seats }

// sidesOf is how many scripts a match between whole teams needs.
func sidesOf(game Release) int { return seatsOf(game) / kindOf(game.Kind).team }

// lined gives every seat of a side to the same script.
func lined(game Release, sides []int) []int {
	var seats []int
	for _, index := range sides {
		seats = append(seats, slices.Repeat([]int{index}, kindOf(game.Kind).team)...)
	}
	return seats
}

// showing is what a table contributes to live shows and lists of results.
type showing interface {
	seat(actor string) int
	gameID() string
	// source is unknown for a table that was read from a stored record.
	source() Release
	// staff seats scripts at a simulated table.
	staff(players []Participant, limits *avatar.Limits)
	setRanking(bool)
	// pauses is how long each event stays before the next one. It may depend only
	// on what viewers have seen by then.
	pauses(place island) []time.Duration
	// broadcast lists the events as the audience may see them during the match.
	broadcast() []any
	// dated is the full replay of a show, with who played and the times at which it
	// was shown.
	dated(show string, cast []LivePlayer, at []time.Time) any
	// final is nil for a match without a result between live players.
	final() *MatchRow
}

// Before anything has happened a match moves on quickly, and close to its end slowly.
const (
	openingStep = 600 * time.Millisecond
	earlyStep   = time.Second
	lastStep    = 2500 * time.Millisecond
	earlyMoves  = 20
	lastSquares = 5
)

func evenly(count int, step time.Duration) []time.Duration {
	return slices.Repeat([]time.Duration{step}, count)
}

func (m *Match) gameID() string { return m.Game }

func (m *Match) source() Release { return m.release }

func (m *Match) staff(players []Participant, limits *avatar.Limits) {
	for i, player := range players {
		m.Players[i] = player.Name
	}
	m.Participants, m.Limits, m.Simulation = players, limits, true
}

func (m *Match) setRanking(ranking bool) { m.Ranking = ranking }

func (m *Match) pauses(place island) []time.Duration {
	list := evenly(len(m.Events), place.step)
	for i, event := range m.Events {
		discs := event.Position.Scores[0] + event.Position.Scores[1]
		switch {
		case event.Opening:
			list[i] = openingStep
		case i <= earlyMoves:
			list[i] = earlyStep
		case discs >= reversi.Size*reversi.Size-lastSquares:
			list[i] = lastStep
		}
		list[i] += event.Moment.hold()
	}
	return list
}

func (m *Match) broadcast() []any {
	var list []any
	for _, event := range m.Events {
		event.Turn = event.masked()
		list = append(list, event)
	}
	return list
}

func (m *Match) dated(show string, cast []LivePlayer, at []time.Time) any {
	record := copyMatch(m, true)
	record.Show, record.Cast = show, cast
	for i := range record.Events {
		record.Events[i].At = at[i]
	}
	return record
}

func (m *Match) final() *MatchRow {
	if m.Simulation || !m.done() {
		return nil
	}
	return newRow(m.Game, m.Events[len(m.Events)-1].At, m.Players[:], m.Position.Scores[:])
}

func (t *heartsTable) gameID() string { return t.record.Game }

func (t *heartsTable) source() Release { return t.release }

func (t *heartsTable) staff(players []Participant, limits *avatar.Limits) {
	for i, player := range players {
		t.record.Players[i] = player.Name
	}
	t.record.Participants, t.record.Limits, t.record.Simulation = players, limits, true
}

func (t *heartsTable) setRanking(ranking bool) { t.record.Ranking = ranking }

func (t *heartsTable) pauses(place island) []time.Duration {
	list := evenly(len(t.record.Events), place.step)
	for i, event := range t.record.Events {
		switch {
		case event.Action == "pass" && event.Position.Phase == string(hearts.Passing):
			// All four pass at once, so the first three wait for the last one.
			list[i] = 0
		case event.Action == "play" && !event.Position.Broken:
			list[i] = earlyStep
		}
		list[i] += event.Moment.hold()
		if trick := event.Position.Trick; trick != nil && trick.Winner != 0 {
			list[i] += place.rest
		}
	}
	return list
}

func (t *heartsTable) broadcast() []any {
	var list []any
	for _, event := range t.shown(t.record.Events) {
		event.Turn = event.masked()
		list = append(list, event)
	}
	return list
}

func (t *heartsTable) dated(show string, cast []LivePlayer, at []time.Time) any {
	record := t.recordFor(0)
	record.Show, record.Cast = show, cast
	for i := range record.Events {
		record.Events[i].At = at[i]
	}
	return struct {
		HeartsRecord
		Events []ShownEvent `json:"events,omitempty"`
	}{record, t.shown(record.Events)}
}

func (t *heartsTable) final() *MatchRow {
	record := &t.record
	if record.Simulation || !t.done() || record.Position.Scores == nil {
		return nil
	}
	return newRow(record.Game, record.Events[len(record.Events)-1].At, record.Players[:], record.Position.Scores[:])
}

func newRow(game string, finished time.Time, names []string, scores []int) *MatchRow {
	row := &MatchRow{Game: game, Status: complete, Kind: "table", Finished: finished}
	for i, name := range names {
		row.Players = append(row.Players, MatchPlayer{Name: name, Score: scores[i]})
	}
	return row
}
