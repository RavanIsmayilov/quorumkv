import { cn } from '@/shared/lib/cn'
import { NodeMenu } from './node-menu'
import { type Point, RING, ringPoints, toPercent } from './ring-layout'
import { RingLinks } from './ring-links'
import type { Cluster, ClusterNode } from './schema'
import { isRunning, nodeLabel } from './selectors'

function nodeStyle(node: ClusterNode, leads: boolean) {
  if (leads) return 'border-signal bg-signal text-white hover:bg-signal-deep'
  if (!isRunning(node)) return 'border-dashed border-pebble bg-sand text-slate hover:border-ink'
  return 'border-ink bg-paper hover:bg-sand'
}

interface RingNodeProps {
  node: ClusterNode
  cluster: Cluster
  point: Point
}

function RingNode({ node, cluster, point }: RingNodeProps) {
  const leads = node.id === cluster.leaderId
  const radius = leads ? RING.leaderRadius : RING.nodeRadius
  const label = nodeLabel(node)
  return (
    <NodeMenu
      node={node}
      cluster={cluster}
      trigger={
        <button
          type="button"
          aria-label={`${node.id}, ${label}`}
          style={{ ...toPercent(point), width: `${(200 * radius) / RING.width}%` }}
          className={cn(
            'absolute grid aspect-square min-w-19 -translate-1/2 place-content-center rounded-full border-2 text-center transition-all duration-300 disabled:cursor-default!',
            nodeStyle(node, leads),
          )}
        />
      }
    >
      <span className={cn('leading-tight font-semibold', leads && 'text-[17px]')}>{node.id}</span>
      <span
        className={cn('max-w-16 text-xs leading-tight', isRunning(node) && !leads && 'text-slate')}
      >
        {label}
      </span>
    </NodeMenu>
  )
}

export function ClusterRing({ cluster }: { cluster: Cluster }) {
  const points = ringPoints(cluster.nodes.length)
  const placed = cluster.nodes.flatMap((node, position) => {
    const point = points[position]
    return point ? [{ node, point }] : []
  })
  const leader = placed.find(({ node }) => node.id === cluster.leaderId)
  return (
    <section
      aria-label="Nodes"
      style={{ aspectRatio: `${RING.width} / ${RING.height}` }}
      className="relative mx-auto w-full max-w-110"
    >
      {leader && (
        <RingLinks
          leader={leader.point}
          pulse={cluster.commitIndex}
          others={placed
            .filter(({ node }) => node !== leader.node)
            .map(({ node, point }) => ({ id: node.id, point, running: isRunning(node) }))}
        />
      )}
      {placed.map(({ node, point }) => (
        <RingNode key={node.id} node={node} cluster={cluster} point={point} />
      ))}
    </section>
  )
}
