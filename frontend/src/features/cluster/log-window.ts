import type { Cluster, ClusterNode } from './schema'

export type BlockState = 'missing' | 'waiting' | 'newest' | 'election' | 'saved'

export interface LogBlock {
  index: number
  state: BlockState
  kind: string
  term: number | null
}

const KIND_LABELS: Record<string, string> = {
  put: 'A key was written',
  delete: 'A key was deleted',
  increment: 'A counter went up',
  batch_mutate: 'Several keys changed together',
  compare_and_swap: 'A key was written on a condition',
  compare_and_delete: 'A key was deleted on a condition',
  expire_delete: 'Expired keys were removed',
  create_namespace: 'A namespace was created',
  delete_namespace: 'A namespace was deleted',
  upsert_token: 'A token was created',
  revoke_token: 'A token was revoked',
  new_leader: 'A new leader started its term',
  membership: 'The list of nodes was set',
  read_check: 'The leader confirmed a read',
}

const newestIndex = (cluster: Cluster) =>
  Math.max(0, ...cluster.nodes.map((node) => node.lastIndex))

export function windowOf(cluster: Cluster, size: number) {
  const last = Math.max(newestIndex(cluster), size)
  return Array.from({ length: size }, (_, position) => last - size + 1 + position)
}

function stateOf(node: ClusterNode, index: number, kind: string, cluster: Cluster): BlockState {
  if (index > node.lastIndex) return 'missing'
  if (index > cluster.commitIndex) return 'waiting'
  if (kind === 'new_leader') return 'election'
  return index === newestIndex(cluster) ? 'newest' : 'saved'
}

export function blockOf(node: ClusterNode, index: number, cluster: Cluster): LogBlock {
  const entry = node.log.find((candidate) => candidate.index === index)
  const kind = entry?.kind ?? ''
  return {
    index,
    kind: KIND_LABELS[kind] ?? 'Housekeeping',
    term: entry?.term ?? null,
    state: stateOf(node, index, kind, cluster),
  }
}
