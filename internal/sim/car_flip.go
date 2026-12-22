package sim

import "math"

const (
	flipTicks       = 0.6 / tick
	flipSpin        = 2 * math.Pi / 0.6
	flipSpeed       = 7.5
	flipHoverTicks  = 0.2 / tick
	flipHoverFactor = 12.0
	doubleJumpSpeed = 6.2
)

// airJump is the one extra move per flight: a flip with the stick held, a hop without.
func (c *Car) airJump(move Vec) {
	c.AirJumpUsed = true
	c.JumpTicksLeft = 0
	if move.Len() < 0.3 {
		c.Velocity.Y = max(c.Velocity.Y, 0) + doubleJumpSpeed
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

// flip hangs in the air for its first moments, which makes it a dash instead of a dive.
func (c *Car) flip() {
	c.FlipTicksLeft--
	falling := c.Velocity.Y < 0
	if falling && c.FlipTicksLeft > flipTicks-flipHoverTicks {
		c.Velocity.Y -= c.Velocity.Y * flipHoverFactor * tick
	}
	if c.FlipTicksLeft == 0 {
		c.Spin *= 0.2
	}
}

// resetFlip gives the air jump back when all wheels land on the ball mid flight.
func (c *Car) resetFlip(towardsBall Vec) {
	onWheels := towardsBall.Dot(c.Up()) < -wheelsDownLean
	if c.AirJumpUsed && onWheels && !c.touching() {
		c.AirJumpUsed = false
		c.FlipResets++
	}
}

func (c *Car) flipping() bool { return c.FlipTicksLeft > 0 }
