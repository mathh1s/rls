import type { Input } from './sim'

export interface Keys { left: string; right: string; up: string; down: string; jump: string; boost: string }

export const leftPlayer: Keys = {
  left: 'KeyA', right: 'KeyD', up: 'KeyW', down: 'KeyS', jump: 'Space', boost: 'ShiftLeft',
}
const rightPlayer: Keys = {
  left: 'ArrowLeft', right: 'ArrowRight', up: 'ArrowUp', down: 'ArrowDown', jump: 'Enter', boost: 'ShiftRight',
}

const held = new Set<string>()
const gameKeys = new Set([...Object.values(leftPlayer), ...Object.values(rightPlayer)])

addEventListener('keydown', (event) => {
  if (event.target instanceof HTMLInputElement) return
  if (gameKeys.has(event.code)) event.preventDefault()
  held.add(event.code)
})
addEventListener('keyup', (event) => held.delete(event.code))
addEventListener('blur', () => held.clear())

let rightPlayerJoined = false
const rightKeys = new Set(Object.values(rightPlayer))

export function readRightPlayer(): Input | null {
  rightPlayerJoined ||= [...held].some((code) => rightKeys.has(code))
  return rightPlayerJoined ? readKeys(rightPlayer) : null
}

export function readKeys(keys: Keys): Input {
  const x = Number(held.has(keys.right)) - Number(held.has(keys.left))
  const y = Number(held.has(keys.up)) - Number(held.has(keys.down))
  const length = Math.hypot(x, y) || 1
  return { x: x / length, y: y / length, jump: held.has(keys.jump), boost: held.has(keys.boost) }
}
