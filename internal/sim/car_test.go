package sim

import (
	"math"
	"math/rand/v2"
	"testing"
)

func randomInput(random *rand.Rand) Input {
	return Input{
		Move:  direction(random.Float64() * 2 * math.Pi).Scale(float64(random.IntN(2))),
		Jump:  random.IntN(2) == 0,
		Boost: random.IntN(2) == 0,
	}
}

func carInBounds(c Car) bool {
	const slack = 0.1
	for _, along := range [3]float64{-0.5, 0, 0.5} {
		p := c.Position.Add(c.Forward().Scale(along * CarSpineLength))
		limit := HalfWidth - CarRadius
		if p.Y > GoalBottom && p.Y < GoalTop {
			limit += GoalDepth
		}
		if !(math.Abs(p.X) < limit+slack && p.Y > CarRadius-slack && p.Y < Height-CarRadius+slack) {
			return false
		}
	}
	return true
}

func TestCarSurvivesRandomDriving(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	for run := range 200 {
		car := NewCar(Vec{random.Float64()*40 - 20, 2 + random.Float64()*15}, Left)
		car.Angle = random.Float64() * 2 * math.Pi
		for step := range 30 * physicsRate / 20 {
			input := randomInput(random)
			for range 20 {
				car.Step(input)
				if !carInBounds(car) {
					t.Fatalf("run %d left the arena at step %d: %+v", run, step, car)
				}
			}
		}
		for range 5 * physicsRate {
			car.Step(Input{})
		}
		if !car.Grounded() {
			t.Fatalf("run %d never got back on its wheels: %+v", run, car)
		}
	}
}

func TestHoldingTowardsWallClimbsIt(t *testing.T) {
	car := NewCar(Vec{0, CarRadius}, Left)
	for range 4 * physicsRate {
		car.Step(Input{Move: Vec{1, 0}})
		if car.Position.Y > GoalBottom && car.Velocity.Y > 5 {
			return
		}
	}
	t.Fatalf("car never climbed: %+v", car)
}

func TestHoldingJumpJumpsOnce(t *testing.T) {
	car := NewCar(Vec{0, CarRadius}, Left)
	car.Step(Input{})
	jumps, wasGrounded := 0, car.Grounded()
	for range 5 * physicsRate {
		car.Step(Input{Jump: true})
		if wasGrounded && !car.Grounded() {
			jumps++
		}
		wasGrounded = car.Grounded()
	}
	if jumps != 1 {
		t.Fatalf("jumped %d times", jumps)
	}
}

func TestNoseFollowsStickInAir(t *testing.T) {
	for _, angle := range []float64{0.5, 2, -2, 3} {
		car := NewCar(Vec{0, 10}, Left)
		car.Velocity.Y = 8
		for range physicsRate {
			car.Step(Input{Move: direction(angle)})
		}
		if off := math.Abs(math.Remainder(car.Angle-angle, 2*math.Pi)); off > 0.1 {
			t.Errorf("stick at %.1f, nose ended %.2f rad off", angle, off)
		}
	}
}

func TestOnlyOneAirJumpPerFlight(t *testing.T) {
	car := NewCar(Vec{0, 10}, Left)
	flips := 0
	for step := range physicsRate / 2 {
		before := car.FlipTicksLeft
		car.Step(Input{Move: Vec{1, 0}, Jump: step%2 == 0})
		if car.FlipTicksLeft > before {
			flips++
		}
	}
	if flips != 1 {
		t.Fatalf("flipped %d times in one flight", flips)
	}
}

func TestRoofRollsOverEvenWhileSteering(t *testing.T) {
	car := NewCar(Vec{0, CarRadius}, Left)
	car.Facing = -1
	for range physicsRate {
		car.Step(Input{Move: Vec{1, 0}})
	}
	if car.Up().Y < 0.9 || !car.Grounded() {
		t.Fatalf("still on its roof: %+v", car)
	}
}

func TestStickLiftsNoseOnTheGround(t *testing.T) {
	car := NewCar(Vec{0, CarRadius}, Left)
	for range physicsRate {
		car.Step(Input{Move: Vec{0, 1}})
	}
	if car.Forward().Y < 0.9 {
		t.Fatalf("nose stayed down: %+v", car)
	}
}
