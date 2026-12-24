import { type FormEvent, useState } from 'react'
import { Button } from '@/shared/ui/button'
import { Dialog, DialogActions } from '@/shared/ui/dialog'
import { FormError } from '@/shared/ui/form-error'
import { Select } from '@/shared/ui/select'
import { useNamespaces } from '../data/api'
import { useCreateToken } from './api'
import { NewToken } from './new-token'
import { PermissionPicker } from './permission-picker'

const DAY_SECONDS = 86_400
const EVERY_NAMESPACE = '*'

const LIFETIMES = [
  { value: String(DAY_SECONDS), label: 'One day' },
  { value: String(30 * DAY_SECONDS), label: '30 days' },
  { value: '0', label: 'Until it is revoked' },
]

interface TokenDialogProps {
  open: boolean
  onClose: () => void
}

export const TokenDialog = ({ open, onClose }: TokenDialogProps) => (
  <Dialog open={open} onOpenChange={(next) => !next && onClose()} title="Create a token">
    <TokenForm onClose={onClose} />
  </Dialog>
)

function TokenForm({ onClose }: { onClose: () => void }) {
  const [permissions, setPermissions] = useState(['read'])
  const [namespace, setNamespace] = useState(EVERY_NAMESPACE)
  const [lifetime, setLifetime] = useState(String(30 * DAY_SECONDS))
  const { data: namespaces = [] } = useNamespaces()
  const { mutate, data, isPending, error } = useCreateToken()

  if (data) return <NewToken value={data.value} onClose={onClose} />

  const create = (event: FormEvent) => {
    event.preventDefault()
    mutate({
      permissions,
      namespaces: namespace === EVERY_NAMESPACE ? [] : [namespace],
      ttlSeconds: Number(lifetime),
    })
  }

  return (
    <form onSubmit={create} className="grid gap-6">
      <FormError error={error} />
      <PermissionPicker value={permissions} onChange={setPermissions} />
      <Select
        label="Namespace"
        options={[
          { value: EVERY_NAMESPACE, label: 'Every namespace' },
          ...namespaces.map(({ name }) => ({ value: name, label: name })),
        ]}
        value={namespace}
        onChange={setNamespace}
      />
      <Select label="Works for" options={LIFETIMES} value={lifetime} onChange={setLifetime} />
      <DialogActions>
        <Button variant="quiet" onClick={onClose}>
          Cancel
        </Button>
        <Button
          type="submit"
          variant="primary"
          busy={isPending}
          disabled={permissions.length === 0}
        >
          Create
        </Button>
      </DialogActions>
    </form>
  )
}
