package sim

import "math"

const (
	jumpSpeed = 6.2
	// Holding the button keeps pushing for a moment, so a tap hops and a hold leaps.
	jumpHoldTicks        = 0.2 / tick
	jumpHoldAcceleration = 19.0

	airTurnSpeed        = 6.5
	airTurnAcceleration = 48.0
	airTurnFactor       = 9.0
	airTurnDamping      = 18.0
)

func (c *Car) jump() {
	c.Velocity = c.Velocity.Add(c.Contact.Scale(jumpSpeed))
	c.JumpTicksLeft = jumpHoldTicks
	c.Ground, c.Contact = Vec{}, Vec{}
}

func (c *Car) holdJump(held bool) {
	if !held {
		c.JumpTicksLeft = 0
	}
	if c.JumpTicksLeft > 0 {
		c.JumpTicksLeft--
		c.Velocity = c.Velocity.Add(c.Up().Scale(jumpHoldAcceleration * tick))
	}
}

// steerInAir turns the nose towards where the stick points, harder the further it is pushed.
func (c *Car) steerInAir(move Vec) {
	push := min(move.Len(), 1)
	if push < 0.2 {
		c.Spin = approach(c.Spin, 0, airTurnDamping*tick)
		return
	}
	turn := math.Remainder(math.Atan2(move.Y, move.X)-c.Angle, 2*math.Pi)
	target := min(max(turn*airTurnFactor, -airTurnSpeed), airTurnSpeed) * push
	c.Spin = approach(c.Spin, target, airTurnAcceleration*tick)
}
