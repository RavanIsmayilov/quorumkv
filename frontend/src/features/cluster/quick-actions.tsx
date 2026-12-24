import { Button } from '@/shared/ui/button'
import { type NodeAction, useNodeAction } from './api'
import type { Cluster } from './schema'
import { downNodes } from './selectors'

export function QuickActions({ cluster }: { cluster: Cluster }) {
  const { mutate, isPending } = useNodeAction()
  const run = (nodeId: string, action: NodeAction) => () => mutate({ nodeId, action })
  const [down] = downNodes(cluster)
  if (!cluster.canControlNodes) return null
  return (
    <div className="flex flex-wrap gap-2">
      {down && (
        <Button variant="primary" busy={isPending} onClick={run(down.id, 'start')}>
          Start {down.id}
        </Button>
      )}
      {cluster.leaderId && (
        <Button
          variant={down ? 'secondary' : 'primary'}
          busy={isPending}
          onClick={run(cluster.leaderId, 'stop')}
        >
          Stop the leader
        </Button>
      )}
    </div>
  )
}
