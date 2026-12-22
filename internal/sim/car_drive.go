package sim

import "math"

const (
	driveMaxSpeed   = 14.0
	driveLaunch     = 30.0 // acceleration from a standstill, fading towards top speed
	driveNearTop    = 6.0
	driveBrake      = 48.0
	driveCoast      = 7.0
	driveOverspeed  = 3.0
	turnAroundSpeed = 1.0

	// Too weak to hold a slow car on the ceiling, so it drops off below about 3 m/s.
	stickForce         = 9.0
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
		next = approach(speed, driveMaxSpeed*throttle, driveAcceleration(speed)*tick)
	default:
		next = approach(speed, driveMaxSpeed*throttle, driveOverspeed*tick)
	}

	stick := (stickForce + stickForcePerSpeed*math.Abs(next)) * tick
	c.Velocity = c.Velocity.Add(tangent.Scale(next - speed)).Sub(c.Ground.Scale(stick))
}

func driveAcceleration(speed float64) float64 {
	share := min(max(speed/driveMaxSpeed, 0), 1)
	return driveLaunch + (driveNearTop-driveLaunch)*share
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
