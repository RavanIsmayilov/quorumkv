import type { KeyDraft } from '@/features/data/api'

const SESSION_SECONDS = 600

export const SAMPLE_KEYS: KeyDraft[] = [
  { key: 'user:1001', value: '{"name":"Ada Lovelace","plan":"team"}', ttlSeconds: 0 },
  { key: 'user:1002', value: '{"name":"Alan Turing","plan":"free"}', ttlSeconds: 0 },
  { key: 'feature:checkout', value: 'on', ttlSeconds: 0 },
  { key: 'feature:search', value: 'off', ttlSeconds: 0 },
  { key: 'session:c7d0', value: 'active', ttlSeconds: SESSION_SECONDS },
]
