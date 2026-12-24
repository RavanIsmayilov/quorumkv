import { useEffect, useState } from 'react'

export function useNow(intervalMs = 1000, active = true) {
  const [now, setNow] = useState(Date.now)

  useEffect(() => {
    if (!active) return
    setNow(Date.now())
    const timer = setInterval(() => setNow(Date.now()), intervalMs)
    return () => clearInterval(timer)
  }, [intervalMs, active])

  return now
}
