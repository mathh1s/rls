import { Phase, type Snapshot } from '../sim'
import { teams } from '../teams'
import type { Particles } from './particles'

const hardHit = 5
const teleport = 5

export class Effects {
  private last?: Snapshot
  private lastSpeed = { x: 0, y: 0 }
  shake = 0

  constructor(private readonly particles: Particles) {}

  update(state: Snapshot, seconds: number) {
    this.shake *= Math.exp(-9 * seconds)
    if (this.last?.cars.length === state.cars.length && seconds > 0) {
      this.showHits(state, this.last, seconds)
      this.showFlipResets(state, this.last)
      if (state.phase === Phase.Celebrating && this.last.phase === Phase.Playing) this.celebrate(state)
    }
    this.showBoost(state)
    this.last = state
  }

  private showHits(state: Snapshot, last: Snapshot, seconds: number) {
    const moved = { x: state.ball.x - last.ball.x, y: state.ball.y - last.ball.y }
    if (Math.hypot(moved.x, moved.y) > teleport) return
    const speed = { x: moved.x / seconds, y: moved.y / seconds }
    const change = Math.hypot(speed.x - this.lastSpeed.x, speed.y - this.lastSpeed.y)
    this.lastSpeed = speed
    const touching = state.cars.find((car) => Math.hypot(car.x - state.ball.x, car.y - state.ball.y) < 3.4)
    if (change < hardHit || !touching) return
    const power = Math.min(change / 25, 1)
    this.shake = Math.max(this.shake, power * 0.35)
    this.particles.burst((touching.x + state.ball.x) / 2, (touching.y + state.ball.y) / 2, {
      count: Math.round(8 + power * 26), speed: 5 + power * 11, life: 0.45, size: 0.4, colors: ['#fff2cf', '#ffc46b'], gravity: 14,
    })
  }

  private showFlipResets(state: Snapshot, last: Snapshot) {
    state.cars.forEach((car, i) => {
      if (car.flipResets <= last.cars[i].flipResets) return
      this.particles.burst(car.x, car.y, { count: 40, speed: 9, life: 0.5, size: 0.5, colors: ['#8fe9ff', '#ffffff'], gravity: 0 })
    })
  }

  private showBoost(state: Snapshot) {
    for (const car of state.cars) {
      if (!car.boosting) continue
      const back = { x: -Math.cos(car.angle), y: -Math.sin(car.angle) }
      this.particles.burst(car.x + back.x * 1.7, car.y + back.y * 1.7, {
        count: 2, speed: 1.2, life: 0.5, size: 0.75, colors: ['#ff9a3d', '#ffd27a', '#ff6a3d'], gravity: -2,
      }, { x: back.x * 6, y: back.y * 6 })
    }
  }

  private celebrate(state: Snapshot) {
    const scorer = state.ball.x > 0 ? 0 : 1
    this.shake = 1
    for (const [count, speed, life, size] of [[120, 24, 1.3, 0.7], [70, 11, 1.8, 1.3]]) {
      this.particles.burst(state.ball.x, state.ball.y, {
        count, speed, life, size, colors: [teams[scorer].color, '#fff2cf', '#ffd27a'], gravity: 7,
      }, { x: -Math.sign(state.ball.x) * 7, y: 2 })
    }
  }
}
