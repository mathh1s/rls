package server

import (
	"crypto/rand"
	"errors"
	"sync"
)

const (
	// Without letters and digits that look alike.
	codeLetters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	codeLength  = 5
	maxRooms    = 200
)

var (
	errUnknownRoom = errors.New("no open room with that code")
	errFull        = errors.New("server is full")
)

type Lobby struct {
	mu    sync.Mutex
	rooms map[string]*Room
}

func NewLobby() *Lobby { return &Lobby{rooms: map[string]*Room{}} }

// quickMatch seats the player with others first, and with bots if nobody waits.
func (l *Lobby) quickMatch(p *player, carsPerSide int) (*Room, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, room := range l.rooms {
		if !room.private && len(room.seats) == 2*carsPerSide && room.join(p) {
			return room, nil
		}
	}
	return l.open(p, false, carsPerSide)
}

func (l *Lobby) createPrivate(p *player, carsPerSide int) (*Room, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.open(p, true, carsPerSide)
}

func (l *Lobby) joinPrivate(p *player, code string) (*Room, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	room := l.rooms[code]
	if room == nil || !room.join(p) {
		return nil, errUnknownRoom
	}
	return room, nil
}

func (l *Lobby) open(p *player, private bool, carsPerSide int) (*Room, error) {
	if len(l.rooms) >= maxRooms {
		return nil, errFull
	}
	code := newCode()
	for l.rooms[code] != nil {
		code = newCode()
	}
	room := newRoom(code, private, carsPerSide)
	room.join(p)
	l.rooms[code] = room
	go func() {
		room.run()
		l.mu.Lock()
		defer l.mu.Unlock()
		delete(l.rooms, code)
	}()
	return room, nil
}

func newCode() string {
	code := make([]byte, codeLength)
	rand.Read(code)
	for i, b := range code {
		code[i] = codeLetters[int(b)%len(codeLetters)]
	}
	return string(code)
}
