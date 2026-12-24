import { createContext, type ReactNode, use, useState } from 'react'
import { useEventStream } from '@/shared/api/use-event-stream'
import { type Cluster, clusterSchema } from './schema'

interface ClusterFeed {
  cluster: Cluster | null
  connected: boolean
}

const ClusterContext = createContext<ClusterFeed>({ cluster: null, connected: true })

export function ClusterProvider({ children }: { children: ReactNode }) {
  const [cluster, setCluster] = useState<Cluster | null>(null)
  const connected = useEventStream('/state/stream', {
    state: (data) => setCluster(clusterSchema.parse(data)),
  })
  return <ClusterContext value={{ cluster, connected }}>{children}</ClusterContext>
}

export const useCluster = () => use(ClusterContext)
