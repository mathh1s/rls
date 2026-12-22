package sim

import (
	"math/rand/v2"
	"testing"
)

func TestNobodyLeavesTheArenaInACrowd(t *testing.T) {
	random := rand.New(rand.NewPCG(5, 6))
	for run := range 100 {
		ball := Ball{Position: Vec{0, 8}}
		cars := []Car{NewCar(Vec{-10, 1}, Left), NewCar(Vec{-15, 1}, Left), NewCar(Vec{10, 1}, Right), NewCar(Vec{15, 1}, Right)}
		inputs := make([]Input, len(cars))
		for tickNumber := range 30 * TickRate {
			if tickNumber%15 == 0 {
				for i := range inputs {
					inputs[i] = randomInput(random)
					if random.IntN(2) == 0 {
						inputs[i].Move = ball.Position.Sub(cars[i].Position).Normalized()
					}
				}
			}
			step(&ball, cars, inputs)
			if !inBounds(ball.Position) {
				t.Fatalf("run %d: ball escaped at tick %d: %+v", run, tickNumber, ball)
			}
			for i, car := range cars {
				if !carInBounds(car) {
					t.Fatalf("run %d: car %d escaped at tick %d: %+v", run, i, tickNumber, car)
				}
			}
		}
	}
}

func TestHitSendsBallAwayFromCar(t *testing.T) {
	for _, side := range []Side{Left, Right} {
		way := -float64(side)
		cars := []Car{NewCar(Vec{-way * 8, CarRadius}, side)}
		ball := Ball{Position: Vec{0, BallRadius}}
		for range TickRate {
			step(&ball, cars, []Input{{Move: Vec{way, 0}}})
		}
		if ball.Velocity.X*way < 10 {
			t.Errorf("side %d: weak or backwards hit: %+v", side, ball)
		}
	}
}

func TestOnlyWheelsOnTheBallResetTheFlip(t *testing.T) {
	for _, test := range []struct {
		name   string
		facing float64
		reset  bool
	}{{"wheels", 1, true}, {"roof", -1, false}} {
		car := NewCar(Vec{0, 12}, Left)
		car.Facing = test.facing
		car.AirJumpUsed = true
		ball := Ball{Position: Vec{0, 12 - CarRadius - BallRadius - 0.1}}
		cars := []Car{car}
		cars[0].Velocity.Y = -5
		for range TickRate / 4 {
			step(&ball, cars, make([]Input, 1))
		}
		if got := !cars[0].AirJumpUsed; got != test.reset {
			t.Errorf("%s on the ball: reset %v", test.name, got)
		}
	}
}
