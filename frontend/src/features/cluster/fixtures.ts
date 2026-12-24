import type { Cluster, ClusterNode } from './schema'

export const node = (id: string, changes: Partial<ClusterNode> = {}): ClusterNode => ({
  id,
  status: 'running',
  role: 'follower',
  lastIndex: 20,
  log: [],
  downSince: null,
  ...changes,
})

export const stopped = (id: string, changes: Partial<ClusterNode> = {}) =>
  node(id, { status: 'stopped', role: '', downSince: '2026-01-01T10:00:00Z', ...changes })

export const cluster = (changes: Partial<Cluster> = {}): Cluster => ({
  clusterId: 'test',
  leaderId: 'node1',
  term: 2,
  commitIndex: 20,
  voters: 3,
  majority: 2,
  nodes: [node('node1', { role: 'leader' }), node('node2'), node('node3')],
  failover: null,
  events: [],
  writer: { running: true, waiting: false, acknowledged: 9, lost: 0, longestMillis: 12 },
  canControlNodes: true,
  ...changes,
})
