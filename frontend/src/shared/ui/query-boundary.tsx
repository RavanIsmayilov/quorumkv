import type { ReactNode } from 'react'
import { Button } from './button'

interface QueryBoundaryProps<T> {
  query: { data: T | undefined; error: Error | null; refetch: () => unknown }
  children: (data: T) => ReactNode
}

export function QueryBoundary<T>({ query, children }: QueryBoundaryProps<T>) {
  if (query.data !== undefined) return children(query.data)
  if (query.error) {
    return (
      <div role="alert" className="grid justify-items-start gap-4 py-8">
        <p className="text-alarm">{query.error.message}</p>
        <Button onClick={() => query.refetch()}>Try again</Button>
      </div>
    )
  }
  return (
    <p role="status" className="animate-breathe py-8 text-slate">
      Loading
    </p>
  )
}
