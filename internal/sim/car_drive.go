package sim

import "math"

const (
	driveMaxSpeed     = 16.0
	driveAcceleration = 26.0
	driveBrake        = 45.0
	driveCoast        = 8.0
	turnAroundSpeed   = 1.0

	// Too weak to hold a slow car on the ceiling, so it drops off below about 4 m/s.
	stickForce         = 10.0
	stickForcePerSpeed = 1.2
)

func (c *Car) drive(move Vec) {
	tangent := c.Ground.RightPerpendicular()
	if tangent.Dot(c.Forward()) < 0 {
		tangent = tangent.Scale(-1)
	}
	speed := c.Velocity.Dot(tangent)
	throttle := c.throttle(move, tangent)

	if throttle < 0 && speed < turnAroundSpeed {
		c.turnAround()
		tangent, speed, throttle = tangent.Scale(-1), -speed, -throttle
	}

	next := speed
	switch {
	case throttle < 0:
		next = approach(speed, 0, driveBrake*tick)
	case throttle == 0:
		next = approach(speed, 0, driveCoast*tick)
	case speed < driveMaxSpeed*throttle:
		next = approach(speed, driveMaxSpeed*throttle, driveAcceleration*tick)
	}

	stick := (stickForce + stickForcePerSpeed*math.Abs(next)) * tick
	c.Velocity = c.Velocity.Add(tangent.Scale(next - speed)).Sub(c.Ground.Scale(stick))
}

func (c Car) throttle(move, tangent Vec) float64 {
	along := move.Dot(tangent)
	if math.Abs(along) > 0.3 {
		return along
	}
	// Holding towards a wall keeps climbing it, although the wall runs upwards.
	onFloor := c.Ground.Y > 0.7
	if !onFloor && move.Dot(c.Ground) < -0.5 {
		return 1
	}
	return 0
}

func (c *Car) turnAround() {
	c.Facing = -c.Facing
	c.Angle = math.Remainder(c.Angle+math.Pi, 2*math.Pi)
}
