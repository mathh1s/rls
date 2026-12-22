import * as THREE from 'three'
import type { CarState, Sim } from '../sim'

const frontWheelRadius = 0.32
const turnSmoothing = 13
const sideways = new THREE.Vector3(0, 0, 1)
const lengthways = new THREE.Vector3(1, 0, 0)
const upsideDown = new THREE.Quaternion().setFromAxisAngle(lengthways, Math.PI)
const still = new THREE.Quaternion()

export class CarView {
  readonly object = new THREE.Group()
  private readonly model: THREE.Object3D
  private readonly wheels: THREE.Object3D[]
  private readonly flame = createFlame()
  private readonly leftover = new THREE.Quaternion()
  private readonly target = new THREE.Quaternion()
  private lastFacing = 0
  private lastX = 0
  private lastY = 0

  // Cars drive through each other, so each keeps to its own lane in depth.
  constructor(template: THREE.Object3D, color: string, private readonly lane: number, sim: Sim) {
    this.model = template.clone(true)
    paint(this.model, color)
    this.wheels = ['wheel_front', 'wheel_rear'].map((name) => this.model.getObjectByName(name)!)
    this.flame.position.x = -sim.carSpineLength / 2 - sim.carRadius - 0.25
    this.model.add(this.flame)
    this.object.add(this.model)
  }

  update(car: CarState, seconds: number) {
    this.object.position.set(car.x, car.y, this.lane)
    this.turn(car, seconds)

    const travelled = Math.cos(car.angle) * (car.x - this.lastX) + Math.sin(car.angle) * (car.y - this.lastY)
    const teleported = Math.abs(travelled) > 3
    if (!teleported) for (const wheel of this.wheels) wheel.rotateZ(-travelled / frontWheelRadius)
    this.lastX = car.x
    this.lastY = car.y

    this.flame.visible = car.boosting
    this.flame.scale.set(0.8 + Math.random() * 0.5, 1, 1)
  }

  // The physics turns the car around in one tick, this spreads the turn over a few frames.
  private turn(car: CarState, seconds: number) {
    this.target.setFromAxisAngle(sideways, car.angle)
    if (car.facing < 0) this.target.multiply(upsideDown)
    if (this.lastFacing !== 0 && car.facing !== this.lastFacing) {
      this.leftover.copy(this.target).invert().multiply(this.model.quaternion)
    }
    this.lastFacing = car.facing
    this.leftover.slerp(still, 1 - Math.exp(-turnSmoothing * seconds))
    this.model.quaternion.copy(this.target).multiply(this.leftover)
  }
}

function paint(model: THREE.Object3D, color: string) {
  model.traverse((part) => {
    if (!(part instanceof THREE.Mesh)) return
    part.castShadow = true
    if (part.material.name !== 'paint') return
    part.material = new THREE.MeshPhysicalMaterial({ color, roughness: 0.38, metalness: 0.15, clearcoat: 1, clearcoatRoughness: 0.12 })
  })
}

function createFlame(): THREE.Group {
  const flame = new THREE.Group()
  for (const [radius, length, color] of [[0.26, 1.5, '#ff8a2e'], [0.14, 0.9, '#fff4d6']] as const) {
    const cone = new THREE.ConeGeometry(radius, length, 14).rotateZ(Math.PI / 2).translate(-length / 2, 0, 0)
    flame.add(new THREE.Mesh(cone, new THREE.MeshBasicMaterial({
      color, transparent: true, opacity: 0.9, blending: THREE.AdditiveBlending, depthWrite: false, toneMapped: false,
    })))
  }
  return flame
}
