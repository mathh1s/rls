package sim

import "math"

const (
	flipTicks      = 36
	flipSpin       = 2 * math.Pi * TickRate / flipTicks
	flipSpeed      = 10.0
	doubleJumpGain = 8.5
)

// airJump is the one extra move per flight: a flip with the stick held, a hop without.
func (c *Car) airJump(move Vec) {
	c.AirJumpUsed = true
	// Cancelling the fall first keeps a late flip as strong as an early one.
	c.Velocity.Y = max(c.Velocity.Y, 0)
	if move.Len() < 0.3 {
		c.Velocity.Y += doubleJumpGain
		return
	}
	way := move.Normalized()
	c.Velocity = c.Velocity.Add(way.Scale(flipSpeed))

	turn := -way.X
	if math.Abs(way.X) < 0.3 {
		turn = way.Y * c.Facing
	}
	c.FlipTicksLeft = flipTicks
	c.Spin = math.Copysign(flipSpin, turn)
}

func (c *Car) flipping() bool { return c.FlipTicksLeft > 0 }
