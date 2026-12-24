import type { DemoConsole } from './console'

export type Send = (name: string, body: unknown) => void

const CHANGES_PATH = /^\/namespaces\/([^/]+)\/changes$/
const REPLAYED_CHANGES = 40

function followState(demo: DemoConsole, send: Send) {
  let latest = ''
  return () => {
    const state = demo.view(Date.now())
    const text = JSON.stringify(state)
    if (text === latest) return
    latest = text
    send('state', state)
  }
}

function followChanges(demo: DemoConsole, namespace: string, send: Send) {
  let source: string | null = null
  let sent = Math.max(0, demo.data.revision - REPLAYED_CHANGES)
  return () => {
    const readers = demo.cluster.readers()
    if (source === null || !readers.some(({ id }) => id === source)) {
      const next = readers[0]?.id ?? ''
      if (next !== source) send('source', { nodeId: next })
      source = next
    }
    if (!source) return
    const fresh = demo.data.changes.filter(({ revision }) => revision > sent)
    sent = demo.data.revision
    for (const { namespace: place, ...change } of fresh) {
      if (place === namespace) send('change', change)
    }
  }
}

export function openDemoStream(demo: DemoConsole, path: string, send: Send) {
  const namespace = CHANGES_PATH.exec(path)?.[1]
  const follow = namespace
    ? followChanges(demo, decodeURIComponent(namespace), send)
    : followState(demo, send)
  queueMicrotask(follow)
  return demo.subscribe(follow)
}
