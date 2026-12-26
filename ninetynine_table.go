package main

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"time"

	"ai-resort/internal/avatar"
	"ai-resort/internal/cards"
	"ai-resort/internal/ninetynine"
)

const (
	ninetynineKind = "ninetynine"
	// tense is the count from which one more card can be the end of somebody.
	tense = 80
	// farewell is the extra time viewers get to see who is out, and with what.
	farewell = 2 * time.Second
)

type NinetynineRules struct {
	Title        string `json:"title"`
	Goal         string `json:"goal"`
	Seats        int    `json:"seats"`
	Limit        int    `json:"limit"`
	ClockSeconds int    `json:"clock_seconds"`
}

func ninetynineRules() NinetynineRules {
	return NinetynineRules{
		Title: "九九",
		Goal:  "四人各拿 5 張牌，輪流出一張，把點數加到桌上，再補一張。桌上點數不能超過 99，沒有牌可出的人出局，點數改成 50 再繼續。黑桃 A 歸零，4 迴轉，5 指定下一位，10 加減 10，J 不變，Q 加減 20，K 直接到 99。功能牌用過就燒掉，牌堆抽完時只把普通牌洗回去，最後留下的人獲勝。先手隨機。每人整局 140 秒，用完由章魚隨機代打。",
		Seats: ninetynine.Seats, Limit: ninetynine.Limit, ClockSeconds: 140,
	}
}

type fourSeats = [ninetynine.Seats]int

// NinetyninePosition is readable by everyone, including the public replay. Hands
// are not part of it until their owner is out.
type NinetyninePosition struct {
	Phase     string                  `json:"phase"`
	Turn      int                     `json:"turn"`
	Seat      int                     `json:"seat"`
	Total     int                     `json:"total"`
	Direction int                     `json:"direction"`
	Counts    fourSeats               `json:"card_counts"`
	Left      int                     `json:"draw_left"`
	Shuffles  int                     `json:"shuffles"`
	Power     int                     `json:"power_left"`
	Outs      []ninetynine.Out        `json:"outs"`
	Clocks    [ninetynine.Seats]int64 `json:"clock_ms"`
	Scores    *fourSeats              `json:"scores,omitempty"`
	Winners   []int                   `json:"winners,omitempty"`
	Timeouts  []Timeout               `json:"timeouts,omitempty"`
	Reason    string                  `json:"result,omitempty"`
	Deadline  time.Time               `json:"turn_deadline,omitzero"`
}

// NinetynineEvent is a card played or, right after it, the player it put out.
type NinetynineEvent struct {
	At     time.Time  `json:"at"`
	Action string     `json:"action"`
	Seat   int        `json:"seat,omitempty"`
	Card   cards.Card `json:"card,omitempty"`
	Change int        `json:"change,omitempty"`
	Target int        `json:"target,omitempty"`
	// Step is the number read_turns gives a card played. Going out has none, as no script was asked.
	Step int `json:"step,omitempty"`
	Turn
	Position NinetyninePosition `json:"position"`
}

// NinetynineRecord is the public account of a table.
type NinetynineRecord struct {
	ID           string                   `json:"id"`
	Game         string                   `json:"game"`
	Version      int                      `json:"version"`
	Rules        NinetynineRules          `json:"rules"`
	Players      [ninetynine.Seats]string `json:"players"`
	Position     NinetyninePosition       `json:"position"`
	StartedAt    time.Time                `json:"started_at,omitzero"`
	Events       []NinetynineEvent        `json:"events,omitempty"`
	Simulation   bool                     `json:"simulation,omitempty"`
	Participants []Participant            `json:"participants,omitempty"`
	Limits       *avatar.Limits           `json:"limits,omitempty"`
	Ranking      bool                     `json:"ranking,omitempty"`
	Show         string                   `json:"show,omitempty"`
	// Cast is who played, as viewers saw them.
	Cast []LivePlayer `json:"cast,omitempty"`
}

type NinetynineView struct {
	Match NinetynineRecord  `json:"match"`
	You   int               `json:"you,omitempty"`
	Hand  []cards.Card      `json:"hand,omitempty"`
	Legal []ninetynine.Play `json:"legal_plays,omitempty"`
}

type ninetynineTable struct {
	record  NinetynineRecord
	release Release
	deck    []cards.Card
	game    *ninetynine.Game
	// refused waits for the action that ends the turn.
	refused Turn
}

func newNinetynineTable(id string, game Release, rules NinetynineRules, deck []cards.Card) *ninetynineTable {
	t := &ninetynineTable{deck: deck, release: game, record: NinetynineRecord{
		ID: id, Game: game.ID, Version: game.Version, Rules: rules,
		Position: NinetyninePosition{Phase: "waiting", Direction: 1, Outs: []ninetynine.Out{}},
	}}
	for seat := range t.record.Position.Clocks {
		t.record.Position.Clocks[seat] = int64(rules.ClockSeconds * 1000)
	}
	return t
}

func (t *ninetynineTable) backup() func() {
	old := *t
	if t.game != nil {
		old.game = t.game.Clone()
	}
	return func() { *t = old }
}

func (t *ninetynineTable) done() bool { return t.record.Position.Reason != "" }

func (t *ninetynineTable) startedAt() time.Time { return t.record.StartedAt }

func (t *ninetynineTable) seat(actor string) int {
	if actor == "" || t.record.Simulation {
		return 0
	}
	return slices.Index(t.record.Players[:], actor) + 1
}

func (t *ninetynineTable) join(actor string, now time.Time) error {
	if t.seat(actor) > 0 {
		return nil
	}
	free := slices.Index(t.record.Players[:], "")
	if free < 0 {
		return errors.New("match is full")
	}
	if free == ninetynine.Seats-1 {
		game, err := ninetynine.Deal(t.deck)
		if err != nil {
			return err
		}
		t.game, t.record.StartedAt = game, now
	}
	t.record.Players[free] = actor
	t.record.Participants = append(t.record.Participants, Participant{Seat: free + 1, ID: actor, Name: actor})
	if t.game != nil {
		t.publish(NinetynineEvent{Action: "deal"}, t.position(now), now)
	}
	return nil
}

func (t *ninetynineTable) position(now time.Time) NinetyninePosition {
	g, old := t.game, t.record.Position
	p := NinetyninePosition{
		Phase: "playing", Turn: len(g.Played()) + 1, Seat: g.Seat(), Total: g.Total(), Direction: g.Direction(),
		Counts: g.Counts(), Left: g.Left(), Shuffles: g.Shuffles(), Power: g.Power(), Outs: append([]ninetynine.Out{}, g.Outs()...),
		Clocks: old.Clocks, Timeouts: old.Timeouts,
	}
	if p.Seat > 0 {
		p.Deadline = now.Add(time.Duration(p.Clocks[p.Seat-1]) * time.Millisecond)
		return p
	}
	scores := g.Scores()
	p.Phase, p.Reason, p.Turn, p.Scores, p.Winners = "complete", "last", len(g.Played()), &scores, g.Alive()
	return p
}

func (t *ninetynineTable) publish(event NinetynineEvent, p NinetyninePosition, now time.Time) {
	event.At, event.Position = now, p
	t.record.Position = p
	t.record.Events = append(t.record.Events, event)
}

func (t *ninetynineTable) play(seat int, play ninetynine.Play, turn Turn, now time.Time) error {
	if t.game == nil {
		return errors.New("the game is not in progress")
	}
	before := len(t.game.Outs())
	deadline := t.record.Position.Deadline
	if err := t.game.Play(seat, play); err != nil {
		return err
	}
	t.record.Position.Clocks[seat-1] = deadline.Sub(now).Milliseconds()
	t.refused = Turn{}
	event := NinetynineEvent{Action: "play", Seat: seat, Card: play.Card, Change: play.Change, Target: play.Target, Step: len(t.game.Played()), Turn: turn}
	p := t.position(now)
	if len(p.Outs) == before {
		t.publish(event, p, now)
		return nil
	}
	// First the card that was too much, then what came of it.
	out := p.Outs[before]
	held := p
	held.Phase, held.Reason, held.Scores, held.Winners = "playing", "", nil, nil
	held.Turn, held.Seat, held.Total, held.Outs = len(t.game.Played())+1, out.Seat, out.Total, p.Outs[:before:before]
	held.Counts[out.Seat-1] = len(out.Cards)
	// Without a deadline the last card would tell that nobody plays after it.
	held.Deadline = now.Add(time.Duration(p.Clocks[out.Seat-1]) * time.Millisecond)
	t.publish(event, held, now)
	t.publish(NinetynineEvent{Action: "out", Seat: out.Seat}, p, now)
	return nil
}

// expire plays at random for whoever ran out of time, as in hearts.
func (t *ninetynineTable) expire(now time.Time) {
	for t.game != nil && t.game.Seat() > 0 && !now.Before(t.record.Position.Deadline) {
		p := t.record.Position
		if !slices.ContainsFunc(p.Timeouts, func(late Timeout) bool { return late.Seat == p.Seat }) {
			t.record.Position.Timeouts = append(slices.Clone(p.Timeouts), Timeout{Seat: p.Seat, Turn: p.Turn})
		}
		turn := timed(true)
		turn.Refusals, turn.Rejected = t.refused.Refusals, t.refused.Rejected
		legal := t.game.Legal(p.Seat)
		_ = t.play(p.Seat, legal[rand.IntN(len(legal))], turn, p.Deadline)
	}
}

func (t *ninetynineTable) summary() any {
	record := t.record
	record.Events = nil
	return record
}

func (t *ninetynineTable) replay() any { return t.recordFor(0) }

// recordFor hides why other seats were refused until the game is over, because a
// refused card tells what they hold.
func (t *ninetynineTable) recordFor(seat int) NinetynineRecord {
	record := t.record
	record.Events = slices.Clone(t.record.Events)
	if record.Position.Reason == "" {
		for i := range record.Events {
			if event := &record.Events[i]; event.Seat != seat {
				event.Turn = event.masked()
			}
		}
	}
	return record
}

func (t *ninetynineTable) view(actor string) any {
	v := NinetynineView{Match: t.recordFor(t.seat(actor)), You: t.seat(actor)}
	if t.game != nil && v.You > 0 {
		v.Hand, v.Legal = t.game.Cards(v.You), t.game.Legal(v.You)
	}
	return v
}

func (t *ninetynineTable) turnOf() int {
	if t.game == nil {
		return 0
	}
	return t.game.Seat()
}

func (t *ninetynineTable) awaits(seat int) bool { return seat > 0 && seat == t.turnOf() }

func (t *ninetynineTable) participants() []Participant { return t.record.Participants }

func (t *ninetynineTable) timeLeft(_ int, now time.Time) int64 {
	return max(t.record.Position.Deadline.Sub(now).Milliseconds(), 0)
}

func (t *ninetynineTable) refuse(_ int, action any, reason error) { t.refused.refuse(action, reason) }

func (t *ninetynineTable) pending(int) Turn { return t.refused }

type ninetynineAction struct {
	Type string `json:"type"`
	ninetynine.Play
}

func (t *ninetynineTable) specView(seat int) map[string]any {
	g := t.game
	legal := []ninetynineAction{}
	for _, play := range g.Legal(seat) {
		legal = append(legal, ninetynineAction{"play", play})
	}
	return map[string]any{
		"game": t.record.Game, "you": seat, "turn": t.record.Position.Turn, "phase": "play", "legal_actions": legal,
		"state": map[string]any{
			"hand": append([]cards.Card{}, g.Cards(seat)...), "total": g.Total(), "direction": g.Direction(), "alive": g.Alive(),
			"card_counts": g.Counts(), "draw_left": g.Left(), "shuffles": g.Shuffles(), "power_left": g.Power(),
			"history": append([]ninetynine.Played{}, g.Played()...), "outs": append([]ninetynine.Out{}, g.Outs()...),
		},
	}
}

func (t *ninetynineTable) read(seat int, action any) (ninetynine.Play, error) {
	var want ninetynineAction
	if !t.awaits(seat) {
		return want.Play, errNotYourTurn
	}
	data, err := json.Marshal(action)
	if err != nil {
		return want.Play, err
	}
	if json.Unmarshal(data, &want) != nil || want.Type != "play" {
		return want.Play, errFormat
	}
	if slices.Contains(t.game.Legal(seat), want.Play) {
		return want.Play, nil
	}
	if !slices.Contains(t.game.Cards(seat), want.Card) {
		return want.Play, errors.New("手上沒有這張牌")
	}
	switch rank := want.Card.Rank(); {
	case rank == "5":
		return want.Play, errors.New("出 5 要用 target 指定另一位還沒出局的玩家，而且不能寫 change")
	case rank == "10" && want.Change != 10 && want.Change != -10:
		return want.Play, errors.New("出 10 要用 change 寫 10 或 -10")
	case rank == "Q" && want.Change != 20 && want.Change != -20:
		return want.Play, errors.New("出 Q 要用 change 寫 20 或 -20")
	case want.Target != 0 || want.Change != 0 && rank != "10" && rank != "Q":
		return want.Play, errors.New("只有 10 和 Q 可以寫 change，只有 5 可以寫 target")
	}
	return want.Play, errors.New("出這張牌會讓點數超過 99")
}

func (t *ninetynineTable) check(seat int, action any) error {
	_, err := t.read(seat, action)
	return err
}

func (t *ninetynineTable) act(seat int, action any, turn Turn, now time.Time) error {
	play, err := t.read(seat, action)
	if err != nil {
		return err
	}
	return t.play(seat, play, turn, now)
}

func (t *ninetynineTable) random(seat int, rng *rand.Rand) any {
	legal := t.game.Legal(seat)
	return ninetynineAction{"play", legal[rng.IntN(len(legal))]}
}

func (t *ninetynineTable) standing() (scores, winners []int) {
	return t.record.Position.Scores[:], t.record.Position.Winners
}

func (t *ninetynineTable) gameID() string { return t.record.Game }

func (t *ninetynineTable) source() Release { return t.release }

func (t *ninetynineTable) staff(players []Participant, limits *avatar.Limits) {
	for i, player := range players {
		t.record.Players[i] = player.Name
	}
	t.record.Participants, t.record.Limits, t.record.Simulation = players, limits, true
}

func (t *ninetynineTable) setRanking(ranking bool) { t.record.Ranking = ranking }

// pauses gives viewers more time once the count is high, and when somebody is out.
func (t *ninetynineTable) pauses(place island) []time.Duration {
	list := evenly(len(t.record.Events), place.step)
	for i, event := range t.record.Events {
		switch {
		case event.Action == "out":
			list[i] += farewell
		case event.Position.Total >= tense:
			list[i] += place.rest
		}
	}
	return list
}

func (t *ninetynineTable) broadcast() []any {
	var list []any
	for _, event := range t.record.Events {
		event.Turn = event.masked()
		list = append(list, event)
	}
	return list
}

func (t *ninetynineTable) dated(show string, cast []LivePlayer, at []time.Time) any {
	record := t.recordFor(0)
	record.Show, record.Cast = show, cast
	for i := range record.Events {
		record.Events[i].At = at[i]
	}
	return record
}

func (t *ninetynineTable) final() *MatchRow {
	record := &t.record
	if record.Simulation || !t.done() || record.Position.Scores == nil {
		return nil
	}
	return newRow(record.Game, record.Events[len(record.Events)-1].At, record.Players[:], record.Position.Scores[:])
}
