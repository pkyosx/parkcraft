// Package armies holds the rules of a battle between two teams of five captains
// with ten characters each. Everything that happens at once is worked out
// without an order among characters, so mirrored play has a mirrored result.
package armies

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

const (
	Seats    = 10
	TeamSize = 5
	// Squads of SquadSize characters are bought, Picks of them by each captain.
	SquadSize = 5
	Picks     = 2
	Units     = SquadSize * Picks
	Width     = 23
	Height    = 15
	Rounds    = 30
	Coins     = 10
	// Stock is how many squads of each kind both teams share.
	Stock      = 4
	FlagReach  = 1
	MaxSignal  = 999
	PopPoints  = 1
	FlagPoints = 1
	// The last Finale rounds count flags FinaleFactor times, which keeps the
	// battle open for the side that is behind.
	Finale       = 10
	FinaleFactor = 3
)

type Cell struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func (c Cell) inside() bool { return c.X >= 1 && c.X <= Width && c.Y >= 1 && c.Y <= Height }

func (c Cell) Distance(o Cell) int { return abs(c.X-o.X) + abs(c.Y-o.Y) }

func abs(n int) int { return max(n, -n) }

// Layouts is how many ways there are to place the flags. They always stand in
// the middle column, so that no side is closer.
const Layouts = 27

func Layout(n int) [3]Cell {
	return [3]Cell{{12, 2 + n%3}, {12, 7 + n/3%3}, {12, 12 + n/9%3}}
}

type Kind struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
	HP    int    `json:"hp"`
	Power int    `json:"power"`
	Move  int    `json:"move"`
	Range int    `json:"range"`
	Heal  int    `json:"heal"`
	// Endless kinds never run out, so that a captain can always spend the rest.
	Endless bool `json:"endless,omitempty"`
}

var Kinds = []Kind{
	{ID: "shark", Name: "鯊魚", Price: 7, HP: 11, Power: 4, Move: 2, Range: 1},
	{ID: "star", Name: "海星", Price: 6, HP: 5, Power: 1, Move: 2, Range: 2, Heal: 2},
	{ID: "shrimp", Name: "水槍蝦", Price: 5, HP: 5, Power: 2, Move: 1, Range: 3},
	{ID: "puffer", Name: "河豚", Price: 4, HP: 14, Power: 3, Move: 2, Range: 1},
	{ID: "flyfish", Name: "飛魚", Price: 3, HP: 7, Power: 2, Move: 3, Range: 1, Endless: true},
}

func KindOf(id string) (Kind, bool) {
	at := slices.IndexFunc(Kinds, func(k Kind) bool { return k.ID == id })
	if at < 0 {
		return Kind{}, false
	}
	return Kinds[at], true
}

var cheapest = slices.MinFunc(Kinds, func(a, b Kind) int { return a.Price - b.Price }).Price

// Unit is a character. Its number counts within its captain's ten, from 1.
type Unit struct {
	Seat   int    `json:"seat"`
	Number int    `json:"unit"`
	Kind   string `json:"kind"`
	Cell
	HP int `json:"hp"`
}

type Order struct {
	Unit int `json:"unit"`
	Cell
}

// Team is 1 on the left and 2 on the right.
func Team(seat int) int { return (seat-1)/TeamSize + 1 }

// Turns is the order of picking. Both teams get the same sum of places.
var Turns = func() []int {
	first := []int{1, 6, 7, 2, 3, 8, 9, 4, 5, 10}
	second := slices.Clone(first)
	slices.Reverse(second)
	return append(first, second...)
}()

type Pick struct {
	Seat int    `json:"seat"`
	Kind string `json:"kind"`
}

type Hit struct {
	From int `json:"from"`
	To   int `json:"to"`
	// Amount is negative for healing.
	Amount int `json:"amount"`
}

type Round struct {
	Number int `json:"number"`
	// Bounced lists characters that wanted to move and could not.
	Bounced []int `json:"bounced"`
	Hits    []Hit `json:"hits"`
	Popped  []int `json:"popped"`
	// Holders names the team at each flag, 0 for none.
	Holders [3]int `json:"holders"`
	Gained  [2]int `json:"gained"`
}

type Battle struct {
	Flags  [3]Cell
	Picked []Pick
	// Units keeps popped characters, with no HP left. ID is the index plus 1.
	Units  []Unit
	Round  int
	Points [2]int
	Popped [2]int
	Over   bool
	// Winner is 0 for a draw.
	Winner int

	orders   [Seats][]Order
	answered [Seats]bool
	// said holds what captains signal this round, heard what they did last round.
	said, heard [Seats]int
}

func New(layout int) *Battle { return &Battle{Flags: Layout(layout % Layouts)} }

func (b *Battle) Clone() *Battle {
	c := *b
	c.Picked, c.Units = slices.Clone(b.Picked), slices.Clone(b.Units)
	return &c
}

func (b *Battle) Drafting() bool { return len(b.Picked) < len(Turns) }

// Awaits tells whether the seat has something to decide now.
func (b *Battle) Awaits(seat int) bool {
	switch {
	case b.Over || seat < 1 || seat > Seats:
		return false
	case b.Drafting():
		return Turns[len(b.Picked)] == seat
	}
	return !b.answered[seat-1] && b.alive(seat)
}

// Seat is the first seat to act, 0 when the battle is over.
func (b *Battle) Seat() int {
	for seat := 1; seat <= Seats; seat++ {
		if b.Awaits(seat) {
			return seat
		}
	}
	return 0
}

func (b *Battle) alive(seat int) bool {
	return slices.ContainsFunc(b.Units, func(u Unit) bool { return u.Seat == seat && u.HP > 0 })
}

func (b *Battle) CoinsLeft(seat int) int {
	left := Coins
	for _, p := range b.Picked {
		if p.Seat == seat {
			kind, _ := KindOf(p.Kind)
			left -= kind.Price
		}
	}
	return left
}

// Left is how many squads of a kind can still be bought, -1 for no limit.
func (b *Battle) Left(kind Kind) int {
	if kind.Endless {
		return -1
	}
	left := Stock
	for _, p := range b.Picked {
		if p.Kind == kind.ID {
			left--
		}
	}
	return left
}

func (b *Battle) CheckPick(seat int, id string) error {
	if !b.Drafting() || !b.Awaits(seat) {
		return errors.New("還沒輪到這個座位搶角色")
	}
	kind, known := KindOf(id)
	if !known {
		return errors.New("沒有這種角色")
	}
	if b.Left(kind) == 0 {
		return errors.New("這種角色已經被搶光了")
	}
	keep := cheapest
	if slices.ContainsFunc(b.Picked, func(p Pick) bool { return p.Seat == seat }) {
		keep = 0
	}
	if b.CoinsLeft(seat)-kind.Price < keep {
		return errors.New("貝殼不夠")
	}
	return nil
}

func (b *Battle) Choices(seat int) []string {
	var list []string
	for _, kind := range Kinds {
		if b.CheckPick(seat, kind.ID) == nil {
			list = append(list, kind.ID)
		}
	}
	return list
}

func (b *Battle) Pick(seat int, id string) error {
	if err := b.CheckPick(seat, id); err != nil {
		return err
	}
	b.Picked = append(b.Picked, Pick{seat, id})
	if !b.Drafting() {
		b.deploy()
	}
	return nil
}

// deploy gives each captain three rows, the first squad in front.
func (b *Battle) deploy() {
	squads := map[int][]string{}
	for _, p := range b.Picked {
		squads[p.Seat] = append(squads[p.Seat], p.Kind)
	}
	for seat := 1; seat <= Seats; seat++ {
		top := (seat-1)%TeamSize*3 + 1
		for i := range Units {
			kind, _ := KindOf(squads[seat][i/SquadSize])
			// Three in the front column of a squad and two behind them.
			column, row := 4-2*(i/SquadSize), i%SquadSize
			if row >= 3 {
				column, row = column-1, (row-3)*2
			}
			cell := Cell{column, top + row}
			if Team(seat) == 2 {
				cell.X = Width + 1 - cell.X
			}
			b.Units = append(b.Units, Unit{Seat: seat, Number: i + 1, Kind: kind.ID, Cell: cell, HP: kind.HP})
		}
	}
	b.Round = 1
}

// Reach lists the cells a character may be sent to, its own first.
func (b *Battle) Reach(u Unit) []Cell {
	kind, _ := KindOf(u.Kind)
	list := []Cell{u.Cell}
	for y := u.Y - kind.Move; y <= u.Y+kind.Move; y++ {
		for x := u.X - kind.Move; x <= u.X+kind.Move; x++ {
			if c := (Cell{x, y}); c != u.Cell && c.inside() && c.Distance(u.Cell) <= kind.Move {
				list = append(list, c)
			}
		}
	}
	return list
}

func (b *Battle) CheckOrders(seat int, orders []Order, signal int) error {
	if b.Drafting() || !b.Awaits(seat) {
		return errors.New("還沒輪到這個座位移動")
	}
	if signal < 0 || signal > MaxSignal {
		return fmt.Errorf("暗號必須是 0 到 %d 的整數", MaxSignal)
	}
	var given [Units + 1]bool
	for _, o := range orders {
		if o.Unit < 1 || o.Unit > Units {
			return errors.New("角色編號必須是 1 到 10")
		}
		if given[o.Unit] {
			return fmt.Errorf("%d 號重複下令", o.Unit)
		}
		given[o.Unit] = true
		u := b.Units[(seat-1)*Units+o.Unit-1]
		kind, _ := KindOf(u.Kind)
		switch {
		case u.HP <= 0:
			return fmt.Errorf("%d 號已經變成泡泡", o.Unit)
		case !o.inside():
			return fmt.Errorf("%d 號不能走出場地", o.Unit)
		case o.Distance(u.Cell) > kind.Move:
			return fmt.Errorf("%d 號走不到這麼遠", o.Unit)
		}
	}
	return nil
}

// Command takes the orders of one captain. The round is played once everybody
// has answered, and nil is returned until then.
func (b *Battle) Command(seat int, orders []Order, signal int) (*Round, error) {
	if err := b.CheckOrders(seat, orders, signal); err != nil {
		return nil, err
	}
	b.orders[seat-1], b.answered[seat-1], b.said[seat-1] = slices.Clone(orders), true, signal
	if b.Seat() != 0 {
		return nil, nil
	}
	return b.play(), nil
}

// Heard is what each teammate signalled last round, by place in the team.
func (b *Battle) Heard(seat int) [TeamSize]int {
	first := (Team(seat) - 1) * TeamSize
	return [TeamSize]int(b.heard[first : first+TeamSize])
}

func (b *Battle) play() *Round {
	r := &Round{Number: b.Round, Bounced: []int{}, Hits: []Hit{}, Popped: []int{}}
	b.move(r)
	b.fight(r)
	b.score(r)
	b.orders, b.answered, b.heard, b.said = [Seats][]Order{}, [Seats]bool{}, b.said, [Seats]int{}
	b.finish()
	return r
}

// move lets everybody go at once. A move fails if somebody else wants the cell,
// if whoever is there does not leave, or if two opponents would change places.
// A failed move can block others, so this goes on until nothing changes; the
// order in which failures are found does not matter.
func (b *Battle) move(r *Round) {
	goal := make([]Cell, len(b.Units))
	at := map[Cell]int{}
	for i, u := range b.Units {
		goal[i] = u.Cell
		if u.HP > 0 {
			at[u.Cell] = i
		}
	}
	for seat, orders := range b.orders {
		for _, o := range orders {
			goal[seat*Units+o.Unit-1] = o.Cell
		}
	}
	wanted := map[Cell]int{}
	for i, u := range b.Units {
		if u.HP > 0 && goal[i] != u.Cell {
			wanted[goal[i]]++
		}
	}
	stuck := make([]bool, len(b.Units))
	for changed := true; changed; {
		changed = false
		for i, u := range b.Units {
			if u.HP <= 0 || stuck[i] || goal[i] == u.Cell {
				continue
			}
			j, taken := at[goal[i]]
			stays := taken && (stuck[j] || goal[j] == b.Units[j].Cell)
			swaps := taken && goal[j] == u.Cell && Team(b.Units[j].Seat) != Team(u.Seat)
			if wanted[goal[i]] > 1 || stays || swaps {
				stuck[i], changed = true, true
			}
		}
	}
	for i := range b.Units {
		if stuck[i] {
			r.Bounced = append(r.Bounced, i+1)
		} else {
			b.Units[i].Cell = goal[i]
		}
	}
}

// fight lets everybody help or hit one other character at once.
func (b *Battle) fight(r *Round) {
	change := make([]int, len(b.Units))
	for i, u := range b.Units {
		if u.HP <= 0 {
			continue
		}
		kind, _ := KindOf(u.Kind)
		target, amount := -1, kind.Power
		if kind.Heal > 0 {
			target = b.target(i, kind, true)
		}
		if target >= 0 {
			amount = -kind.Heal
		} else {
			target = b.target(i, kind, false)
		}
		if target >= 0 {
			change[target] -= amount
			r.Hits = append(r.Hits, Hit{i + 1, target + 1, amount})
		}
	}
	for i := range b.Units {
		u := &b.Units[i]
		if u.HP <= 0 {
			continue
		}
		kind, _ := KindOf(u.Kind)
		if u.HP = min(u.HP+change[i], kind.HP); u.HP <= 0 {
			u.HP = 0
			r.Popped = append(r.Popped, i+1)
			b.Popped[Team(u.Seat)-1]++
			r.Gained[2-Team(u.Seat)] += PopPoints
		}
	}
}

// target is the most hurt teammate for healing and otherwise the opponent with
// the least HP. Ties go to the nearest, then to the lowest number in the team,
// which is the same on both sides.
func (b *Battle) target(i int, kind Kind, healing bool) int {
	u := b.Units[i]
	best, key := -1, [3]int{}
	for j, other := range b.Units {
		if j == i || other.HP <= 0 || (Team(other.Seat) == Team(u.Seat)) != healing || u.Distance(other.Cell) > kind.Range {
			continue
		}
		worth := other.HP
		if healing {
			full, _ := KindOf(other.Kind)
			if worth = other.HP - full.HP; worth == 0 {
				continue
			}
		}
		now := [3]int{worth, u.Distance(other.Cell), j % (TeamSize * Units)}
		if best < 0 || slices.Compare(now[:], key[:]) < 0 {
			best, key = j, now
		}
	}
	return best
}

// FlagWorth is what holding one flag at the end of a round brings.
func FlagWorth(round int) int {
	if round > Rounds-Finale {
		return FlagPoints * FinaleFactor
	}
	return FlagPoints
}

func (b *Battle) score(r *Round) {
	r.Holders = b.Holders()
	worth := FlagWorth(b.Round)
	for _, team := range r.Holders {
		if team > 0 {
			r.Gained[team-1] += worth
		}
	}
	for team := range b.Points {
		b.Points[team] += r.Gained[team]
	}
}

// Holders are the teams with more characters on and right around each flag.
func (b *Battle) Holders() (list [3]int) {
	for i, flag := range b.Flags {
		var count [3]int
		for _, u := range b.Units {
			if u.HP > 0 && max(abs(u.X-flag.X), abs(u.Y-flag.Y)) <= FlagReach {
				count[Team(u.Seat)]++
			}
		}
		switch cmp.Compare(count[1], count[2]) {
		case 1:
			list[i] = 1
		case -1:
			list[i] = 2
		}
	}
	return list
}

func (b *Battle) finish() {
	left, right := b.Popped[0] < TeamSize*Units, b.Popped[1] < TeamSize*Units
	switch {
	case left && right && b.Round < Rounds:
		b.Round++
		return
	case left && !right:
		b.Winner = 1
	case right && !left:
		b.Winner = 2
	case b.Points[0] > b.Points[1]:
		b.Winner = 1
	case b.Points[1] > b.Points[0]:
		b.Winner = 2
	}
	b.Over = true
}
