package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"ai-resort/internal/avatar"
	"ai-resort/internal/cards"
	"ai-resort/internal/football"
)

const footballKind = "football"

type FootballRules struct {
	Title        string `json:"title"`
	Goal         string `json:"goal"`
	Players      int    `json:"players"`
	HalfLength   int    `json:"half_length"`
	HalfWidth    int    `json:"half_width"`
	GoalHalf     int    `json:"goal_half"`
	BoxLength    int    `json:"box_length"`
	BoxHalf      int    `json:"box_half"`
	Turns        int    `json:"turns"`
	TicksPerTurn int    `json:"ticks_per_turn"`
	TickMS       int    `json:"tick_ms"`
}

func footballRules() FootballRules {
	return FootballRules{
		Title:   "足球",
		Goal:    "兩隊各五人，每隊由一個 AI 同時指揮。進球多的一隊勝，相同就是和局。上下半場各 90 秒，每半秒下一次指令。",
		Players: football.Players, HalfLength: football.HalfLength, HalfWidth: football.HalfWidth, GoalHalf: football.GoalHalf,
		BoxLength: football.BoxLength, BoxHalf: football.BoxHalf,
		Turns: football.Turns, TicksPerTurn: football.TicksPerTurn, TickMS: 1000 / football.TicksPerSecond,
	}
}

type perTeam = [football.Teams]int

type FootballPosition struct {
	Turn int `json:"turn"`
	Half int `json:"half"`
	// Left is the playing time left in this half, in tenths of a second.
	Left    int     `json:"left"`
	Scores  perTeam `json:"scores"`
	Winners []int   `json:"winners,omitempty"`
	Reason  string  `json:"result,omitempty"`
}

type FootballEvent struct {
	At        time.Time           `json:"at"`
	Action    string              `json:"action"`
	Frames    []football.Frame    `json:"frames"`
	Incidents []football.Incident `json:"incidents,omitempty"`
	Seats     []SeatTurn          `json:"seats,omitempty"`
	// Text tells in words what the picture shows.
	Text     string           `json:"text,omitempty"`
	Position FootballPosition `json:"position"`
}

type FootballRecord struct {
	ID           string                 `json:"id"`
	Game         string                 `json:"game"`
	Version      int                    `json:"version"`
	Rules        FootballRules          `json:"rules"`
	Players      [football.Teams]string `json:"players"`
	Position     FootballPosition       `json:"position"`
	StartedAt    time.Time              `json:"started_at,omitzero"`
	Events       []FootballEvent        `json:"events,omitempty"`
	Simulation   bool                   `json:"simulation,omitempty"`
	Participants []Participant          `json:"participants,omitempty"`
	Limits       *avatar.Limits         `json:"limits,omitempty"`
	Ranking      bool                   `json:"ranking,omitempty"`
	Show         string                 `json:"show,omitempty"`
	Cast         []LivePlayer           `json:"cast,omitempty"`
}

type footballTable struct {
	record  FootballRecord
	release Release
	game    *football.Game
	// orders waits for the second team. Its avatar is not told that the first
	// one has answered.
	orders  [football.Teams][]football.Order
	turns   [football.Teams]Turn
	before  [football.Teams][]football.Order
	refused [football.Teams]Turn
}

var footballs = gameKind{
	seats: football.Teams, team: 1, scripted: true, steps: 200_000, rules: rulesFor[FootballRules],
	table: func(id string, game Release, deck []cards.Card) (contested, error) {
		rules, ok := game.Rules.(FootballRules)
		if !ok {
			return nil, errRules
		}
		return &footballTable{release: game, game: football.New(footballSeed(deck)), record: FootballRecord{
			ID: id, Game: game.ID, Version: game.Version, Rules: rules,
		}}, nil
	},
	stored: func(record []byte) (table, error) {
		t := &footballTable{}
		return t, json.Unmarshal(record, &t.record)
	},
	tell: tellFootball,
}

// footballSeed takes the match's luck from the shuffled deck, which every table
// receives and which comes from the seed of the pairing.
func footballSeed(deck []cards.Card) [2]uint64 {
	data, _ := json.Marshal(deck)
	sum := sha256.Sum256(data)
	return [2]uint64{binary.BigEndian.Uint64(sum[:]), binary.BigEndian.Uint64(sum[8:])}
}

func (t *footballTable) backup() func() {
	old := *t
	if t.game != nil {
		old.game = t.game.Clone()
	}
	return func() { *t = old }
}

func (t *footballTable) done() bool           { return t.record.Position.Reason != "" }
func (t *footballTable) startedAt() time.Time { return t.record.StartedAt }
func (t *footballTable) gameID() string       { return t.record.Game }
func (t *footballTable) source() Release      { return t.release }
func (t *footballTable) setRanking(on bool)   { t.record.Ranking = on }
func (t *footballTable) final() *MatchRow     { return nil }
func (t *footballTable) seat(string) int      { return 0 }
func (t *footballTable) expire(time.Time)     {}

func (t *footballTable) join(actor string, now time.Time) error {
	free := slices.Index(t.record.Players[:], "")
	if free < 0 {
		return errors.New("match is full")
	}
	if t.record.Players[free] = actor; free == football.Teams-1 {
		t.record.StartedAt = now
		t.publish("start", now)
	}
	return nil
}

func (t *footballTable) staff(players []Participant, limits *avatar.Limits) {
	for i, player := range players {
		t.record.Players[i] = player.Name
	}
	t.record.Participants, t.record.Limits, t.record.Simulation = players, limits, true
}

func (t *footballTable) publish(action string, now time.Time) {
	g := t.game
	p := FootballPosition{Turn: g.Turn(), Half: 1 + min(g.Turn()/football.TurnsPerHalf, 1), Scores: g.Score()}
	p.Left = (p.Half*football.TurnsPerHalf - p.Turn) * football.TicksPerTurn
	event := FootballEvent{At: now, Action: action, Frames: slices.Clone(g.Frames()), Incidents: slices.Clone(g.Incidents())}
	if action == "start" {
		event.Frames, event.Text = []football.Frame{g.Still()}, "兩隊站好位置，準備開球。"
	} else {
		for seat, turn := range t.turns {
			event.Seats = append(event.Seats, SeatTurn{seat + 1, turn})
		}
		event.Text = t.tell(event.Incidents, p.Scores)
	}
	if g.Done() {
		p.Reason = "score"
		switch {
		case p.Scores[0] > p.Scores[1]:
			p.Winners = []int{1}
		case p.Scores[1] > p.Scores[0]:
			p.Winners = []int{2}
		}
	}
	event.Position = p
	t.record.Position = p
	t.record.Events = append(t.record.Events, event)
}

// tell puts what happened into words, for AI players and for everybody else.
func (t *footballTable) tell(incidents []football.Incident, scores perTeam) string {
	who := func(p int) string {
		return fmt.Sprintf("%s %d 號", t.record.Players[p/football.Players], p%football.Players+1)
	}
	var said []string
	for _, i := range incidents {
		switch i.Type {
		case football.Kickoff:
			said = append(said, who(i.Player)+"開球。")
		case football.Shot:
			said = append(said, who(i.Player)+"射門！")
		case football.Saved:
			said = append(said, who(i.Player)+"把球救了下來。")
		case football.Post:
			said = append(said, "球打到門柱，就差一點點。")
		case football.Whiff:
			said = append(said, who(i.Player)+"用力一踢，沒踢到球，自己跌倒了。")
		case football.Bump:
			if i.Player/football.Players == i.Other/football.Players {
				said = append(said, fmt.Sprintf("%s的 %d 號和 %d 號自己人撞在一起，一起跌倒。", t.record.Players[i.Player/football.Players], i.Player%football.Players+1, i.Other%football.Players+1))
			} else {
				said = append(said, who(i.Player)+"和"+who(i.Other)+"撞在一起，一起跌倒。")
			}
		case football.Tackled:
			said = append(said, who(i.Player)+"把"+who(i.Other)+"鏟倒了。")
		case football.Goal, football.EmptyGoal, football.OwnGoal:
			// A shot that goes in at once is told in one sentence with the goal.
			words, last := who(i.Player)+"的球進了！", len(said)-1
			shot := last >= 0 && said[last] == who(i.Player)+"射門！" && i.Type != football.OwnGoal
			if shot {
				said, words = said[:last], who(i.Player)+"射門，球進了！"
			}
			switch {
			case i.Type == football.OwnGoal:
				words = who(i.Player) + "把球踢進自己的球門了！"
			case i.Type == football.EmptyGoal && shot:
				words = who(i.Player) + "射門，守門員跑太遠，球進了！"
			case i.Type == football.EmptyGoal:
				words = "守門員跑太遠，" + words
			}
			said = append(said, fmt.Sprintf("%s現在 %d 比 %d。", words, scores[0], scores[1]))
		case football.HalfTime:
			said = append(said, fmt.Sprintf("上半場結束，%d 比 %d。", scores[0], scores[1]))
		case football.FullTime:
			said = append(said, fmt.Sprintf("比賽結束，%s %d 比 %d %s。", t.record.Players[0], scores[0], scores[1], t.record.Players[1]))
		}
	}
	return strings.Join(said, "")
}

// tellFootball is what somebody at the side of the pitch hears about a step.
func tellFootball(event json.RawMessage, name func(seat int) string) string {
	var e FootballEvent
	if json.Unmarshal(event, &e) != nil {
		return ""
	}
	p, told := e.Position, false
	if p.Reason != "" {
		if len(p.Winners) == 1 {
			return e.Text + name(p.Winners[0]) + "獲勝。"
		}
		return e.Text + "平手，大家一起慶祝。"
	}
	for _, i := range e.Incidents {
		switch i.Type {
		case football.HalfTime:
			return e.Text + "現在是中場休息。"
		case football.Goal, football.OwnGoal, football.EmptyGoal:
			told = true
		}
	}
	score := ""
	if !told {
		score = fmt.Sprintf("，%s %d 比 %d %s", name(1), p.Scores[0], p.Scores[1], name(2))
	}
	return fmt.Sprintf("%s%s還有 %d 秒%s。", e.Text, []string{"上半場", "下半場"}[p.Half/2], (p.Left+9)/10, score)
}

func (t *footballTable) summary() any {
	record := t.record
	record.Events = nil
	return record
}

func (t *footballTable) replay() any     { return t.record }
func (t *footballTable) view(string) any { return t.record }

func (t *footballTable) pauses(place island) []time.Duration {
	list := evenly(len(t.record.Events), place.step)
	for i, event := range t.record.Events {
		// Only the longest one counts.
		var extra time.Duration
		for _, incident := range event.Incidents {
			switch incident.Type {
			case football.Goal, football.OwnGoal, football.EmptyGoal:
				extra = max(extra, place.rest)
			case football.HalfTime:
				extra = max(extra, place.rest/2)
			case football.Whiff:
				extra = max(extra, place.rest/5)
			}
		}
		list[i] += extra
	}
	return list
}

func (t *footballTable) broadcast() []any {
	var list []any
	for _, event := range t.record.Events {
		event.Seats = slices.Clone(event.Seats)
		for i := range event.Seats {
			event.Seats[i].Turn = event.Seats[i].masked()
			event.Seats[i].Usage = nil
		}
		list = append(list, event)
	}
	return list
}

func (t *footballTable) dated(show string, cast []LivePlayer, at []time.Time) any {
	record := t.record
	record.Show, record.Cast, record.Events = show, cast, slices.Clone(record.Events)
	for i := range record.Events {
		record.Events[i].At = at[i]
	}
	return record
}

func (t *footballTable) turnOf() int {
	if t.game == nil || t.game.Done() {
		return 0
	}
	if t.orders[0] == nil {
		return 1
	}
	return 2
}

func (t *footballTable) awaits(seat int) bool {
	return seat > 0 && t.game != nil && !t.game.Done() && t.orders[seat-1] == nil
}

func (t *footballTable) participants() []Participant   { return t.record.Participants }
func (t *footballTable) timeLeft(int, time.Time) int64 { return 0 }
func (t *footballTable) pending(seat int) Turn         { return t.refused[seat-1] }
func (t *footballTable) standing() (scores, winners []int) {
	return t.record.Position.Scores[:], t.record.Position.Winners
}

func (t *footballTable) refuse(seat int, action any, reason error) {
	t.refused[seat-1].refuse(action, reason)
}

func (t *footballTable) specView(seat int) map[string]any {
	p := t.record.Position
	sight := t.game.See(seat - 1)
	before := []any{}
	for _, order := range t.before[seat-1] {
		before = append(before, scripted(order))
	}
	return map[string]any{
		"game": t.record.Game, "you": seat, "turn": p.Turn + 1, "phase": "play",
		"legal_actions": []any{actionOf(sight.Plain()), map[string]any{"type": "orders", "free": true}},
		"state": map[string]any{
			"ball": sight.Ball, "mine": sight.Mine, "theirs": sight.Theirs,
			"score": map[string]int{"mine": p.Scores[seat-1], "theirs": p.Scores[2-seat]},
			"half":  p.Half, "turns_left": football.Turns - p.Turn, "last_orders": before,
		},
	}
}

// scripted writes an order as scripts do, such as ["run", 100, -200].
func scripted(o football.Order) []any {
	switch o.Do {
	case football.Run, football.Sprint, football.Kick, football.Lob:
		return []any{o.Do, o.X, o.Y}
	case football.Pass:
		return []any{o.Do, o.To}
	case football.Shoot:
		return []any{o.Do, o.Y}
	}
	return []any{o.Do}
}

func actionOf(orders []football.Order) map[string]any {
	list := []any{}
	for _, order := range orders {
		list = append(list, scripted(order))
	}
	return map[string]any{"type": "orders", "orders": list}
}

func footballOrders(action any) ([]football.Order, error) {
	data, err := json.Marshal(action)
	if err != nil {
		return nil, errFormat
	}
	var fields struct {
		Type   string  `json:"type"`
		Orders [][]any `json:"orders"`
	}
	if json.Unmarshal(data, &fields) != nil || fields.Type != "orders" {
		return nil, errFormat
	}
	orders := []football.Order{}
	for _, words := range fields.Orders {
		if len(words) == 0 {
			return nil, errFormat
		}
		do, _ := words[0].(string)
		numbers := []int{}
		for _, word := range words[1:] {
			n, ok := word.(float64)
			// A conversion that overflows differs from machine to machine.
			if !ok || math.Abs(n) > 1e6 || n != math.Trunc(n) {
				return nil, errFormat
			}
			numbers = append(numbers, int(n))
		}
		order := football.Order{Do: do}
		want := 0
		switch do {
		case football.Run, football.Sprint, football.Kick, football.Lob:
			want = 2
		case football.Pass, football.Shoot:
			want = 1
		}
		if len(numbers) != want {
			return nil, errFormat
		}
		switch {
		case want == 2:
			order.X, order.Y = numbers[0], numbers[1]
		case do == football.Pass:
			order.To = numbers[0]
		case do == football.Shoot:
			order.Y = numbers[0]
		}
		orders = append(orders, order)
	}
	return orders, football.Check(orders)
}

func (t *footballTable) check(seat int, action any) error {
	if !t.awaits(seat) {
		return errNotYourTurn
	}
	_, err := footballOrders(action)
	return err
}

func (t *footballTable) act(seat int, action any, turn Turn, now time.Time) error {
	if err := t.check(seat, action); err != nil {
		return err
	}
	orders, err := footballOrders(action)
	if err != nil {
		return err
	}
	t.orders[seat-1], t.turns[seat-1], t.before[seat-1] = orders, turn, orders
	if t.orders[0] == nil || t.orders[1] == nil {
		return nil
	}
	if err := t.game.Advance(t.orders); err != nil {
		return err
	}
	t.orders = [football.Teams][]football.Order{}
	t.publish("play", now)
	return nil
}

// random keeps the plain orders for most players, so that a broken script still
// has a team on the pitch.
func (t *footballTable) random(seat int, rng *rand.Rand) any {
	orders := t.game.See(seat - 1).Plain()
	for i := range orders {
		if rng.IntN(3) == 0 {
			orders[i] = football.Order{Do: football.Run, X: rng.IntN(2*football.HalfLength) - football.HalfLength, Y: rng.IntN(2*football.HalfWidth) - football.HalfWidth}
		}
	}
	return actionOf(orders)
}
