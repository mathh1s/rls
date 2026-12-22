import * as THREE from 'three'

const capacity = 420

interface Puff { x: number; y: number; z: number; vx: number; vy: number; vz: number; life: number; age: number; size: number; color: THREE.Color; gravity: number }

export interface Burst { count: number; speed: number; life: number; size: number; colors: string[]; gravity: number }

export class Particles {
  readonly object: THREE.Points
  private readonly puffs: Puff[] = []
  private readonly positions = new Float32Array(capacity * 3)
  private readonly colors = new Float32Array(capacity * 4)
  private readonly sizes = new Float32Array(capacity)
  private readonly geometry = new THREE.BufferGeometry()

  constructor() {
    this.geometry.setAttribute('position', new THREE.BufferAttribute(this.positions, 3))
    this.geometry.setAttribute('tint', new THREE.BufferAttribute(this.colors, 4))
    this.geometry.setAttribute('size', new THREE.BufferAttribute(this.sizes, 1))
    this.object = new THREE.Points(this.geometry, new THREE.ShaderMaterial({
      transparent: true,
      depthWrite: false,
      blending: THREE.AdditiveBlending,
      uniforms: { scale: { value: 1 } },
      vertexShader: `
        attribute vec4 tint; attribute float size; uniform float scale; varying vec4 color;
        void main() {
          color = tint;
          vec4 seen = modelViewMatrix * vec4(position, 1.0);
          gl_PointSize = size * scale / -seen.z;
          gl_Position = projectionMatrix * seen;
        }`,
      fragmentShader: `
        varying vec4 color;
        void main() {
          float edge = 1.0 - smoothstep(0.1, 0.5, length(gl_PointCoord - 0.5));
          gl_FragColor = vec4(color.rgb, color.a * edge);
          #include <colorspace_fragment>
        }`,
    }))
    this.object.frustumCulled = false
  }

  setScale(pixelsPerUnitAtDistanceOne: number) {
    (this.object.material as THREE.ShaderMaterial).uniforms.scale.value = pixelsPerUnitAtDistanceOne
  }

  burst(x: number, y: number, { count, speed, life, size, colors, gravity }: Burst, push = { x: 0, y: 0 }) {
    for (let i = 0; i < count; i++) {
      if (this.puffs.length >= capacity) this.puffs.shift()
      const direction = new THREE.Vector3().randomDirection().multiplyScalar(speed * (0.3 + 0.7 * Math.random()))
      this.puffs.push({
        x, y, z: 0, vx: direction.x + push.x, vy: direction.y + push.y, vz: direction.z * 0.6,
        life: life * (0.5 + Math.random() * 0.5), age: 0, size: size * (0.6 + Math.random() * 0.8),
        color: new THREE.Color(colors[Math.floor(Math.random() * colors.length)]), gravity,
      })
    }
  }

  update(seconds: number) {
    let alive = 0
    for (const puff of this.puffs) {
      puff.age += seconds
      if (puff.age >= puff.life) continue
      puff.vy -= puff.gravity * seconds
      puff.x += puff.vx * seconds
      puff.y += puff.vy * seconds
      puff.z += puff.vz * seconds
      const left = 1 - puff.age / puff.life
      this.positions.set([puff.x, puff.y, puff.z], alive * 3)
      this.colors.set([puff.color.r, puff.color.g, puff.color.b, left * left], alive * 4)
      this.sizes[alive] = puff.size * (1.4 - 0.6 * left)
      this.puffs[alive++] = puff
    }
    this.puffs.length = alive
    this.geometry.setDrawRange(0, alive)
    for (const name of ['position', 'tint', 'size']) this.geometry.attributes[name].needsUpdate = true
  }
}
