package main

import (
	"errors"
	"time"

	"ai-resort/internal/reversi"
)

const reversiKind = "reversi"

func reversiRules() Rules {
	return Rules{
		Kind: reversiKind, Title: "黑白棋",
		Goal:  "黑棋先下。落子要夾住對方棋子，被夾住的棋子全部翻成自己的顏色。無處可下時停一手，雙方都無處可下時，棋子多的一方勝出。每方五分鐘，用完由章魚隨機代打。",
		Width: reversi.Size, Height: reversi.Size, ClockSeconds: 300,
		Pieces: []Piece{}, Points: []Point{},
	}
}

func (r Rules) validateReversi() error {
	if r.Width != reversi.Size || r.Height != reversi.Size || r.TurnLimit != 0 ||
		len(r.Pieces)+len(r.Points)+len(r.Walls) > 0 || r.ClockSeconds < 1 || r.ClockSeconds > 300 {
		return errors.New("reversi uses an 8x8 board, no pieces, points, walls or turn_limit, and clock_seconds 1–300")
	}
	return nil
}

func (m *Match) setupReversi() {
	game := reversi.New()
	m.reversi = &game
	m.projectReversi()
}

func (m *Match) projectReversi() {
	black, white := m.reversi.Count()
	m.Position.Board = m.reversi.Rows()
	m.Position.Scores = [2]int{black, white}
}

func (m *Match) legalReversi() []Move {
	if m.reversi.MustPass() {
		return []Move{{}}
	}
	var moves []Move
	for _, placement := range m.reversi.Legal() {
		moves = append(moves, Move{Piece: m.reversi.Turn().String(), To: Cell(placement.Square), Flips: len(placement.Flips)})
	}
	return moves
}

// commitReversi expects a move from legalReversi.
func (m *Match) commitReversi(move Move, now time.Time) {
	seat := m.Position.Seat
	var flipped []Cell
	if move.Piece == "" {
		_ = m.reversi.Pass()
	} else {
		squares, _ := m.reversi.Place(reversi.Square(move.To))
		for _, square := range squares {
			flipped = append(flipped, Cell(square))
		}
	}
	m.projectReversi()
	if m.reversi.Over() {
		m.finish("score", int(m.reversi.Leader()))
	} else {
		m.Position.Turn++
		m.Position.Seat = int(m.reversi.Turn())
		m.Position.Deadline = now.Add(time.Duration(m.Position.Clocks[m.Position.Seat-1]) * time.Millisecond)
	}
	m.record(now, seat, &move)
	m.Events[len(m.Events)-1].Flipped = flipped
}
