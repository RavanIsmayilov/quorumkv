import { expect, it } from 'vitest'
import { formatAge, formatBytes, formatDuration, plural } from './format'

it('formats sizes, ages and counts for people', () => {
  expect(formatBytes(900)).toBe('900 B')
  expect(formatBytes(50_688)).toBe('49.5 KB')
  expect(formatDuration(42_400)).toBe('42 s')
  expect(formatDuration(7_300_000)).toBe('2 h')
  expect(plural(1, 'node')).toBe('1 node')
  expect(plural(1204, 'write')).toBe('1,204 writes')
  const now = Date.parse('2026-01-01T10:05:00Z')
  expect(formatAge('2026-01-01T10:04:59Z', now)).toBe('just now')
  expect(formatAge('2026-01-01T10:04:52Z', now)).toBe('8 seconds ago')
  expect(formatAge('2026-01-01T10:00:00Z', now)).toBe('5 min ago')
})
