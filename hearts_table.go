package main

import (
	crand "crypto/rand"
	"errors"
	"math/rand/v2"
	"slices"
	"time"

	"ai-resort/internal/avatar"
	"ai-resort/internal/hearts"
)

type HeartsRules struct {
	Title        string `json:"title"`
	Goal         string `json:"goal"`
	Seats        int    `json:"seats"`
	PassSeconds  int    `json:"pass_seconds"`
	ClockSeconds int    `json:"clock_seconds"`
	// Tiebreak is empty in matches from before there was one. They keep their result.
	Tiebreak string `json:"tiebreak,omitempty"`
}

// mostTricks lets the one with more tricks win among those with the fewest points.
const mostTricks = "tricks"

func heartsRules() HeartsRules {
	return HeartsRules{
		Title:       "傷心小棧",
		Goal:        "四人各拿 13 張，先傳三張給左家，再打完十三墩。每張紅心 1 分，黑桃 Q 13 分，低分者勝；同分時收下較多墩的人勝，再相同才並列。一人收下全部 26 分時，自己記 0 分，其他三家各記 26 分。傳牌共用 30 秒，出牌每人整手 140 秒，用完由章魚隨機代打。",
		Seats:       hearts.Seats,
		PassSeconds: 30, ClockSeconds: 140, Tiebreak: mostTricks,
	}
}

type perSeat = [hearts.Seats]int

// HeartsTie tells who had the fewest points together, and the tricks of each.
type HeartsTie struct {
	Seats  []int `json:"seats"`
	Tricks []int `json:"tricks"`
}

// HeartsPosition is readable by everyone, including the public replay.
type HeartsPosition struct {
	Phase    string              `json:"phase"`
	Turn     int                 `json:"turn"`
	Seat     int                 `json:"seat"`
	Passed   [hearts.Seats]bool  `json:"passed"`
	Counts   perSeat             `json:"card_counts"`
	Broken   bool                `json:"hearts_broken"`
	Trick    *hearts.Trick       `json:"trick,omitempty"`
	Taken    perSeat             `json:"points_taken"`
	Clocks   [hearts.Seats]int64 `json:"clock_ms"`
	Scores   *perSeat            `json:"scores,omitempty"`
	Winners  []int               `json:"winners,omitempty"`
	Tie      *HeartsTie          `json:"tie,omitempty"`
	Timeouts []Timeout           `json:"timeouts,omitempty"`
	Reason   string              `json:"result,omitempty"`
	Deadline time.Time           `json:"turn_deadline,omitzero"`
}

type HeartsEvent struct {
	At     time.Time   `json:"at"`
	Action string      `json:"action"`
	Seat   int         `json:"seat,omitempty"`
	Card   hearts.Card `json:"card,omitempty"`
	Turn
	Position HeartsPosition `json:"position"`
	Moment   *Moment        `json:"moment,omitempty"`
}

// HeartsRecord is the public account of a table. Hands never enter it.
type HeartsRecord struct {
	ID           string               `json:"id"`
	Game         string               `json:"game"`
	Version      int                  `json:"version"`
	Rules        HeartsRules          `json:"rules"`
	Players      [hearts.Seats]string `json:"players"`
	Position     HeartsPosition       `json:"position"`
	StartedAt    time.Time            `json:"started_at,omitzero"`
	Events       []HeartsEvent        `json:"events,omitempty"`
	Simulation   bool                 `json:"simulation,omitempty"`
	Participants []Participant        `json:"participants,omitempty"`
	Limits       *avatar.Limits       `json:"limits,omitempty"`
	Ranking      bool                 `json:"ranking,omitempty"`
	// Show is live or exhibition for a match that was shown on a table.
	Show string `json:"show,omitempty"`
	// Cast is who played, as viewers saw them.
	Cast []LivePlayer `json:"cast,omitempty"`
}

type HeartsView struct {
	Match    HeartsRecord   `json:"match"`
	Tricks   []hearts.Trick `json:"tricks"`
	You      int            `json:"you,omitempty"`
	Hand     []hearts.Card  `json:"hand,omitempty"`
	Sent     []hearts.Card  `json:"sent,omitempty"`
	Received []hearts.Card  `json:"received,omitempty"`
	Legal    []hearts.Card  `json:"legal_cards,omitempty"`
}

type heartsTable struct {
	record  HeartsRecord
	release Release
	deck    []hearts.Card
	hand    *hearts.Hand
	// refused waits, per seat, for the action that ends its turn.
	refused [hearts.Seats]Turn
}

func shuffledDeck() []hearts.Card {
	var seed [32]byte
	_, _ = crand.Read(seed[:])
	deck := hearts.Deck()
	rand.New(rand.NewChaCha8(seed)).Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	return deck
}

func newHeartsTable(id string, game Release, rules HeartsRules, deck []hearts.Card) *heartsTable {
	t := &heartsTable{deck: deck, release: game, record: HeartsRecord{
		ID: id, Game: game.ID, Version: game.Version, Rules: rules, Position: HeartsPosition{Phase: "waiting"},
	}}
	for seat := range t.record.Position.Clocks {
		t.record.Position.Clocks[seat] = int64(rules.ClockSeconds * 1000)
	}
	return t
}

func (t *heartsTable) backup() func() {
	old := *t
	if t.hand != nil {
		old.hand = t.hand.Clone()
	}
	return func() { *t = old }
}

func (t *heartsTable) done() bool { return t.record.Position.Reason != "" }

func (t *heartsTable) startedAt() time.Time { return t.record.StartedAt }

func (t *heartsTable) seat(actor string) int {
	if actor == "" || t.record.Simulation {
		return 0
	}
	return slices.Index(t.record.Players[:], actor) + 1
}

func (t *heartsTable) join(actor string, now time.Time) error {
	if t.seat(actor) > 0 {
		return nil
	}
	free := slices.Index(t.record.Players[:], "")
	if free < 0 {
		return errors.New("match is full")
	}
	if free == hearts.Seats-1 {
		hand, err := hearts.Deal(t.deck)
		if err != nil {
			return err
		}
		t.hand, t.record.StartedAt = hand, now
	}
	t.record.Players[free] = actor
	t.record.Participants = append(t.record.Participants, Participant{Seat: free + 1, ID: actor, Name: actor})
	if t.hand != nil {
		t.publish(HeartsEvent{Action: "deal"}, now)
	}
	return nil
}

func (t *heartsTable) publish(event HeartsEvent, now time.Time) {
	h := t.hand
	tricks := h.Tricks()
	p := HeartsPosition{
		Phase: string(h.Phase()), Seat: h.Seat(), Counts: h.Counts(), Broken: h.Broken(), Taken: h.Taken(),
		Clocks: t.record.Position.Clocks, Timeouts: t.record.Position.Timeouts, Deadline: t.record.Position.Deadline,
	}
	for seat := range p.Passed {
		p.Passed[seat] = h.Passed(seat + 1)
	}
	for _, trick := range tricks {
		p.Turn += len(trick.Plays)
	}
	if len(tricks) > 0 {
		p.Trick = &tricks[len(tricks)-1]
	}
	switch h.Phase() {
	case hearts.Passing:
		if event.Action == "deal" {
			p.Deadline = now.Add(time.Duration(t.record.Rules.PassSeconds) * time.Second)
		}
	case hearts.Playing:
		p.Turn++
		p.Deadline = now.Add(time.Duration(p.Clocks[p.Seat-1]) * time.Millisecond)
	case hearts.Complete:
		scores := hearts.Score(h.Taken())
		p.Scores, p.Reason, p.Deadline = &scores, "score", time.Time{}
		p.Winners, p.Tie = t.record.Rules.decide(scores, tricks)
	}
	event.At, event.Position = now, p
	if event.Seat > 0 {
		pending := &t.refused[event.Seat-1]
		event.Refusals, event.Rejected = pending.Refusals, pending.Rejected
		*pending = Turn{}
	}
	t.record.Position = p
	t.record.Events = append(t.record.Events, event)
}

// decide names the winners. The tie is told only where tricks count.
func (r HeartsRules) decide(scores perSeat, tricks []hearts.Trick) (winners []int, tie *HeartsTie) {
	var first []int
	for seat, score := range scores {
		if score == slices.Min(scores[:]) {
			first = append(first, seat+1)
		}
	}
	if len(first) == 1 || r.Tiebreak != mostTricks {
		return first, nil
	}
	tie = &HeartsTie{Seats: first}
	for _, seat := range first {
		count := 0
		for _, trick := range tricks {
			if trick.Winner == seat {
				count++
			}
		}
		tie.Tricks = append(tie.Tricks, count)
	}
	for i, seat := range first {
		if tie.Tricks[i] == slices.Max(tie.Tricks) {
			winners = append(winners, seat)
		}
	}
	return winners, tie
}

func (t *heartsTable) pass(seat int, cards []hearts.Card, auto bool, now time.Time) error {
	if t.hand == nil {
		return errors.New("the hand is not in progress")
	}
	if err := t.hand.Pass(seat, cards); err != nil {
		return err
	}
	t.publish(HeartsEvent{Action: "pass", Seat: seat, Turn: timed(auto)}, now)
	return nil
}

func (t *heartsTable) play(seat, turn int, card hearts.Card, auto bool, now time.Time) error {
	if t.hand == nil {
		return errors.New("the hand is not in progress")
	}
	if turn != t.record.Position.Turn {
		return errors.New("that is not the current turn; read the current position")
	}
	if err := t.hand.Play(seat, card); err != nil {
		return err
	}
	t.record.Position.Clocks[seat-1] = t.record.Position.Deadline.Sub(now).Milliseconds()
	t.publish(HeartsEvent{Action: "play", Seat: seat, Card: card, Turn: timed(auto)}, now)
	return nil
}

func timed(auto bool) Turn {
	if auto {
		return Turn{Auto: true, Fault: outOfTime}
	}
	return Turn{}
}

// expire acts for players who ran out of time so the others can finish the hand.
// Each action is dated at its deadline, which keeps server delay off the next
// clock. Cards are picked at random because a fixed choice would hint at the hand.
func (t *heartsTable) expire(now time.Time) {
	for t.hand != nil && t.hand.Phase() != hearts.Complete && !now.Before(t.record.Position.Deadline) {
		t.actForAbsent()
	}
}

func (t *heartsTable) actForAbsent() {
	p := t.record.Position
	mark := func(timeout Timeout) {
		if !slices.ContainsFunc(p.Timeouts, func(t Timeout) bool { return t.Seat == timeout.Seat && t.Turn > 0 }) {
			t.record.Position.Timeouts = append(t.record.Position.Timeouts, timeout)
		}
	}
	if t.hand.Phase() == hearts.Playing {
		mark(Timeout{Seat: p.Seat, Turn: p.Turn})
		legal := t.hand.Legal(p.Seat)
		_ = t.play(p.Seat, p.Turn, legal[rand.IntN(len(legal))], true, p.Deadline)
		return
	}
	for seat := 1; seat <= hearts.Seats; seat++ {
		if !t.hand.Passed(seat) {
			mark(Timeout{Seat: seat})
			cards := t.hand.Cards(seat)
			rand.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
			_ = t.pass(seat, cards[:hearts.PassSize], true, p.Deadline)
		}
	}
}

func (t *heartsTable) summary() any {
	record := t.record
	record.Events = nil
	return record
}

func (t *heartsTable) replay() any { return t.recordFor(0) }

// recordFor hides why other seats were refused until the hand is over, because
// a reason such as "must follow suit" tells what they still hold.
func (t *heartsTable) recordFor(seat int) HeartsRecord {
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

func (t *heartsTable) view(actor string) any {
	v := HeartsView{Match: t.recordFor(t.seat(actor)), Tricks: []hearts.Trick{}, You: t.seat(actor)}
	if t.hand == nil {
		// A stored table has no hands, but its events hold every finished trick.
		for _, event := range t.record.Events {
			if trick := event.Position.Trick; event.Action == "play" && trick != nil && trick.Winner != 0 {
				v.Tricks = append(v.Tricks, *trick)
			}
		}
		return v
	}
	v.Tricks = t.hand.Tricks()
	if v.You > 0 {
		v.Hand, v.Legal = t.hand.Cards(v.You), t.hand.Legal(v.You)
		v.Sent, v.Received = t.hand.Sent(v.You), t.hand.Received(v.You)
	}
	return v
}

type PassInput struct {
	Match string        `json:"match"`
	Cards []hearts.Card `json:"cards"`
}

type CardInput struct {
	Match string      `json:"match"`
	Turn  int         `json:"turn"`
	Card  hearts.Card `json:"card"`
}

// noted remembers a refused action of the seat whose turn it is.
func (t *heartsTable) noted(seat int, action any, err error) error {
	if err != nil && t.awaits(seat) {
		if reason := t.check(seat, action); reason != nil {
			t.refused[seat-1].refuse(action, reason)
		}
	}
	return err
}

func (r *Resort) heartsAction(actor, id string, act func(*heartsTable, int, time.Time) error) (any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	defer r.protect(id)()
	t, ok := r.matches[id].(*heartsTable)
	if !ok || t.seat(actor) == 0 {
		return nil, errors.New("join a hearts table before playing cards")
	}
	now := r.now()
	t.expire(now)
	if err := act(t, t.seat(actor), now); err != nil {
		return nil, err
	}
	t.expire(now)
	return t.view(actor), nil
}

func (r *Resort) passCards(actor string, i PassInput) (any, error) {
	return r.heartsAction(actor, i.Match, func(t *heartsTable, seat int, now time.Time) error {
		return t.noted(seat, map[string]any{"type": "pass", "cards": i.Cards}, t.pass(seat, i.Cards, false, now))
	})
}

func (r *Resort) playCard(actor string, i CardInput) (any, error) {
	return r.heartsAction(actor, i.Match, func(t *heartsTable, seat int, now time.Time) error {
		if i.Turn != t.record.Position.Turn {
			return errors.New("that is not the current turn; read the current position")
		}
		return t.noted(seat, map[string]any{"type": "play", "card": i.Card}, t.play(seat, i.Turn, i.Card, false, now))
	})
}
