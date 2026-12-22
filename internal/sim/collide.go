package sim

const (
	ballMass    = 0.25 // the car weighs 1
	hitCarShift = 0.15
	hitGrip     = 0.25

	// On top of the plain bounce, hits push the ball straight away from the car's
	// middle. That makes shots aimable by where the ball is struck.
	hitPunchSlow   = 0.3
	hitPunchFast   = 0.27
	hitPunchFastAt = 28.0
	hitPunchFlip   = 1.5
	hitPunchRise   = 0.7
)

func (c Car) spine() segment {
	half := c.Forward().Scale(CarSpineLength / 2)
	return segment{c.Position.Sub(half), c.Position.Add(half)}
}

func hitBall(car *Car, ball *Ball) bool {
	nearest := car.spine().nearest(ball.Position)
	offset := ball.Position.Sub(nearest)
	depth := CarRadius + BallRadius - offset.Len()
	if depth <= 0 {
		return false
	}
	normal := offset.Normalized()
	if normal == (Vec{}) {
		normal = car.Up()
	}
	car.Position = car.Position.Sub(normal.Scale(depth * hitCarShift))
	ball.Position = ball.Position.Add(normal.Scale(depth * (1 - hitCarShift)))

	car.resetFlip(normal)

	arm := nearest.Add(normal.Scale(CarRadius)).Sub(car.Position)
	relative := car.velocityAt(arm).Sub(ball.Velocity)
	closing := relative.Dot(normal)
	if closing <= 0 {
		return true
	}
	leverage := arm.Cross(normal)
	impulse := closing / (1 + leverage*leverage/carInertia + 1/ballMass)
	car.applyImpulse(normal.Scale(-impulse), arm)
	ball.Velocity = ball.Velocity.Add(normal.Scale(impulse / ballMass))
	ball.Velocity = ball.Velocity.Add(car.punch(ball.Position, closing))
	ball.Spin -= hitGrip * relative.Cross(normal) / BallRadius
	return true
}

func (c Car) punch(ball Vec, closing float64) Vec {
	away := ball.Sub(c.Position)
	away.Y *= hitPunchRise
	share := min(closing/hitPunchFastAt, 1)
	strength := hitPunchSlow + (hitPunchFast-hitPunchSlow)*share
	if c.flipping() {
		strength *= hitPunchFlip
	}
	return away.Normalized().Scale(strength * closing)
}

func step(ball *Ball, cars []Car, inputs []Input) {
	for range substeps {
		substep(ball, cars, inputs)
	}
}

func substep(ball *Ball, cars []Car, inputs []Input) {
	for i := range cars {
		cars[i].Step(inputs[i])
	}
	ball.Step()

	for i := range cars {
		if hitBall(&cars[i], ball) {
			cars[i].collideWithArena()
		}
	}
	ball.collideWithArena()
}
