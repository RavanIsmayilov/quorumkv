import type { ReactNode } from 'react'

interface EmptyStateProps {
  title: string
  children: ReactNode
  action?: ReactNode
}

export const EmptyState = ({ title, children, action }: EmptyStateProps) => (
  <section className="grid justify-items-start gap-2 border-y border-rule py-12">
    <h2 className="text-2xl tracking-tight">{title}</h2>
    <p className="max-w-md text-graphite">{children}</p>
    {action && <div className="mt-4">{action}</div>}
  </section>
)
