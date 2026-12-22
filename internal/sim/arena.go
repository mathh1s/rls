package sim

import "math"

// Metres, with the origin on the floor at midfield and Y up.
const (
	HalfWidth    = 28.0
	Height       = 20.0
	CornerRadius = 5.0
	GoalBottom   = CornerRadius
	GoalTop      = 12.0
	GoalDepth    = 4.0
)

type Side int

const (
	Left  Side = -1
	Right Side = 1
)

type contact struct {
	normal Vec
	depth  float64
}

type surface interface {
	touch(center Vec, radius float64) (contact, bool)
}

type segment struct{ from, to Vec }

func (s segment) nearest(p Vec) Vec {
	along := s.to.Sub(s.from)
	t := p.Sub(s.from).Dot(along) / along.Dot(along)
	return s.from.Add(along.Scale(min(max(t, 0), 1)))
}

func (s segment) touch(center Vec, radius float64) (contact, bool) {
	offset := center.Sub(s.nearest(center))
	distance := offset.Len()
	if distance >= radius || distance == 0 {
		return contact{}, false
	}
	return contact{offset.Scale(1 / distance), radius - distance}, true
}

// corner is a quarter circle seen from its hollow side.
type corner struct {
	center       Vec
	signX, signY float64
}

func (c corner) touch(center Vec, radius float64) (contact, bool) {
	offset := center.Sub(c.center)
	if offset.X*c.signX < 0 || offset.Y*c.signY < 0 {
		return contact{}, false
	}
	distance := offset.Len()
	depth := distance + radius - CornerRadius
	if depth <= 0 || distance == 0 {
		return contact{}, false
	}
	return contact{offset.Scale(-1 / distance), depth}, true
}

var arena = buildArena()

func buildArena() []surface {
	const flat = HalfWidth - CornerRadius
	surfaces := []surface{
		segment{Vec{-flat, 0}, Vec{flat, 0}},
		segment{Vec{-flat, Height}, Vec{flat, Height}},
	}
	for _, side := range []Side{Left, Right} {
		sign := float64(side)
		wall, net := sign*HalfWidth, sign*(HalfWidth+GoalDepth)
		surfaces = append(surfaces,
			corner{Vec{sign * flat, CornerRadius}, sign, -1},
			corner{Vec{sign * flat, Height - CornerRadius}, sign, 1},
			segment{Vec{wall, GoalTop}, Vec{wall, Height - CornerRadius}},
			segment{Vec{wall, GoalBottom}, Vec{net, GoalBottom}},
			segment{Vec{net, GoalBottom}, Vec{net, GoalTop}},
			segment{Vec{net, GoalTop}, Vec{wall, GoalTop}},
		)
	}
	return surfaces
}

// GoalEntered reports whose goal the ball is in, once it is fully over the line.
func GoalEntered(ball Ball) (Side, bool) {
	if math.Abs(ball.Position.X) <= HalfWidth+BallRadius {
		return 0, false
	}
	if ball.Position.X < 0 {
		return Left, true
	}
	return Right, true
}
