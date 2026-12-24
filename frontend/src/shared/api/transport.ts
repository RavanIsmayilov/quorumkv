export interface StreamListener {
  receive: (name: string, data: string) => void
  connected: (value: boolean) => void
}

export interface Transport {
  fetch: (url: string, init?: RequestInit) => Promise<Response>
  openStream: (url: string, names: string[], listener: StreamListener) => () => void
}

const browserTransport: Transport = {
  fetch: (url, init) => fetch(url, init),
  openStream(url, names, listener) {
    const source = new EventSource(url)
    source.onopen = () => listener.connected(true)
    source.onerror = () => listener.connected(false)
    for (const name of names) {
      source.addEventListener(name, (event) => listener.receive(name, event.data))
    }
    return () => source.close()
  },
}

let current = browserTransport

export const transport = () => current

export const replaceTransport = (next: Transport) => {
  current = next
}
