// Package football plays five-a-side matches between two teams of orders. It
// counts in whole centimetres and tenths of a second, so that a match is the
// same on every machine.
package football

import (
	"errors"
	"fmt"
	"slices"
)

const (
	Teams   = 2
	Players = 5
	// Keeper is the shirt number of the goalkeeper.
	Keeper = 1

	TicksPerSecond = 10
	TicksPerTurn   = 5
	TurnsPerHalf   = 180
	Turns          = 2 * TurnsPerHalf

	HalfLength = 2800
	HalfWidth  = 1800
	GoalHalf   = 330
	BoxLength  = 650
	BoxHalf    = 800
	// GoalDepth is how far the ball rolls into the net.
	GoalDepth = 160

	FullStamina = 1000
)

// Kinds of orders.
const (
	Stay   = "stay"
	Run    = "run"
	Sprint = "sprint"
	Pass   = "pass"
	Kick   = "kick"
	Lob    = "lob"
	Shoot  = "shoot"
	Tackle = "tackle"
)

// Order tells one player what to do for the next turn. Coordinates are seen from
// the player's own team, which always attacks towards positive x.
type Order struct {
	Do   string
	X, Y int
	To   int
}

// Poses, as they are shown.
const (
	Up = iota
	Sliding
	Tumbled
	Whiffed
	Diving
)

type body struct {
	x, y, vx, vy int
	// fx and fy point where the player faces, about 100 long.
	fx, fy  int
	stamina int
	pose    int
	// still is how long the pose lasts, calm how long the player cannot touch the ball.
	still, calm int
	order       Order
	kicked      bool
}

type ball struct {
	x, y, vx, vy int
	// air is how long the ball flies over everybody, flight how long it does in all.
	air, flight int
	holder      int
	held        int
	last, prior int
	// shot is the team whose attempt is under way, plus one.
	shot int
}

const nobody = -1

// Incident is something worth telling. Player and Other count from 0 to 9; the
// first five belong to the first team.
type Incident struct {
	Tick   int    `json:"tick"`
	Type   string `json:"type"`
	Player int    `json:"player"`
	Other  int    `json:"other"`
}

// Types of incidents.
const (
	Kickoff   = "kickoff"
	Passed    = "pass"
	Received  = "receive"
	Shot      = "shot"
	Saved     = "save"
	Post      = "post"
	Stolen    = "steal"
	Tackled   = "tackle"
	Missed    = "tackle_miss"
	Bump      = "bump"
	Whiff     = "whiff"
	Goal      = "goal"
	OwnGoal   = "own_goal"
	EmptyGoal = "empty_goal"
	HalfTime  = "half_time"
	FullTime  = "full_time"
)

// Frame is one tick as it is shown: ball x, y, height and holder, then x, y and
// pose of every player.
type Frame [4 + 3*Teams*Players]int

type Game struct {
	seed [2]uint64
	// mirrored plays the same match with the teams in each other's place. Only
	// the test for fairness uses it.
	mirrored  bool
	tick      int
	bodies    [Teams * Players]body
	ball      ball
	score     [Teams]int
	frames    []Frame
	incidents []Incident
	// order is the lineup of the current tick.
	order []int
	// fresh marks a kick-off that has not been told yet.
	fresh bool
}

func New(seed [2]uint64) *Game {
	g := &Game{seed: seed}
	g.kickoff(g.opener())
	return g
}

func (g *Game) Clone() *Game {
	c := *g
	return &c
}

func (g *Game) Done() bool        { return g.tick >= Turns*TicksPerTurn }
func (g *Game) Turn() int         { return g.tick / TicksPerTurn }
func (g *Game) Score() [Teams]int { return g.score }
func (g *Game) Frames() []Frame   { return g.frames }

// Still is the pitch as it is now.
func (g *Game) Still() Frame { return g.frame() }

func (g *Game) Incidents() []Incident  { return g.incidents }
func teamOf(p int) int                 { return p / Players }
func side(team int) int                { return 1 - 2*team }
func (g *Game) canonical(team int) int { return team ^ flag(g.mirrored) }

func flag(b bool) int {
	if b {
		return 1
	}
	return 0
}

// roll is a number from 0 to n-1. It depends on who rolls for what and when, but
// not on the order in which players are looked at.
func (g *Game) roll(n int, label string, team, number int) int {
	h := g.seed[0]
	mix := func(v uint64) {
		h += v + 0x9e3779b97f4a7c15
		h = (h ^ h>>30) * 0xbf58476d1ce4e5b9
		h = (h ^ h>>27) * 0x94d049bb133111eb
		h ^= h >> 31
	}
	mix(g.seed[1])
	mix(uint64(g.tick))
	for _, c := range []byte(label) {
		mix(uint64(c))
	}
	mix(uint64(g.canonical(team)))
	mix(uint64(number))
	return int(h % uint64(n))
}

// spread is a number from -n to n, more often near 0.
func (g *Game) spread(n int, label string, p int) int {
	if n <= 0 {
		return 0
	}
	team, number := teamOf(p), p%Players
	return g.roll(n+1, label+"+", team, number) - g.roll(n+1, label+"-", team, number)
}

// jolt is a spread along an axis of the pitch.
func (g *Game) jolt(n int, label string, p int) int {
	return side(teamOf(p)) * g.spread(n, label, p)
}

// lineup is the order in which players are looked at in this tick. It is drawn
// anew every time, so that no shirt number and no team is always first.
func (g *Game) lineup() []int {
	list := make([]int, len(g.bodies))
	for p := range list {
		list[p] = p
	}
	slices.SortFunc(list, func(p, q int) int {
		return g.roll(1<<40, "lineup", teamOf(p), p%Players) - g.roll(1<<40, "lineup", teamOf(q), q%Players)
	})
	return list
}

func (g *Game) chance(percent int, label string, p int) bool {
	return g.roll(100, label, teamOf(p), p%Players) < percent
}

func (g *Game) opener() int { return g.canonical(g.roll(2, "opener", g.canonical(0), 0)) }

// Home is where players stand at a kick-off, seen from their own team.
var Home = [Players][2]int{{-2650, 0}, {-1600, -350}, {-1600, 350}, {-600, -900}, {-600, 900}}

func (g *Game) kickoff(team int) {
	for p := range g.bodies {
		s, home := side(teamOf(p)), Home[p%Players]
		b := body{x: s * home[0], y: s * home[1], fx: s * 100, stamina: max(g.bodies[p].stamina, FullStamina*7/10), order: Order{Do: Stay}}
		if g.tick == 0 || g.tick == Turns*TicksPerTurn/2 {
			b.stamina = FullStamina
		}
		g.bodies[p] = b
	}
	taker := team*Players + Players - 1
	g.bodies[taker].x, g.bodies[taker].y = -side(team)*60, 0
	g.ball = ball{holder: taker, last: taker, prior: nobody}
	g.carry()
	g.fresh = true
}

func (g *Game) tell(kind string, player, other int) {
	g.incidents = append(g.incidents, Incident{g.tick % TicksPerTurn, kind, player, other})
}

func Check(orders []Order) error {
	if len(orders) != Players {
		return fmt.Errorf("要給 %d 位球員各一個指令", Players)
	}
	for i, o := range orders {
		switch o.Do {
		case Stay, Tackle:
		case Run, Sprint, Kick, Lob:
			if abs(o.X) > HalfLength || abs(o.Y) > HalfWidth {
				return fmt.Errorf("%d 號的目標在球場外", i+1)
			}
		case Pass:
			if o.To < 1 || o.To > Players || o.To == i+1 {
				return fmt.Errorf("%d 號要傳給另一位隊友", i+1)
			}
		case Shoot:
			if abs(o.Y) > GoalHalf {
				return fmt.Errorf("%d 號瞄準的位置在球門外", i+1)
			}
		default:
			return fmt.Errorf("%d 號的指令不存在", i+1)
		}
	}
	return nil
}

var ErrOver = errors.New("比賽已經結束")

// Advance plays one turn with the orders of both teams.
func (g *Game) Advance(orders [Teams][]Order) error {
	if g.Done() {
		return ErrOver
	}
	for team := range orders {
		if err := Check(orders[team]); err != nil {
			return err
		}
	}
	g.frames, g.incidents = nil, nil
	if g.fresh {
		g.tell(Kickoff, g.ball.holder, nobody)
		g.fresh = false
	}
	for team := range orders {
		for i, o := range orders[team] {
			b := &g.bodies[team*Players+i]
			o.X, o.Y = side(team)*o.X, side(team)*o.Y
			b.order, b.kicked = o, false
		}
	}
	for range TicksPerTurn {
		scorer := g.step()
		g.frames = append(g.frames, g.frame())
		g.tick++
		if scorer >= 0 {
			// The rest of the turn is not played, so that nobody starts with
			// orders from before the goal.
			for g.tick%TicksPerTurn != 0 {
				g.tick++
			}
			g.kickoff(1 - scorer)
			break
		}
	}
	switch g.tick {
	case Turns * TicksPerTurn / 2:
		g.incidents = append(g.incidents, Incident{TicksPerTurn, HalfTime, nobody, nobody})
		g.kickoff(1 - g.opened())
	case Turns * TicksPerTurn:
		g.incidents = append(g.incidents, Incident{TicksPerTurn, FullTime, nobody, nobody})
	}
	return nil
}

func (g *Game) opened() int {
	now := g.tick
	g.tick = 0
	team := g.opener()
	g.tick = now
	return team
}

func (g *Game) frame() Frame {
	height := 0
	if g.ball.flight > 0 {
		height = 4 * 60 * g.ball.air * (g.ball.flight - g.ball.air) / g.ball.flight
	}
	f := Frame{g.ball.x, g.ball.y, height, g.ball.holder}
	for p, b := range g.bodies {
		f[4+3*p], f[5+3*p], f[6+3*p] = b.x, b.y, b.pose
	}
	return f
}

// step plays one tick and returns the team that scored, or -1.
func (g *Game) step() int {
	g.order = g.lineup()
	g.move()
	g.collide()
	g.tackles()
	g.challenge()
	g.keeperWaits()
	g.kicks()
	if g.ball.holder != nobody {
		g.carry()
		return -1
	}
	return g.roam()
}

const (
	walkSpeed    = 58
	sprintSpeed  = 80
	dribbleSpeed = 60
	slideSpeed   = 105
	acceleration = 16
	reach        = 95
	keeperReach  = 150
	bodyWidth    = 80
)

func (g *Game) move() {
	from := g.bodies
	carrier := g.ball.holder
	for p := range g.bodies {
		b := &g.bodies[p]
		b.calm = max(0, b.calm-1)
		wx, wy := 0, 0
		if b.still > 0 {
			if b.still--; b.pose == Sliding && b.still >= 12 {
				wx, wy = b.vx, b.vy
			} else if b.pose == Diving && b.still >= 6 {
				wx, wy = b.vx, b.vy
			}
			if b.still == 0 {
				b.pose = Up
			}
			b.vx, b.vy = wx, wy
		} else {
			tx, ty, fast := g.target(p, from)
			dx, dy := tx-from[p].x, ty-from[p].y
			speed := walkSpeed
			if fast && b.stamina > 60 {
				speed = sprintSpeed
			}
			if p == carrier {
				speed = min(speed*88/100, dribbleSpeed)
			}
			if d := length(dx, dy); d > speed {
				wx, wy = dx*speed/d, dy*speed/d
			} else {
				wx, wy = dx, dy
			}
			ax, ay := wx-b.vx, wy-b.vy
			if a := length(ax, ay); a > acceleration {
				ax, ay = ax*acceleration/a, ay*acceleration/a
			}
			b.vx, b.vy = b.vx+ax, b.vy+ay
		}
		pace := length(b.vx, b.vy)
		if b.still == 0 && pace > walkSpeed+4 {
			b.stamina = max(0, b.stamina-22)
		} else {
			b.stamina = min(FullStamina, b.stamina+7)
		}
		if pace > 12 {
			b.fx, b.fy = b.vx*100/pace, b.vy*100/pace
		}
		b.x, b.y = clamp(b.x+b.vx, HalfLength-30), clamp(b.y+b.vy, HalfWidth-30)
	}
}

// target is where a player runs to. Those who shall kick without having the ball
// go and meet it.
func (g *Game) target(p int, from [Teams * Players]body) (x, y int, fast bool) {
	b, o := from[p], from[p].order
	switch o.Do {
	case Run:
		return o.X, o.Y, false
	case Sprint:
		return o.X, o.Y, true
	case Pass, Kick, Lob, Shoot, Tackle:
		if g.ball.holder == p || b.kicked {
			return b.x + b.vx/2, b.y + b.vy/2, false
		}
		ahead := min(length(g.ball.x-b.x, g.ball.y-b.y)/80, 8)
		return g.ball.x + g.ball.vx*ahead, g.ball.y + g.ball.vy*ahead, true
	}
	return b.x, b.y, false
}

func (g *Game) fall(p, pose, ticks int) {
	b := &g.bodies[p]
	b.pose, b.still, b.calm = pose, ticks, ticks
	if g.ball.holder == p {
		g.ball.holder = nobody
		g.ball.vx, g.ball.vy = b.vx+g.jolt(45, "drop x", p), b.vy+g.jolt(45, "drop y", p)
	}
}

func (g *Game) collide() {
	from := g.bodies
	for i, p := range g.order {
		for _, q := range g.order[i+1:] {
			a, b := from[p], from[q]
			dx, dy := b.x-a.x, b.y-a.y
			d := length(dx, dy)
			wx, wy := b.vx-a.vx, b.vy-a.vy
			closing := length(wx, wy)
			// Two who run fast can meet and part within one tick.
			met := d < bodyWidth || dx*wx+dy*wy > 0 && (dx-wx)*wx+(dy-wy)*wy < 0 && abs(dx*wy-dy*wx) < bodyWidth*closing
			if !met || a.still > 0 || b.still > 0 {
				continue
			}
			// Both players roll, so that the pair has no order.
			if closing > 105 && g.chance(55, "bump", p) && g.chance(55, "bump", q) {
				g.fall(p, Tumbled, 13)
				g.fall(q, Tumbled, 13)
				g.tell(Bump, p, q)
				continue
			}
			if d >= bodyWidth {
				continue
			}
			if d == 0 {
				dx, dy, d = side(teamOf(p)), 0, 1
			}
			push := (bodyWidth - d + 1) / 2
			for _, one := range []struct{ p, s int }{{p, -1}, {q, 1}} {
				it := &g.bodies[one.p]
				it.x, it.y = clamp(it.x+one.s*dx*push/d, HalfLength-30), clamp(it.y+one.s*dy*push/d, HalfWidth-30)
			}
		}
	}
}

func (g *Game) tackles() {
	holder := g.ball.holder
	for _, p := range g.order {
		b := &g.bodies[p]
		dx, dy := g.ball.x-b.x, g.ball.y-b.y
		d := length(dx, dy)
		switch {
		case b.order.Do == Tackle && b.still == 0 && !b.kicked && d < 330 && holder != p && (holder == nobody || teamOf(holder) != teamOf(p)):
			// The slide goes where the ball is about to be.
			dx, dy = dx+2*g.ball.vx, dy+2*g.ball.vy
			if holder != nobody {
				dx, dy = g.ball.x-b.x+2*g.bodies[holder].vx, g.ball.y-b.y+2*g.bodies[holder].vy
			}
			if d = length(dx, dy); d == 0 {
				dx, d = side(teamOf(p)), 1
			}
			b.vx, b.vy = dx*slideSpeed/d, dy*slideSpeed/d
			b.pose, b.still, b.kicked = Sliding, 16, true
		case b.pose == Sliding && b.still == 11 && b.calm == 0:
			g.tell(Missed, p, holder)
		}
	}
	// Everybody who slides into the holder counts, whoever is looked at first.
	if holder == nobody {
		for _, p := range g.order {
			b := &g.bodies[p]
			if b.pose == Sliding && b.still >= 11 && b.calm == 0 && g.ball.air == 0 && length(g.ball.x-b.x, g.ball.y-b.y) < 110 {
				b.calm = b.still
				g.touch(p)
				g.ball.vx, g.ball.vy = b.vx+g.jolt(30, "poke x", p), b.vy+g.jolt(30, "poke y", p)
			}
		}
		return
	}
	for _, p := range g.order {
		b := &g.bodies[p]
		if b.pose != Sliding || b.still < 11 || b.calm > 0 || length(g.bodies[holder].x-b.x, g.bodies[holder].y-b.y) > 120 {
			continue
		}
		b.calm = b.still
		if g.ball.holder != holder {
			continue
		}
		if g.chance(62, "tackle", p) {
			g.fall(holder, Tumbled, 12)
			g.touch(p)
			g.ball.vx, g.ball.vy = b.vx*3/4+g.jolt(40, "won x", p), b.vy*3/4+g.jolt(40, "won y", p)
			g.tell(Tackled, p, holder)
		} else {
			g.tell(Missed, p, holder)
		}
	}
}

// touch notes who sent the ball where it goes now.
func (g *Game) touch(p int) {
	if g.ball.last != p {
		g.ball.prior, g.ball.last = g.ball.last, p
	}
	g.ball.shot = 0
}

// challenge lets opponents who stand next to the holder take the ball away.
func (g *Game) challenge() {
	holder := g.ball.holder
	if holder == nobody || g.protected(holder) {
		return
	}
	best, luck := nobody, 0
	for _, p := range g.order {
		b := &g.bodies[p]
		if teamOf(p) == teamOf(holder) || b.still > 0 || b.calm > 0 || length(g.ball.x-b.x, g.ball.y-b.y) > reach {
			continue
		}
		if roll := g.roll(1000, "steal", teamOf(p), p%Players); roll < 100 && (best == nobody || roll < luck) {
			best, luck = p, roll
		}
	}
	if best == nobody {
		return
	}
	g.bodies[holder].calm = 6
	g.take(best)
	g.tell(Stolen, best, holder)
}

func inBox(p, x, y int) bool {
	return -side(teamOf(p))*x > HalfLength-BoxLength && abs(y) < BoxHalf
}

// protected keepers hold the ball in their hands.
func (g *Game) protected(p int) bool {
	return p%Players == Keeper-1 && inBox(p, g.bodies[p].x, g.bodies[p].y)
}

func (g *Game) take(p int) {
	g.touch(p)
	g.ball.holder, g.ball.held, g.ball.air, g.ball.flight = p, 0, 0, 0
	g.ball.vx, g.ball.vy = 0, 0
}

// keeperWaits sends the ball away when a keeper keeps it for too long.
func (g *Game) keeperWaits() {
	p := g.ball.holder
	if p == nobody {
		return
	}
	if g.ball.held++; g.ball.held > 3*TicksPerSecond && g.protected(p) {
		b := &g.bodies[p]
		if !b.kicked && b.order.Do != Pass && b.order.Do != Lob && b.order.Do != Kick {
			b.order = Order{Do: Lob, X: side(teamOf(p)) * 300, Y: g.jolt(1100, "punt", p)}
		}
	}
}

func (g *Game) kicks() {
	for _, p := range g.order {
		b := &g.bodies[p]
		if b.still > 0 || b.kicked || b.calm > 0 {
			continue
		}
		switch b.order.Do {
		case Pass, Kick, Lob, Shoot:
		default:
			continue
		}
		if g.ball.holder == p {
			b.kicked = true
			g.kick(p)
			continue
		}
		if g.ball.holder != nobody || g.ball.air > 1 || length(g.ball.x-b.x, g.ball.y-b.y) > reach {
			continue
		}
		b.kicked = true
		// Hitting a rolling ball first time looks great when it works.
		if g.chance(12+length(g.ball.vx, g.ball.vy)/5, "whiff", p) {
			g.fall(p, Whiffed, 10)
			g.tell(Whiff, p, nobody)
			continue
		}
		g.kick(p)
	}
}

const (
	passFrom, passTo = 70, 165
	shotSpeed        = 215
	lobSpeed         = 105
)

func (g *Game) kick(p int) {
	b := &g.bodies[p]
	o := b.order
	x, y := o.X, o.Y
	receiver := nobody
	switch o.Do {
	case Shoot:
		x = side(teamOf(p)) * HalfLength
	case Pass:
		receiver = teamOf(p)*Players + o.To - 1
		mate := g.bodies[receiver]
		ahead := min(length(mate.x-b.x, mate.y-b.y)/120, 9)
		x, y = clamp(mate.x+mate.vx*ahead, HalfLength-60), clamp(mate.y+mate.vy*ahead, HalfWidth-60)
	}
	g.touch(p)
	g.ball.holder, g.ball.air, g.ball.flight = nobody, 0, 0
	b.calm = 5
	dx, dy := x-g.ball.x, y-g.ball.y
	d := max(length(dx, dy), 1)
	b.fx, b.fy = dx*100/d, dy*100/d
	// Kicks go astray with distance, pace and opponents nearby.
	error := 45 + length(b.vx, b.vy)/2 + 35*g.pressure(p)
	speed := 0
	switch o.Do {
	case Shoot:
		speed = shotSpeed - g.roll(35, "power", teamOf(p), p%Players)
		error += 100
		g.ball.shot = teamOf(p) + 1
		g.tell(Shot, p, nobody)
	case Lob:
		speed = lobSpeed
		error += 20
		g.ball.air = max(d/lobSpeed, 3)
		g.ball.flight = g.ball.air
		speed = d / g.ball.air
		g.tell(Passed, p, nobody)
	default:
		speed = min(max(d/25+48, passFrom), passTo)
		g.tell(Passed, p, receiver)
	}
	miss := g.spread(error, "aim", p)
	g.ball.vx, g.ball.vy = dx*speed/d-dy*speed/d*miss/1000, dy*speed/d+dx*speed/d*miss/1000
}

func (g *Game) pressure(p int) int {
	count := 0
	for q, b := range g.bodies {
		if teamOf(q) != teamOf(p) && b.still == 0 && length(b.x-g.bodies[p].x, b.y-g.bodies[p].y) < 260 {
			count++
		}
	}
	return min(count, 3)
}

func (g *Game) carry() {
	b := g.bodies[g.ball.holder]
	g.ball.x, g.ball.y = clamp(b.x+b.fx*45/100, HalfLength-15), clamp(b.y+b.fy*45/100, HalfWidth-15)
	g.ball.vx, g.ball.vy = b.vx, b.vy
}

const parts = 8

// roam moves a free ball in small parts, so that it cannot jump over anybody.
func (g *Game) roam() int {
	ball := &g.ball
	x, y := ball.x, ball.y
	for part := 1; part <= parts; part++ {
		ball.x, ball.y = x+ball.vx*part/parts, y+ball.vy*part/parts
		if ball.air > 0 {
			ball.x, ball.y = clamp(ball.x, HalfLength-20), clamp(ball.y, HalfWidth-20)
			continue
		}
		if team := g.lines(); team >= 0 {
			return team
		}
		if ball.x != x+ball.vx*part/parts || ball.y != y+ball.vy*part/parts {
			// It bounced; the rest of this tick starts from here.
			x, y = ball.x-ball.vx*part/parts, ball.y-ball.vy*part/parts
		}
		if g.receive() {
			return -1
		}
	}
	if ball.air > 0 {
		if ball.air--; ball.air == 0 {
			ball.flight = 0
			ball.vx, ball.vy = ball.vx*2/5, ball.vy*2/5
		}
		return -1
	}
	ball.vx, ball.vy = ball.vx*24/25, ball.vy*24/25
	return -1
}

// lines keeps the ball on the pitch. There is a fence around it, and the goals
// are the only gaps.
func (g *Game) lines() int {
	ball := &g.ball
	if abs(ball.y) > HalfWidth-15 {
		ball.y = clamp(ball.y, HalfWidth-15)
		ball.vy = -ball.vy * 3 / 5
	}
	if abs(ball.x) <= HalfLength-15 {
		return -1
	}
	if abs(ball.y) < GoalHalf {
		team := flag(ball.x < 0)
		scorer, kind := ball.last, Goal
		if teamOf(scorer) != team {
			kind = OwnGoal
		} else if keeper := g.bodies[(1-team)*Players]; !inBox((1-team)*Players, keeper.x, keeper.y) {
			kind = EmptyGoal
		}
		g.score[team]++
		assist := nobody
		if ball.prior != nobody && kind != OwnGoal && teamOf(ball.prior) == team {
			assist = ball.prior
		}
		g.tell(kind, scorer, assist)
		ball.x += sign(ball.x) * GoalDepth / 2
		ball.vx, ball.vy = 0, 0
		return team
	}
	if ball.shot > 0 && abs(ball.y) < GoalHalf+35 {
		g.tell(Post, ball.last, nobody)
	}
	ball.x = clamp(ball.x, HalfLength-15)
	ball.vx = -ball.vx * 3 / 5
	return -1
}

// receive hands the ball to the closest player who can get it, and tells whether
// it stopped there or changed its way.
func (g *Game) receive() bool {
	ball := &g.ball
	best, near := nobody, 0
	for _, p := range g.order {
		b := &g.bodies[p]
		if b.calm > 0 || b.still > 0 {
			continue
		}
		limit := reach
		if g.protected(p) {
			limit = keeperReach
			if ball.shot == 2-teamOf(p) {
				limit += 90
			}
		}
		d := length(ball.x-b.x, ball.y-b.y)
		if d > limit || !b.kicked && b.order.Do != Stay && g.wantsFirstTime(p) {
			continue
		}
		d = d * 100 / limit
		if best == nobody || d < near {
			best, near = p, d
		}
	}
	if best == nobody {
		return false
	}
	b := &g.bodies[best]
	speed := length(ball.vx, ball.vy)
	shot := ball.shot > 0 && ball.shot != teamOf(best)+1
	if g.protected(best) {
		if !shot {
			g.take(best)
			g.tell(Received, best, nobody)
			return true
		}
		// The further the keeper has to stretch to the line of the shot, the less
		// likely the save.
		stretch := abs((ball.x-b.x)*ball.vy-(ball.y-b.y)*ball.vx) / max(speed, 1)
		if g.chance(97-stretch*stretch/1000-max(0, speed-170)/4, "save", best) {
			if stretch > 60 {
				b.vx, b.vy = (ball.x-b.x)/3, (ball.y-b.y)/3
				b.pose, b.still = Diving, 8
			}
			g.tell(Saved, best, ball.last)
			g.take(best)
			return true
		}
		b.vx, b.vy = (ball.x-b.x)/3, (ball.y-b.y)/3
		b.pose, b.still, b.calm = Diving, 10, 10
		return false
	}
	if g.chance(100-max(0, speed-60)*45/100, "control", best) {
		same := teamOf(best) == teamOf(ball.last)
		from := ball.last
		g.take(best)
		if same {
			g.tell(Received, best, from)
		} else {
			g.tell(Stolen, best, from)
		}
		return true
	}
	// A ball that is too fast bounces off.
	b.calm = 5
	g.touch(best)
	ball.vx, ball.vy = ball.vx/4+g.jolt(speed/2, "off x", best), ball.vy/4+g.jolt(speed/2, "off y", best)
	return true
}

// wantsFirstTime leaves the ball to kicks, which comes in the next tick.
func (g *Game) wantsFirstTime(p int) bool {
	switch g.bodies[p].order.Do {
	case Pass, Kick, Lob, Shoot:
		return true
	}
	return false
}

func sign(n int) int {
	if n < 0 {
		return -1
	}
	return 1
}

func abs(n int) int { return max(n, -n) }

func clamp(n, limit int) int { return max(-limit, min(limit, n)) }

// length rounds down, so it is the same for opposite directions.
func length(x, y int) int {
	n := x*x + y*y
	if n == 0 {
		return 0
	}
	r := n
	for next := (r + 1) / 2; next < r; next = (r + n/r) / 2 {
		r = next
	}
	return r
}
