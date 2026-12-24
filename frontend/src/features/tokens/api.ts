import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { request } from '@/shared/api/http'
import { z } from '@/shared/lib/zod'

const tokenSchema = z.object({
  id: z.string(),
  enabled: z.boolean(),
  namespaces: z.array(z.string()),
  permissions: z.array(z.string()),
  createdAt: z.number(),
  expiresAt: z.number(),
  revokedAt: z.number(),
})

const createdTokenSchema = z.object({ id: z.string(), value: z.string() })

export type Token = z.infer<typeof tokenSchema>

export interface TokenDraft {
  permissions: string[]
  namespaces: string[]
  ttlSeconds: number
}

const TOKENS = ['tokens']

export const useTokens = () =>
  useQuery({
    queryKey: TOKENS,
    queryFn: ({ signal }) => request('/tokens', z.array(tokenSchema), { signal }),
  })

export function useCreateToken() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (body: TokenDraft) =>
      request('/tokens', createdTokenSchema, { method: 'POST', body }),
    onSuccess: () => client.invalidateQueries({ queryKey: TOKENS }),
  })
}

export function useRevokeToken() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (id: string) =>
      request(`/tokens/${encodeURIComponent(id)}`, z.unknown(), { method: 'DELETE' }),
    onSuccess: () => client.invalidateQueries({ queryKey: TOKENS }),
  })
}
