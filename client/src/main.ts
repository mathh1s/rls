import { createHud } from './hud'
import { interpolate } from './interpolate'
import { leftPlayer, readKeys, readRightPlayer } from './keyboard'
import { loadModels } from './scene/models'
import { createView } from './scene/view'
import { loadSim, Phase } from './sim'
import { readTouch } from './touch'

const carsPerSide = 1
const longestCatchUp = 250

const [sim, models] = await Promise.all([loadSim(), loadModels()])
document.querySelector('#loading')!.remove()
const draw = createView(document.querySelector<HTMLCanvasElement>('#game')!, sim, models, 2 * carsPerSide)
const updateHud = createHud(sim)
const tickLength = 1000 / sim.tickRate

let match = sim.newMatch(carsPerSide)
let previous = match.snapshot()
let current = previous
let last = performance.now()
let owed = 0

function restart() {
  match = sim.newMatch(carsPerSide)
  previous = current = match.snapshot()
}

addEventListener('keydown', (event) => {
  if (event.code === 'KeyR') restart()
})
addEventListener('pointerdown', () => {
  if (current.phase === Phase.Finished) restart()
})

function frame(now: number) {
  const elapsed = Math.min(now - last, longestCatchUp)
  last = now
  owed += elapsed
  while (owed >= tickLength) {
    match.step([readTouch() ?? readKeys(leftPlayer), readRightPlayer()])
    previous = current
    current = match.snapshot()
    owed -= tickLength
  }
  draw(interpolate(previous, current, owed / tickLength), elapsed / 1000)
  updateHud(current)
  requestAnimationFrame(frame)
}
requestAnimationFrame(frame)
