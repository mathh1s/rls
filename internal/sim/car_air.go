package sim

import "math"

const (
	jumpSpeed = 10.5

	airTurnSpeed        = 7.5
	airTurnAcceleration = 60.0
	airTurnFactor       = 10.0
)

func (c *Car) jump() {
	c.Velocity = c.Velocity.Add(c.Ground.Scale(jumpSpeed))
	c.Ground = Vec{}
}

// steerInAir turns the nose towards where the stick points.
func (c *Car) steerInAir(move Vec) {
	target := 0.0
	if move.Len() > 0.3 {
		turn := math.Remainder(math.Atan2(move.Y, move.X)-c.Angle, 2*math.Pi)
		target = min(max(turn*airTurnFactor, -airTurnSpeed), airTurnSpeed)
	}
	c.Spin = approach(c.Spin, target, airTurnAcceleration*tick)
}
