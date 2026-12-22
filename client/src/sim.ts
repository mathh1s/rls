export interface Input { x: number; y: number; jump: boolean; boost: boolean }

export interface CarState { x: number; y: number; angle: number; facing: number; boost: number; boosting: boolean; airJump: boolean; flipResets: number }

export const enum Phase { Kickoff, Playing, Celebrating, Finished }

export interface Snapshot {
  ball: { x: number; y: number; angle: number }
  cars: CarState[]
  phase: Phase
  phaseTicks: number
  ticksLeft: number
  overtime: boolean
  leftScore: number
  rightScore: number
}

// A car without input is driven by the bot.
export interface Match { step(inputs: (Input | null)[]): void; snapshot(): Snapshot }

export interface OnlineMatch {
  receive(message: Uint8Array): boolean
  ready(): boolean
  seat(): number
  code(): string
  step(input: Input): Uint8Array<ArrayBuffer>
  snapshot(): Snapshot
}

export interface Sim {
  tickRate: number
  arena: {
    halfWidth: number; height: number; cornerRadius: number
    goalBottom: number; goalTop: number; goalDepth: number
  }
  ballRadius: number
  carRadius: number
  carSpineLength: number
  boostFull: number
  newMatch(carsPerSide: number): Match
  newOnlineMatch(): OnlineMatch
}

declare global {
  class Go { importObject: WebAssembly.Imports; run(instance: WebAssembly.Instance): Promise<void> }
  var wedgeball: Sim
}

export async function loadSim(): Promise<Sim> {
  const go = new Go()
  const { instance } = await WebAssembly.instantiateStreaming(fetch('/sim.wasm'), go.importObject)
  void go.run(instance)
  return globalThis.wedgeball
}
