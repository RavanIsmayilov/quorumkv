import { useState } from 'react'
import { Button } from '@/shared/ui/button'
import { ConfirmDialog } from '@/shared/ui/confirm-dialog'
import { Page } from '@/shared/ui/page'
import { QueryBoundary } from '@/shared/ui/query-boundary'
import { type Token, useRevokeToken, useTokens } from './api'
import { TokenDialog } from './token-dialog'
import { TokenTable } from './token-table'

function RevokeDialog({ token, onClose }: { token: Token | null; onClose: () => void }) {
  const { mutate, isPending, error, reset } = useRevokeToken()
  const close = () => {
    reset()
    onClose()
  }
  return (
    <ConfirmDialog
      open={token !== null}
      onClose={close}
      onConfirm={() => token && mutate(token.id, { onSuccess: close })}
      title="Revoke this token?"
      confirmLabel="Revoke token"
      busy={isPending}
      error={error}
    >
      Programs that use <b className="font-mono text-sm text-ink">{token?.id}</b> lose access at
      once.
    </ConfirmDialog>
  )
}

export function TokensPage() {
  const [creating, setCreating] = useState(false)
  const [revoked, setRevoked] = useState<Token | null>(null)
  const query = useTokens()
  return (
    <Page
      title="Tokens"
      description="A program needs a token to talk to the cluster. Give each one only what it needs."
      actions={
        <Button variant="primary" onClick={() => setCreating(true)}>
          Create a token
        </Button>
      }
    >
      <QueryBoundary query={query}>
        {(tokens) => <TokenTable tokens={tokens} onRevoke={setRevoked} />}
      </QueryBoundary>
      <TokenDialog open={creating} onClose={() => setCreating(false)} />
      <RevokeDialog token={revoked} onClose={() => setRevoked(null)} />
    </Page>
  )
}
