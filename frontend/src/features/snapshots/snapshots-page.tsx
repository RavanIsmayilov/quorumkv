import { Button } from '@/shared/ui/button'
import { Page } from '@/shared/ui/page'
import { QueryBoundary } from '@/shared/ui/query-boundary'
import { type NodeSnapshots, useSnapshots, useTakeSnapshot } from './api'
import { SnapshotRow } from './snapshot-row'

function NodeSection({ nodeId, running, snapshots }: NodeSnapshots) {
  const { mutate, isPending } = useTakeSnapshot()
  return (
    <section aria-label={nodeId}>
      <header className="flex min-h-14 items-center justify-between gap-4">
        <h2 className="text-xl tracking-tight">{nodeId}</h2>
        {running ? (
          <Button busy={isPending} onClick={() => mutate(nodeId)}>
            Take a snapshot
          </Button>
        ) : (
          <span className="text-slate">Not running</span>
        )}
      </header>
      <ul className="border-b border-rule">
        {snapshots.map((snapshot) => (
          <SnapshotRow key={snapshot.id} nodeId={nodeId} snapshot={snapshot} />
        ))}
        {running && snapshots.length === 0 && (
          <li className="border-t border-rule py-4 text-slate">No snapshot yet</li>
        )}
      </ul>
    </section>
  )
}

export function SnapshotsPage() {
  const query = useSnapshots()
  return (
    <Page
      title="Snapshots"
      description="Each node saves its whole state to a file now and then, so it does not replay every change after a restart."
    >
      <QueryBoundary query={query}>
        {(nodes) => (
          <div className="grid gap-9">
            {nodes.map((node) => (
              <NodeSection key={node.nodeId} {...node} />
            ))}
          </div>
        )}
      </QueryBoundary>
    </Page>
  )
}
