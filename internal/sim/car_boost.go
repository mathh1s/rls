package sim

const (
	BoostFull         = 100.0
	boostStart        = 60.0
	boostGround       = 15.0
	boostAir          = 25.0
	boostUse          = 33.0
	boostRecharge     = 38.0
	boostRechargeWait = 0.25 / tick
)

// Boost has no pickups, it recharges while the wheels touch a surface.
func (c *Car) boost(wanted bool) {
	c.Boosting = wanted && c.Boost > 0
	if c.Grounded() && !wanted {
		c.GroundedTicks++
	} else {
		c.GroundedTicks = 0
	}
	switch {
	case c.Boosting:
		push := boostAir
		if c.Grounded() {
			push = boostGround
		}
		c.Velocity = c.Velocity.Add(c.Forward().Scale(push * tick))
		c.Boost = max(c.Boost-boostUse*tick, 0)
	case c.GroundedTicks > boostRechargeWait:
		c.Boost = min(c.Boost+boostRecharge*tick, BoostFull)
	}
}
