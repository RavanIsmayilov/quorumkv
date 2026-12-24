import type { Change } from '@/features/changes/use-changes'
import type { KeyDraft, KeyRecord, Namespace } from '@/features/data/api'
import { Problem } from './problem'

const KEPT_CHANGES = 500
const KEYS_PER_PAGE = 50
const MAX_NAME_LENGTH = 128
const NAME_PATTERN = /^[a-z0-9][a-z0-9_-]*$/
const SECOND = 1_000

interface NamespaceStore {
  maxKeys: number
  records: Map<string, KeyRecord>
}

export interface StoredChange extends Change {
  namespace: string
}

const encoder = new TextEncoder()
const sizeOf = (text: string) => encoder.encode(text).length
const byKey = (a: KeyRecord, b: KeyRecord) => (a.key < b.key ? -1 : 1)

export class DemoData {
  revision = 0
  changes: StoredChange[] = []
  #namespaces = new Map<string, NamespaceStore>([['default', { maxKeys: 0, records: new Map() }]])

  listNamespaces(): Namespace[] {
    return Array.from(this.#namespaces, ([name, { maxKeys, records }]) => ({
      name,
      keys: records.size,
      bytes: Array.from(records.values()).reduce(
        (sum, { key, bytes }) => sum + sizeOf(key) + bytes,
        0,
      ),
      maxKeys,
      maxBytes: 0,
    }))
  }

  createNamespace(name: string, maxKeys: number) {
    if (name.length > MAX_NAME_LENGTH || !NAME_PATTERN.test(name)) {
      throw new Problem(400, 'Use small letters, digits, - and _ for the name.')
    }
    if (this.#namespaces.has(name)) throw new Problem(409, `${name} already exists.`)
    this.revision++
    this.#namespaces.set(name, { maxKeys, records: new Map() })
  }

  deleteNamespace(name: string) {
    if (name === 'default') throw new Problem(400, 'The default namespace cannot be deleted.')
    this.#open(name)
    this.revision++
    this.#namespaces.delete(name)
  }

  listKeys(namespace: string, prefix: string, after: string) {
    const matches = Array.from(this.#open(namespace).records.values())
      .filter(({ key }) => key.startsWith(prefix) && key > after)
      .sort(byKey)
    const records = matches.slice(0, KEYS_PER_PAGE)
    const next = matches.length > records.length ? (records.at(-1)?.key ?? '') : ''
    return { records, next }
  }

  put(namespace: string, { key, value, ttlSeconds }: KeyDraft, now: number) {
    const { records, maxKeys } = this.#open(namespace)
    if (maxKeys && records.size >= maxKeys && !records.has(key)) {
      throw new Problem(413, `${namespace} already holds the ${maxKeys} keys that it may hold.`)
    }
    const expiresAt = ttlSeconds ? now + ttlSeconds * SECOND : 0
    this.#save(namespace, 'put', key, value, expiresAt)
  }

  increment(namespace: string, key: string) {
    const value = Number(this.#open(namespace).records.get(key)?.value ?? 0) + 1
    this.#save(namespace, 'increment', key, String(value), 0)
    return value
  }

  delete(namespace: string, key: string, kind: 'delete' | 'expire' = 'delete') {
    if (!this.#open(namespace).records.delete(key)) return
    this.revision++
    this.#announce({ namespace, kind, key, value: '' })
  }

  removeExpired(now: number) {
    const expired = Array.from(this.#namespaces).flatMap(([namespace, { records }]) =>
      Array.from(records.values())
        .filter(({ expiresAt }) => expiresAt > 0 && expiresAt <= now)
        .map(({ key }) => ({ namespace, key })),
    )
    for (const { namespace, key } of expired) this.delete(namespace, key, 'expire')
    return expired.length
  }

  serialize() {
    return JSON.stringify(
      Array.from(this.#namespaces, ([name, { records }]) => [name, Array.from(records.values())]),
    )
  }

  #open(name: string) {
    const namespace = this.#namespaces.get(name)
    if (!namespace) throw new Problem(404, `The namespace ${name} does not exist.`)
    return namespace
  }

  #save(namespace: string, kind: Change['kind'], key: string, value: string, expiresAt: number) {
    this.revision++
    const record = { key, value, bytes: sizeOf(value), binary: false, expiresAt }
    this.#open(namespace).records.set(key, { ...record, revision: this.revision })
    this.#announce({ namespace, kind, key, value })
  }

  #announce(change: Pick<StoredChange, 'namespace' | 'kind' | 'key' | 'value'>) {
    const announced = { ...change, revision: this.revision, binary: false }
    this.changes = [...this.changes, announced].slice(-KEPT_CHANGES)
  }
}
