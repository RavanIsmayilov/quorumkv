import { useEffect, useEffectEvent, useState } from 'react'

type Handlers = Record<string, (data: unknown) => void>

export function useEventStream(path: string, handlers: Handlers) {
  const [connected, setConnected] = useState(true)
  const receive = useEffectEvent((name: string, data: string) => handlers[name]?.(JSON.parse(data)))
  const names = Object.keys(handlers).join()

  useEffect(() => {
    const source = new EventSource(`/api${path}`)
    source.onopen = () => setConnected(true)
    source.onerror = () => setConnected(false)
    for (const name of names.split(',')) {
      source.addEventListener(name, (event) => receive(name, event.data))
    }
    return () => source.close()
  }, [path, names])

  return connected
}
