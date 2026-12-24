import { formatAge, formatSeconds, plural } from '@/shared/lib/format'
import type { Cluster } from './schema'
import { canStillLose, downNodes, hasMajority, isRunning, runningNodes } from './selectors'

export interface Headline {
  title: [string, string]
  text: string
}

const listOf = new Intl.ListFormat('en', { type: 'conjunction' })

const names = (ids: { id: string }[]) => listOf.format(ids.map(({ id }) => id))

const writesStopped = (cluster: Cluster): Headline => ({
  title: ['Writes have stopped.', 'The data is safe.'],
  text: `${plural(runningNodes(cluster).length, 'node')} of ${cluster.nodes.length} still running, and a write needs ${cluster.majority}. Start a node and the cluster carries on.`,
})

const electing = (cluster: Cluster): Headline => ({
  title: ['No leader right now.', 'The nodes are voting.'],
  text: `${plural(runningNodes(cluster).length, 'node')} running. The first one to collect ${cluster.majority} votes leads.`,
})

const writesMissing = (cluster: Cluster, lost: number): Headline => ({
  title: [`${plural(lost, 'write')} missing.`, 'This must not happen.'],
  text: `The test counter is lower than the number of writes that ${cluster.leaderId} and earlier leaders confirmed.`,
})

function afterFailover(cluster: Cluster, now: number): Headline | null {
  const { failover, leaderId, writer } = cluster
  if (!failover || failover.to !== leaderId) return null
  const former = cluster.nodes.find((node) => node.id === failover.from)
  if (!former || isRunning(former)) return null
  const stopped = former.downSince ? `stopped ${formatAge(former.downSince, now)}` : 'stopped'
  return {
    title: [
      `${leaderId} leads now.`,
      writer?.acknowledged ? 'No write was lost.' : 'The others carry on.',
    ],
    text: `${failover.from} ${stopped}. The other nodes chose a new leader in ${formatSeconds(failover.millis)}.`,
  }
}

const followersDown = (cluster: Cluster): Headline => {
  const down = downNodes(cluster)
  const spare = canStillLose(cluster)
  return {
    title: [`${names(down)} ${down.length > 1 ? 'are' : 'is'} down.`, 'Writes carry on.'],
    text: spare
      ? `${cluster.leaderId} still reaches a majority. The cluster can lose ${plural(spare, 'more node')}.`
      : `${cluster.leaderId} still reaches a majority, but there is nothing to spare. One more stop and writes wait.`,
  }
}

const healthy = (cluster: Cluster): Headline => ({
  title: [`${cluster.leaderId} leads.`, `All ${cluster.nodes.length} nodes agree.`],
  text: `Every change is copied to all of them. ${cluster.canControlNodes ? 'Stop any node and watch the others carry on.' : `The cluster can lose ${plural(canStillLose(cluster), 'node')} without stopping.`}`,
})

export function describeCluster(cluster: Cluster, now: number): Headline {
  if (!hasMajority(cluster)) return writesStopped(cluster)
  if (!cluster.leaderId) return electing(cluster)
  if (cluster.writer?.lost) return writesMissing(cluster, cluster.writer.lost)
  if (downNodes(cluster).length === 0) return healthy(cluster)
  return afterFailover(cluster, now) ?? followersDown(cluster)
}
