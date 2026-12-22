// Package server hosts the matches and connects browsers to them.
package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/mathh1s/rls/internal/wire"
)

const (
	maxMessageBytes = 64
	silenceLimit    = 15 * time.Second
	writeLimit      = 5 * time.Second
)

// ServeHTTP seats a browser. The query picks the match:
// > mode=1v1 or 2v2 for a quick match
// > private=1 with a mode to open a private room
// > code=ABCDE to join one
func (l *Lobby) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(maxMessageBytes)

	p := newPlayer()
	room, err := l.seat(p, r)
	if err != nil {
		conn.Close(websocket.StatusPolicyViolation, err.Error())
		return
	}
	defer room.leave(p)
	defer close(p.disconnected)
	go p.write(conn)

	for {
		ctx, cancel := context.WithTimeout(r.Context(), silenceLimit)
		_, message, err := conn.Read(ctx)
		cancel()
		if err != nil {
			return
		}
		input, err := wire.DecodeInput(message)
		if err != nil {
			conn.Close(websocket.StatusUnsupportedData, err.Error())
			return
		}
		room.receive(p, input)
	}
}

func (l *Lobby) seat(p *player, r *http.Request) (*Room, error) {
	query := r.URL.Query()
	if code := query.Get("code"); code != "" {
		return l.joinPrivate(p, strings.ToUpper(code))
	}
	carsPerSide := 1
	if query.Get("mode") == "2v2" {
		carsPerSide = 2
	}
	if query.Has("private") {
		return l.createPrivate(p, carsPerSide)
	}
	return l.quickMatch(p, carsPerSide)
}

func (p *player) write(conn *websocket.Conn) {
	for {
		select {
		case <-p.disconnected:
			return
		case message := <-p.send:
			ctx, cancel := context.WithTimeout(context.Background(), writeLimit)
			err := conn.Write(ctx, websocket.MessageBinary, message)
			cancel()
			if err != nil {
				conn.CloseNow()
				return
			}
		}
	}
}
