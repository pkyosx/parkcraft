package football

// Someone is a player as the scripts see them, from the reader's own side.
type Someone struct {
	Number  int  `json:"number"`
	X       int  `json:"x"`
	Y       int  `json:"y"`
	VX      int  `json:"vx"`
	VY      int  `json:"vy"`
	Stamina int  `json:"stamina"`
	Down    int  `json:"down"`
	HasBall bool `json:"has_ball"`
}

type Ball struct {
	X      int  `json:"x"`
	Y      int  `json:"y"`
	VX     int  `json:"vx"`
	VY     int  `json:"vy"`
	Flying int  `json:"flying"`
	Free   bool `json:"free"`
}

// Sight is the pitch turned so that the team attacks towards positive x.
type Sight struct {
	Ball   Ball      `json:"ball"`
	Mine   []Someone `json:"mine"`
	Theirs []Someone `json:"theirs"`
}

func (g *Game) See(team int) Sight {
	s := side(team)
	list := func(team int) []Someone {
		all := make([]Someone, Players)
		for i := range all {
			p := team*Players + i
			b := g.bodies[p]
			all[i] = Someone{i + 1, s * b.x, s * b.y, s * b.vx, s * b.vy, b.stamina, b.still, g.ball.holder == p}
		}
		return all
	}
	b := g.ball
	return Sight{Ball{s * b.x, s * b.y, s * b.vx, s * b.vy, b.air, b.holder == nobody}, list(team), list(1 - team)}
}

// Plain is a playable, simple-minded set of orders: the closest player goes for
// the ball, the holder runs at the goal and shoots, the others keep their places.
func (s Sight) Plain() []Order {
	closest, near := 0, 0
	for i, one := range s.Mine {
		d := length(one.X-s.Ball.X, one.Y-s.Ball.Y) + 40*one.Down
		if i > 0 && (closest == 0 || d < near) {
			closest, near = i, d
		}
	}
	orders := make([]Order, Players)
	for i, one := range s.Mine {
		home := Home[i]
		switch {
		case one.HasBall && i == Keeper-1:
			orders[i] = Order{Do: Lob, X: 200, Y: 600}
		case one.HasBall && one.X > HalfLength-1100:
			orders[i] = Order{Do: Shoot}
		case one.HasBall:
			orders[i] = Order{Do: Run, X: HalfLength - 200, Y: one.Y / 2}
		case i == Keeper-1:
			orders[i] = Order{Do: Run, X: home[0], Y: clamp(s.Ball.Y/4, GoalHalf)}
		case i == closest:
			orders[i] = Order{Do: Sprint, X: clamp(s.Ball.X+3*s.Ball.VX, HalfLength), Y: clamp(s.Ball.Y+3*s.Ball.VY, HalfWidth)}
		default:
			orders[i] = Order{Do: Run, X: clamp(home[0]+s.Ball.X/2+300, HalfLength), Y: clamp(home[1]+s.Ball.Y/4, HalfWidth)}
		}
	}
	return orders
}
