// Package netplay predicts an online match in the browser and folds in the server's corrections.
package netplay

import (
	"math"

	"github.com/mathh1s/rls/internal/sim"
	"github.com/mathh1s/rls/internal/wire"
)

const (
	// Two seconds of unanswered input. Past that the connection is gone anyway.
	maxPending = 2 * sim.TickRate

	correctionFade = 0.86
	// Corrections this large are kickoffs and resets, sliding there would look wrong.
	correctionJump = 5.0
)

type offset struct {
	position sim.Vec
	angle    float64
}

type Client struct {
	Seat int
	Code string

	match    *sim.Match
	pending  []wire.Input
	sequence uint32
	ball     offset
	cars     []offset
}

func (c *Client) Ready() bool { return c.match != nil }

func (c *Client) Receive(message []byte) error {
	switch wire.KindOf(message) {
	case wire.KindWelcome:
		welcome, err := wire.DecodeWelcome(message)
		if err != nil {
			return err
		}
		c.Seat, c.Code = welcome.Seat, welcome.Code
	case wire.KindSnapshot:
		snapshot, err := wire.DecodeSnapshot(message)
		if err != nil {
			return err
		}
		if c.Seat < len(snapshot.Match.Cars) {
			c.correct(snapshot)
		}
	}
	return nil
}

// Step plays one tick ahead of the server and returns the message that tells it so.
func (c *Client) Step(input sim.Input) []byte {
	if !c.Ready() {
		return nil
	}
	c.sequence++
	sent := wire.Input{Sequence: c.sequence, Input: input}
	c.pending = append(c.pending, sent)
	if len(c.pending) > maxPending {
		c.pending = c.pending[1:]
	}
	c.advance(input)

	c.ball.fade()
	for i := range c.cars {
		c.cars[i].fade()
	}
	return wire.EncodeInput(sent)
}

// View is the predicted match with the rest of any correction still sliding out.
func (c *Client) View() *sim.Match {
	view := *c.match
	view.Cars = append([]sim.Car(nil), c.match.Cars...)
	view.Ball.Position = view.Ball.Position.Add(c.ball.position)
	view.Ball.Angle += c.ball.angle
	for i := range view.Cars {
		view.Cars[i].Position = view.Cars[i].Position.Add(c.cars[i].position)
		view.Cars[i].Angle += c.cars[i].angle
	}
	return &view
}

func (c *Client) correct(snapshot wire.Snapshot) {
	var before *sim.Match
	if c.Ready() && len(c.match.Cars) == len(snapshot.Match.Cars) {
		before = c.View()
	}

	answered := 0
	for answered < len(c.pending) && c.pending[answered].Sequence <= snapshot.Acknowledged {
		answered++
	}
	c.pending = c.pending[answered:]
	c.match = &snapshot.Match
	for _, input := range c.pending {
		c.advance(input.Input)
	}

	c.ball, c.cars = offset{}, make([]offset, len(c.match.Cars))
	if before == nil {
		return
	}
	c.ball = between(before.Ball.Position, before.Ball.Angle, c.match.Ball.Position, c.match.Ball.Angle)
	for i, car := range c.match.Cars {
		was := before.Cars[i]
		c.cars[i] = between(was.Position, was.Angle, car.Position, car.Angle)
		turnedAround := was.Facing != car.Facing
		if turnedAround {
			c.cars[i].angle = 0
		}
	}
}

// advance assumes the other cars keep doing what they last did.
func (c *Client) advance(input sim.Input) {
	inputs := append([]sim.Input(nil), c.match.Inputs...)
	inputs[c.Seat] = input
	c.match.Step(inputs)
}

func between(shown sim.Vec, shownAngle float64, now sim.Vec, nowAngle float64) offset {
	position := shown.Sub(now)
	if position.Len() > correctionJump {
		return offset{}
	}
	return offset{position, math.Remainder(shownAngle-nowAngle, 2*math.Pi)}
}

func (o *offset) fade() {
	o.position = o.position.Scale(correctionFade)
	o.angle *= correctionFade
}
