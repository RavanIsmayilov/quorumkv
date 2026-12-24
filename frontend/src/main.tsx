import { QueryClientProvider } from '@tanstack/react-query'
import { createRouter, RouterProvider } from '@tanstack/react-router'
import { MotionConfig } from 'motion/react'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { isDemo } from './features/shell/demo-notice'
import { routeTree } from './routeTree.gen'
import { queryClient } from './shared/api/query-client'
import { Toaster } from './shared/ui/toaster'
import './styles.css'

const router = createRouter({ routeTree, defaultPreload: 'intent', scrollRestoration: true })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}

if (isDemo) {
  const { startDemo } = await import('./demo')
  startDemo()
}

const root = document.getElementById('root')
if (!root) throw new Error('The page has no root element')

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <MotionConfig reducedMotion="user">
        <Toaster>
          <RouterProvider router={router} />
        </Toaster>
      </MotionConfig>
    </QueryClientProvider>
  </StrictMode>,
)
