import { motion } from 'motion/react'
import { type Point, RING } from './ring-layout'

interface LinkProps {
  from: Point
  to: Point
  running: boolean
  pulse: number
}

const Link = ({ from, to, running, pulse }: LinkProps) => (
  <>
    <line
      x1={from.x}
      y1={from.y}
      x2={to.x}
      y2={to.y}
      strokeWidth="2"
      strokeDasharray={running ? undefined : '3 7'}
      className={running ? 'stroke-pebble' : 'stroke-rule'}
    />
    {running && (
      <motion.circle
        key={pulse}
        r="5"
        className="fill-signal"
        initial={{ cx: from.x, cy: from.y, opacity: 1 }}
        animate={{ cx: to.x, cy: to.y, opacity: [1, 1, 0] }}
        transition={{ duration: 0.45, ease: 'easeInOut' }}
      />
    )}
  </>
)

interface RingLinksProps {
  leader: Point
  others: { id: string; point: Point; running: boolean }[]
  pulse: number
}

export const RingLinks = ({ leader, others, pulse }: RingLinksProps) => (
  <svg
    aria-hidden="true"
    viewBox={`0 0 ${RING.width} ${RING.height}`}
    className="absolute inset-0 size-full"
  >
    {others.map(({ id, point, running }) => (
      <Link key={id} from={leader} to={point} running={running} pulse={pulse} />
    ))}
  </svg>
)
