import { useCluster } from '@/features/cluster/cluster-context'

export function LoadingCluster() {
  const { connected } = useCluster()
  return (
    <main className="px-5 py-16 text-lg sm:px-10">
      {connected ? (
        <p className="animate-breathe text-slate">Asking the nodes how they are</p>
      ) : (
        <p role="alert">
          The console program does not answer. Start it again and this page connects by itself.
        </p>
      )}
    </main>
  )
}
