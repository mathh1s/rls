import { readKeys, leftPlayer, readRightPlayer } from './keyboard'
import type { Input, OnlineMatch, Sim, Snapshot } from './sim'
import { readTouch } from './touch'

export interface Game {
  readonly player: number
  step(): void
  // Missing until the first state has arrived.
  snapshot(): Snapshot | undefined
  restart?(): void
  leave(): void
}

const readPlayer = (): Input => readTouch() ?? readKeys(leftPlayer)

export function practice(sim: Sim): Game {
  let match = sim.newMatch(1)
  return {
    player: 0,
    step: () => match.step([readPlayer(), readRightPlayer()]),
    snapshot: () => match.snapshot(),
    restart: () => { match = sim.newMatch(1) },
    leave() {},
  }
}

export interface OnlineEvents { joined(code: string): void; lost(reason: string): void }

export function online(sim: Sim, query: string, events: OnlineEvents): Game {
  const match: OnlineMatch = sim.newOnlineMatch()
  const socket = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/play?${query}`)
  socket.binaryType = 'arraybuffer'
  let left = false
  let announced = false

  socket.onmessage = ({ data }) => {
    match.receive(new Uint8Array(data))
    if (!announced) events.joined(match.code())
    announced = true
  }
  socket.onclose = ({ reason }) => {
    if (!left) events.lost(reason || 'Connection lost')
  }

  return {
    get player() { return match.seat() },
    step() {
      if (!match.ready() || socket.readyState !== WebSocket.OPEN) return
      socket.send(match.step(readPlayer()))
    },
    snapshot: () => match.ready() ? match.snapshot() : undefined,
    leave() {
      left = true
      socket.close()
    },
  }
}
