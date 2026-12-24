import { AnimatePresence, motion } from 'motion/react'
import { formatClock, plural } from '@/shared/lib/format'
import type { ClusterEvent } from './schema'

const VISIBLE = 5

const DESCRIPTIONS: Record<ClusterEvent['kind'], (event: ClusterEvent) => string> = {
  stopped: ({ nodeId }) => `You stopped ${nodeId}`,
  unreachable: ({ nodeId }) => `${nodeId} does not answer`,
  returned: ({ nodeId }) => `${nodeId} is running again`,
  caught_up: ({ nodeId, count }) =>
    `${nodeId} copied the ${plural(count, 'change')} that it missed`,
  leaderless: ({ nodeId }) => `${nodeId} no longer leads, the others vote`,
  elected: ({ nodeId }) => `${nodeId} won the vote and leads`,
}

const describe = (event: ClusterEvent) => DESCRIPTIONS[event.kind](event)

export const Timeline = ({ events }: { events: ClusterEvent[] }) => (
  <section aria-label="What happened">
    <h2 className="text-2xl tracking-tight">What happened</h2>
    <p className="mt-1 mb-5 text-fog">Newest first</p>
    <ol>
      <AnimatePresence initial={false} mode="popLayout">
        {events.slice(0, VISIBLE).map((event) => (
          <motion.li
            key={event.id}
            layout
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="border-t border-coal py-2.5 leading-snug"
          >
            {describe(event)}
            <span className="mt-0.5 block text-[13px] text-fog">
              {formatClock(event.at)}
              {event.term > 0 && `, term ${event.term}`}
            </span>
          </motion.li>
        ))}
      </AnimatePresence>
    </ol>
  </section>
)
