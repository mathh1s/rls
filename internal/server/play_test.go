package server

import (
	"context"
	"math"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/mathh1s/rls/internal/netplay"
	"github.com/mathh1s/rls/internal/sim"
	"github.com/mathh1s/rls/internal/wire"
)

func connect(t *testing.T, url, query string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(url, "http")+"/?"+query, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return conn
}

func welcome(t *testing.T, conn *websocket.Conn) (wire.Welcome, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, message, err := conn.Read(ctx)
	if err != nil {
		return wire.Welcome{}, err
	}
	return wire.DecodeWelcome(message)
}

func TestPlayersMeetOnOppositeTeams(t *testing.T) {
	server := httptest.NewServer(NewLobby())
	defer server.Close()
	first, err := welcome(t, connect(t, server.URL, "mode=1v1"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := welcome(t, connect(t, server.URL, "mode=1v1"))
	if err != nil {
		t.Fatal(err)
	}
	if first.Code != second.Code || first.Seat != 0 || second.Seat != 1 {
		t.Fatalf("not matched up: %+v %+v", first, second)
	}
}

func TestPrivateRoomsNeedTheCode(t *testing.T) {
	server := httptest.NewServer(NewLobby())
	defer server.Close()
	host, err := welcome(t, connect(t, server.URL, "mode=1v1&private=1"))
	if err != nil {
		t.Fatal(err)
	}
	if stranger, err := welcome(t, connect(t, server.URL, "mode=1v1")); err != nil || stranger.Code == host.Code {
		t.Fatalf("quick match landed in a private room: %+v %v", stranger, err)
	}
	if friend, err := welcome(t, connect(t, server.URL, "code="+strings.ToLower(host.Code))); err != nil || friend.Code != host.Code {
		t.Fatalf("friend could not join: %+v %v", friend, err)
	}
	if late, err := welcome(t, connect(t, server.URL, "code="+host.Code)); err == nil {
		t.Fatalf("third player got into a full 1v1: %+v", late)
	}
}

// Runs a client against a room with delay on both ways and checks that the own car
// does not need visible corrections, which is what the prediction is for.
func TestPredictionHidesLatency(t *testing.T) {
	const delay = 6 // ticks each way, 200 ms round trip
	room := newRoom("TEST", true, 1)
	p := newPlayer()
	room.join(p)
	client := &netplay.Client{}
	var toClient, toServer [][]byte
	worst, travelled, checks := 0.0, 0.0, 0
	for tick := range 20 * sim.TickRate {
		room.step()
		var arriving []byte
		select {
		case arriving = <-p.send:
		default:
		}
		toClient = append(toClient, arriving)
		if tick >= delay && toClient[tick-delay] != nil {
			var before sim.Vec
			ready := client.Ready()
			if ready {
				before = predicted(client)
			}
			if err := client.Receive(toClient[tick-delay]); err != nil {
				t.Fatal(err)
			}
			settled := tick > 5*sim.TickRate
			if ready && settled {
				worst = math.Max(worst, predicted(client).Sub(before).Len())
				travelled += math.Abs(client.View().Cars[client.Seat].Velocity.X) / sim.TickRate
				checks++
			}
		}
		move := sim.Vec{X: math.Copysign(1, math.Sin(float64(tick)/50))}
		sent := client.Step(sim.Input{Move: move, Jump: tick%70 < 9, Boost: tick%90 < 20})
		toServer = append(toServer, sent)
		if tick >= delay && toServer[tick-delay] != nil {
			input, err := wire.DecodeInput(toServer[tick-delay])
			if err != nil {
				t.Fatal(err)
			}
			room.receive(p, input)
		}
	}
	t.Logf("largest correction of the own car: %.3f m in %d snapshots", worst, checks)
	if checks < 100 || travelled < 20 {
		t.Fatalf("nothing was tested: %d snapshots, %.1f m driven", checks, travelled)
	}
	if worst > 1.5 {
		t.Fatalf("own car jumped %.2f m", worst)
	}
}

func predicted(c *netplay.Client) sim.Vec { return c.View().Cars[c.Seat].Position }
