import { expect, it } from 'vitest'
import { addChange, type Change } from './use-changes'

const change = (revision: number, key = 'a'): Change => ({
  revision,
  key,
  kind: 'put',
  value: '1',
  binary: false,
})

it('puts new changes first and drops repeats after a reconnect', () => {
  const known = [change(2), change(1)]
  expect(addChange(known, change(3))).toEqual([change(3), change(2), change(1)])
  expect(addChange(known, change(2))).toBe(known)
})

it('keeps every key of a batch and at most one hundred changes', () => {
  expect(addChange([change(2, 'a')], change(2, 'b'))).toHaveLength(2)
  const many = Array.from({ length: 100 }, (_, position) => change(100 - position))
  expect(addChange(many, change(101))).toHaveLength(100)
})
