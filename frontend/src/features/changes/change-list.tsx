import { cn } from '@/shared/lib/cn'
import { formatNumber } from '@/shared/lib/format'
import { type Change, changeId } from './use-changes'

const KIND_LABELS: Record<Change['kind'], string> = {
  put: 'Written',
  delete: 'Deleted',
  expire: 'Expired',
  increment: 'Counted up',
  batch: 'Written in a batch',
}

const isRemoval = ({ kind }: Change) => kind === 'delete' || kind === 'expire'

const valueText = (change: Change) => (change.binary ? 'Binary data' : change.value)

const ChangeRow = ({ change }: { change: Change }) => (
  <li className="grid gap-x-4 gap-y-1 border-t border-coal py-3 transition-colors duration-700 max-md:grid-cols-[4rem_1fr_auto] md:grid-cols-[6rem_10rem_minmax(0,1fr)_minmax(0,1.4fr)] starting:bg-signal/50">
    <span className="font-mono text-sm leading-6 text-fog">{formatNumber(change.revision)}</span>
    <span className={cn(isRemoval(change) ? 'text-alarm-soft' : 'text-signal-soft')}>
      {KIND_LABELS[change.kind]}
    </span>
    <span className="break-all max-md:col-start-2 max-md:row-start-2">{change.key}</span>
    <span className="line-clamp-2 font-mono text-sm leading-6 break-all text-mist max-md:col-span-2 max-md:col-start-2">
      {!isRemoval(change) && valueText(change)}
    </span>
  </li>
)

export const ChangeList = ({ changes }: { changes: Change[] }) => (
  <ol aria-label="Changes, newest first">
    {changes.map((change) => (
      <ChangeRow key={changeId(change)} change={change} />
    ))}
  </ol>
)
