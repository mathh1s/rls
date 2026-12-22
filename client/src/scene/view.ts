import * as THREE from 'three'
import type { Sim, Snapshot } from '../sim'
import { teams } from '../teams'
import { FollowCamera } from './camera'
import { CarView } from './car'
import { Effects } from './effects'
import type { Models } from './models'
import { Particles } from './particles'
import { createPort } from './port'

const maxPixelRatio = 2
const laneSpacing = 1.7

export function createView(element: HTMLCanvasElement, sim: Sim, models: Models) {
  const renderer = new THREE.WebGLRenderer({ canvas: element, antialias: true, powerPreference: 'high-performance' })
  renderer.toneMapping = THREE.ACESFilmicToneMapping
  renderer.toneMappingExposure = 1.05
  renderer.shadowMap.enabled = true
  renderer.shadowMap.type = THREE.PCFShadowMap

  const scene = new THREE.Scene()
  scene.background = new THREE.Color('#2a5b6e')
  scene.environment = createReflections(renderer, models.textures.reflections)
  scene.environmentIntensity = 0.9
  scene.add(createPort(models), ...createLights())

  models.ball.traverse((part) => { part.castShadow = true })
  const particles = new Particles()
  const effects = new Effects(particles)
  scene.add(models.ball, particles.object)

  let cars: CarView[] = []
  function seatCars(count: number) {
    for (const car of cars) scene.remove(car.object)
    cars = Array.from({ length: count }, (_, i) => {
      const lane = ((count - 1) / 2 - i) * laneSpacing
      return new CarView(models.car, teams[i < count / 2 ? 0 : 1].color, lane, sim)
    })
    for (const car of cars) scene.add(car.object)
  }

  const follow = new FollowCamera(sim)

  function fitWindow() {
    renderer.setPixelRatio(Math.min(devicePixelRatio, maxPixelRatio))
    renderer.setSize(innerWidth, innerHeight, false)
    follow.camera.aspect = innerWidth / innerHeight
    follow.camera.updateProjectionMatrix()
    const halfAngle = THREE.MathUtils.degToRad(follow.camera.fov / 2)
    particles.setScale(element.height / 2 / Math.tan(halfAngle))
  }
  addEventListener('resize', fitWindow)
  fitWindow()

  function draw(state: Snapshot, player: number, seconds: number) {
    if (cars.length !== state.cars.length) seatCars(state.cars.length)
    state.cars.forEach((car, i) => cars[i].update(car, seconds))
    models.ball.position.set(state.ball.x, state.ball.y, 0)
    models.ball.rotation.z = state.ball.angle
    effects.update(state, seconds)
    particles.update(seconds)
    follow.update(state, player, effects.shake, seconds)
    renderer.render(scene, follow.camera)
  }
  return { draw }
}

function createReflections(renderer: THREE.WebGLRenderer, picture: THREE.Texture): THREE.Texture {
  picture.mapping = THREE.EquirectangularReflectionMapping
  const generator = new THREE.PMREMGenerator(renderer)
  const reflections = generator.fromEquirectangular(picture).texture
  generator.dispose()
  return reflections
}

// Matches the sun that was used to light the port.
function createLights(): THREE.Object3D[] {
  const sun = new THREE.DirectionalLight('#ffd9a8', 3.6)
  sun.position.set(-31, 26, 31)
  sun.castShadow = true
  sun.shadow.mapSize.set(2048, 1024)
  sun.shadow.camera.left = -38
  sun.shadow.camera.right = 38
  sun.shadow.camera.top = 19
  sun.shadow.camera.bottom = -19
  sun.shadow.camera.far = 110
  sun.shadow.radius = 3
  sun.target.position.set(0, 4, 0)
  return [sun, sun.target]
}
