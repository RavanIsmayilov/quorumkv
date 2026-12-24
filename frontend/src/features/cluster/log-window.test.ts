import { describe, expect, it } from 'vitest'
import { cluster, node, stopped } from './fixtures'
import { blockOf, windowOf } from './log-window'

const election = { index: 18, term: 2, kind: 'new_leader' }

describe('the log window', () => {
  it('ends at the newest change of any node', () => {
    expect(windowOf(cluster(), 4)).toEqual([17, 18, 19, 20])
  })

  it('starts at one while the log is short', () => {
    const nodes = [node('node1', { lastIndex: 2 })]
    expect(windowOf(cluster({ nodes }), 4)).toEqual([1, 2, 3, 4])
  })

  it('tells saved, missing, newest and election blocks apart', () => {
    const state = cluster()
    const leader = node('node1', { log: [election] })
    const behind = stopped('node3', { lastIndex: 17 })
    expect(blockOf(leader, 17, state).state).toBe('saved')
    expect(blockOf(leader, 18, state).state).toBe('election')
    expect(blockOf(leader, 20, state).state).toBe('newest')
    expect(blockOf(behind, 18, state).state).toBe('missing')
  })

  it('marks a change that no majority has yet', () => {
    expect(blockOf(node('node1'), 20, cluster({ commitIndex: 19 })).state).toBe('waiting')
  })
})
