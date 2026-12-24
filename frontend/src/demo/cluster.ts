import type { Cluster } from '@/features/cluster/schema'
import { History, toInstant } from './history'
import { DemoNode, type LogEntry } from './node'
import { Problem } from './problem'

const NODE_COUNT = 5
const MAJORITY = 3
const STARTUP_MS = 700
const SHORTEST_VOTE_MS = 1_200
const VOTE_SPREAD_MS = 1_000

export class DemoCluster {
  readonly nodes = Array.from({ length: NODE_COUNT }, (_, position) => {
    return new DemoNode(`node${position + 1}`)
  })
  leaderId = ''
  #term = 1
  #log: LogEntry[] = []
  #history = new History()
  #failover: Cluster['failover'] = null
  #lost: { leaderId: string; at: number } | null = null
  #voteEndsAt: number | null = null

  constructor(now: number) {
    this.#append('membership')
    this.#elect(this.find('node1'), now)
  }

  get newestIndex() {
    return this.#log.length
  }

  get term() {
    return this.#term
  }

  find(id: string) {
    const node = this.nodes.find((candidate) => candidate.id === id)
    if (!node) throw new Problem(404, 'The console does not know this node.')
    return node
  }

  readers() {
    const running = this.nodes.filter((node) => node.running)
    return running.sort((a, b) => Number(b.id === this.leaderId) - Number(a.id === this.leaderId))
  }

  commit(kind: string) {
    if (!this.leaderId) throw new Error('A write needs a leader')
    this.#append(kind)
  }

  stop(id: string, now: number) {
    const node = this.find(id)
    if (!node.running) throw new Problem(409, `${id} is not running`)
    node.stop(now)
    this.#history.record(now, 'stopped', id)
    if (id === this.leaderId || !this.#hasMajority()) this.#loseLeader(now)
  }

  start(id: string, now: number) {
    const node = this.find(id)
    if (node.running || node.startsAt) throw new Problem(409, `${id} is already running`)
    node.startsAt = now + STARTUP_MS
  }

  lead(id: string, now: number) {
    const node = this.find(id)
    if (!node.running || !this.leaderId) throw new Problem(409, `${id} cannot lead right now`)
    if (id !== this.leaderId) this.#elect(node, now)
  }

  advance(now: number) {
    this.#resumeNodes(now)
    if (this.#hasMajority()) this.#vote(now)
    else this.#loseLeader(now)
    if (this.leaderId) this.#replicate(now)
  }

  view(): Omit<Cluster, 'writer'> {
    const waitingRole = this.#hasMajority() ? 'follower' : 'candidate'
    const role = this.leaderId ? 'follower' : waitingRole
    return {
      clusterId: 'quorumkv-demo',
      leaderId: this.leaderId,
      term: this.#term,
      commitIndex: this.newestIndex,
      voters: NODE_COUNT,
      majority: MAJORITY,
      nodes: this.nodes.map((node) =>
        node.view(node.id === this.leaderId ? 'leader' : role, this.#log),
      ),
      failover: this.#failover,
      events: this.#history.events,
      canControlNodes: true,
    }
  }

  #hasMajority() {
    return this.readers().length >= MAJORITY
  }

  #append(kind: string) {
    this.#log.push({ index: this.#log.length + 1, term: this.#term, kind })
    const [leader, ...followers] = this.readers()
    const quickest = followers.sort((a, b) => b.lastIndex - a.lastIndex).slice(0, MAJORITY - 1)
    for (const node of [leader, ...quickest]) if (node) node.lastIndex = this.newestIndex
  }

  #resumeNodes(now: number) {
    for (const node of this.nodes) {
      if (node.startsAt === null || now < node.startsAt) continue
      node.resume(this.newestIndex)
      this.#history.record(now, 'returned', node.id)
    }
  }

  #vote(now: number) {
    if (this.leaderId) return
    this.#voteEndsAt ??= now + SHORTEST_VOTE_MS + Math.random() * VOTE_SPREAD_MS
    if (now < this.#voteEndsAt) return
    const upToDate = this.readers().filter((node) => node.lastIndex === this.newestIndex)
    const winner = upToDate[Math.floor(Math.random() * upToDate.length)]
    if (winner) this.#elect(winner, now)
  }

  #elect(winner: DemoNode, now: number) {
    this.#term++
    this.leaderId = winner.id
    this.#voteEndsAt = null
    this.#history.record(now, 'elected', winner.id, { term: this.#term })
    if (this.#lost && this.#lost.leaderId !== winner.id) {
      const { leaderId, at } = this.#lost
      this.#failover = { from: leaderId, to: winner.id, millis: now - at, at: toInstant(now) }
    }
    this.#lost = null
    this.#append('new_leader')
  }

  #loseLeader(now: number) {
    this.#voteEndsAt = null
    if (!this.leaderId) return
    this.#lost = { leaderId: this.leaderId, at: now }
    this.#history.record(now, 'leaderless', this.leaderId, { term: this.#term })
    this.leaderId = ''
  }

  #replicate(now: number) {
    for (const node of this.readers()) {
      node.copy(this.newestIndex)
      const count = node.takeCaughtUp()
      if (count) this.#history.record(now, 'caught_up', node.id, { count })
    }
  }
}
