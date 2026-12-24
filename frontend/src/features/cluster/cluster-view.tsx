import { useNow } from '@/shared/lib/use-now'
import { ClusterFacts } from './cluster-facts'
import { ClusterRing } from './cluster-ring'
import { describeCluster } from './headline'
import { LogLanes } from './log-lanes'
import { QuickActions } from './quick-actions'
import type { Cluster } from './schema'
import { Timeline } from './timeline'

export function ClusterView({ cluster }: { cluster: Cluster }) {
  const now = useNow()
  const { title, text } = describeCluster(cluster, now)
  return (
    <main className="flex flex-1 flex-col">
      <div className="grid gap-x-6 gap-y-8 px-5 pt-9 pb-8 sm:px-10 lg:grid-cols-[minmax(0,470px)_1fr]">
        <div className="grid content-start gap-7">
          <div className="lg:min-h-46">
            <h1 className="text-[42px] leading-[1.02] tracking-[-0.035em] sm:text-[52px]">
              {title.map((sentence) => (
                <span key={sentence} className="block">
                  {sentence}
                </span>
              ))}
            </h1>
            <p className="mt-4 max-w-105 text-lg leading-normal text-graphite">{text}</p>
          </div>
          <QuickActions cluster={cluster} />
          <ClusterFacts cluster={cluster} />
        </div>
        <ClusterRing cluster={cluster} />
      </div>
      <div className="grid flex-1 content-start gap-x-11 gap-y-10 rounded-t-sheet bg-ink px-5 pt-8 pb-12 text-paper sm:px-10 xl:grid-cols-[1fr_350px]">
        <LogLanes cluster={cluster} />
        <Timeline events={cluster.events} />
      </div>
    </main>
  )
}
