import type { Input } from './sim'

const stick = document.querySelector<HTMLElement>('#stick')!
const knob = stick.querySelector('i')!
const reach = 60

let move = { x: 0, y: 0 }

function moveStick(event: PointerEvent) {
  const box = stick.getBoundingClientRect()
  const x = (event.clientX - box.left - box.width / 2) / reach
  const y = (box.top + box.height / 2 - event.clientY) / reach
  const overshoot = Math.max(Math.hypot(x, y), 1)
  setMove(x / overshoot, y / overshoot)
}

function setMove(x: number, y: number) {
  move = { x, y }
  knob.style.transform = `translate(${x * reach}px, ${-y * reach}px)`
}

stick.addEventListener('pointerdown', (event) => {
  stick.setPointerCapture(event.pointerId)
  moveStick(event)
})
stick.addEventListener('pointermove', (event) => {
  if (stick.hasPointerCapture(event.pointerId)) moveStick(event)
})
stick.addEventListener('lostpointercapture', () => setMove(0, 0))

function holdButton(selector: string): () => boolean {
  const button = document.querySelector<HTMLElement>(selector)!
  button.addEventListener('pointerdown', (event) => {
    button.setPointerCapture(event.pointerId)
    button.classList.add('held')
  })
  button.addEventListener('lostpointercapture', () => button.classList.remove('held'))
  return () => button.classList.contains('held')
}

const jump = holdButton('#jump')
const boost = holdButton('#boost')

// Without a finger down the keyboard stays in charge, so an iPad with keys works too.
export function readTouch(): Input | undefined {
  const input = { ...move, jump: jump(), boost: boost() }
  const touched = move.x !== 0 || move.y !== 0 || input.jump || input.boost
  return touched ? input : undefined
}
