import { type FormEvent, useState } from 'react'
import { Button } from '@/shared/ui/button'
import { Dialog, DialogActions } from '@/shared/ui/dialog'
import { CodeField, TextField } from '@/shared/ui/field'
import { FormError } from '@/shared/ui/form-error'
import { type KeyRecord, useWriteKey } from './api'

interface KeyDialogProps {
  namespace: string
  record: KeyRecord | null
  open: boolean
  onClose: () => void
}

export const KeyDialog = ({ namespace, record, open, onClose }: KeyDialogProps) => (
  <Dialog
    open={open}
    onOpenChange={(next) => !next && onClose()}
    title={record ? 'Change a value' : 'Write a key'}
    description="The leader copies it to a majority of the nodes before it says yes."
  >
    <KeyForm namespace={namespace} record={record} onClose={onClose} />
  </Dialog>
)

function KeyForm({ namespace, record, onClose }: Omit<KeyDialogProps, 'open'>) {
  const [key, setKey] = useState(record?.key ?? '')
  const [value, setValue] = useState(record?.value ?? '')
  const [ttl, setTtl] = useState('')
  const { mutate, isPending, error } = useWriteKey(namespace)

  const save = (event: FormEvent) => {
    event.preventDefault()
    mutate({ key, value, ttlSeconds: Number(ttl) }, { onSuccess: onClose })
  }

  return (
    <form onSubmit={save} className="grid gap-5">
      <FormError error={error} />
      <TextField
        label="Key"
        name="key"
        required
        readOnly={Boolean(record)}
        placeholder="user:1001"
        value={key}
        onChange={(event) => setKey(event.target.value)}
      />
      <CodeField
        label="Value"
        name="value"
        value={value}
        onChange={(event) => setValue(event.target.value)}
      />
      <TextField
        label="Delete after (seconds)"
        name="ttl"
        inputMode="numeric"
        pattern="[0-9]*"
        title="A whole number of seconds"
        hint="Leave it empty to keep the key."
        value={ttl}
        onChange={(event) => setTtl(event.target.value)}
      />
      <DialogActions>
        <Button variant="quiet" onClick={onClose}>
          Cancel
        </Button>
        <Button type="submit" variant="primary" busy={isPending}>
          Save
        </Button>
      </DialogActions>
    </form>
  )
}
