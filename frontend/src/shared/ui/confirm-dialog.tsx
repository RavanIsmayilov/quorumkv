import type { ReactNode } from 'react'
import { Button } from './button'
import { Dialog, DialogActions } from './dialog'
import { FormError } from './form-error'

interface ConfirmDialogProps {
  open: boolean
  onClose: () => void
  onConfirm: () => void
  title: string
  confirmLabel: string
  busy: boolean
  error: Error | null
  children: ReactNode
}

export const ConfirmDialog = ({
  open,
  onClose,
  onConfirm,
  title,
  confirmLabel,
  busy,
  error,
  children,
}: ConfirmDialogProps) => (
  <Dialog
    open={open}
    onOpenChange={(next) => !next && onClose()}
    title={title}
    description={children}
  >
    <FormError error={error} />
    <DialogActions>
      <Button variant="quiet" onClick={onClose}>
        Cancel
      </Button>
      <Button variant="danger" busy={busy} onClick={onConfirm}>
        {confirmLabel}
      </Button>
    </DialogActions>
  </Dialog>
)
