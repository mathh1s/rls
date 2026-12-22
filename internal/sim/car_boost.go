package sim

const (
	BoostFull         = 100.0
	boostStart        = 50.0
	boostAcceleration = 32.0
	boostUse          = 40.0
	boostRecharge     = 30.0
)

// Boost has no pickups, it recharges while the wheels touch a surface.
func (c *Car) boost(wanted bool) {
	c.Boosting = wanted && c.Boost > 0
	switch {
	case c.Boosting:
		c.Velocity = c.Velocity.Add(c.Forward().Scale(boostAcceleration * tick))
		c.Boost = max(c.Boost-boostUse*tick, 0)
	case c.Grounded() && !wanted:
		c.Boost = min(c.Boost+boostRecharge*tick, BoostFull)
	}
}
