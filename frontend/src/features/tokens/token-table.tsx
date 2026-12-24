import { formatDateTime } from '@/shared/lib/format'
import { useNow } from '@/shared/lib/use-now'
import { Button } from '@/shared/ui/button'
import { type Column, DataTable } from '@/shared/ui/data-table'
import type { Token } from './api'
import { describePermissions } from './permissions'

function stateText({ enabled, revokedAt, expiresAt }: Token, now: number) {
  if (!enabled || revokedAt) return 'Revoked'
  if (expiresAt && expiresAt < now) return 'Expired'
  return expiresAt ? `Until ${formatDateTime(expiresAt)}` : 'Until it is revoked'
}

interface TokenTableProps {
  tokens: Token[]
  onRevoke: (token: Token) => void
}

export function TokenTable({ tokens, onRevoke }: TokenTableProps) {
  const now = useNow(10_000)
  const columns: Column<Token>[] = [
    {
      header: 'Token',
      className: 'max-md:basis-full',
      cell: ({ id }) => <span className="font-mono text-sm">{id}</span>,
    },
    {
      header: 'Permissions',
      className: 'w-2/5 max-md:basis-full',
      cell: ({ permissions }) => describePermissions(permissions),
    },
    {
      header: 'Namespace',
      className: 'max-md:text-slate',
      cell: ({ namespaces }) => namespaces.join(', ') || 'Every namespace',
    },
    {
      header: 'Works',
      className: 'whitespace-nowrap max-md:text-slate',
      cell: (token) => stateText(token, now),
    },
    {
      header: 'Actions',
      className: 'text-right max-md:ml-auto',
      cell: (token) =>
        token.enabled && (
          <Button variant="quiet" onClick={() => onRevoke(token)}>
            Revoke
          </Button>
        ),
    },
  ]
  return <DataTable label="Tokens" rows={tokens} rowKey={({ id }) => id} columns={columns} />
}
