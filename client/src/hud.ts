import { Phase, type Sim, type Snapshot } from './sim'
import { teams } from './teams'

const find = (id: string) => document.getElementById(id)!

export function createHud(sim: Sim) {
  const [left, right, clock, message, boost, jump] = ['left', 'right', 'clock', 'message', 'boost', 'jump'].map(find)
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
        return `${winner} wins`
      }
    }
  }

  let resets = 0
  function showFlipReset({ flipResets }: Snapshot['cars'][number]) {
    if (flipResets > resets) {
      jump.classList.remove('reset')
      void jump.offsetWidth // restarts the animation
      jump.classList.add('reset')
    }
    resets = flipResets
  }

  return (state: Snapshot, player: number) => {
    const own = state.cars[player]
    const seconds = Math.ceil(state.ticksLeft / sim.tickRate)
    write(left, String(state.leftScore))
    write(right, String(state.rightScore))
    write(clock, state.overtime ? 'Overtime' : `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`)
    write(message, messageFor(state))
    showFlipReset(own)
    jump.classList.toggle('used', !own.airJump)
    boost.style.setProperty('--level', `${Math.round((own.boost / sim.boostFull) * 100)}%`)
  }
}
