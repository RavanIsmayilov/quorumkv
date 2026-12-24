import {
  keepPreviousData,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { request } from '@/shared/api/http'
import { z } from '@/shared/lib/zod'
import { useNotify } from '@/shared/ui/toaster'

const REFRESH_MS = 1_500

const recordSchema = z.object({
  key: z.string(),
  value: z.string(),
  bytes: z.number(),
  binary: z.boolean(),
  revision: z.number(),
  expiresAt: z.number(),
})

const pageSchema = z.object({
  records: z.array(recordSchema),
  next: z.string(),
  nodeId: z.string(),
})

const namespaceSchema = z.object({
  name: z.string(),
  keys: z.number(),
  bytes: z.number(),
  maxKeys: z.number(),
  maxBytes: z.number(),
})

export type KeyRecord = z.infer<typeof recordSchema>
export type Namespace = z.infer<typeof namespaceSchema>

export interface KeyDraft {
  key: string
  value: string
  ttlSeconds: number
}

const namespacePath = (name: string) => `/namespaces/${encodeURIComponent(name)}`

export const useNamespaces = () =>
  useQuery({
    queryKey: ['namespaces'],
    queryFn: ({ signal }) => request('/namespaces', z.array(namespaceSchema), { signal }),
    refetchInterval: REFRESH_MS,
  })

export const useKeys = (namespace: string, prefix: string) =>
  useInfiniteQuery({
    queryKey: ['keys', namespace, prefix],
    queryFn: ({ pageParam, signal }) => {
      const query = new URLSearchParams({ prefix, after: pageParam })
      return request(`${namespacePath(namespace)}/keys?${query}`, pageSchema, { signal })
    },
    initialPageParam: '',
    getNextPageParam: ({ next }) => next || undefined,
    placeholderData: keepPreviousData,
    refetchInterval: REFRESH_MS,
  })

function useDataMutation<Input>(
  send: (input: Input) => Promise<unknown>,
  done: (input: Input) => string,
) {
  const client = useQueryClient()
  const notify = useNotify()
  return useMutation({
    mutationFn: send,
    onSuccess: (_, input) => {
      notify.success(done(input))
      return Promise.all([
        client.invalidateQueries({ queryKey: ['keys'] }),
        client.invalidateQueries({ queryKey: ['namespaces'] }),
      ])
    },
  })
}

export const useWriteKey = (namespace: string) =>
  useDataMutation(
    (body: KeyDraft) =>
      request(`${namespacePath(namespace)}/keys`, z.unknown(), { method: 'PUT', body }),
    ({ key }) => `${key} is saved`,
  )

export const useDeleteKey = (namespace: string) =>
  useDataMutation(
    (key: string) =>
      request(`${namespacePath(namespace)}/keys?${new URLSearchParams({ key })}`, z.unknown(), {
        method: 'DELETE',
      }),
    (key) => `${key} is deleted`,
  )

export const useCreateNamespace = () =>
  useDataMutation(
    (body: { name: string; maxKeys: number }) =>
      request('/namespaces', z.unknown(), { method: 'POST', body }),
    ({ name }) => `${name} is created`,
  )

export const useDeleteNamespace = () =>
  useDataMutation(
    (name: string) => request(namespacePath(name), z.unknown(), { method: 'DELETE' }),
    (name) => `${name} is deleted`,
  )
