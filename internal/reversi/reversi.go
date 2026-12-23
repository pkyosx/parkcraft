// Package reversi implements the rules of 8x8 Reversi without clocks, players or transport.
package reversi

import (
	"errors"
	"fmt"
)

const Size = 8

type Side int8

const (
	None Side = iota
	Black
	White
)

func (s Side) Other() Side {
	switch s {
	case Black:
		return White
	case White:
		return Black
	}
	return None
}

func (s Side) String() string {
	return [...]string{"none", "black", "white"}[s]
}

// Square is 1-based from the top left, so {4, 3} is d3.
type Square struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func (s Square) String() string {
	return fmt.Sprintf("%c%d", 'a'+s.X-1, s.Y)
}

func (s Square) inBounds() bool {
	return s.X >= 1 && s.X <= Size && s.Y >= 1 && s.Y <= Size
}

type Placement struct {
	Square Square
	Flips  []Square
}

// Game is a value: assigning it copies the whole position.
type Game struct {
	board [Size][Size]Side
	turn  Side
}

func New() Game {
	g := Game{turn: Black}
	g.set(Square{4, 4}, White)
	g.set(Square{5, 5}, White)
	g.set(Square{5, 4}, Black)
	g.set(Square{4, 5}, Black)
	return g
}

// Parse reads rows in the format returned by Rows.
func Parse(rows []string, turn Side) (Game, error) {
	if turn != Black && turn != White {
		return Game{}, errors.New("turn must be black or white")
	}
	if len(rows) != Size {
		return Game{}, errors.New("a board has eight rows")
	}
	g := Game{turn: turn}
	for y, row := range rows {
		if len(row) != Size {
			return Game{}, errors.New("a row has eight squares")
		}
		for x := range Size {
			switch row[x] {
			case '.':
			case 'B':
				g.board[y][x] = Black
			case 'W':
				g.board[y][x] = White
			default:
				return Game{}, fmt.Errorf("unknown square %q", row[x])
			}
		}
	}
	g.settle()
	return g, nil
}

// Rows lists the board from top to bottom: B black, W white, . empty.
func (g Game) Rows() []string {
	rows := make([]string, Size)
	for y, line := range g.board {
		row := make([]byte, Size)
		for x, side := range line {
			row[x] = ".BW"[side]
		}
		rows[y] = string(row)
	}
	return rows
}

// Turn is None once neither side can place a disc.
func (g Game) Turn() Side { return g.turn }

func (g Game) Over() bool { return g.turn == None }

func (g Game) Count() (black, white int) {
	for _, line := range g.board {
		for _, side := range line {
			switch side {
			case Black:
				black++
			case White:
				white++
			}
		}
	}
	return black, white
}

// Leader is None when the disc counts are equal.
func (g Game) Leader() Side {
	black, white := g.Count()
	switch {
	case black > white:
		return Black
	case white > black:
		return White
	}
	return None
}

// Legal is empty when the side to move must pass or the game is over.
func (g Game) Legal() []Placement {
	return g.placements(g.turn)
}

func (g Game) MustPass() bool {
	return !g.Over() && len(g.Legal()) == 0
}

func (g *Game) Place(square Square) ([]Square, error) {
	if g.Over() {
		return nil, errors.New("the game is over")
	}
	flips := g.flips(square, g.turn)
	if len(flips) == 0 {
		return nil, fmt.Errorf("%s cannot place a disc at (%d,%d)", g.turn, square.X, square.Y)
	}
	g.set(square, g.turn)
	for _, flipped := range flips {
		g.set(flipped, g.turn)
	}
	g.turn = g.turn.Other()
	g.settle()
	return flips, nil
}

func (g *Game) Pass() error {
	if !g.MustPass() {
		return errors.New("passing is only allowed without a legal placement")
	}
	g.turn = g.turn.Other()
	return nil
}

func (g *Game) settle() {
	if len(g.placements(Black)) == 0 && len(g.placements(White)) == 0 {
		g.turn = None
	}
}

func (g Game) at(s Square) Side { return g.board[s.Y-1][s.X-1] }

func (g *Game) set(s Square, side Side) { g.board[s.Y-1][s.X-1] = side }

func (g Game) placements(side Side) []Placement {
	if side == None {
		return nil
	}
	var result []Placement
	for y := 1; y <= Size; y++ {
		for x := 1; x <= Size; x++ {
			square := Square{x, y}
			if flips := g.flips(square, side); len(flips) > 0 {
				result = append(result, Placement{Square: square, Flips: flips})
			}
		}
	}
	return result
}

func (g Game) flips(square Square, side Side) []Square {
	if !square.inBounds() || g.at(square) != None {
		return nil
	}
	var result []Square
	for _, d := range [...]Square{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}} {
		var line []Square
		next := Square{square.X + d.X, square.Y + d.Y}
		for next.inBounds() && g.at(next) == side.Other() {
			line = append(line, next)
			next = Square{next.X + d.X, next.Y + d.Y}
		}
		if len(line) > 0 && next.inBounds() && g.at(next) == side {
			result = append(result, line...)
		}
	}
	return result
}
