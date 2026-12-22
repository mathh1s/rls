// Package sim is the match physics shared by the server and the browser.
package sim

import "math"

const (
	TickRate = 60
	tick     = 1.0 / TickRate

	Gravity = 14.0

	BallRadius = 1.5
	// Must stay below BallRadius*TickRate, or the ball can tunnel through walls.
	BallMaxSpeed = 45.0

	ballBounce      = 0.7
	ballFriction    = 0.35
	ballDrag        = 0.06
	ballSettleSpeed = 0.8
)

type Ball struct {
	Position Vec
	Velocity Vec
	Angle    float64
	Spin     float64 // rad/s, counterclockwise
}

func (b *Ball) Step() {
	b.Velocity.Y -= Gravity * tick
	b.Velocity = b.Velocity.Scale(1 - ballDrag*tick)
	if speed := b.Velocity.Len(); speed > BallMaxSpeed {
		b.Velocity = b.Velocity.Scale(BallMaxSpeed / speed)
	}
	b.Position = b.Position.Add(b.Velocity.Scale(tick))
	b.Angle = math.Remainder(b.Angle+b.Spin*tick, 2*math.Pi)
	b.collideWithArena()
}

func (b *Ball) collideWithArena() {
	for _, s := range arena {
		if c, ok := s.touch(b.Position, BallRadius); ok {
			b.bounce(c)
		}
	}
}

func (b *Ball) bounce(c contact) {
	b.Position = b.Position.Add(c.normal.Scale(c.depth))

	impact := -b.Velocity.Dot(c.normal)
	if impact <= 0 {
		return
	}
	push := impact
	if impact > ballSettleSpeed {
		push += impact * ballBounce
	}

	tangent := c.normal.RightPerpendicular()
	slip := b.Velocity.Dot(tangent) + b.Spin*BallRadius
	// 2/7 of the slip is what stops a solid sphere from sliding.
	limit := ballFriction * push
	grip := min(max(-slip*2/7, -limit), limit)

	b.Velocity = b.Velocity.Add(c.normal.Scale(push)).Add(tangent.Scale(grip))
	b.Spin += grip * 5 / (2 * BallRadius)
}
