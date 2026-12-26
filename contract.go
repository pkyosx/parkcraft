package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	"ai-resort/internal/avatar"
	"ai-resort/internal/cards"
	"ai-resort/internal/hearts"
	"ai-resort/internal/spec"
)

//go:embed specs/*.json
var specFiles embed.FS

//go:embed specs/starters/*.star
var starterFiles embed.FS

// taught is a spec with a program to change, for games in which the first one is hard to write.
type taught struct {
	*spec.Spec
	Starter string `json:"starter,omitempty"`
}

func (r *Resort) taughtSpec(game string) (taught, error) {
	s, err := r.specOf(game)
	if err != nil {
		return taught{}, err
	}
	starter, _ := starterFiles.ReadFile("specs/starters/" + s.Game + ".star")
	return taught{s, string(starter)}, nil
}

func builtInSpec(game string) *spec.Spec {
	data, err := specFiles.ReadFile("specs/" + game + ".json")
	if err != nil {
		panic(err)
	}
	s, err := spec.Parse(data)
	if err != nil {
		panic(fmt.Errorf("%s: %w", game, err))
	}
	return s
}

// contested is a table whose seats read and answer in the terms of its spec.
type contested interface {
	table
	showing
	// turnOf is the seat to act, and 0 once the match is over.
	turnOf() int
	// awaits also covers rounds in which several seats act at once.
	awaits(seat int) bool
	participants() []Participant
	timeLeft(seat int, now time.Time) int64
	refuse(seat int, action any, reason error)
	// pending holds the refusals of the seat's unfinished turn.
	pending(seat int) Turn
	specView(seat int) map[string]any
	act(seat int, action any, turn Turn, now time.Time) error
	// check refuses what act would refuse, without changing anything.
	check(seat int, action any) error
	random(seat int, rng *rand.Rand) any
	// standing lists every seat's score and the winning seats.
	standing() (scores, winners []int)
}

type actionFields struct {
	Type  string       `json:"type"`
	Piece string       `json:"piece"`
	X     int          `json:"x"`
	Y     int          `json:"y"`
	Card  cards.Card   `json:"card"`
	Cards []cards.Card `json:"cards"`
}

func decodeAction(action any) (fields actionFields, err error) {
	data, err := json.Marshal(action)
	if err != nil {
		return fields, err
	}
	if json.Unmarshal(data, &fields) != nil {
		return fields, errFormat
	}
	return fields, nil
}

func (m *Match) actionOf(move Move) map[string]any {
	switch {
	case move.Piece == "":
		return map[string]any{"type": "pass"}
	case m.reversi != nil:
		return map[string]any{"type": "place", "x": move.To.X, "y": move.To.Y}
	}
	return map[string]any{"type": "move", "piece": move.Piece, "x": move.To.X, "y": move.To.Y}
}

func (m *Match) turnOf() int {
	if m.Position.Reason != "" {
		return 0
	}
	return m.Position.Seat
}

func (m *Match) specView(seat int) map[string]any {
	p := m.Position
	legal := []any{}
	if seat == m.turnOf() {
		for _, move := range m.legal() {
			legal = append(legal, m.actionOf(move))
		}
	}
	var state map[string]any
	if m.reversi != nil {
		history := []any{}
		for _, event := range m.Events {
			if event.Move != nil {
				history = append(history, map[string]any{"seat": event.Seat, "action": m.actionOf(*event.Move)})
			}
		}
		state = map[string]any{
			"color": []string{"B", "W"}[seat-1], "board": p.Board,
			"discs": map[string]int{"B": p.Scores[0], "W": p.Scores[1]}, "history": history,
		}
	} else {
		pieces, points, walls := []any{}, []any{}, []any{}
		for _, piece := range p.Pieces {
			pieces = append(pieces, map[string]any{"id": piece.ID, "seat": piece.Seat, "x": piece.Cell.X, "y": piece.Cell.Y, "steps": piece.Steps})
		}
		for _, point := range p.Points {
			points = append(points, map[string]any{"x": point.Cell.X, "y": point.Cell.Y, "value": point.Value})
		}
		for _, wall := range m.Rules.Walls {
			walls = append(walls, map[string]any{"x": wall.X, "y": wall.Y})
		}
		state = map[string]any{
			"width": m.Rules.Width, "height": m.Rules.Height, "pieces": pieces, "points": points, "walls": walls,
			"scores": p.Scores, "turn_limit": m.Rules.TurnLimit,
		}
	}
	return map[string]any{"game": m.Game, "you": seat, "turn": p.Turn, "phase": "play", "state": state, "legal_actions": legal}
}

func (m *Match) awaits(seat int) bool { return seat > 0 && seat == m.turnOf() }

func (m *Match) participants() []Participant { return m.Participants }

func (m *Match) timeLeft(_ int, now time.Time) int64 {
	return max(m.Position.Deadline.Sub(now).Milliseconds(), 0)
}

func (m *Match) refuse(_ int, action any, reason error) { m.refused.refuse(action, reason) }

func (m *Match) pending(int) Turn { return m.refused }

func (m *Match) find(seat int, action any) (Move, error) {
	if !m.awaits(seat) {
		return Move{}, errNotYourTurn
	}
	want, err := decodeAction(action)
	if err != nil {
		return Move{}, err
	}
	legal := m.legal()
	for _, move := range legal {
		have, err := decodeAction(m.actionOf(move))
		if err == nil && have.Type == want.Type && have.Piece == want.Piece && have.X == want.X && have.Y == want.Y {
			return move, nil
		}
	}
	kind := "move"
	if m.reversi != nil {
		kind = "place"
	}
	switch {
	case want.Type != kind && want.Type != "pass":
		return Move{}, errFormat
	case legal[0].Piece == "":
		return Move{}, errors.New("無處可下，只能停一手")
	case want.Type == "pass":
		return Move{}, errors.New("有棋可下時不能停手")
	case m.reversi != nil:
		return Move{}, errors.New("這格不能下")
	}
	return Move{}, errors.New("這枚棋子不能走到這格")
}

func (m *Match) check(seat int, action any) error {
	_, err := m.find(seat, action)
	return err
}

func (m *Match) act(seat int, action any, turn Turn, now time.Time) error {
	move, err := m.find(seat, action)
	if err != nil {
		return err
	}
	m.commit(move, now)
	m.Events[len(m.Events)-1].Turn = turn
	return nil
}

func (m *Match) random(_ int, rng *rand.Rand) any {
	moves := m.legal()
	return m.actionOf(moves[rng.IntN(len(moves))])
}

func (m *Match) standing() (scores, winners []int) {
	if m.Position.Winner > 0 {
		winners = []int{m.Position.Winner}
	}
	return m.Position.Scores[:], winners
}

func (t *heartsTable) turnOf() int {
	if t.hand == nil {
		return 0
	}
	if t.hand.Phase() == hearts.Passing {
		for seat := 1; seat <= hearts.Seats; seat++ {
			if !t.hand.Passed(seat) {
				return seat
			}
		}
	}
	return t.hand.Seat()
}

func (t *heartsTable) specView(seat int) map[string]any {
	h := t.hand
	phase, legal := "play", []any{}
	if h.Phase() == hearts.Passing {
		phase = "pass"
		if !h.Passed(seat) {
			legal = append(legal, map[string]any{"type": "pass", "choose": hearts.PassSize, "from": h.Cards(seat)})
		}
	}
	for _, card := range h.Legal(seat) {
		legal = append(legal, map[string]any{"type": "play", "card": card})
	}
	current, past := []hearts.Play{}, []any{}
	for _, trick := range h.Tricks() {
		if trick.Winner == 0 {
			current = trick.Plays
		} else {
			past = append(past, map[string]any{"plays": trick.Plays, "winner": trick.Winner, "points": trick.Points})
		}
	}
	list := func(cards []hearts.Card) []hearts.Card { return append([]hearts.Card{}, cards...) }
	return map[string]any{
		"game": t.record.Game, "you": seat, "turn": t.record.Position.Turn, "phase": phase, "legal_actions": legal,
		"state": map[string]any{
			"hand": list(h.Cards(seat)), "sent": list(h.Sent(seat)), "received": list(h.Received(seat)),
			"current_trick": current, "past_tricks": past,
			"card_counts": h.Counts(), "points_taken": h.Taken(), "hearts_broken": h.Broken(),
		},
	}
}

func (t *heartsTable) awaits(seat int) bool {
	if t.hand == nil || seat == 0 {
		return false
	}
	if t.hand.Phase() == hearts.Passing {
		return !t.hand.Passed(seat)
	}
	return seat == t.hand.Seat()
}

func (t *heartsTable) participants() []Participant { return t.record.Participants }

func (t *heartsTable) timeLeft(_ int, now time.Time) int64 {
	return max(t.record.Position.Deadline.Sub(now).Milliseconds(), 0)
}

func (t *heartsTable) refuse(seat int, action any, reason error) {
	t.refused[seat-1].refuse(action, reason)
}

func (t *heartsTable) pending(seat int) Turn { return t.refused[seat-1] }

func (t *heartsTable) check(seat int, action any) error {
	if !t.awaits(seat) {
		return errNotYourTurn
	}
	want, err := decodeAction(action)
	if err != nil {
		return err
	}
	if want.Type != "pass" && want.Type != "play" {
		return errFormat
	}
	held := t.hand.Cards(seat)
	if t.hand.Phase() == hearts.Passing {
		if want.Type != "pass" {
			return errors.New("現在要先傳三張牌")
		}
		if len(want.Cards) != hearts.PassSize {
			return errors.New("必須傳三張牌")
		}
		for i, card := range want.Cards {
			if slices.Contains(want.Cards[:i], card) {
				return errors.New("不能重複傳同一張牌")
			}
			if !slices.Contains(held, card) {
				return errors.New("手上沒有要傳的牌")
			}
		}
		return nil
	}
	legal := t.hand.Legal(seat)
	switch tricks := t.hand.Tricks(); {
	case want.Type != "play":
		return errors.New("傳牌已經結束，現在要出牌")
	case slices.Contains(legal, want.Card):
		return nil
	case !slices.Contains(held, want.Card):
		return errors.New("手上沒有這張牌")
	case len(tricks) == 0:
		return errors.New("首墩必須先出梅花 2")
	case tricks[len(tricks)-1].Winner != 0:
		return errors.New("紅心還不能首引")
	case legal[0][len(legal[0])-1] == tricks[len(tricks)-1].Plays[0].Card[len(tricks[len(tricks)-1].Plays[0].Card)-1]:
		return errors.New("必須跟首引的花色")
	}
	return errors.New("首墩不能出分牌")
}

func (t *heartsTable) act(seat int, action any, turn Turn, now time.Time) error {
	want, err := decodeAction(action)
	if err != nil {
		return err
	}
	if err := t.check(seat, action); err != nil {
		return err
	}
	if want.Type == "pass" {
		err = t.pass(seat, want.Cards, false, now)
	} else {
		err = t.play(seat, t.record.Position.Turn, want.Card, false, now)
	}
	if err == nil {
		t.record.Events[len(t.record.Events)-1].Turn = turn
	}
	return err
}

func (t *heartsTable) random(seat int, rng *rand.Rand) any {
	if t.hand.Phase() == hearts.Passing {
		cards := t.hand.Cards(seat)
		rng.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
		return map[string]any{"type": "pass", "cards": cards[:hearts.PassSize]}
	}
	legal := t.hand.Legal(seat)
	return map[string]any{"type": "play", "card": legal[rng.IntN(len(legal))]}
}

func (t *heartsTable) standing() (scores, winners []int) {
	return t.record.Position.Scores[:], t.record.Position.Winners
}

// opened makes a simulated table with every seat taken. Card games deal the given deck.
func opened(id string, game Release, players []Participant, limits *avatar.Limits, deck []cards.Card, now time.Time) (contested, error) {
	t, err := kindOf(game.Kind).table(id, game, deck)
	if err != nil {
		return nil, err
	}
	for i := range players {
		if err := t.join(fmt.Sprint(i), now); err != nil {
			return nil, err
		}
	}
	t.staff(players, limits)
	return t, nil
}

func strangers(game Release) []Participant {
	players := make([]Participant, seatsOf(game))
	for i := range players {
		players[i] = Participant{Seat: i + 1, ID: fmt.Sprintf("player-%d", i+1), Name: fmt.Sprintf("玩家 %d", i+1), Version: 1}
	}
	return players
}

// audit plays one whole match at random and holds every view and action to the
// game's spec, starting with the position the first player would meet.
func audit(game Release) error {
	if game.Spec == nil {
		return errors.New("a game needs a spec before it can be listed")
	}
	kind := kindOf(game.Kind)
	if kind.team < 1 || kind.seats%kind.team != 0 {
		return fmt.Errorf("%d seats cannot be split into teams of %d", kind.seats, kind.team)
	}
	if sides := sidesOf(game); sides != 2 && sides != len(circles[0]) {
		return fmt.Errorf("a game of %d sides cannot be listed: matches are arranged for 2 or %d", sides, len(circles[0]))
	}
	if game.Spec.Game != game.ID {
		return fmt.Errorf("spec is for %q, not %q", game.Spec.Game, game.ID)
	}
	if err := game.Spec.Prepare(); err != nil {
		return err
	}
	rng := rand.New(rand.NewPCG(1, 1))
	t, err := opened("audit", game, strangers(game), nil, dealt(rng), time.Unix(0, 0))
	if err != nil {
		return err
	}
	for seat := t.turnOf(); seat > 0; seat = t.turnOf() {
		view, err := scriptView(game, t, seat, 0, 0)
		if err != nil {
			return err
		}
		action, err := spec.Decoded(t.random(seat, rng))
		if err != nil {
			return err
		}
		if err := game.Spec.CheckOutput(action); err != nil {
			return fmt.Errorf("turn %v: output_schema refuses a legal action: %w", view["turn"], err)
		}
		if err := t.act(seat, action, Turn{}, time.Unix(0, 0)); err != nil {
			return err
		}
	}
	return nil
}

// scriptView is exactly what play(view) receives on its first call of a turn.
func scriptView(game Release, t contested, seat, seed, steps int) (map[string]any, error) {
	view := t.specView(seat)
	view["seed"], view["compute_left"], view["rejected"] = seed, steps, []any{}
	return checked(game, t, view)
}

func checked(game Release, t contested, view map[string]any) (map[string]any, error) {
	view["version"], view["players"] = game.Spec.Version, t.participants()
	decoded, err := spec.Decoded(view)
	if err != nil {
		return nil, err
	}
	if err := game.Spec.CheckInput(decoded); err != nil {
		return nil, fmt.Errorf("turn %v: view does not match the spec: %w", view["turn"], err)
	}
	return decoded, nil
}

func dealt(rng *rand.Rand) []cards.Card {
	deck := cards.Deck()
	rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	return deck
}
