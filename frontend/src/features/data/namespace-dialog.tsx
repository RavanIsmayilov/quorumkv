import { type FormEvent, useState } from 'react'
import { Button } from '@/shared/ui/button'
import { Dialog, DialogActions } from '@/shared/ui/dialog'
import { TextField } from '@/shared/ui/field'
import { FormError } from '@/shared/ui/form-error'
import { useCreateNamespace } from './api'

interface NamespaceDialogProps {
  open: boolean
  onClose: () => void
  onCreated: (name: string) => void
}

export const NamespaceDialog = ({ open, onClose, onCreated }: NamespaceDialogProps) => (
  <Dialog
    open={open}
    onOpenChange={(next) => !next && onClose()}
    title="Create a namespace"
    description="A namespace keeps the keys of one app apart from the others."
  >
    <NamespaceForm onClose={onClose} onCreated={onCreated} />
  </Dialog>
)

function NamespaceForm({ onClose, onCreated }: Omit<NamespaceDialogProps, 'open'>) {
  const [name, setName] = useState('')
  const [maxKeys, setMaxKeys] = useState('')
  const { mutate, isPending, error } = useCreateNamespace()

  const create = (event: FormEvent) => {
    event.preventDefault()
    mutate(
      { name, maxKeys: Number(maxKeys) },
      {
        onSuccess: () => {
          onCreated(name)
          onClose()
        },
      },
    )
  }

  return (
    <form onSubmit={create} className="grid gap-5">
      <FormError error={error} />
      <TextField
        label="Name"
        name="name"
        required
        placeholder="sessions"
        value={name}
        onChange={(event) => setName(event.target.value)}
      />
      <TextField
        label="Most keys allowed"
        name="maxKeys"
        inputMode="numeric"
        pattern="[0-9]*"
        title="A whole number"
        hint="Leave it empty for no limit."
        value={maxKeys}
        onChange={(event) => setMaxKeys(event.target.value)}
      />
      <DialogActions>
        <Button variant="quiet" onClick={onClose}>
          Cancel
        </Button>
        <Button type="submit" variant="primary" busy={isPending}>
          Create
        </Button>
      </DialogActions>
    </form>
  )
}
