package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	"ai-resort/internal/avatar"
	"ai-resort/internal/reversi"
)

type Cell struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Piece struct {
	ID    string `json:"id"`
	Seat  int    `json:"seat"`
	Cell  Cell   `json:"cell"`
	Steps int    `json:"steps"`
}

type Point struct {
	Cell  Cell `json:"cell"`
	Value int  `json:"value"`
}

type Rules struct {
	Kind         string  `json:"kind,omitempty"`
	Title        string  `json:"title"`
	Goal         string  `json:"goal"`
	Width        int     `json:"width"`
	Height       int     `json:"height"`
	Pieces       []Piece `json:"pieces"`
	Points       []Point `json:"points"`
	Walls        []Cell  `json:"walls,omitempty"`
	TurnLimit    int     `json:"turn_limit"`
	ClockSeconds int     `json:"clock_seconds"`
}

func (r Rules) contains(cell Cell) bool {
	return cell.X >= 1 && cell.X <= r.Width && cell.Y >= 1 && cell.Y <= r.Height
}

func (r Rules) validate() error {
	if len(r.Title) == 0 || len(r.Title) > 160 || len(r.Goal) == 0 || len(r.Goal) > 600 {
		return errors.New("provide a title and short goal")
	}
	if r.Kind == reversiKind {
		return r.validateReversi()
	}
	if r.Kind != "" {
		return fmt.Errorf("unknown game kind %q", r.Kind)
	}
	if r.Width < 3 || r.Width > 8 || r.Height < 3 || r.Height > 8 {
		return errors.New("board width and height must be between 3 and 8")
	}
	if r.TurnLimit < 2 || r.TurnLimit > 40 || r.ClockSeconds < 1 || r.ClockSeconds > 300 {
		return errors.New("turn_limit must be 2–40 and clock_seconds 1–300")
	}
	if len(r.Pieces) < 2 || len(r.Pieces) > 10 || len(r.Points) < 1 || len(r.Points) > 16 || len(r.Walls) > 16 {
		return errors.New("use 2–10 pieces, 1–16 scoring cells and up to 16 walls")
	}
	occupied := make(map[Cell]bool)
	for _, cell := range r.Walls {
		if !r.contains(cell) || occupied[cell] {
			return errors.New("walls must occupy distinct in-bounds cells")
		}
		occupied[cell] = true
	}
	ids := make(map[string]bool)
	var seats [2]bool
	for _, piece := range r.Pieces {
		if piece.Seat < 1 || piece.Seat > 2 || len(piece.ID) == 0 || len(piece.ID) > 16 || ids[piece.ID] || piece.Steps < 1 || piece.Steps > 3 || !r.contains(piece.Cell) || occupied[piece.Cell] {
			return errors.New("pieces need unique short IDs, a seat, 1–3 steps and a free in-bounds starting cell")
		}
		seats[piece.Seat-1], ids[piece.ID], occupied[piece.Cell] = true, true, true
	}
	if !seats[0] || !seats[1] {
		return errors.New("each seat needs at least one piece")
	}
	for _, point := range r.Points {
		if !r.contains(point.Cell) || occupied[point.Cell] || point.Value < 1 || point.Value > 9 {
			return errors.New("scoring cells must be distinct, initially free and worth 1–9 points")
		}
		occupied[point.Cell] = true
	}
	return nil
}

type Move struct {
	Piece  string `json:"piece,omitempty"`
	To     Cell   `json:"to"`
	Points int    `json:"points,omitempty"`
	Flips  int    `json:"flips,omitempty"`
}

// Timeout names the first turn the system played for a seat that ran out of time.
// Turn 0 is the passing round in hearts.
type Timeout struct {
	Seat int `json:"seat"`
	Turn int `json:"turn"`
}

type Position struct {
	Board    []string  `json:"board,omitempty"`
	Pieces   []Piece   `json:"pieces"`
	Points   []Point   `json:"points"`
	Scores   [2]int    `json:"scores"`
	Turn     int       `json:"turn"`
	Seat     int       `json:"seat"`
	Clocks   [2]int64  `json:"clock_ms"`
	Deadline time.Time `json:"turn_deadline,omitempty"`
	Reason   string    `json:"result,omitempty"`
	Winner   int       `json:"winner,omitempty"`
	Timeouts []Timeout `json:"timeouts,omitempty"`
}

type Event struct {
	At      time.Time `json:"at"`
	Seat    int       `json:"seat,omitempty"`
	Move    *Move     `json:"move,omitempty"`
	Flipped []Cell    `json:"flipped,omitempty"`
	Turn
	Position Position `json:"position"`
	Moment   *Moment  `json:"moment,omitempty"`
}

type Match struct {
	ID           string         `json:"id"`
	Game         string         `json:"game"`
	Version      int            `json:"version"`
	Rules        Rules          `json:"rules"`
	Players      [2]string      `json:"players"`
	Position     Position       `json:"position"`
	StartedAt    time.Time      `json:"started_at,omitempty"`
	Events       []Event        `json:"events"`
	Simulation   bool           `json:"simulation,omitempty"`
	Participants []Participant  `json:"participants,omitempty"`
	Limits       *avatar.Limits `json:"limits,omitempty"`
	Ranking      bool           `json:"ranking,omitempty"`
	// Show is live or exhibition for a match that was shown on a table.
	Show string `json:"show,omitempty"`
	// Cast is who played, as viewers saw them.
	Cast []LivePlayer `json:"cast,omitempty"`

	reversi *reversi.Game
	// release is the version the table opened with, even if a newer one is out.
	release Release
	// refused waits for the move that ends the current turn.
	refused Turn
}

func newMatch(id, game string, version int, rules Rules) *Match {
	clock := int64(rules.ClockSeconds * 1000)
	match := &Match{ID: id, Game: game, Version: version, Rules: rules,
		Position: Position{Pieces: slices.Clone(rules.Pieces), Points: slices.Clone(rules.Points), Clocks: [2]int64{clock, clock}}}
	if rules.Kind == reversiKind {
		match.setupReversi()
	}
	return match
}

func (m *Match) backup() func() {
	old := *m
	old.Position.Pieces, old.Position.Points = slices.Clone(m.Position.Pieces), slices.Clone(m.Position.Points)
	if m.reversi != nil {
		game := *m.reversi
		old.reversi = &game
	}
	return func() { *m = old }
}

func (m *Match) start(now time.Time) {
	m.StartedAt = now
	m.Position.Turn, m.Position.Seat = 1, 1
	m.Position.Deadline = now.Add(time.Duration(m.Position.Clocks[0]) * time.Millisecond)
	m.record(now, 0, nil)
}

func (m *Match) record(now time.Time, seat int, move *Move) {
	position := m.Position
	position.Pieces = slices.Clone(position.Pieces)
	position.Points = slices.Clone(position.Points)
	m.Events = append(m.Events, Event{At: now, Seat: seat, Move: move, Position: position, Turn: m.refused})
	m.refused = Turn{}
}

func (m *Match) finish(reason string, winner int) {
	m.Position.Reason, m.Position.Winner = reason, winner
	m.Position.Deadline = time.Time{}
}

// expire plays random legal moves for a seat without time left. Each move is dated
// at its deadline, which keeps server delay off the other clock.
func (m *Match) expire(now time.Time) {
	p := &m.Position
	for p.Seat != 0 && p.Reason == "" && !now.Before(p.Deadline) {
		seat := p.Seat
		if !slices.ContainsFunc(p.Timeouts, func(t Timeout) bool { return t.Seat == seat }) {
			p.Timeouts = append(p.Timeouts, Timeout{Seat: seat, Turn: p.Turn})
		}
		moves := m.legal()
		m.commit(moves[rand.IntN(len(moves))], p.Deadline)
		last := &m.Events[len(m.Events)-1]
		last.Auto, last.Fault = true, outOfTime
	}
}

func (m *Match) legal() []Move {
	p := &m.Position
	if p.Seat == 0 || p.Reason != "" {
		return nil
	}
	if m.reversi != nil {
		return m.legalReversi()
	}
	var moves []Move
	blocked := make(map[Cell]bool)
	for _, wall := range m.Rules.Walls {
		blocked[wall] = true
	}
	for _, piece := range p.Pieces {
		blocked[piece.Cell] = true
	}
	for _, piece := range p.Pieces {
		if piece.Seat != p.Seat {
			continue
		}
		visited := map[Cell]bool{piece.Cell: true}
		frontier := []Cell{piece.Cell}
		for step := 0; step < piece.Steps; step++ {
			var next []Cell
			for _, cell := range frontier {
				for _, offset := range []Cell{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
					to := Cell{cell.X + offset.X, cell.Y + offset.Y}
					if !m.Rules.contains(to) || blocked[to] || visited[to] {
						continue
					}
					visited[to] = true
					next = append(next, to)
					moves = append(moves, Move{Piece: piece.ID, To: to, Points: m.pointValue(to)})
				}
			}
			frontier = next
		}
	}
	if len(moves) == 0 {
		return []Move{{}}
	}
	return moves
}

func (m *Match) pointValue(cell Cell) int {
	for _, point := range m.Position.Points {
		if point.Cell == cell {
			return point.Value
		}
	}
	return 0
}

func (m *Match) play(seat, turn int, piece string, to Cell, now time.Time) error {
	m.expire(now)
	p := &m.Position
	if p.Reason != "" {
		return fmt.Errorf("match ended: %s", p.Reason)
	}
	if p.Seat == 0 || p.Seat != seat || turn != p.Turn {
		return errors.New("that is not your current turn; read the current position")
	}
	for _, move := range m.legal() {
		if move.Piece == piece && move.To == to {
			m.commit(move, now)
			m.expire(now)
			return nil
		}
	}
	action := m.actionOf(Move{Piece: piece, To: to})
	reason := m.check(seat, action)
	if reason == nil {
		reason = errPiece
	}
	m.refused.refuse(action, reason)
	return errors.New("move not legal; choose from legal_moves")
}

func (m *Match) commit(move Move, now time.Time) {
	p := &m.Position
	seat := p.Seat
	remaining := p.Deadline.Sub(now)
	p.Clocks[seat-1] = remaining.Milliseconds()
	if m.reversi != nil {
		m.commitReversi(move, now)
		return
	}
	for i := range p.Pieces {
		if p.Pieces[i].ID == move.Piece {
			p.Pieces[i].Cell = move.To
			break
		}
	}
	if move.Points > 0 {
		p.Scores[seat-1] += move.Points
		p.Points = slices.DeleteFunc(p.Points, func(point Point) bool { return point.Cell == move.To })
	}
	if p.Turn >= m.Rules.TurnLimit || len(p.Points) == 0 {
		winner := 0
		switch {
		case p.Scores[0] > p.Scores[1]:
			winner = 1
		case p.Scores[1] > p.Scores[0]:
			winner = 2
		}
		m.finish("score", winner)
	} else {
		p.Turn++
		p.Seat = 3 - seat
		p.Deadline = now.Add(time.Duration(p.Clocks[p.Seat-1]) * time.Millisecond)
	}
	m.record(now, seat, &move)
}

type Strategy struct {
	Name   string   `json:"name"`
	Prefer []string `json:"prefer"`
}

func (s Strategy) validate() error {
	if len(s.Name) == 0 || len(s.Name) > 80 || len(s.Prefer) == 0 || len(s.Prefer) > 4 {
		return errors.New("provide a short name and one to four priorities")
	}
	for _, priority := range s.Prefer {
		switch priority {
		case "score", "nearest_point", "center", "edge":
		default:
			return fmt.Errorf("unknown priority %q", priority)
		}
	}
	return nil
}

func (m *Match) choose(s Strategy) Move {
	moves := m.legal()
	slices.SortStableFunc(moves, func(a, b Move) int {
		for _, priority := range s.Prefer {
			if delta := m.preference(b, priority) - m.preference(a, priority); delta != 0 {
				return delta
			}
		}
		return 0
	})
	return moves[0]
}

func (m *Match) preference(move Move, priority string) int {
	switch priority {
	case "score":
		return move.Points + move.Flips
	case "nearest_point":
		best := m.Rules.Width + m.Rules.Height
		for _, p := range m.Position.Points {
			best = min(best, distance(move.To, p.Cell))
		}
		return -best
	case "center":
		return -distance(Cell{2 * move.To.X, 2 * move.To.Y}, Cell{m.Rules.Width + 1, m.Rules.Height + 1})
	case "edge":
		return -min(move.To.X-1, move.To.Y-1, m.Rules.Width-move.To.X, m.Rules.Height-move.To.Y)
	}
	return 0
}

func distance(a, b Cell) int {
	return max(a.X-b.X, b.X-a.X) + max(a.Y-b.Y, b.Y-a.Y)
}
