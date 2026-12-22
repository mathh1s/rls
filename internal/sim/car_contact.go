package sim

const (
	// Keeps the wheels down between ticks, when they hover a hair above the surface.
	groundMargin     = 0.05
	liftOffSpeed     = 2.0
	rearingPush      = 0.5
	wheelsDownLean   = 0.7
	roofDownLean     = -0.5
	settleTurnFactor = 10.0
	// Faster than this and the landing nose bounces the car above liftOffSpeed again.
	settleTurnSpeed = 4.5
)

func (c *Car) collideWithArena() {
	var wheels, hull Vec
	for _, s := range arena {
		// Middle first, or flat landings tip the car and bounce.
		for _, along := range [3]float64{0, -0.5, 0.5} {
			offset := c.Forward().Scale(along * CarSpineLength)
			hit, ok := s.touch(c.Position.Add(offset), CarRadius+groundMargin)
			if !ok {
				continue
			}
			hit.depth -= groundMargin
			arm := offset.Sub(hit.normal.Scale(CarRadius))
			lifting := c.Velocity.Dot(hit.normal) > liftOffSpeed
			if hit.normal.Dot(c.Up()) > wheelsDownLean {
				if !lifting {
					wheels = wheels.Add(hit.normal)
				}
			} else {
				hull = hull.Add(hit.normal)
			}
			c.push(hit, arm)
		}
	}

	c.Ground = wheels.Normalized()
	if c.Grounded() {
		c.AirJumpUsed = false
		c.JumpTicksLeft = 0
	}
	if c.Grounded() || hull != (Vec{}) {
		c.FlipTicksLeft = 0
	}
	c.Contact = wheels.Add(hull).Normalized()
}

func (c *Car) touching() bool { return c.Contact != Vec{} }

func (c *Car) canPushOff() bool {
	onCeiling := c.Contact.Y < -0.3 && !c.Grounded()
	return c.touching() && !onCeiling
}

func (c *Car) steering(move Vec) bool { return move.Len() > 0.3 }

// rearing lifts the nose off the surface when the stick points away from it.
func (c *Car) rearing(move Vec) bool { return move.Dot(c.Ground) > rearingPush }

// recover rolls a car off its roof, and tips it onto its wheels while nobody steers it.
func (c *Car) recover(move Vec) {
	if c.Contact.Dot(c.Up()) < roofDownLean {
		c.Facing = -c.Facing
		return
	}
	if !c.steering(move) {
		turn := -c.Forward().Dot(c.Contact) * c.Facing * settleTurnFactor
		c.Spin = min(max(turn, -settleTurnSpeed), settleTurnSpeed)
	}
}

func (c Car) velocityAt(arm Vec) Vec {
	return c.Velocity.Add(arm.LeftPerpendicular().Scale(c.Spin))
}

func (c *Car) push(hit contact, arm Vec) {
	leverage := arm.Cross(hit.normal)
	resistance := 1 + leverage*leverage/carInertia

	if hit.depth > 0 {
		shift := hit.depth / resistance
		c.Position = c.Position.Add(hit.normal.Scale(shift))
		c.Angle += shift * leverage / carInertia
	}
	if approaching := -c.velocityAt(arm).Dot(hit.normal); approaching > 0 {
		c.applyImpulse(hit.normal.Scale(approaching/resistance), arm)
	}
}

func (c *Car) applyImpulse(impulse, arm Vec) {
	c.Velocity = c.Velocity.Add(impulse)
	c.Spin += arm.Cross(impulse) / carInertia
}
