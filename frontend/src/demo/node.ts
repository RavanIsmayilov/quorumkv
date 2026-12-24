import type { ClusterNode } from '@/features/cluster/schema'
import { toInstant } from './history'

export type LogEntry = ClusterNode['log'][number]

const SHOWN_ENTRIES = 12
const COPY_SHARE = 3

export class DemoNode {
  readonly id: string
  running = true
  lastIndex = 0
  downSince: number | null = null
  startsAt: number | null = null
  #missed = 0
  #catchUpTo = 0

  constructor(id: string) {
    this.id = id
  }

  stop(now: number) {
    this.running = false
    this.downSince = now
    this.startsAt = null
  }

  resume(newestIndex: number) {
    this.running = true
    this.downSince = null
    this.startsAt = null
    this.#catchUpTo = newestIndex
    this.#missed = newestIndex - this.lastIndex
  }

  copy(newestIndex: number) {
    this.lastIndex += Math.ceil((newestIndex - this.lastIndex) / COPY_SHARE)
  }

  takeCaughtUp() {
    if (!this.#missed || this.lastIndex < this.#catchUpTo) return 0
    const missed = this.#missed
    this.#missed = 0
    return missed
  }

  view(role: string, log: LogEntry[]): ClusterNode {
    return {
      id: this.id,
      status: this.running ? 'running' : 'stopped',
      role: this.running ? role : '',
      lastIndex: this.lastIndex,
      log: log.slice(Math.max(0, this.lastIndex - SHOWN_ENTRIES), this.lastIndex),
      downSince: this.downSince === null ? null : toInstant(this.downSince),
    }
  }
}
