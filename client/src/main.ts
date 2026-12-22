import { online, practice, type Game } from './game'
import { createHud } from './hud'
import { interpolate } from './interpolate'
import { createMenu } from './menu'
import { blockPageZoom } from './zoom'
import { loadModels } from './scene/models'
import { createView } from './scene/view'
import { loadSim, Phase, type Snapshot } from './sim'

const longestCatchUp = 250

blockPageZoom()

const [sim, models] = await Promise.all([loadSim(), loadModels()])
const view = createView(document.querySelector<HTMLCanvasElement>('#game')!, sim, models)
const updateHud = createHud(sim)
const tickLength = 1000 / sim.tickRate

let game: Game = practice(sim)
let previous: Snapshot | undefined
let current: Snapshot | undefined
let last = performance.now()
let owed = 0

function play(next: Game) {
  game.leave()
  game = next
  previous = current = undefined
}

const menu = createMenu({
  practice: () => play(practice(sim)),
  online: (query) => play(online(sim, query, {
    joined: menuRoom,
    lost(reason) {
      play(practice(sim))
      menu.show(reason)
    },
  })),
  leave: () => play(practice(sim)),
})

function menuRoom(code: string) { menu.showRoom(code) }

function restart() {
  if (current?.phase === Phase.Finished) game.restart?.()
}
addEventListener('keydown', (event) => {
  if (event.code === 'KeyR') restart()
})
addEventListener('pointerdown', restart)

function frame(now: number) {
  const elapsed = Math.min(now - last, longestCatchUp)
  last = now
  owed += elapsed
  while (owed >= tickLength) {
    game.step()
    previous = current
    current = game.snapshot()
    owed -= tickLength
  }
  if (current) {
    view.draw(interpolate(previous ?? current, current, owed / tickLength), game.player, elapsed / 1000)
    updateHud(current, game.player)
  }
  requestAnimationFrame(frame)
}
document.querySelector('#loading')!.remove()
menu.show()
requestAnimationFrame(frame)
