import { Tooltip } from '@base-ui/react/tooltip'
import { cn } from '@/shared/lib/cn'
import { formatNumber } from '@/shared/lib/format'
import { type BlockState, blockOf, type LogBlock, windowOf } from './log-window'
import type { Cluster, ClusterNode } from './schema'
import { isRunning, nodeLabel } from './selectors'
import { WriterPanel } from './writer-panel'

const WINDOW = 11
const PHONE_WINDOW = 4

const BLOCK_STYLE: Record<BlockState, string> = {
  missing: 'border border-dashed border-seam',
  waiting: 'border border-signal-soft text-signal-soft',
  newest: 'bg-signal text-white',
  election: 'bg-paper text-ink',
  saved: 'bg-coal text-mist',
}

const blockClass = (state: BlockState, position: number) =>
  cn(
    'grid h-8 place-items-center rounded-control font-mono text-[13px]',
    position < WINDOW - PHONE_WINDOW && 'max-md:hidden',
    BLOCK_STYLE[state],
  )

function Block({ block, position }: { block: LogBlock; position: number }) {
  if (block.state === 'missing') return <span className={blockClass('missing', position)} />
  return (
    <Tooltip.Root>
      <Tooltip.Trigger
        render={<span />}
        className={blockClass(block.state, position)}
        data-state={block.state}
      >
        {block.index}
      </Tooltip.Trigger>
      <Tooltip.Portal>
        <Tooltip.Positioner sideOffset={6}>
          <Tooltip.Popup className="rounded-control bg-paper px-3 py-2 text-sm text-ink shadow-popup">
            {block.kind}
            {block.term !== null && <span className="text-slate">, term {block.term}</span>}
          </Tooltip.Popup>
        </Tooltip.Positioner>
      </Tooltip.Portal>
    </Tooltip.Root>
  )
}

function behindText(node: ClusterNode, cluster: Cluster) {
  const missing = Math.max(0, cluster.commitIndex - node.lastIndex)
  return missing ? `misses ${formatNumber(missing)}` : 'has every change'
}

interface LaneProps {
  node: ClusterNode
  cluster: Cluster
  window: number[]
}

const Lane = ({ node, cluster, window }: LaneProps) => (
  <li
    aria-label={`${node.id}, ${nodeLabel(node)}, ${behindText(node, cluster)}`}
    className="grid grid-cols-[4rem_1fr] items-center gap-x-3 border-t border-coal py-2.5 md:grid-cols-[3.9rem_7.5rem_1fr]"
  >
    <b className={cn('font-medium', !isRunning(node) && 'text-fog')}>{node.id}</b>
    <span
      className={cn(
        'text-sm text-fog max-md:col-start-1 max-md:row-start-2',
        node.id === cluster.leaderId && 'text-signal-soft',
      )}
    >
      {nodeLabel(node)}
    </span>
    <div
      aria-hidden="true"
      className={cn(
        'grid grid-cols-4 gap-1 max-md:col-start-2 max-md:row-span-2 max-md:row-start-1 md:grid-cols-11',
        !isRunning(node) && 'opacity-55',
      )}
    >
      {window.map((index, position) => (
        <Block key={index} block={blockOf(node, index, cluster)} position={position} />
      ))}
    </div>
  </li>
)

export function LogLanes({ cluster }: { cluster: Cluster }) {
  const window = windowOf(cluster, WINDOW)
  return (
    <section aria-label="The log of every node">
      <div className="mb-5 flex flex-wrap items-start justify-between gap-x-8 gap-y-4">
        <div>
          <h2 className="text-2xl tracking-tight">The same log on every node</h2>
          <p className="mt-1 text-fog">
            Each block is one change. It counts once {cluster.majority} nodes have it.
          </p>
        </div>
        {cluster.writer && <WriterPanel writer={cluster.writer} />}
      </div>
      <Tooltip.Provider delay={150}>
        <ul>
          {cluster.nodes.map((node) => (
            <Lane key={node.id} node={node} cluster={cluster} window={window} />
          ))}
        </ul>
      </Tooltip.Provider>
    </section>
  )
}
