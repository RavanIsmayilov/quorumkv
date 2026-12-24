import { plural } from '@/shared/lib/format'
import { Button } from '@/shared/ui/button'
import { EmptyState } from '@/shared/ui/empty-state'
import { QueryBoundary } from '@/shared/ui/query-boundary'
import { type KeyRecord, useKeys } from './api'
import { KeyTable } from './key-table'

interface KeyListProps {
  namespace: string
  prefix: string
  onEdit: (record: KeyRecord) => void
  onDelete: (record: KeyRecord) => void
}

export function KeyList({ namespace, prefix, onEdit, onDelete }: KeyListProps) {
  const query = useKeys(namespace, prefix)
  return (
    <QueryBoundary query={query}>
      {({ pages }) => {
        const records = pages.flatMap((page) => page.records)
        if (records.length === 0) {
          return (
            <EmptyState title={prefix ? 'No key starts like this' : 'No keys here yet'}>
              {prefix
                ? 'Check the spelling, or clear the search to see every key.'
                : 'Write the first key and every node gets a copy.'}
            </EmptyState>
          )
        }
        return (
          <div className="grid gap-5">
            <KeyTable records={records} onEdit={onEdit} onDelete={onDelete} />
            <div className="flex flex-wrap items-center justify-between gap-4 text-slate">
              <p>
                {plural(records.length, 'key')} shown, read from {pages[0]?.nodeId}
              </p>
              {query.hasNextPage && (
                <Button busy={query.isFetchingNextPage} onClick={() => query.fetchNextPage()}>
                  Show more keys
                </Button>
              )}
            </div>
          </div>
        )
      }}
    </QueryBoundary>
  )
}
