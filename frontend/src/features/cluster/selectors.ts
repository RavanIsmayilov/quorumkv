import type { Cluster, ClusterNode } from './schema'

export const isRunning = (node: ClusterNode) => node.status === 'running'

export const runningNodes = (cluster: Cluster) => cluster.nodes.filter(isRunning)

export const downNodes = (cluster: Cluster) => cluster.nodes.filter((node) => !isRunning(node))

const runningVoters = (cluster: Cluster) =>
  runningNodes(cluster).filter((node) => node.role !== 'learner').length

export const hasMajority = (cluster: Cluster) => runningVoters(cluster) >= cluster.majority

export const canStillLose = (cluster: Cluster) =>
  Math.max(0, runningVoters(cluster) - cluster.majority)

const LABELS: Record<string, string> = {
  leader: 'Leader',
  follower: 'Follower',
  candidate: 'Asking for votes',
  learner: 'Learner',
}

export function nodeLabel(node: ClusterNode) {
  if (node.status === 'stopped') return 'Stopped'
  if (node.status === 'unreachable') return 'No answer'
  return LABELS[node.role] ?? node.role
}
