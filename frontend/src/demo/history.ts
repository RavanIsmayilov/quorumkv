import type { ClusterEvent } from '@/features/cluster/schema'

const KEPT_EVENTS = 50

export const toInstant = (now: number) => new Date(now).toISOString()

export class History {
  events: ClusterEvent[] = []
  #lastId = 0

  record(
    now: number,
    kind: ClusterEvent['kind'],
    nodeId: string,
    detail: Partial<Pick<ClusterEvent, 'term' | 'count'>> = {},
  ) {
    this.#lastId++
    const event = { id: this.#lastId, at: toInstant(now), kind, nodeId, term: 0, count: 0 }
    this.events = [{ ...event, ...detail }, ...this.events].slice(0, KEPT_EVENTS)
  }
}
