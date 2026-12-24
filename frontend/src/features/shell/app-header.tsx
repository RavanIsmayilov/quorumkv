import { Link, type LinkProps } from '@tanstack/react-router'
import { useCluster } from '@/features/cluster/cluster-context'
import { runningNodes } from '@/features/cluster/selectors'
import { cn } from '@/shared/lib/cn'

const NAV_ITEMS: { to: LinkProps['to']; label: string }[] = [
  { to: '/', label: 'Cluster' },
  { to: '/data', label: 'Data' },
  { to: '/changes', label: 'Live changes' },
  { to: '/snapshots', label: 'Snapshots' },
  { to: '/tokens', label: 'Tokens' },
]

function ClusterStatus() {
  const { cluster, connected } = useCluster()
  if (!connected) return <span className="text-alarm">Console not answering</span>
  if (!cluster) return null
  return (
    <span className={cn('text-graphite', !cluster.leaderId && 'text-alarm')}>
      {runningNodes(cluster).length} of {cluster.nodes.length} nodes running
    </span>
  )
}

export const AppHeader = () => (
  <header className="flex min-h-16 flex-wrap items-center gap-x-10 border-b border-rule px-5 sm:px-10">
    <Link to="/" className="py-4 text-[19px] font-semibold tracking-tight">
      QuorumKV
    </Link>
    <nav
      aria-label="Main"
      className="flex gap-x-3 self-stretch overflow-x-auto [scrollbar-width:none] md:gap-7 max-md:order-last max-md:w-full max-md:justify-between max-md:text-sm"
    >
      {NAV_ITEMS.map(({ to, label }) => (
        <Link
          key={label}
          to={to}
          className="flex items-center border-b-2 whitespace-nowrap transition-colors hover:text-ink max-md:pb-3"
          activeOptions={{ exact: to === '/' }}
          activeProps={{ className: 'border-signal font-medium text-ink' }}
          inactiveProps={{ className: 'border-transparent text-slate' }}
        >
          {label}
        </Link>
      ))}
    </nav>
    <p role="status" className="ml-auto text-sm">
      <ClusterStatus />
    </p>
  </header>
)
