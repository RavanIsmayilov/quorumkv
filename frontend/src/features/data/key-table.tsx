import { Pencil, Trash2 } from 'lucide-react'
import { formatBytes, formatDuration, formatNumber } from '@/shared/lib/format'
import { useNow } from '@/shared/lib/use-now'
import { type Column, DataTable } from '@/shared/ui/data-table'
import { IconButton } from '@/shared/ui/icon-button'
import type { KeyRecord } from './api'

const Value = ({ record }: { record: KeyRecord }) =>
  record.binary ? (
    <span className="text-slate">{formatBytes(record.bytes)} of binary data</span>
  ) : (
    <span className="line-clamp-2 font-mono text-sm break-all">{record.value}</span>
  )

const expiryText = ({ expiresAt }: KeyRecord, now: number) =>
  expiresAt ? `in ${formatDuration(expiresAt - now)}` : 'Never'

interface KeyTableProps {
  records: KeyRecord[]
  onEdit: (record: KeyRecord) => void
  onDelete: (record: KeyRecord) => void
}

export function KeyTable({ records, onEdit, onDelete }: KeyTableProps) {
  const now = useNow()
  const columns: Column<KeyRecord>[] = [
    {
      header: 'Key',
      className: 'max-w-72 font-medium break-all max-md:max-w-none max-md:basis-full',
      cell: ({ key }) => key,
    },
    {
      header: 'Value',
      className: 'w-1/2 max-md:basis-full',
      cell: (record) => <Value record={record} />,
    },
    {
      header: 'Expires',
      className:
        'whitespace-nowrap max-md:text-sm max-md:text-slate max-md:before:content-["Expires_"]',
      cell: (record) => expiryText(record, now),
    },
    {
      header: 'Revision',
      className: 'max-md:text-sm max-md:text-slate max-md:before:content-["Revision_"]',
      cell: ({ revision }) => formatNumber(revision),
    },
    {
      header: 'Actions',
      className: 'w-20 whitespace-nowrap max-md:ml-auto max-md:w-auto',
      cell: (record) => (
        <span className="flex justify-end">
          {!record.binary && (
            <IconButton
              icon={Pencil}
              label={`Change ${record.key}`}
              onClick={() => onEdit(record)}
            />
          )}
          <IconButton
            icon={Trash2}
            label={`Delete ${record.key}`}
            onClick={() => onDelete(record)}
          />
        </span>
      ),
    },
  ]
  return <DataTable label="Keys" rows={records} rowKey={({ key }) => key} columns={columns} />
}
