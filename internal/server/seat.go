package server

import (
	"github.com/mathh1s/rls/internal/sim"
	"github.com/mathh1s/rls/internal/wire"
)

// Inputs arrive in clumps on bad connections. This many wait before old ones are skipped.
const maxQueued = 6

type player struct {
	queue        []wire.Input
	received     uint32
	last         wire.Input
	send         chan []byte
	disconnected chan struct{}
}

func newPlayer() *player {
	return &player{send: make(chan []byte, 2), disconnected: make(chan struct{})}
}

func (p *player) enqueue(input wire.Input) {
	if input.Sequence <= p.received {
		return
	}
	p.received = input.Sequence
	p.queue = append(p.queue, input)
	if len(p.queue) > maxQueued {
		p.queue = p.queue[1:]
	}
}

// next repeats the last input while the connection stalls.
func (p *player) next() sim.Input {
	if len(p.queue) > 0 {
		p.last = p.queue[0]
		p.queue = p.queue[1:]
	}
	return p.last.Input
}

// offer drops the oldest waiting message for a slow player, only the newest state matters.
func (p *player) offer(message []byte) {
	for {
		select {
		case p.send <- message:
			return
		default:
		}
		select {
		case <-p.send:
		default:
		}
	}
}
