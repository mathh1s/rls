package sim

import "math"

const (
	botRunUp      = 4.5
	botJumpReach  = 5.5
	botFlipReach  = 3.0
	botAerialLead = 0.35
)

// BotInput plays for a car: get behind the ball, then drive or fly through it.
func (m *Match) BotInput(index int) Input {
	car := &m.Cars[index]
	attack := 1.0
	if index >= len(m.Cars)/2 {
		attack = -1
	}
	ball := m.Ball.Position.Add(m.Ball.Velocity.Scale(botAerialLead))
	toBall := ball.Sub(car.Position)
	goalSide := toBall.X*attack > 0

	if !goalSide {
		// Driving home beats knocking the ball towards the own goal.
		return Input{Move: Vec{-attack, 0}, Boost: car.Grounded() && toBall.Len() > 8}
	}
	if !car.Grounded() {
		lined := car.Forward().Dot(toBall.Normalized()) > 0.85
		close := toBall.Len() < botFlipReach && !car.AirJumpUsed
		return Input{
			Move:  toBall.Normalized(),
			Boost: lined && toBall.Y > 0.5,
			Jump:  close && !car.JumpHeld,
		}
	}
	ready := math.Abs(toBall.X) < botJumpReach && toBall.Y > 1.8
	return Input{
		Move:  Vec{attack, 0},
		Jump:  ready,
		Boost: math.Abs(toBall.X) > botRunUp+4 && car.Boost > 30,
	}
}
