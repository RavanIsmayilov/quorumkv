import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { describeCluster } from '@/features/cluster/headline'
import { type Cluster, clusterSchema } from '@/features/cluster/schema'
import { request } from '@/shared/api/http'
import { transport } from '@/shared/api/transport'
import { z } from '@/shared/lib/zod'
import { startDemo } from '.'

type Options = Parameters<typeof request>[2]

let cluster: Cluster

const pass = (millis: number) => vi.advanceTimersByTimeAsync(millis)

async function send(path: string, options?: Options) {
  const result = request(path, z.any(), options).catch((error: Error) => error.message)
  await pass(100)
  return result
}

const stop = (id: string) => send(`/nodes/${id}/stop`, { method: 'POST' })
const start = (id: string) => send(`/nodes/${id}/start`, { method: 'POST' })
const title = () => describeCluster(cluster, Date.now()).title.join(' ')
const eventKinds = () => cluster.events.map(({ kind }) => kind)

function listen(path: string) {
  const received: { name: string; body: Record<string, unknown> }[] = []
  transport().openStream(`/api${path}`, [], {
    receive: (name, data) => received.push({ name, body: JSON.parse(data) }),
    connected: () => undefined,
  })
  return received
}

beforeEach(async () => {
  vi.useFakeTimers()
  startDemo()
  transport().openStream('/api/state/stream', ['state'], {
    receive: (_, data) => {
      cluster = clusterSchema.parse(JSON.parse(data))
    },
    connected: () => undefined,
  })
  await pass(2_000)
})

afterEach(() => vi.useRealTimers())

test('a stopped leader is replaced without losing a write', async () => {
  expect(title()).toBe('node1 leads. All 5 nodes agree.')
  await stop('node1')
  expect(title()).toBe('No leader right now. The nodes are voting.')
  await pass(3_000)
  expect(title()).toMatch(/^node[2-5] leads now\. No write was lost\.$/)
  expect(cluster.failover?.millis).toBeGreaterThan(1_000)
  expect(cluster.writer?.lost).toBe(0)

  await start('node1')
  await pass(3_000)
  expect(title()).toContain('All 5 nodes agree.')
  expect(eventKinds().slice(0, 2)).toEqual(['caught_up', 'returned'])
})

test('writes wait without a majority and finish when it is back', async () => {
  for (const id of ['node1', 'node2', 'node3']) await stop(id)
  await pass(3_000)
  expect(title()).toBe('Writes have stopped. The data is safe.')
  const committed = cluster.commitIndex
  const body = { key: 'order:1', value: 'paid', ttlSeconds: 0 }
  const saved = send('/namespaces/default/keys', { method: 'PUT', body })
  await pass(1_000)
  expect(cluster.commitIndex).toBe(committed)

  await start('node2')
  await pass(4_000)
  await expect(saved).resolves.toEqual({})
  expect(cluster.leaderId).not.toBe('')
  expect(cluster.commitIndex).toBeGreaterThan(committed)

  const { records } = await send('/namespaces/default/keys?prefix=order:')
  expect(records).toMatchObject([{ key: 'order:1', value: 'paid' }])
})

test('a write is refused when no majority returns', async () => {
  for (const id of ['node1', 'node2', 'node3']) await stop(id)
  const saved = send('/namespaces', { method: 'POST', body: { name: 'shop', maxKeys: 0 } })
  await pass(11_000)
  await expect(saved).resolves.toMatch('No leader accepted the request')
})

test('changes go on from another node when their source stops', async () => {
  const received = listen('/namespaces/default/changes')
  await pass(100)
  await stop('node1')
  await pass(4_000)
  const sources = received.filter(({ name }) => name === 'source').map(({ body }) => body.nodeId)
  const revisions = received
    .filter(({ name }) => name === 'change')
    .map(({ body }) => Number(body.revision))
  expect(sources).toEqual(['node1', 'node2'])
  expect(revisions).toEqual(revisions.map((_, position) => position + 1))
})

test('keys expire, limits hold and the counter key is protected', async () => {
  await send('/namespaces', { method: 'POST', body: { name: 'shop', maxKeys: 1 } })
  const put = (key: string) =>
    send('/namespaces/shop/keys', { method: 'PUT', body: { key, value: '1', ttlSeconds: 2 } })
  await put('a')
  expect(await put('b')).toMatch('already holds the 1 keys')
  await pass(3_000)
  expect((await send('/namespaces/shop/keys')).records).toEqual([])
  const removal = send('/namespaces/default/keys?key=console:writes', { method: 'DELETE' })
  expect(await removal).toMatch('test writer')
})

test('tokens are revoked and snapshots match their checksum', async () => {
  const body = { permissions: ['read'], namespaces: [], ttlSeconds: 0 }
  const { id } = await send('/tokens', { method: 'POST', body })
  await send(`/tokens/${id}`, { method: 'DELETE' })
  const [own, revoked] = await send('/tokens')
  expect(revoked).toMatchObject({ id, enabled: false })
  expect(await send(`/tokens/${own.id}`, { method: 'DELETE' })).toMatch('uses this token itself')

  vi.useRealTimers()
  const snapshot = await request('/nodes/node2/snapshots', z.any(), { method: 'POST' })
  const path = `/nodes/node2/snapshots/${snapshot.id}/verify`
  expect(await request(path, z.any(), { method: 'POST' })).toMatchObject({ valid: true })
})
