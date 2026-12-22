import * as THREE from 'three'
import type { Models } from './models'

// Where the backdrop picture was taken from, so its horizon lines up with the quay.
const shot = { distance: 197, z: -150, width: 236.7, height: 118.4, y: 32.7 }

export function createPort({ port, textures }: Models): THREE.Group {
  const world = new THREE.Group()
  // The light is already in the pictures, so none of this costs anything to shade.
  const baked = (map: THREE.Texture) => new THREE.MeshBasicMaterial({ map, toneMapped: false })
  const skins: Record<string, THREE.Material> = {
    deck: baked(textures.deck), near: baked(textures.near), far: baked(textures.far),
  }
  port.traverse((part) => {
    if (part instanceof THREE.Mesh) part.material = skins[part.name] ?? skins[part.parent!.name]
  })
  world.add(port, createBackdrop(textures.backdrop), createWater(), createShadowCatcher(port))
  return world
}

function createBackdrop(map: THREE.Texture): THREE.Mesh {
  const geometry = new THREE.PlaneGeometry(shot.width, shot.height)
  const uv = geometry.attributes.uv
  for (let i = 0; i < uv.count; i++) uv.setY(i, 1 - uv.getY(i))
  const backdrop = new THREE.Mesh(geometry, new THREE.MeshBasicMaterial({ map, toneMapped: false, depthWrite: false }))
  backdrop.position.set(0, shot.y, shot.z)
  backdrop.renderOrder = -1
  return backdrop
}

function createWater(): THREE.Mesh {
  const water = new THREE.Mesh(
    new THREE.PlaneGeometry(400, 120).rotateX(-Math.PI / 2),
    new THREE.MeshStandardMaterial({ color: '#1f5a70', roughness: 0.22, metalness: 0.1 }),
  )
  water.position.set(0, -8.5, 20)
  return water
}

function createShadowCatcher(port: THREE.Group): THREE.Mesh {
  let deck: THREE.Mesh | undefined
  port.traverse((part) => {
    if (part instanceof THREE.Mesh && (part.name === 'deck' || part.parent!.name === 'deck')) deck = part
  })
  const catcher = new THREE.Mesh(deck!.geometry, new THREE.ShadowMaterial({ color: '#1c1a2c', opacity: 0.55, polygonOffset: true, polygonOffsetFactor: -2 }))
  catcher.receiveShadow = true
  return catcher
}
