import type { Snapshot } from '@/features/snapshots/api'
import { Problem } from './problem'

interface StoredSnapshot {
  info: Snapshot
  content: Uint8Array<ArrayBuffer>
}

async function checksumOf(content: Uint8Array<ArrayBuffer>) {
  const digest = await crypto.subtle.digest('SHA-256', content)
  return Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, '0')).join('')
}

export class DemoSnapshots {
  #stored = new Map<string, StoredSnapshot[]>()

  list(nodeId: string) {
    return this.#open(nodeId).map(({ info }) => info)
  }

  async take(
    nodeId: string,
    state: string,
    position: Pick<Snapshot, 'index' | 'term' | 'revision'>,
    now: number,
  ) {
    const content = new TextEncoder().encode(state)
    const info: Snapshot = {
      ...position,
      id: `${position.term}-${position.index}-${now}`,
      createdAt: now,
      bytes: content.length,
      checksum: await checksumOf(content),
    }
    this.#stored.set(nodeId, [{ info, content }, ...this.#open(nodeId)])
    return info
  }

  async verify(nodeId: string, id: string) {
    const snapshot = this.#open(nodeId).find(({ info }) => info.id === id)
    if (!snapshot) throw new Problem(404, 'This snapshot does not exist.')
    return { valid: (await checksumOf(snapshot.content)) === snapshot.info.checksum, detail: '' }
  }

  #open(nodeId: string) {
    return this.#stored.get(nodeId) ?? []
  }
}
