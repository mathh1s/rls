package sim

import "math"

const (
	ballMass      = 0.45 // the car weighs 1
	hitBounce     = 0.35
	hitPunch      = 0.1
	hitCarShift   = 0.2
	carCarBounce  = 0.4
	hitSpinFactor = 0.3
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

	arm := nearest.Add(normal.Scale(CarRadius)).Sub(car.Position)
	relative := car.velocityAt(arm).Sub(ball.Velocity)
	closing := relative.Dot(normal)
	if closing <= 0 {
		return true
	}
	leverage := arm.Cross(normal)
	impulse := (1 + hitBounce) * closing / (1 + leverage*leverage/carInertia + 1/ballMass)
	car.applyImpulse(normal.Scale(-impulse), arm)
	ball.Velocity = ball.Velocity.Add(normal.Scale(impulse/ballMass + hitPunch*closing))
	ball.Spin -= hitSpinFactor * relative.Cross(normal) / BallRadius
	return true
}

func bumpCars(a, b *Car) bool {
	from, to := closestPoints(a.spine(), b.spine())
	offset := to.Sub(from)
	depth := 2*CarRadius - offset.Len()
	if depth <= 0 {
		return false
	}
	normal := offset.Normalized()
	if normal == (Vec{}) {
		normal = Vec{0, 1}
	}
	a.Position = a.Position.Sub(normal.Scale(depth / 2))
	b.Position = b.Position.Add(normal.Scale(depth / 2))

	armA := from.Add(normal.Scale(CarRadius)).Sub(a.Position)
	armB := to.Sub(normal.Scale(CarRadius)).Sub(b.Position)
	closing := a.velocityAt(armA).Sub(b.velocityAt(armB)).Dot(normal)
	if closing <= 0 {
		return true
	}
	leverageA, leverageB := armA.Cross(normal), armB.Cross(normal)
	resistance := 2 + (leverageA*leverageA+leverageB*leverageB)/carInertia
	impulse := normal.Scale((1 + carCarBounce) * closing / resistance)
	a.applyImpulse(impulse.Scale(-1), armA)
	b.applyImpulse(impulse, armB)
	return true
}

// closestPoints ignores crossing spines, bumps are resolved long before that.
func closestPoints(a, b segment) (onA, onB Vec) {
	shortest := math.Inf(1)
	try := func(p, q Vec) {
		if distance := p.Sub(q).Len(); distance < shortest {
			shortest, onA, onB = distance, p, q
		}
	}
	try(a.from, b.nearest(a.from))
	try(a.to, b.nearest(a.to))
	try(a.nearest(b.from), b.from)
	try(a.nearest(b.to), b.to)
	return onA, onB
}

func step(ball *Ball, cars []Car, inputs []Input) {
	for i := range cars {
		cars[i].Step(inputs[i])
	}
	ball.Step()

	for i := range cars {
		if hitBall(&cars[i], ball) {
			cars[i].collideWithArena()
		}
		for j := i + 1; j < len(cars); j++ {
			if bumpCars(&cars[i], &cars[j]) {
				cars[i].collideWithArena()
				cars[j].collideWithArena()
			}
		}
	}
	ball.collideWithArena()
}
