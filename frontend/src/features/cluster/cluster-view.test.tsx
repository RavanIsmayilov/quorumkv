import { QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { queryClient } from '@/shared/api/query-client'
import { Toaster } from '@/shared/ui/toaster'
import { ClusterView } from './cluster-view'
import { cluster, node, stopped } from './fixtures'
import type { Cluster } from './schema'

const send = vi.fn((_url: string, _options?: RequestInit) => Promise.resolve(Response.json({})))

beforeEach(() => vi.stubGlobal('fetch', send))

afterEach(() => {
  send.mockClear()
  vi.unstubAllGlobals()
})

const show = (state: Cluster) =>
  render(
    <QueryClientProvider client={queryClient}>
      <Toaster>
        <ClusterView cluster={state} />
      </Toaster>
    </QueryClientProvider>,
  )

it('stops the leader with one click', async () => {
  show(cluster())
  await userEvent.click(screen.getByRole('button', { name: 'Stop the leader' }))
  expect(send).toHaveBeenCalledWith('/api/nodes/node1/stop', expect.anything())
})

it('starts a stopped node and shows what it misses', async () => {
  const nodes = [
    node('node1', { role: 'leader' }),
    node('node2'),
    stopped('node3', { lastIndex: 15 }),
  ]
  show(cluster({ nodes }))
  expect(screen.getByRole('listitem', { name: 'node3, Stopped, misses 5' })).toBeVisible()
  await userEvent.click(screen.getByRole('button', { name: 'Start node3' }))
  expect(send).toHaveBeenCalledWith('/api/nodes/node3/start', expect.anything())
})

it('moves the leadership from the menu of a node', async () => {
  show(cluster())
  await userEvent.click(screen.getByRole('button', { name: 'node2, Follower' }))
  await userEvent.click(await screen.findByRole('menuitem', { name: 'Make it the leader' }))
  expect(send).toHaveBeenCalledWith(
    '/api/leader',
    expect.objectContaining({ body: '{"nodeId":"node2"}' }),
  )
})

it('offers no stop button for nodes that the console did not start', () => {
  show(cluster({ canControlNodes: false, writer: null }))
  expect(screen.queryByRole('button', { name: /^Stop/ })).toBeNull()
  expect(screen.queryByRole('switch')).toBeNull()
})
