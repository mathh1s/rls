package sim

import "math"

// The car collides as a capsule, three circles along its spine.
const (
	CarRadius      = 0.6
	CarSpineLength = 1.5
	carInertia     = 0.73

	// Must stay below CarRadius*TickRate, or the car can tunnel through walls.
	CarMaxSpeed = 28.0
)

type Input struct {
	Move  Vec
	Jump  bool
	Boost bool
}

type Car struct {
	Position Vec
	Velocity Vec
	Angle    float64
	Spin     float64
	Facing   float64 // 1 or -1, which side of the nose the roof is on
	Ground   Vec     // normal of the surface under the wheels, zero in the air

	Boost    float64
	Boosting bool

	JumpHeld      bool
	AirJumpUsed   bool
	FlipTicksLeft int
}

func NewCar(position Vec, side Side) Car {
	car := Car{Position: position, Facing: 1, Boost: boostStart}
	if side == Right {
		car.Facing = -1
		car.Angle = math.Pi
	}
	return car
}

func (c Car) Forward() Vec   { return direction(c.Angle) }
func (c Car) Up() Vec        { return c.Forward().LeftPerpendicular().Scale(c.Facing) }
func (c Car) Grounded() bool { return c.Ground != Vec{} }

func (c *Car) Step(input Input) {
	c.Velocity.Y -= Gravity * tick
	jumpPressed := input.Jump && !c.JumpHeld
	c.JumpHeld = input.Jump
	switch {
	case c.Grounded() && jumpPressed:
		c.jump()
	case c.Grounded():
		c.drive(input.Move)
	case jumpPressed && !c.AirJumpUsed:
		c.airJump(input.Move)
	case c.flipping():
		c.FlipTicksLeft--
	default:
		c.steerInAir(input.Move)
	}
	c.boost(input.Boost)
	if speed := c.Velocity.Len(); speed > CarMaxSpeed {
		c.Velocity = c.Velocity.Scale(CarMaxSpeed / speed)
	}
	c.Position = c.Position.Add(c.Velocity.Scale(tick))
	c.Angle = math.Remainder(c.Angle+c.Spin*tick, 2*math.Pi)
	c.collideWithArena()
}
