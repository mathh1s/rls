import { Phase, type Sim, type Snapshot } from './sim'
import { teams } from './teams'

const find = (id: string) => document.getElementById(id)!

export function createHud(sim: Sim) {
  const [left, right, clock, message, boost] = ['left', 'right', 'clock', 'message', 'boost'].map(find)
  const shown = new Map<HTMLElement, string>()

  // Touching the DOM only on change keeps layout out of the frame.
  function write(element: HTMLElement, text: string) {
    if (shown.get(element) === text) return
    shown.set(element, text)
    element.textContent = text
  }

  function messageFor(state: Snapshot): string {
    switch (state.phase) {
      case Phase.Kickoff: return String(Math.ceil(state.phaseTicks / sim.tickRate))
      case Phase.Playing: return ''
      case Phase.Celebrating: return 'Goal!'
      case Phase.Finished: {
        const winner = teams[state.leftScore > state.rightScore ? 0 : 1].name
        return `${winner} wins. Tap or press R`
      }
    }
  }

  return (state: Snapshot) => {
    const seconds = Math.ceil(state.ticksLeft / sim.tickRate)
    write(left, String(state.leftScore))
    write(right, String(state.rightScore))
    write(clock, state.overtime ? 'Overtime' : `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`)
    write(message, messageFor(state))
    boost.style.setProperty('--level', `${Math.round((state.cars[0].boost / sim.boostFull) * 100)}%`)
  }
}
