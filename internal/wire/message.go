package wire

import (
	"errors"
	"math"

	"github.com/mathh1s/rls/internal/sim"
)

type Kind byte

const (
	KindWelcome Kind = iota + 1
	KindSnapshot
	KindInput
)

const maxCars = 8

var errInvalid = errors.New("invalid message")

type Welcome struct {
	Seat int
	Code string
}

// Snapshot is the whole match, so a client can simulate on from it.
type Snapshot struct {
	Acknowledged uint32 // the last input of this client that the match contains
	Match        sim.Match
}

type Input struct {
	Sequence uint32
	sim.Input
}

func KindOf(message []byte) Kind {
	if len(message) == 0 {
		return 0
	}
	return Kind(message[0])
}

func EncodeWelcome(w Welcome) []byte {
	return append([]byte{byte(KindWelcome), byte(w.Seat)}, w.Code...)
}

func DecodeWelcome(message []byte) (Welcome, error) {
	if KindOf(message) != KindWelcome || len(message) < 2 {
		return Welcome{}, errInvalid
	}
	return Welcome{Seat: int(message[1]), Code: string(message[2:])}, nil
}

func EncodeInput(in Input) []byte {
	c := codec{data: []byte{byte(KindInput)}}
	c.uint32(&in.Sequence)
	c.input(&in.Input)
	return c.data
}

func DecodeInput(message []byte) (Input, error) {
	if KindOf(message) != KindInput {
		return Input{}, errInvalid
	}
	c := codec{data: message[1:], reading: true}
	var in Input
	c.uint32(&in.Sequence)
	c.input(&in.Input)
	length := in.Move.Len()
	if c.err != nil || math.IsNaN(length) || math.IsInf(length, 0) {
		return Input{}, errInvalid
	}
	if length > 1 {
		in.Move = in.Move.Scale(1 / length)
	}
	return in, nil
}

func EncodeSnapshot(s Snapshot) []byte {
	c := codec{data: []byte{byte(KindSnapshot)}}
	c.uint32(&s.Acknowledged)
	// Encoding rounds in place, which must not reach the caller's match.
	s.Match.Cars = append([]sim.Car(nil), s.Match.Cars...)
	s.Match.Inputs = append([]sim.Input(nil), s.Match.Inputs...)
	c.match(&s.Match)
	return c.data
}

func DecodeSnapshot(message []byte) (Snapshot, error) {
	if KindOf(message) != KindSnapshot {
		return Snapshot{}, errInvalid
	}
	c := codec{data: message[1:], reading: true}
	var s Snapshot
	c.uint32(&s.Acknowledged)
	c.match(&s.Match)
	return s, c.err
}

func (c *codec) match(m *sim.Match) {
	c.vec(&m.Ball.Position)
	c.vec(&m.Ball.Velocity)
	c.float(&m.Ball.Angle)
	c.float(&m.Ball.Spin)

	phase := int(m.Phase)
	c.int(&phase)
	m.Phase = sim.Phase(phase)
	c.int(&m.PhaseTicks)
	c.int(&m.TicksLeft)
	c.int(&m.LeftScore)
	c.int(&m.RightScore)
	c.bools(&m.Overtime)

	count := byte(len(m.Cars))
	c.byte(&count)
	if count > maxCars {
		c.err = errInvalid
		return
	}
	if c.reading {
		m.Cars = make([]sim.Car, count)
		m.Inputs = make([]sim.Input, count)
	}
	for i := range m.Cars {
		c.car(&m.Cars[i])
		c.input(&m.Inputs[i])
	}
}

func (c *codec) car(car *sim.Car) {
	for _, v := range []*sim.Vec{&car.Position, &car.Velocity, &car.Ground, &car.Contact} {
		c.vec(v)
	}
	for _, v := range []*float64{&car.Angle, &car.Spin, &car.Facing, &car.Boost} {
		c.float(v)
	}
	for _, v := range []*int{&car.JumpTicksLeft, &car.FlipTicksLeft, &car.GroundedTicks, &car.FlipResets} {
		c.int(v)
	}
	c.bools(&car.Boosting, &car.JumpHeld, &car.AirJumpUsed)
}

func (c *codec) vec(v *sim.Vec) {
	c.float(&v.X)
	c.float(&v.Y)
}

func (c *codec) input(in *sim.Input) {
	c.vec(&in.Move)
	c.bools(&in.Jump, &in.Boost)
}
