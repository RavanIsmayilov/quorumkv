import type { WriterState } from '@/features/cluster/schema'

export const WRITER_KEY = 'console:writes'

const PAUSE_MS = 600
const WAITING_AFTER_MS = 500

export class DemoWriter {
  #running = true
  #acknowledged = 0
  #longestMillis = 0
  #base = 0
  #lost = 0
  #dueAt: number

  constructor(now: number) {
    this.#dueAt = now
  }

  setRunning(running: boolean, now: number) {
    if (running === this.#running) return
    this.#running = running
    if (!running) return
    this.#acknowledged = 0
    this.#longestMillis = 0
    this.#lost = 0
    this.#dueAt = now
  }

  isDue(now: number) {
    return this.#running && now >= this.#dueAt
  }

  acknowledge(value: number, now: number) {
    if (!this.#acknowledged) this.#base = value - 1
    this.#acknowledged++
    this.#lost = Math.max(0, this.#base + this.#acknowledged - value)
    this.#longestMillis = Math.max(this.#longestMillis, now - this.#dueAt)
    this.#dueAt = now + PAUSE_MS
  }

  view(now: number): WriterState {
    return {
      running: this.#running,
      waiting: this.#running && now - this.#dueAt > WAITING_AFTER_MS,
      acknowledged: this.#acknowledged,
      lost: this.#lost,
      longestMillis: this.#longestMillis,
    }
  }
}
