//go:build js && wasm

// Command wasm runs the match physics in the browser.
package main

import (
	"syscall/js"

	"github.com/mathh1s/rls/internal/netplay"
	"github.com/mathh1s/rls/internal/sim"
)

func main() {
	js.Global().Set("wedgeball", js.ValueOf(map[string]any{
		"tickRate": sim.TickRate,
		"arena": map[string]any{
			"halfWidth":    sim.HalfWidth,
			"height":       sim.Height,
			"cornerRadius": sim.CornerRadius,
			"goalBottom":   sim.GoalBottom,
			"goalTop":      sim.GoalTop,
			"goalDepth":    sim.GoalDepth,
		},
		"ballRadius":     sim.BallRadius,
		"carRadius":      sim.CarRadius,
		"carSpineLength": sim.CarSpineLength,
		"boostFull":      sim.BoostFull,
		"newMatch":       js.FuncOf(newMatch),
		"newOnlineMatch": js.FuncOf(newOnlineMatch),
	}))
	select {}
}

func newMatch(_ js.Value, args []js.Value) any {
	match := sim.NewMatch(args[0].Int())
	return map[string]any{
		"step": js.FuncOf(func(_ js.Value, args []js.Value) any {
			match.Step(readInputs(args[0], match))
			return nil
		}),
		"snapshot": js.FuncOf(func(js.Value, []js.Value) any { return snapshot(match) }),
	}
}

func newOnlineMatch(js.Value, []js.Value) any {
	client := &netplay.Client{}
	return map[string]any{
		"receive": js.FuncOf(func(_ js.Value, args []js.Value) any {
			message := make([]byte, args[0].Length())
			js.CopyBytesToGo(message, args[0])
			return client.Receive(message) == nil
		}),
		"ready": js.FuncOf(func(js.Value, []js.Value) any { return client.Ready() }),
		"seat":  js.FuncOf(func(js.Value, []js.Value) any { return client.Seat }),
		"code":  js.FuncOf(func(js.Value, []js.Value) any { return client.Code }),
		"step": js.FuncOf(func(_ js.Value, args []js.Value) any {
			message := client.Step(readInput(args[0]))
			bytes := js.Global().Get("Uint8Array").New(len(message))
			js.CopyBytesToJS(bytes, message)
			return bytes
		}),
		"snapshot": js.FuncOf(func(js.Value, []js.Value) any { return snapshot(client.View()) }),
	}
}

// A null input hands that car to the bot.
func readInputs(values js.Value, match *sim.Match) []sim.Input {
	inputs := make([]sim.Input, len(match.Cars))
	for i := range inputs {
		v := values.Index(i)
		if v.IsNull() {
			inputs[i] = match.BotInput(i)
			continue
		}
		inputs[i] = readInput(v)
	}
	return inputs
}

func readInput(v js.Value) sim.Input {
	return sim.Input{
		Move:  sim.Vec{X: v.Get("x").Float(), Y: v.Get("y").Float()},
		Jump:  v.Get("jump").Bool(),
		Boost: v.Get("boost").Bool(),
	}
}

func snapshot(m *sim.Match) map[string]any {
	cars := make([]any, len(m.Cars))
	for i, car := range m.Cars {
		cars[i] = map[string]any{
			"x": car.Position.X, "y": car.Position.Y, "angle": car.Angle,
			"facing": car.Facing, "boost": car.Boost, "boosting": car.Boosting,
			"airJump": !car.AirJumpUsed, "flipResets": car.FlipResets,
		}
	}
	return map[string]any{
		"ball":       map[string]any{"x": m.Ball.Position.X, "y": m.Ball.Position.Y, "angle": m.Ball.Angle},
		"cars":       cars,
		"phase":      int(m.Phase),
		"phaseTicks": m.PhaseTicks,
		"ticksLeft":  m.TicksLeft,
		"overtime":   m.Overtime,
		"leftScore":  m.LeftScore,
		"rightScore": m.RightScore,
	}
}
