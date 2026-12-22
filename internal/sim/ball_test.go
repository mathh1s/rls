package sim

import (
	"math"
	"math/rand/v2"
	"testing"
)

const physicsRate = TickRate * substeps

func energy(b Ball) float64 {
	surfaceSpin := b.Spin * BallRadius
	return Gravity*b.Position.Y + b.Velocity.Dot(b.Velocity)/2 + surfaceSpin*surfaceSpin/5
}

func inBounds(p Vec) bool {
	const slack = 0.05
	limit := HalfWidth - BallRadius
	if p.Y > GoalBottom && p.Y < GoalTop {
		limit += GoalDepth
	}
	return math.Abs(p.X) < limit+slack && p.Y > BallRadius-slack && p.Y < Height-BallRadius+slack
}

func TestBallStaysInArenaWithoutGainingEnergy(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	for shot := range 2000 {
		angle := random.Float64() * 2 * math.Pi
		ball := Ball{
			Position: Vec{random.Float64()*40 - 20, 3 + random.Float64()*14},
			Velocity: Vec{math.Cos(angle), math.Sin(angle)}.Scale(BallMaxSpeed),
			Spin:     random.Float64()*60 - 30,
		}
		for step := range 20 * physicsRate {
			before := energy(ball)
			ball.Step()
			if !inBounds(ball.Position) {
				t.Fatalf("shot %d escaped at step %d: %+v", shot, step, ball)
			}
			// Pushing the ball out of the floor lifts it by at most one tick of travel.
			if gained := energy(ball) - before; gained > Gravity*BallMaxSpeed*tick {
				t.Fatalf("shot %d gained %.2f energy at step %d: %+v", shot, gained, step, ball)
			}
		}
	}
}

func TestSlidingBallStartsRollingForward(t *testing.T) {
	ball := Ball{Position: Vec{0, BallRadius}, Velocity: Vec{10, 0}}
	for range 2 * physicsRate {
		ball.Step()
	}
	if ball.Velocity.X <= 0 || math.Abs(ball.Velocity.X+ball.Spin*BallRadius) > 0.05 {
		t.Fatalf("not rolling without slip: %+v", ball)
	}
}

func TestGoalNeedsWholeBallOverLine(t *testing.T) {
	for _, side := range []Side{Left, Right} {
		sign := float64(side)
		onLine := Ball{Position: Vec{sign * (HalfWidth + BallRadius), 8}}
		if _, ok := GoalEntered(onLine); ok {
			t.Errorf("side %d: counted while touching the line", side)
		}

		shot := Ball{Position: Vec{sign * 15, 8}, Velocity: Vec{sign * 40, 0}}
		scored := false
		for range physicsRate {
			shot.Step()
			if got, ok := GoalEntered(shot); ok {
				scored = true
				if got != side {
					t.Fatalf("shot at %d counted for %d", side, got)
				}
			}
		}
		if !scored {
			t.Errorf("side %d: shot into the open goal never counted", side)
		}
	}
}
