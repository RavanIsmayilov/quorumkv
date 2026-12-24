import { createFileRoute } from '@tanstack/react-router'
import { useCluster } from '@/features/cluster/cluster-context'
import { ClusterView } from '@/features/cluster/cluster-view'
import { LoadingCluster } from '@/features/shell/loading-cluster'

export const Route = createFileRoute('/')({ component: ClusterPage })

function ClusterPage() {
  const { cluster } = useCluster()
  return cluster ? <ClusterView cluster={cluster} /> : <LoadingCluster />
}
