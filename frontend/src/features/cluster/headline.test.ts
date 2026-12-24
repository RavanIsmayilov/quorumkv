import { describe, expect, it } from 'vitest'
import { cluster, node, stopped } from './fixtures'
import { describeCluster } from './headline'
import type { Cluster } from './schema'

const NOW = Date.parse('2026-01-01T10:00:08Z')
const titleOf = (changes: Partial<Cluster>) =>
  describeCluster(cluster(changes), NOW).title.join(' ')

const replaced: Partial<Cluster> = {
  leaderId: 'node2',
  nodes: [stopped('node1'), node('node2', { role: 'leader' }), node('node3')],
  failover: { from: 'node1', to: 'node2', millis: 2040, at: '2026-01-01T10:00:02Z' },
}

describe('describeCluster', () => {
  it('names the leader of a healthy cluster', () => {
    expect(titleOf({})).toBe('node1 leads. All 3 nodes agree.')
  })

  it('tells how a stopped leader was replaced', () => {
    expect(describeCluster(cluster(replaced), NOW)).toEqual({
      title: ['node2 leads now.', 'No write was lost.'],
      text: 'node1 stopped 8 seconds ago. The other nodes chose a new leader in 2.0 seconds.',
    })
  })

  it('claims nothing about writes that were never tested', () => {
    expect(titleOf({ ...replaced, writer: null })).toBe('node2 leads now. The others carry on.')
  })

  it('reports lost writes before anything else', () => {
    const writer = { running: true, waiting: false, acknowledged: 9, lost: 2, longestMillis: 0 }
    expect(titleOf({ ...replaced, writer })).toContain('2 writes missing.')
  })

  it('says that the nodes vote while a majority runs without a leader', () => {
    expect(titleOf({ leaderId: '', nodes: replaced.nodes })).toContain('No leader right now.')
  })

  it('says that writes stopped once the majority is gone', () => {
    const nodes = [node('node1'), stopped('node2'), stopped('node3')]
    expect(titleOf({ leaderId: '', nodes })).toContain('Writes have stopped.')
  })

  it('lists followers that are down', () => {
    const nodes = [node('node1', { role: 'leader' }), node('node2'), stopped('node3')]
    const { title, text } = describeCluster(cluster({ nodes }), NOW)
    expect(title[0]).toBe('node3 is down.')
    expect(text).toContain('nothing to spare')
  })
})
