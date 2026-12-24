import { formatNumber, plural } from '@/shared/lib/format'
import type { Cluster } from './schema'
import { canStillLose } from './selectors'

const Fact = ({ label, value }: { label: string; value: string }) => (
  <div>
    <dt className="text-sm text-slate">{label}</dt>
    <dd className="text-[28px] leading-tight font-light tracking-tight">{value}</dd>
  </div>
)

export const ClusterFacts = ({ cluster }: { cluster: Cluster }) => (
  <dl className="flex flex-wrap gap-x-9 gap-y-3">
    <Fact label="Term" value={formatNumber(cluster.term)} />
    <Fact label="Changes saved" value={formatNumber(cluster.commitIndex)} />
    <Fact label="Can still lose" value={plural(canStillLose(cluster), 'node')} />
  </dl>
)
