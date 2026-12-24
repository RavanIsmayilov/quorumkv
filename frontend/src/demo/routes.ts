import type { KeyDraft } from '@/features/data/api'
import type { TokenDraft } from '@/features/tokens/api'
import type { DemoConsole } from './console'
import { Problem } from './problem'
import { WRITER_KEY } from './writer'

export interface DemoRequest {
  demo: DemoConsole
  now: number
  params: Record<string, string>
  query: URLSearchParams
  body: unknown
}

type Handler = (request: DemoRequest) => unknown

const name = ({ params }: DemoRequest) => params.namespace ?? ''
const nodeId = ({ params }: DemoRequest) => params.node ?? ''

function refuseWriterKey(namespace: string, key: string) {
  if (namespace !== 'default' || key !== WRITER_KEY) return
  throw new Problem(409, 'The test writer counts with this key, so the console does not change it.')
}

function runningNode(request: DemoRequest) {
  const node = request.demo.cluster.find(nodeId(request))
  if (!node.running) throw new Problem(503, `${node.id} is not running.`)
  return node
}

function putKey(request: DemoRequest) {
  const { demo, now } = request
  const draft = request.body as KeyDraft
  refuseWriterKey(name(request), draft.key)
  return demo.write('put', () => demo.data.put(name(request), draft, now), now)
}

function deleteKey(request: DemoRequest) {
  const { demo, now } = request
  const key = request.query.get('key') ?? ''
  refuseWriterKey(name(request), key)
  return demo.write('delete', () => demo.data.delete(name(request), key), now)
}

function listKeys(request: DemoRequest) {
  const { demo, query } = request
  const [reader] = demo.cluster.readers()
  if (!reader) throw new Problem(503, 'No node is running.')
  const page = demo.data.listKeys(
    name(request),
    query.get('prefix') ?? '',
    query.get('after') ?? '',
  )
  return { ...page, nodeId: reader.id }
}

function createNamespace({ demo, now, body }: DemoRequest) {
  const draft = body as { name: string; maxKeys: number }
  const create = () => demo.data.createNamespace(draft.name, draft.maxKeys)
  return demo.write('create_namespace', create, now)
}

function takeSnapshot(request: DemoRequest) {
  const { demo, now } = request
  const { id, lastIndex: index } = runningNode(request)
  const position = { index, term: demo.cluster.term, revision: demo.data.revision }
  return demo.snapshots.take(id, demo.data.serialize(), position, now)
}

const listSnapshots = ({ demo }: DemoRequest) =>
  demo.cluster.nodes.map(({ id, running }) => ({
    nodeId: id,
    running,
    snapshots: running ? demo.snapshots.list(id) : [],
  }))

const ROUTES: Record<string, Handler> = {
  'PUT /leader': ({ demo, now, body }) =>
    demo.cluster.lead((body as { nodeId: string }).nodeId, now),
  'PUT /writer': ({ demo, now, body }) =>
    demo.writer.setRunning((body as { running: boolean }).running, now),
  'POST /nodes/:node/stop': (request) => request.demo.cluster.stop(nodeId(request), request.now),
  'POST /nodes/:node/start': (request) => request.demo.cluster.start(nodeId(request), request.now),
  'POST /nodes/:node/snapshots': takeSnapshot,
  'POST /nodes/:node/snapshots/:snapshot/verify': (request) =>
    request.demo.snapshots.verify(runningNode(request).id, request.params.snapshot ?? ''),
  'GET /snapshots': listSnapshots,
  'GET /tokens': ({ demo }) => demo.tokens.list(),
  'POST /tokens': ({ demo, now, body }) =>
    demo.write('upsert_token', () => demo.tokens.create(body as TokenDraft, now), now),
  'DELETE /tokens/:token': ({ demo, now, params }) =>
    demo.write('revoke_token', () => demo.tokens.revoke(params.token ?? '', now), now),
  'GET /namespaces': ({ demo }) => demo.data.listNamespaces(),
  'POST /namespaces': createNamespace,
  'DELETE /namespaces/:namespace': (request) => {
    const { demo, now } = request
    return demo.write('delete_namespace', () => demo.data.deleteNamespace(name(request)), now)
  },
  'GET /namespaces/:namespace/keys': listKeys,
  'PUT /namespaces/:namespace/keys': putKey,
  'DELETE /namespaces/:namespace/keys': deleteKey,
}

const PATTERNS = Object.entries(ROUTES).map(([route, handler]) => ({
  pattern: new RegExp(`^${route.replace(/:(\w+)/g, '(?<$1>[^/]+)')}$`),
  handler,
}))

export function matchRoute(method: string, path: string) {
  for (const { pattern, handler } of PATTERNS) {
    const match = pattern.exec(`${method} ${path}`)
    if (!match) continue
    const params = Object.entries(match.groups ?? {}).map(([key, value]) => [
      key,
      decodeURIComponent(value),
    ])
    return { handler, params: Object.fromEntries(params) as Record<string, string> }
  }
  throw new Problem(404, 'There is no such address in the console API.')
}
