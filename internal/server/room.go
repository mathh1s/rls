package server

import (
	"sync"
	"time"

	"github.com/mathh1s/rls/internal/sim"
	"github.com/mathh1s/rls/internal/wire"
)

const (
	ticksPerSnapshot = 2
	restartAfter     = 6 * sim.TickRate
)

// Room runs one match. Seats without a player are driven by the bot.
type Room struct {
	code    string
	private bool

	mu            sync.Mutex
	match         *sim.Match
	seats         []*player
	tick          int
	finishedTicks int
	closed        bool
}

func newRoom(code string, private bool, carsPerSide int) *Room {
	return &Room{
		code: code, private: private,
		match: sim.NewMatch(carsPerSide),
		seats: make([]*player, 2*carsPerSide),
	}
}

func (r *Room) join(p *player) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	seat := r.freeSeat()
	if r.closed || seat < 0 {
		return false
	}
	r.seats[seat] = p
	p.offer(wire.EncodeWelcome(wire.Welcome{Seat: seat, Code: r.code}))
	if r.players() == 2 {
		// The match so far was only against bots.
		r.match = sim.NewMatch(len(r.seats) / 2)
	}
	return true
}

// freeSeat fills the teams evenly, or returns -1.
func (r *Room) freeSeat() int {
	perSide := len(r.seats) / 2
	for i := range perSide {
		for _, seat := range []int{i, perSide + i} {
			if r.seats[seat] == nil {
				return seat
			}
		}
	}
	return -1
}

func (r *Room) players() int {
	count := 0
	for _, p := range r.seats {
		if p != nil {
			count++
		}
	}
	return count
}

func (r *Room) leave(p *player) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, seated := range r.seats {
		if seated == p {
			r.seats[i] = nil
		}
	}
	r.closed = r.players() == 0
}

func (r *Room) receive(p *player, input wire.Input) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p.enqueue(input)
}

// run returns once the last player has left.
func (r *Room) run() {
	clock := time.NewTicker(time.Second / sim.TickRate)
	defer clock.Stop()
	for range clock.C {
		if !r.step() {
			return
		}
	}
}

func (r *Room) step() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return false
	}

	inputs := make([]sim.Input, len(r.seats))
	for i, p := range r.seats {
		if p == nil {
			inputs[i] = r.match.BotInput(i)
		} else {
			inputs[i] = p.next()
		}
	}
	r.match.Step(inputs)
	r.restartWhenDone()

	r.tick++
	if r.tick%ticksPerSnapshot == 0 {
		for _, p := range r.seats {
			if p != nil {
				p.offer(wire.EncodeSnapshot(wire.Snapshot{Acknowledged: p.last.Sequence, Match: *r.match}))
			}
		}
	}
	return true
}

func (r *Room) restartWhenDone() {
	if r.match.Phase != sim.Finished {
		return
	}
	if r.finishedTicks++; r.finishedTicks == restartAfter {
		r.finishedTicks = 0
		r.match = sim.NewMatch(len(r.seats) / 2)
	}
}
