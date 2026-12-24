import { replaceTransport } from '@/shared/api/transport'
import { DemoConsole } from './console'
import { Problem } from './problem'
import { matchRoute } from './routes'
import { openDemoStream } from './streams'

const API_ROOT = '/api'
const TICK_MS = 100
const LATENCY_MS = 80

const wait = (millis: number) => new Promise((resolve) => setTimeout(resolve, millis))

const withoutRoot = (path: string) => path.slice(API_ROOT.length)

async function answer(demo: DemoConsole, url: string, init: RequestInit = {}) {
  const { pathname, searchParams: query } = new URL(url, location.origin)
  const { handler, params } = matchRoute(init.method ?? 'GET', withoutRoot(pathname))
  const body = init.body ? JSON.parse(String(init.body)) : null
  const result = await handler({ demo, now: Date.now(), params, query, body })
  demo.notify()
  return Response.json(result ?? {})
}

export function startDemo() {
  const demo = new DemoConsole(Date.now())
  setInterval(() => demo.advance(Date.now()), TICK_MS)

  replaceTransport({
    async fetch(url, init) {
      await wait(LATENCY_MS)
      try {
        return await answer(demo, url, init)
      } catch (error) {
        if (!(error instanceof Problem)) throw error
        return Response.json({ message: error.message }, { status: error.status })
      }
    },
    openStream: (url, _, listener) =>
      openDemoStream(demo, withoutRoot(url), (name, body) =>
        listener.receive(name, JSON.stringify(body)),
      ),
  })
}
