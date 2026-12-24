import { Dialog as BaseDialog } from '@base-ui/react/dialog'
import { X } from 'lucide-react'
import type { ReactNode } from 'react'
import { dialogClass } from './popup'

interface DialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: string
  description?: ReactNode
  children: ReactNode
}

export const Dialog = ({ open, onOpenChange, title, description, children }: DialogProps) => (
  <BaseDialog.Root open={open} onOpenChange={onOpenChange}>
    <BaseDialog.Portal>
      <BaseDialog.Backdrop className="fixed inset-0 z-40 bg-ink/45 transition-opacity data-ending-style:opacity-0 data-starting-style:opacity-0" />
      <BaseDialog.Popup className={dialogClass}>
        <BaseDialog.Title className="pr-10 text-2xl tracking-tight">{title}</BaseDialog.Title>
        {description && (
          <BaseDialog.Description className="mt-2 text-graphite">
            {description}
          </BaseDialog.Description>
        )}
        <BaseDialog.Close
          aria-label="Close"
          className="absolute top-5 right-5 grid size-9 place-items-center rounded-control text-slate hover:bg-sand hover:text-ink"
        >
          <X className="size-4.5" />
        </BaseDialog.Close>
        <div className="mt-6">{children}</div>
      </BaseDialog.Popup>
    </BaseDialog.Portal>
  </BaseDialog.Root>
)

export const DialogActions = ({ children }: { children: ReactNode }) => (
  <div className="mt-2 flex flex-wrap justify-end gap-2">{children}</div>
)
