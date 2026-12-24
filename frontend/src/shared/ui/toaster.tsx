import { Toast } from '@base-ui/react/toast'
import { X } from 'lucide-react'
import type { ReactNode } from 'react'
import { cn } from '@/shared/lib/cn'

const VISIBLE_MS = 3_500
const ERROR_VISIBLE_MS = 8_000
const VISIBLE_TOASTS = 2

function ToastList() {
  const { toasts } = Toast.useToastManager()
  return toasts.map((toast) => (
    <Toast.Root
      key={toast.id}
      toast={toast}
      className={cn(
        'mt-2 flex items-start data-limited:hidden gap-3 rounded-control border-l-4 bg-ink p-4 text-paper shadow-popup transition duration-200 data-ending-style:translate-y-2 data-ending-style:opacity-0 data-starting-style:translate-y-3 data-starting-style:opacity-0',
        toast.type === 'error' ? 'border-alarm-soft' : 'border-signal',
      )}
    >
      <Toast.Title className="flex-1" />
      <Toast.Close aria-label="Dismiss" className="p-0.5 text-mist hover:text-paper">
        <X className="size-4" />
      </Toast.Close>
    </Toast.Root>
  ))
}

export const Toaster = ({ children }: { children: ReactNode }) => (
  <Toast.Provider timeout={VISIBLE_MS} limit={VISIBLE_TOASTS}>
    {children}
    <Toast.Portal>
      <Toast.Viewport className="fixed right-4 bottom-4 z-50 w-[calc(100vw-2rem)] max-w-sm">
        <ToastList />
      </Toast.Viewport>
    </Toast.Portal>
  </Toast.Provider>
)

export function useNotify() {
  const { add } = Toast.useToastManager()
  return {
    success: (title: string) => add({ title, type: 'success' }),
    error: (error: Error) =>
      add({ title: error.message, type: 'error', priority: 'high', timeout: ERROR_VISIBLE_MS }),
  }
}
