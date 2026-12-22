import * as THREE from 'three'
import type { Sim, Snapshot } from '../sim'

const smoothing = 4.5
const nearestView = 15
const widestView = 27
const playerMargin = 6
const lookDown = 0.1

export class FollowCamera {
  readonly camera = new THREE.PerspectiveCamera(30, 1, 5, 600)
  private readonly focus = new THREE.Vector3(0, 7, 20)

  constructor(private readonly sim: Sim) {}

  update({ ball, cars }: Snapshot, player: number, shake: number, seconds: number) {
    const car = cars[player]
    const { halfWidth, goalDepth } = this.sim.arena
    const apart = Math.max(Math.abs(ball.x - car.x), Math.abs(ball.y - car.y) * this.camera.aspect)
    const halfView = THREE.MathUtils.clamp(apart / 2 + 7, nearestView, widestView)
    const halfHeight = halfView / this.camera.aspect
    const limit = Math.max(halfWidth + goalDepth + 3 - halfView, 0)
    const between = THREE.MathUtils.clamp((car.x + ball.x) / 2, -limit, limit)
    const slack = halfView - playerMargin
    const target = new THREE.Vector3(
      THREE.MathUtils.clamp(between, car.x - slack, car.x + slack),
      Math.max((car.y + ball.y) / 2, halfHeight - 5),
      halfView,
    )
    this.focus.lerp(target, 1 - Math.exp(-smoothing * seconds))

    const halfAngle = THREE.MathUtils.degToRad(this.camera.fov / 2)
    const distance = this.focus.z / this.camera.aspect / Math.tan(halfAngle)
    const jolt = () => (Math.random() - 0.5) * shake
    this.camera.position.set(this.focus.x + jolt(), this.focus.y + distance * lookDown + jolt(), distance)
    this.camera.lookAt(this.focus.x + jolt(), this.focus.y, 0)
  }
}
