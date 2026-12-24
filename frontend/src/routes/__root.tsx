import { createRootRoute, Outlet } from '@tanstack/react-router'
import { ClusterProvider } from '@/features/cluster/cluster-context'
import { AppHeader } from '@/features/shell/app-header'
import { DemoNotice, isDemo } from '@/features/shell/demo-notice'
import { NotFound } from '@/features/shell/not-found'

const Root = () => (
  <ClusterProvider>
    <div className="flex min-h-dvh flex-col">
      {isDemo && <DemoNotice />}
      <AppHeader />
      <Outlet />
    </div>
  </ClusterProvider>
)

export const Route = createRootRoute({ component: Root, notFoundComponent: NotFound })
