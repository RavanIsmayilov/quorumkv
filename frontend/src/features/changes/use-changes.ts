import { useState } from 'react'
import { useEventStream } from '@/shared/api/use-event-stream'
import { z } from '@/shared/lib/zod'

const KEPT_CHANGES = 100

const changeSchema = z.object({
  revision: z.number(),
  kind: z.enum(['put', 'delete', 'expire', 'increment', 'batch']),
  key: z.string(),
  value: z.string(),
  binary: z.boolean(),
})

const sourceSchema = z.object({ nodeId: z.string() })

export type Change = z.infer<typeof changeSchema>

export const changeId = ({ revision, key }: Change) => `${revision} ${key}`

export function addChange(changes: Change[], next: Change) {
  if (changes.some((known) => changeId(known) === changeId(next))) return changes
  return [next, ...changes].slice(0, KEPT_CHANGES)
}

export function useChanges(namespace: string) {
  const [changes, setChanges] = useState<Change[]>([])
  const [nodeId, setNodeId] = useState('')
  const connected = useEventStream(`/namespaces/${encodeURIComponent(namespace)}/changes`, {
    source: (data) => setNodeId(sourceSchema.parse(data).nodeId),
    change: (data) => setChanges((known) => addChange(known, changeSchema.parse(data))),
  })
  return { changes, source: connected ? nodeId : '' }
}
