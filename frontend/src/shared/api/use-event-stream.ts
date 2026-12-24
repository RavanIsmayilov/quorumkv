import { useEffect, useEffectEvent, useState } from 'react'
import { transport } from './transport'

type Handlers = Record<string, (data: unknown) => void>

export function useEventStream(path: string, handlers: Handlers) {
  const [connected, setConnected] = useState(true)
  const receive = useEffectEvent((name: string, data: string) => handlers[name]?.(JSON.parse(data)))
  const names = Object.keys(handlers).join()

  useEffect(
    () =>
      transport().openStream(`/api${path}`, names.split(','), {
        receive: (name, data) => receive(name, data),
        connected: setConnected,
      }),
    [path, names],
  )

  return connected
}
