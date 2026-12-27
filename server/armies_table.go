package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	"ai-resort/internal/armies"
	"ai-resort/internal/avatar"
)

const (
	armiesKind = "armies"
	// pickStep is how long viewers get to see one squad being picked.
	pickStep = 1600 * time.Millisecond
	// crowdedRound is how many popped characters make a round worth a closer look.
	crowdedRound = 4
)

type ArmiesRules struct {
	Title        string        `json:"title"`
	Goal         string        `json:"goal"`
	Seats        int           `json:"seats"`
	TeamSize     int           `json:"team_size"`
	Width        int           `json:"width"`
	Height       int           `json:"height"`
	Rounds       int           `json:"rounds"`
	Kinds        []armies.Kind `json:"kinds"`
	PickSeconds  int           `json:"pick_seconds"`
	RoundSeconds int           `json:"round_seconds"`
}

func armiesRules() ArmiesRules {
	return ArmiesRules{
		Title: "兩軍大戰",
		Goal:  "珊瑚隊和海浪隊各 5 位，每位帶 10 個角色，搶三支旗子。先輪流用貝殼選角色，之後每回合 100 個角色一起移動，走完自動出手。把一個對手變成泡泡得 1 分，每回合結束時占住一支旗子得 1 分，最後 10 回合改成 3 分。30 回合後分數高的隊獲勝，一隊全部變成泡泡就直接輸。選角色每次 20 秒，每回合 60 秒，用完由小章魚隨機代替。",
		Seats: armies.Seats, TeamSize: armies.TeamSize, Width: armies.Width, Height: armies.Height, Rounds: armies.Rounds,
		Kinds: armies.Kinds, PickSeconds: 20, RoundSeconds: 60,
	}
}

type ArmiesPosition struct {
	Phase  string `json:"phase"`
	Turn   int    `json:"turn"`
	Seat   int    `json:"seat"`
	Round  int    `json:"round"`
	Points [2]int `json:"points"`
	Popped [2]int `json:"popped"`
	// Flags are where they stand in this match, Holders the teams at them.
	Flags   [3]armies.Cell `json:"flags"`
	Holders [3]int         `json:"holders"`
	// Units has x, y and HP of every character, captain by captain. Its kinds
	// follow from the picks.
	Units    [][3]int  `json:"units,omitempty"`
	Scores   []int     `json:"scores,omitempty"`
	Winners  []int     `json:"winners,omitempty"`
	Team     int       `json:"winning_team,omitempty"`
	Timeouts []Timeout `json:"timeouts,omitempty"`
	Reason   string    `json:"result,omitempty"`
	Deadline time.Time `json:"turn_deadline,omitzero"`
}

// SeatTurn is how one seat came to a decision where several decide at once.
type SeatTurn struct {
	Seat int `json:"seat"`
	Turn
}

type ArmiesEvent struct {
	At     time.Time `json:"at"`
	Action string    `json:"action"`
	Seat   int       `json:"seat,omitempty"`
	Kind   string    `json:"kind,omitempty"`
	Turn
	Round *armies.Round `json:"round,omitempty"`
	// Turns lists the captains whose turn did not go as planned.
	Turns []SeatTurn `json:"turns,omitempty"`
	// Signals are secret between teams until the battle is over.
	Signals  []int          `json:"signals,omitempty"`
	Position ArmiesPosition `json:"position"`
}

type ArmiesRecord struct {
	ID           string               `json:"id"`
	Game         string               `json:"game"`
	Version      int                  `json:"version"`
	Rules        ArmiesRules          `json:"rules"`
	Players      [armies.Seats]string `json:"players"`
	Position     ArmiesPosition       `json:"position"`
	StartedAt    time.Time            `json:"started_at,omitzero"`
	Events       []ArmiesEvent        `json:"events,omitempty"`
	Simulation   bool                 `json:"simulation,omitempty"`
	Participants []Participant        `json:"participants,omitempty"`
	Limits       *avatar.Limits       `json:"limits,omitempty"`
	Ranking      bool                 `json:"ranking,omitempty"`
	Show         string               `json:"show,omitempty"`
	// Cast is who played, as viewers saw them.
	Cast []LivePlayer `json:"cast,omitempty"`
}

type ArmiesView struct {
	Match ArmiesRecord `json:"match"`
	You   int          `json:"you,omitempty"`
}

type armiesTable struct {
	record  ArmiesRecord
	release Release
	layout  int
	battle  *armies.Battle
	refused [armies.Seats]Turn
	// turns and signals wait for the end of the round.
	turns   []SeatTurn
	signals [armies.Seats]int
}

func newArmiesTable(id string, game Release, rules ArmiesRules, layout int) *armiesTable {
	return &armiesTable{release: game, layout: layout, record: ArmiesRecord{
		ID: id, Game: game.ID, Version: game.Version, Rules: rules, Position: ArmiesPosition{Phase: "waiting"},
	}}
}

func (t *armiesTable) backup() func() {
	old := *t
	if t.battle != nil {
		old.battle = t.battle.Clone()
	}
	return func() { *t = old }
}

func (t *armiesTable) done() bool { return t.record.Position.Reason != "" }

func (t *armiesTable) startedAt() time.Time { return t.record.StartedAt }

func (t *armiesTable) seat(actor string) int {
	if actor == "" || t.record.Simulation {
		return 0
	}
	return slices.Index(t.record.Players[:], actor) + 1
}

func (t *armiesTable) join(actor string, now time.Time) error {
	if t.seat(actor) > 0 {
		return nil
	}
	free := slices.Index(t.record.Players[:], "")
	if free < 0 {
		return errors.New("match is full")
	}
	t.record.Players[free] = actor
	t.record.Participants = append(t.record.Participants, Participant{Seat: free + 1, ID: actor, Name: actor})
	if free == armies.Seats-1 {
		t.battle, t.record.StartedAt = armies.New(t.layout), now
		t.publish(ArmiesEvent{Action: "start"}, now)
	}
	return nil
}

func (t *armiesTable) publish(event ArmiesEvent, now time.Time) {
	b := t.battle
	p := ArmiesPosition{
		Phase: "picking", Turn: len(b.Picked) + 1, Round: b.Round, Points: b.Points, Popped: b.Popped, Flags: b.Flags,
		Timeouts: t.record.Position.Timeouts,
	}
	seconds := t.record.Rules.PickSeconds
	if b.Drafting() {
		p.Seat = b.Seat()
	} else {
		p.Phase, p.Turn, p.Holders, seconds = "playing", len(armies.Turns)+b.Round, b.Holders(), t.record.Rules.RoundSeconds
		for _, u := range b.Units {
			p.Units = append(p.Units, [3]int{u.X, u.Y, u.HP})
		}
	}
	if b.Over {
		p.Phase, p.Reason, p.Team = "complete", "score", b.Winner
		for seat := 1; seat <= armies.Seats; seat++ {
			p.Scores = append(p.Scores, b.Points[armies.Team(seat)-1])
			if armies.Team(seat) == b.Winner {
				p.Winners = append(p.Winners, seat)
			}
		}
	} else {
		p.Deadline = now.Add(time.Duration(seconds) * time.Second)
	}
	event.At, event.Position = now, p
	t.record.Position = p
	t.record.Events = append(t.record.Events, event)
}

type armiesAction struct {
	Type   string         `json:"type"`
	Kind   string         `json:"kind,omitempty"`
	Orders []armies.Order `json:"orders"`
	Signal int            `json:"signal,omitempty"`
}

func (t *armiesTable) read(seat int, action any) (want armiesAction, err error) {
	if !t.awaits(seat) {
		return want, errNotYourTurn
	}
	data, err := json.Marshal(action)
	if err != nil {
		return want, err
	}
	if json.Unmarshal(data, &want) != nil || want.Type != "pick" && want.Type != "move" {
		return want, errFormat
	}
	switch {
	case t.battle.Drafting() && want.Type != "pick":
		return want, errors.New("現在要先選一小隊角色")
	case t.battle.Drafting():
		return want, t.battle.CheckPick(seat, want.Kind)
	case want.Type != "move":
		return want, errors.New("選角色已經結束，現在要移動")
	}
	return want, t.battle.CheckOrders(seat, want.Orders, want.Signal)
}

func (t *armiesTable) check(seat int, action any) error {
	_, err := t.read(seat, action)
	return err
}

func (t *armiesTable) act(seat int, action any, turn Turn, now time.Time) error {
	want, err := t.read(seat, action)
	if err != nil {
		return err
	}
	t.refused[seat-1] = Turn{}
	if want.Type == "pick" {
		if err := t.battle.Pick(seat, want.Kind); err != nil {
			return err
		}
		t.publish(ArmiesEvent{Action: "pick", Seat: seat, Kind: want.Kind, Turn: turn}, now)
		return nil
	}
	round, err := t.battle.Command(seat, want.Orders, want.Signal)
	if err != nil {
		return err
	}
	t.signals[seat-1] = want.Signal
	if turn.Fault != "" || turn.Auto || turn.Refusals > 0 {
		t.turns = append(slices.Clone(t.turns), SeatTurn{seat, turn})
	}
	if round != nil {
		event := ArmiesEvent{Action: "round", Round: round, Turns: t.turns, Signals: slices.Clone(t.signals[:])}
		t.turns, t.signals = nil, [armies.Seats]int{}
		t.publish(event, now)
	}
	return nil
}

// expire decides at random for everybody who ran out of time.
func (t *armiesTable) expire(now time.Time) {
	for t.battle != nil && !t.battle.Over && !now.Before(t.record.Position.Deadline) {
		p := t.record.Position
		for t.record.Position.Turn == p.Turn && !t.battle.Over {
			seat := t.battle.Seat()
			if !slices.ContainsFunc(t.record.Position.Timeouts, func(late Timeout) bool { return late.Seat == seat }) {
				t.record.Position.Timeouts = append(slices.Clone(t.record.Position.Timeouts), Timeout{Seat: seat, Turn: p.Turn})
			}
			turn := timed(true)
			turn.Refusals, turn.Rejected = t.refused[seat-1].Refusals, t.refused[seat-1].Rejected
			_ = t.act(seat, t.choose(seat, rand.IntN), turn, p.Deadline)
		}
	}
}

func (t *armiesTable) choose(seat int, pick func(int) int) armiesAction {
	if t.battle.Drafting() {
		choices := t.battle.Choices(seat)
		return armiesAction{Type: "pick", Kind: choices[pick(len(choices))]}
	}
	action := armiesAction{Type: "move", Orders: []armies.Order{}}
	for _, u := range t.own(seat) {
		reach := t.battle.Reach(u)
		action.Orders = append(action.Orders, armies.Order{Unit: u.Number, Cell: reach[pick(len(reach))]})
	}
	return action
}

func (t *armiesTable) own(seat int) []armies.Unit {
	list := slices.Clone(t.battle.Units[(seat-1)*armies.Units : seat*armies.Units])
	return slices.DeleteFunc(list, func(u armies.Unit) bool { return u.HP <= 0 })
}

func (t *armiesTable) random(seat int, rng *rand.Rand) any {
	action := t.choose(seat, rng.IntN)
	if action.Type == "pick" {
		return map[string]any{"type": "pick", "kind": action.Kind}
	}
	return action
}

func (t *armiesTable) summary() any {
	record := t.record
	record.Events = nil
	return record
}

func (t *armiesTable) replay() any { return t.recordFor(0) }

// recordFor hides signals and refused orders, which tell what a team is up to,
// until the battle is over.
func (t *armiesTable) recordFor(seat int) ArmiesRecord {
	record := t.record
	record.Events = slices.Clone(t.record.Events)
	if record.Position.Reason == "" {
		for i := range record.Events {
			record.Events[i] = record.Events[i].masked(seat)
		}
	}
	return record
}

func (e ArmiesEvent) masked(seat int) ArmiesEvent {
	if e.Seat != seat {
		e.Turn = e.Turn.masked()
	}
	e.Signals, e.Turns = nil, slices.Clone(e.Turns)
	for i, turn := range e.Turns {
		if turn.Seat != seat {
			e.Turns[i].Turn = turn.Turn.masked()
		}
	}
	return e
}

func (t *armiesTable) view(actor string) any {
	return ArmiesView{Match: t.recordFor(t.seat(actor)), You: t.seat(actor)}
}

func (t *armiesTable) turnOf() int {
	if t.battle == nil {
		return 0
	}
	return t.battle.Seat()
}

func (t *armiesTable) awaits(seat int) bool { return t.battle != nil && t.battle.Awaits(seat) }

func (t *armiesTable) participants() []Participant { return t.record.Participants }

func (t *armiesTable) timeLeft(_ int, now time.Time) int64 {
	return max(t.record.Position.Deadline.Sub(now).Milliseconds(), 0)
}

func (t *armiesTable) refuse(seat int, action any, reason error) {
	t.refused[seat-1].refuse(action, reason)
}

func (t *armiesTable) pending(seat int) Turn { return t.refused[seat-1] }

type armiesReach struct {
	Unit  int      `json:"unit"`
	Cells [][2]int `json:"cells"`
}

type armiesStock struct {
	armies.Kind
	Left int `json:"left"`
}

func (t *armiesTable) specView(seat int) map[string]any {
	b := t.battle
	phase, legal, reach := "move", []any{map[string]any{"type": "move", "orders": []any{}}, map[string]any{"type": "move", "free": true}}, []armiesReach{}
	if b.Drafting() {
		phase, legal = "pick", []any{}
		for _, kind := range b.Choices(seat) {
			legal = append(legal, map[string]any{"type": "pick", "kind": kind})
		}
	}
	units := slices.DeleteFunc(slices.Clone(b.Units), func(u armies.Unit) bool { return u.HP <= 0 })
	if len(b.Units) > 0 {
		for _, u := range t.own(seat) {
			r := armiesReach{Unit: u.Number}
			for _, c := range b.Reach(u) {
				r.Cells = append(r.Cells, [2]int{c.X, c.Y})
			}
			reach = append(reach, r)
		}
	}
	stock, coins, flags := []armiesStock{}, []int{}, []any{}
	for _, kind := range armies.Kinds {
		stock = append(stock, armiesStock{kind, b.Left(kind)})
	}
	for i := 1; i <= armies.Seats; i++ {
		coins = append(coins, b.CoinsLeft(i))
	}
	for i, holder := range b.Holders() {
		flags = append(flags, map[string]int{"x": b.Flags[i].X, "y": b.Flags[i].Y, "holder": holder})
	}
	return map[string]any{
		"game": t.record.Game, "you": seat, "turn": t.record.Position.Turn, "phase": phase, "legal_actions": legal,
		"state": map[string]any{
			"team": armies.Team(seat), "round": b.Round, "rounds": armies.Rounds, "width": armies.Width, "height": armies.Height,
			"flags": flags, "points": b.Points, "kinds": stock, "coins": coins,
			"picks": append([]armies.Pick{}, b.Picked...), "units": append([]armies.Unit{}, units...),
			"reach": reach, "signals": b.Heard(seat),
		},
	}
}

func (t *armiesTable) standing() (scores, winners []int) {
	return t.record.Position.Scores, t.record.Position.Winners
}

func (t *armiesTable) gameID() string { return t.record.Game }

func (t *armiesTable) source() Release { return t.release }

func (t *armiesTable) staff(players []Participant, limits *avatar.Limits) {
	for i, player := range players {
		t.record.Players[i] = player.Name
	}
	t.record.Participants, t.record.Limits, t.record.Simulation = players, limits, true
}

func (t *armiesTable) setRanking(ranking bool) { t.record.Ranking = ranking }

// pauses gives viewers more time when much happens at once.
func (t *armiesTable) pauses(place island) []time.Duration {
	list := evenly(len(t.record.Events), place.step)
	for i, event := range t.record.Events {
		switch {
		case event.Action != "round":
			list[i] = pickStep
		case len(event.Round.Popped) >= crowdedRound:
			list[i] += place.rest
		}
	}
	return list
}

func (t *armiesTable) broadcast() []any {
	var list []any
	for _, event := range t.record.Events {
		list = append(list, event.masked(0))
	}
	return list
}

func (t *armiesTable) dated(show string, cast []LivePlayer, at []time.Time) any {
	record := t.recordFor(0)
	record.Show, record.Cast = show, cast
	for i := range record.Events {
		record.Events[i].At = at[i]
	}
	return record
}

func (t *armiesTable) final() *MatchRow {
	record := &t.record
	if record.Simulation || !t.done() {
		return nil
	}
	return newRow(record.Game, record.Events[len(record.Events)-1].At, record.Players[:], record.Position.Scores)
}

var armyNames = [2]string{"珊瑚隊", "海浪隊"}

func tellArmies(event json.RawMessage, _ func(int) string) string {
	var e ArmiesEvent
	if err := json.Unmarshal(event, &e); err != nil {
		return "正在比賽。"
	}
	if e.Round == nil {
		return "兩隊正在輪流選角色。"
	}
	p := e.Position
	score := fmt.Sprintf("%s %d 分，%s %d 分", armyNames[0], p.Points[0], armyNames[1], p.Points[1])
	switch {
	case p.Reason == "":
		return fmt.Sprintf("第 %d 回合剛打完，%s。", e.Round.Number, score)
	case p.Team == 0:
		return "比賽結束，兩隊平手。" + score + "。"
	}
	return fmt.Sprintf("比賽結束，%s獲勝。%s。", armyNames[p.Team-1], score)
}
