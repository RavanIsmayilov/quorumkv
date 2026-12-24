import { formatBytes, formatDateTime, formatNumber } from '@/shared/lib/format'
import { Button } from '@/shared/ui/button'
import { type Snapshot, useVerifySnapshot } from './api'

function CheckResult({ valid }: { valid: boolean }) {
  return valid ? (
    <span className="text-signal-deep">Checksum matches</span>
  ) : (
    <span className="text-alarm">The file is damaged</span>
  )
}

export function SnapshotRow({ nodeId, snapshot }: { nodeId: string; snapshot: Snapshot }) {
  const { mutate, data, isPending } = useVerifySnapshot(nodeId)
  return (
    <li className="flex flex-wrap items-center gap-x-8 gap-y-2 border-t border-rule py-3">
      <span className="min-w-44">{formatDateTime(snapshot.createdAt)}</span>
      <span className="min-w-52 text-graphite">
        Holds changes up to {formatNumber(snapshot.index)}
      </span>
      <span className="min-w-20 text-graphite">{formatBytes(snapshot.bytes)}</span>
      <span className="font-mono text-sm text-slate" title={snapshot.checksum}>
        {snapshot.checksum.slice(0, 12)}
      </span>
      <span role="status" className="ml-auto flex min-h-10 items-center">
        {data ? (
          <CheckResult valid={data.valid} />
        ) : (
          <Button variant="quiet" busy={isPending} onClick={() => mutate(snapshot.id)}>
            Check the file
          </Button>
        )}
      </span>
    </li>
  )
}
