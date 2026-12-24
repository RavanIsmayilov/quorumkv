import type { Token, TokenDraft } from '@/features/tokens/api'
import { PERMISSIONS } from '@/features/tokens/permissions'
import { Problem } from './problem'

const ID_BYTES = 12
const SECRET_BYTES = 32
const SECOND = 1_000

const randomHex = (length: number) =>
  Array.from(crypto.getRandomValues(new Uint8Array(length)), (byte) =>
    byte.toString(16).padStart(2, '0'),
  ).join('')

export class DemoTokens {
  #ownId = randomHex(ID_BYTES)
  #tokens: Token[]

  constructor(now: number) {
    const permissions = PERMISSIONS.map(({ value }) => value)
    this.#tokens = [this.#build(this.#ownId, { permissions, namespaces: [], ttlSeconds: 0 }, now)]
  }

  list() {
    return this.#tokens
  }

  create(draft: TokenDraft, now: number) {
    if (!draft.permissions.length) throw new Problem(400, 'Choose at least one permission.')
    const id = randomHex(ID_BYTES)
    this.#tokens = [...this.#tokens, this.#build(id, draft, now)]
    return { id, value: `qkv_${id}_${randomHex(SECRET_BYTES)}` }
  }

  revoke(id: string, now: number) {
    if (id === this.#ownId) {
      throw new Problem(409, 'The console uses this token itself, so it cannot revoke it.')
    }
    if (!this.#tokens.some((token) => token.id === id)) {
      throw new Problem(404, 'This token does not exist.')
    }
    this.#tokens = this.#tokens.map((token) =>
      token.id === id ? { ...token, enabled: false, revokedAt: now } : token,
    )
  }

  #build(id: string, { permissions, namespaces, ttlSeconds }: TokenDraft, now: number): Token {
    const expiresAt = ttlSeconds ? now + ttlSeconds * SECOND : 0
    return { id, enabled: true, permissions, namespaces, createdAt: now, expiresAt, revokedAt: 0 }
  }
}
