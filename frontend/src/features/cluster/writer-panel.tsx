import { formatNumber } from '@/shared/lib/format'
import { Switch } from '@/shared/ui/switch'
import { useSetWriter } from './api'
import type { WriterState } from './schema'

function describeWriter({ running, waiting, acknowledged, lost }: WriterState) {
  if (waiting) return 'A write is waiting for a leader.'
  if (!running && acknowledged === 0)
    return 'Writes a counter and checks that nothing goes missing.'
  return `${formatNumber(acknowledged)} confirmed, ${formatNumber(lost)} lost.`
}

export function WriterPanel({ writer }: { writer: WriterState }) {
  const { mutate } = useSetWriter()
  return (
    <div className="flex items-center gap-4">
      <Switch
        label="Test writes"
        checked={writer.running}
        onChange={(running) => mutate(running)}
      />
      <p>
        <span className="font-medium">Test writes</span>
        <span className="block text-sm text-fog" aria-live="off">
          {describeWriter(writer)}
        </span>
      </p>
    </div>
  )
}
