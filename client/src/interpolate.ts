import type { Snapshot } from './sim'

const mix = (from: number, to: number, t: number) => from + (to - from) * t
const mixAngle = (from: number, to: number, t: number) =>
  from + Math.atan2(Math.sin(to - from), Math.cos(to - from)) * t

// Screens rarely refresh at exactly the tick rate, so frames land between ticks.
export function interpolate(from: Snapshot, to: Snapshot, t: number): Snapshot {
  const kickoffReset = from.phase !== to.phase
  if (kickoffReset || from.cars.length !== to.cars.length) return to
  return {
    ...to,
    ball: {
      x: mix(from.ball.x, to.ball.x, t),
      y: mix(from.ball.y, to.ball.y, t),
      angle: mixAngle(from.ball.angle, to.ball.angle, t),
    },
    cars: to.cars.map((car, i) => {
      const before = from.cars[i]
      const turnedAround = before.facing !== car.facing
      return {
        ...car,
        x: mix(before.x, car.x, t),
        y: mix(before.y, car.y, t),
        angle: turnedAround ? car.angle : mixAngle(before.angle, car.angle, t),
      }
    }),
  }
}
