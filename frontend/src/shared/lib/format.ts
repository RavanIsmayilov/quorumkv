const SECOND = 1000
const MINUTE = 60 * SECOND
const HOUR = 60 * MINUTE
const DAY = 24 * HOUR
const KIBIBYTE = 1024

const whole = new Intl.NumberFormat('en-US')
const clock = new Intl.DateTimeFormat('en-GB', { timeStyle: 'medium' })
const dateTime = new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium', timeStyle: 'short' })

export const formatNumber = (value: number) => whole.format(value)

export const formatClock = (instant: string) => clock.format(new Date(instant))

export const formatDateTime = (millis: number) => dateTime.format(new Date(millis))

export const formatSeconds = (millis: number) => `${(millis / SECOND).toFixed(1)} seconds`

export function formatBytes(bytes: number) {
  if (bytes < KIBIBYTE) return `${bytes} B`
  if (bytes < KIBIBYTE ** 2) return `${(bytes / KIBIBYTE).toFixed(1)} KB`
  if (bytes < KIBIBYTE ** 3) return `${(bytes / KIBIBYTE ** 2).toFixed(1)} MB`
  return `${(bytes / KIBIBYTE ** 3).toFixed(1)} GB`
}

export function formatDuration(millis: number) {
  const value = Math.max(0, millis)
  if (value < MINUTE) return `${Math.round(value / SECOND)} s`
  if (value < HOUR) return `${Math.floor(value / MINUTE)} min`
  if (value < DAY) return `${Math.floor(value / HOUR)} h`
  return `${Math.floor(value / DAY)} d`
}

export function formatAge(instant: string, now: number) {
  const seconds = Math.max(0, Math.floor((now - Date.parse(instant)) / SECOND))
  if (seconds < 2) return 'just now'
  if (seconds < 60) return `${seconds} seconds ago`
  return `${formatDuration(seconds * SECOND)} ago`
}

export const plural = (count: number, one: string, many = `${one}s`) =>
  `${formatNumber(count)} ${count === 1 ? one : many}`
