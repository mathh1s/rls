package sim

import "testing"

func playUntil(t *testing.T, m *Match, phase Phase) {
	t.Helper()
	for range matchTicks + kickoffTicks {
		if m.Phase == phase {
			return
		}
		m.Step(make([]Input, len(m.Cars)))
	}
	t.Fatalf("never reached phase %d: %+v", phase, m)
}

func shootAt(m *Match, side Side) {
	m.Ball = Ball{Position: Vec{float64(side) * 25, 8}, Velocity: Vec{float64(side) * 40, 0}}
}

func TestGoalCountsOnceForTheOtherTeam(t *testing.T) {
	m := NewMatch(1)
	playUntil(t, m, Playing)
	shootAt(m, Right)
	playUntil(t, m, Celebrating)
	playUntil(t, m, Kickoff)
	if m.LeftScore != 1 || m.RightScore != 0 {
		t.Fatalf("score %d:%d", m.LeftScore, m.RightScore)
	}
}

func TestDrawGoesToSuddenDeath(t *testing.T) {
	m := NewMatch(1)
	playUntil(t, m, Playing)
	m.TicksLeft = 1
	m.Step(make([]Input, 2))
	if !m.Overtime || m.Phase != Kickoff {
		t.Fatalf("no overtime after a draw: %+v", m)
	}
	playUntil(t, m, Playing)
	shootAt(m, Left)
	playUntil(t, m, Finished)
	if m.RightScore != 1 {
		t.Fatalf("overtime goal not counted: %+v", m)
	}
}

func TestLastSecondEqualizerStillGetsOvertime(t *testing.T) {
	m := NewMatch(1)
	m.LeftScore = 1
	playUntil(t, m, Playing)
	m.TicksLeft = 1
	m.Ball = Ball{Position: Vec{-HalfWidth - BallRadius - 0.1, 8}}
	playUntil(t, m, Celebrating)
	playUntil(t, m, Kickoff)
	if !m.Overtime {
		t.Fatalf("match ended level: %+v", m)
	}
}
