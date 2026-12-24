import { ConfirmDialog } from '@/shared/ui/confirm-dialog'
import { type KeyRecord, useDeleteKey, useDeleteNamespace } from './api'

interface DeleteKeyDialogProps {
  namespace: string
  record: KeyRecord | null
  onClose: () => void
}

export function DeleteKeyDialog({ namespace, record, onClose }: DeleteKeyDialogProps) {
  const { mutate, isPending, error } = useDeleteKey(namespace)
  return (
    <ConfirmDialog
      open={record !== null}
      onClose={onClose}
      onConfirm={() => record && mutate(record.key, { onSuccess: onClose })}
      title="Delete this key?"
      confirmLabel="Delete key"
      busy={isPending}
      error={error}
    >
      <b className="font-medium break-all text-ink">{record?.key}</b> disappears from every node.
    </ConfirmDialog>
  )
}

interface DeleteNamespaceDialogProps {
  name: string
  open: boolean
  onClose: () => void
  onDeleted: () => void
}

export function DeleteNamespaceDialog({
  name,
  open,
  onClose,
  onDeleted,
}: DeleteNamespaceDialogProps) {
  const { mutate, isPending, error } = useDeleteNamespace()
  const remove = () =>
    mutate(name, {
      onSuccess: () => {
        onDeleted()
        onClose()
      },
    })
  return (
    <ConfirmDialog
      open={open}
      onClose={onClose}
      onConfirm={remove}
      title="Delete this namespace?"
      confirmLabel="Delete namespace"
      busy={isPending}
      error={error}
    >
      <b className="font-medium text-ink">{name}</b> and all of its keys disappear from every node.
    </ConfirmDialog>
  )
}
