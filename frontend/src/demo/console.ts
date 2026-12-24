import type { Cluster } from '@/features/cluster/schema'
import { DemoCluster } from './cluster'
import { DemoData } from './data'
import { Problem } from './problem'
import { SAMPLE_KEYS } from './sample-keys'
import { DemoSnapshots } from './snapshots'
import { DemoTokens } from './tokens'
import { DemoWriter, WRITER_KEY } from './writer'

const PATIENCE_MS = 10_000

interface PendingWrite {
  deadline: number
  run: () => void
  refuse: (problem: Problem) => void
}

export class DemoConsole {
  readonly cluster: DemoCluster
  readonly data = new DemoData()
  readonly tokens: DemoTokens
  readonly snapshots = new DemoSnapshots()
  readonly writer: DemoWriter
  #pending: PendingWrite[] = []
  #listeners = new Set<() => void>()

  constructor(now: number) {
    this.cluster = new DemoCluster(now)
    this.tokens = new DemoTokens(now)
    this.writer = new DemoWriter(now)
    for (const draft of SAMPLE_KEYS) {
      this.data.put('default', draft, now)
      this.cluster.commit('put')
    }
  }

  advance(now: number) {
    this.cluster.advance(now)
    if (this.cluster.leaderId) this.#serveWrites(now)
    else this.#refuseLateWrites(now)
    this.notify()
  }

  write<T>(kind: string, change: () => T, now: number): Promise<T> {
    return new Promise((resolve, reject) => {
      const run = () => {
        try {
          const result = change()
          this.cluster.commit(kind)
          resolve(result)
        } catch (error) {
          reject(error)
        }
      }
      if (this.cluster.leaderId) run()
      else this.#pending.push({ deadline: now + PATIENCE_MS, run, refuse: reject })
    })
  }

  subscribe(listener: () => void) {
    this.#listeners.add(listener)
    return () => {
      this.#listeners.delete(listener)
    }
  }

  notify() {
    for (const listener of this.#listeners) listener()
  }

  view(now: number): Cluster {
    return { ...this.cluster.view(), writer: this.writer.view(now) }
  }

  #serveWrites(now: number) {
    const pending = this.#pending
    this.#pending = []
    for (const { run } of pending) run()
    if (this.data.removeExpired(now)) this.cluster.commit('expire_delete')
    if (!this.writer.isDue(now)) return
    this.writer.acknowledge(this.data.increment('default', WRITER_KEY), now)
    this.cluster.commit('increment')
  }

  #refuseLateWrites(now: number) {
    const late = this.#pending.filter(({ deadline }) => deadline <= now)
    this.#pending = this.#pending.filter(({ deadline }) => deadline > now)
    for (const { refuse } of late) {
      const message = 'No leader accepted the request. A majority of the nodes must be running.'
      refuse(new Problem(503, message))
    }
  }
}
