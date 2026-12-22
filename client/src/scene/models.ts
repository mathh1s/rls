import * as THREE from 'three'
import { GLTFLoader } from 'three/addons/loaders/GLTFLoader.js'

export interface Models {
  car: THREE.Group
  ball: THREE.Group
  port: THREE.Group
  textures: { deck: THREE.Texture; near: THREE.Texture; far: THREE.Texture; backdrop: THREE.Texture; reflections: THREE.Texture }
}

export async function loadModels(): Promise<Models> {
  const [car, ball, port, deck, near, far, backdrop, reflections] = await Promise.all([
    loadModel('/car.glb'), loadModel('/ball.glb'), loadModel('/port.glb'),
    loadTexture('/deck.jpg'), loadTexture('/near.jpg'), loadTexture('/far.jpg'),
    loadTexture('/backdrop.jpg'), loadTexture('/reflections.jpg'),
  ])
  return { car, ball, port, textures: { deck, near, far, backdrop, reflections } }
}

async function loadModel(url: string): Promise<THREE.Group> {
  const data = await (await fetch(url)).arrayBuffer()
  return (await new GLTFLoader().parseAsync(data, '')).scene
}

async function loadTexture(url: string): Promise<THREE.Texture> {
  const image = await createImageBitmap(await (await fetch(url)).blob(), { imageOrientation: 'none' })
  const texture = new THREE.Texture(image)
  texture.flipY = false
  texture.colorSpace = THREE.SRGBColorSpace
  texture.anisotropy = 8
  texture.needsUpdate = true
  return texture
}
