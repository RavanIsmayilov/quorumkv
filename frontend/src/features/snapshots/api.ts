import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { request } from '@/shared/api/http'
import { z } from '@/shared/lib/zod'
import { useNotify } from '@/shared/ui/toaster'

const REFRESH_MS = 4_000

const snapshotSchema = z.object({
  id: z.string(),
  index: z.number(),
  term: z.number(),
  revision: z.number(),
  createdAt: z.number(),
  bytes: z.number(),
  checksum: z.string(),
})

const nodeSnapshotsSchema = z.object({
  nodeId: z.string(),
  running: z.boolean(),
  snapshots: z.array(snapshotSchema),
})

const verdictSchema = z.object({ valid: z.boolean(), detail: z.string() })

export type Snapshot = z.infer<typeof snapshotSchema>
export type NodeSnapshots = z.infer<typeof nodeSnapshotsSchema>

const snapshotsPath = (nodeId: string) => `/nodes/${encodeURIComponent(nodeId)}/snapshots`

export const useSnapshots = () =>
  useQuery({
    queryKey: ['snapshots'],
    queryFn: ({ signal }) => request('/snapshots', z.array(nodeSnapshotsSchema), { signal }),
    refetchInterval: REFRESH_MS,
  })

export function useTakeSnapshot() {
  const client = useQueryClient()
  const notify = useNotify()
  return useMutation({
    mutationFn: (nodeId: string) =>
      request(snapshotsPath(nodeId), snapshotSchema, { method: 'POST' }),
    onSuccess: (_, nodeId) => {
      notify.success(`${nodeId} saved a snapshot`)
      return client.invalidateQueries({ queryKey: ['snapshots'] })
    },
    onError: notify.error,
  })
}

export function useVerifySnapshot(nodeId: string) {
  const notify = useNotify()
  return useMutation({
    mutationFn: (id: string) =>
      request(`${snapshotsPath(nodeId)}/${encodeURIComponent(id)}/verify`, verdictSchema, {
        method: 'POST',
      }),
    onError: notify.error,
  })
}
