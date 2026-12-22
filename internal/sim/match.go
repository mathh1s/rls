package sim

type Phase int

const (
	Kickoff Phase = iota
	Playing
	Celebrating
	Finished
)

const (
	matchTicks       = 120 * TickRate
	kickoffTicks     = 3 * TickRate
	celebrationTicks = 5 * TickRate / 2

	kickoffFront   = 14.0
	kickoffSpacing = 4.0
)

type Match struct {
	Ball Ball
	Cars []Car // the left team first, then the right team
	// What each car was last told to do, the best guess for what it does next.
	Inputs []Input

	Phase      Phase
	PhaseTicks int // ticks left in a kickoff or celebration
	TicksLeft  int
	Overtime   bool
	LeftScore  int
	RightScore int
}

func NewMatch(carsPerSide int) *Match {
	m := &Match{Cars: make([]Car, 2*carsPerSide), Inputs: make([]Input, 2*carsPerSide), TicksLeft: matchTicks}
	m.startKickoff()
	return m
}

func (m *Match) startKickoff() {
	m.Phase, m.PhaseTicks = Kickoff, kickoffTicks
	m.Ball = Ball{Position: Vec{0, BallRadius}}
	perSide := len(m.Cars) / 2
	for i := range m.Cars {
		side := Left
		if i >= perSide {
			side = Right
		}
		x := float64(side) * (kickoffFront + kickoffSpacing*float64(i%perSide))
		m.Cars[i] = NewCar(Vec{x, CarRadius}, side)
	}
}

func (m *Match) Step(inputs []Input) {
	copy(m.Inputs, inputs)
	switch m.Phase {
	case Kickoff:
		if m.PhaseTicks--; m.PhaseTicks == 0 {
			m.Phase = Playing
		}
	case Playing:
		step(&m.Ball, m.Cars, inputs)
		m.play()
	case Celebrating:
		step(&m.Ball, m.Cars, inputs)
		if m.PhaseTicks--; m.PhaseTicks == 0 {
			m.afterGoal()
		}
	}
}

func (m *Match) play() {
	if !m.Overtime {
		m.TicksLeft--
	}
	if goal, ok := GoalEntered(m.Ball); ok {
		if goal == Left {
			m.RightScore++
		} else {
			m.LeftScore++
		}
		m.Phase, m.PhaseTicks = Celebrating, celebrationTicks
		return
	}
	if m.TicksLeft == 0 && !m.Overtime {
		m.timeUp()
	}
}

func (m *Match) afterGoal() {
	switch {
	case m.Overtime:
		m.Phase = Finished
	case m.TicksLeft == 0:
		m.timeUp()
	default:
		m.startKickoff()
	}
}

// timeUp ends the match, or starts sudden death on a draw.
func (m *Match) timeUp() {
	if m.LeftScore != m.RightScore {
		m.Phase = Finished
		return
	}
	m.Overtime = true
	m.startKickoff()
}
