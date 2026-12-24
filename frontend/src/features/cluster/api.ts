import { useMutation } from '@tanstack/react-query'
import { request } from '@/shared/api/http'
import { z } from '@/shared/lib/zod'
import { useNotify } from '@/shared/ui/toaster'

const anything = z.unknown()

export type NodeAction = 'start' | 'stop' | 'lead'

const runNodeAction = ({ nodeId, action }: { nodeId: string; action: NodeAction }) =>
  action === 'lead'
    ? request('/leader', anything, { method: 'PUT', body: { nodeId } })
    : request(`/nodes/${encodeURIComponent(nodeId)}/${action}`, anything, { method: 'POST' })

export function useNodeAction() {
  const notify = useNotify()
  return useMutation({ mutationFn: runNodeAction, onError: notify.error })
}

export function useSetWriter() {
  const notify = useNotify()
  return useMutation({
    mutationFn: (running: boolean) =>
      request('/writer', anything, { method: 'PUT', body: { running } }),
    onError: notify.error,
  })
}
