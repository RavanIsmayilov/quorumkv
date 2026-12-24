export const RING = { width: 440, height: 380, radius: 140, nodeRadius: 41, leaderRadius: 51 }

export interface Point {
  x: number
  y: number
}

export function ringPoints(count: number): Point[] {
  const center = { x: RING.width / 2, y: RING.height / 2 + (count % 2 ? 11 : 0) }
  const radius = count > 1 ? RING.radius : 0
  return Array.from({ length: count }, (_, position) => {
    const angle = (2 * Math.PI * position) / count - Math.PI / 2
    return {
      x: center.x + radius * 1.18 * Math.cos(angle),
      y: center.y + radius * Math.sin(angle),
    }
  })
}

export const toPercent = ({ x, y }: Point) => ({
  left: `${(100 * x) / RING.width}%`,
  top: `${(100 * y) / RING.height}%`,
})
