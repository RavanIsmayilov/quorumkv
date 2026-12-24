# QuorumKV

QuorumKV is a distributed key-value store built on top of Raft. It replicates
data across a cluster of nodes, elects a leader, survives node restarts and
crashes, and exposes a gRPC API for reads, writes, namespaces, watches,
snapshots, and cluster administration.

I built this to get a real, working handle on how a Raft-backed database
actually fits together end to end — not just the consensus part, but
everything around it: a deterministic state machine, TTL expiration that
stays consistent across replicas, watch streams, snapshotting without
stalling writers, membership changes that don't accidentally split quorum,
and so on. Consensus itself comes from
[HashiCorp Raft](https://github.com/hashicorp/raft) — I didn't want to
reinvent that part, plenty of production systems already trust it. Storage
is [bbolt](https://github.com/etcd-io/bbolt), used both for the Raft log and
for the key-value state.

## See it survive

![node1 was stopped and another node leads](docs/failover.png)

Try the [live demo](https://quorumkv.vercel.app). It simulates the cluster in
your browser, so it needs no server. To run the real thing:

```
docker compose up --build
```

Open http://localhost:8090. The container runs five real `quorumkv-server`
processes and a web console. **Stop the leader** kills its process with
SIGKILL. The other nodes vote, and a test writer that never pauses shows that
no confirmed write went missing.

Without Docker, with Go 1.26 and Node.js 24:

```
(cd frontend && npm ci && npm run build)
go build -o bin/ ./cmd/...
bin/quorumkv-console lab
```

## What it does

- Leader election, replicated writes, leader hints for followers to redirect on
- Voter and non-voter (learner) membership — add, promote, demote, remove, transfer leadership
- Linearizable, stale, and bounded-staleness reads
- Compare-and-swap / compare-and-delete with four condition types
- Atomic multi-key batch writes
- TTL expiration driven entirely by the leader
- Watch streams (by key, prefix, or namespace) servable from any node
- Idempotency keys, checked and recorded atomically inside the same Raft entry as the write
- Streaming, checksummed snapshots — manual or threshold/interval triggered
- Namespaces with their own quotas and stats
- API tokens scoped by namespace and permission
- Optional TLS, including mutual TLS between nodes
- Prometheus metrics, structured logging via `slog`

## Layout

```
cmd/quorumkv-server/   server binary: init, bootstrap, start, inspect-storage, verify-storage, version
cmd/quorumkvctl/       CLI for data ops and cluster administration
cmd/quorumkv-console/  web console: serve shows a running cluster, lab starts a local one
frontend/              the console page: React, TypeScript, Tailwind CSS
api/proto/             Protocol Buffer service/message definitions
internal/config/       YAML config, env overrides, validation
internal/node/         node wiring, bootstrap, graceful shutdown
internal/raftstore/    Raft log/stable store, raft.Config construction
internal/fsm/          the state machine itself, snapshot/restore, idempotency
internal/storage/      on-disk layout, directory locking, metadata
internal/command/      the replicated command schema
internal/kv/           key-value record model, bbolt repository
internal/namespace/    namespace metadata, quotas, stats
internal/ttl/          leader-only expiration scheduler
internal/watch/        watch registry, event history, backpressure
internal/auth/         tokens, hashing, authorization
internal/cluster/      membership changes, cluster/node status
internal/snapshot/     listing, checksum verification, retention
internal/transport/    TLS for Raft and gRPC
internal/grpcapi/      gRPC services and interceptors
internal/client/       leader-aware client used by quorumkvctl
internal/cli/          the quorumkvctl commands
internal/console/      polls the nodes, HTTP API and live streams for the page
internal/lab/          starts, kills and restarts local server processes
internal/web/          the built page, embedded in the console program
internal/server/       gRPC and metrics listeners, start and shutdown of a node
internal/metrics/      Prometheus collectors
internal/logging/      slog setup
internal/common/       shared errors and helpers
examples/              three-node configs, sample batch/export/cert files
```

Every node has four listeners, each on its own configured address: client
gRPC, admin gRPC, Raft peer traffic, and metrics. Startup checks that none of
them collide before anything actually opens.

## How Raft fits in

`raft.NewRaft` is wired up from a bbolt-backed log/stable store
(`hashicorp/raft-boltdb`), a `raft.FileSnapshotStore`, a TCP or TLS
`raft.NetworkTransport`, and QuorumKV's own FSM. Membership changes go
through Raft's own `AddVoter` / `AddNonvoter` / `DemoteVoter` / `RemoveServer`
calls — there's no code path that edits Raft's log or configuration on disk
directly, which is the kind of shortcut that tends to corrupt a cluster
eventually.

## Keeping the state machine deterministic

`FSM.Apply` decodes a versioned command, hands it to a handler, and commits
the result in one bbolt write transaction. The handlers never touch the wall
clock, never make network calls, never spawn goroutines, and never rely on Go
map iteration order for anything that ends up replicated. TTL timestamps
come from the command itself — set once by the leader when it proposes the
write — not from `time.Now()` inside `Apply`. Every command also carries a
schema version, and `Apply` refuses versions it doesn't recognize instead of
guessing.

## Write path

```mermaid
sequenceDiagram
    participant C as Client
    participant L as Leader gRPC
    participant R as Raft (leader)
    participant F as followers (Raft)
    participant S as FSM (bbolt)

    C->>L: Put/CAS/BatchMutate request
    L->>L: authenticate + authorize
    L->>R: raft.Apply(command)
    R->>F: AppendEntries (replicate)
    F-->>R: ack (quorum)
    R->>S: commit -> FSM.Apply(command)
    S->>S: bbolt Update tx: validate, mutate, bump revision
    S-->>R: command.Result
    R-->>L: ApplyFuture.Response()
    L-->>C: response (metadata, new revision)
```

Every successful mutation bumps a single monotonic revision counter inside
the same transaction that applies it, so the revision and the data can never
drift apart.

## Read consistency

- **Linearizable** (default): only the leader serves these. It calls
  `raft.Raft.Barrier` first, which round-trips through the log so we know
  every prior commit has actually been applied locally before we read.
  Returns `Unavailable` if quorum can't be confirmed.
- **Stale**: any node, including followers, can answer straight from bbolt.
  The response reports the applied index and is explicitly flagged stale —
  it's never presented as anything stronger than what it is.
- **Bounded staleness**: served locally only if `raft.Raft.LastContact()` —
  Raft's own record of the last time this node heard from the leader — is
  within a configured window. Otherwise the read is rejected instead of
  quietly serving something that might be arbitrarily old.

## Compare-and-swap

CAS and compare-and-delete conditions (key missing, value hash, mod
revision, or exact value match) get encoded straight into the replicated
command and evaluated inside the same `FSM.Apply` call that performs the
write. I deliberately avoided the "read the current value, then send a
conditional write" pattern — even with linearizable reads, there's a gap
between the read and the write where the value can change underneath you.
Putting the condition inside the command and evaluating it atomically as
part of applying that single log entry closes that gap entirely.

## TTL

1. The absolute expiration time is stored right inside the replicated record.
2. Only the current leader runs the expiration scan, against its own local TTL index.
3. The leader proposes a bounded batch of expiration deletes as a normal replicated command.
4. Followers only remove an expired key when they apply that command — never on their own.
5. A read that finds a logically expired record treats it as gone, even before the delete has actually been proposed.

There's no extra fencing logic built on top of this for leadership changes.
Raft already guarantees that once a node stops being the real leader, any
`AppendEntries` it tries to send gets rejected as soon as a higher term
shows up elsewhere — so a stale ex-leader's in-flight expiration batch just
fails to commit on its own. Every time a node becomes leader, it simply
starts the scan loop fresh; there's nothing from a previous leader's scan
that needs reconciling, because Raft's term check already ruled that case
out.

## Replay after a restart

The key-value state lives on disk, and Raft replays its log after a restart.
Every transaction therefore also stores the index of the log entry it applied,
and `Apply` skips entries the state already holds. Without that, a restart
would run every increment a second time.

## Watch streams

Watch events come from commands each node has already applied to its own
FSM. Since every node applies the same commands in the same order, the
event sequence for a given revision is identical everywhere — which is why
watch connections are **not** routed through the leader. Any node, follower
included, can serve one. Forcing every long-lived watch through the leader
would just create a bottleneck for a feature that doesn't need leadership at
all.

Each subscriber gets a bounded buffered channel. If a publish would block
because that buffer is full, the subscriber gets dropped and its channel
closed right there — no extra goroutines involved — so one slow client can't
stall the FSM or anyone else watching. A configurable amount of recent
history is kept so a client can resume by revision after a short
disconnect; asking for something older than what's retained gets a
compaction notice instead of silently missing events.

## Idempotency

An idempotency key is scoped to the caller's token identity and checked
inside the same `FSM.Apply` call — the same Raft log entry — as the write it
protects. Raft already applies entries one at a time per node, so doing the
"have I seen this key, does the request match" check inside that single call
is what actually stops two near-simultaneous requests with the same
idempotency key from both slipping past a "not seen yet" check and getting
committed twice. A pre-check in the gRPC handler, before the command even
reaches Raft, couldn't give that guarantee. A key reused with a different
request comes back as a conflict, and old idempotency records get cleaned up
through a leader-only replicated command on a timer.

## Persistence

Each node locks its data directory with an exclusive flock for as long as
it's running, so two processes can't open the same one by accident. Node
identity — node ID, cluster ID — gets written once with an atomic
temp-file-then-rename and checked on every start; a directory that doesn't
match the configured IDs refuses to start rather than quietly adopting them.
The Raft log/stable store, the key-value state, and snapshots each get their
own bbolt file or directory, and every transaction used by the FSM and
repository layer is short-lived with no network calls inside it.

## Snapshots

A snapshot captures the key-value state, namespace metadata, TTL metadata,
the current revision, and a schema version, streams it to Raft's snapshot
sink, and gets a SHA-256 checksum recorded afterward for listing and
verification later.

The point-in-time consistency comes for free from bbolt's own MVCC: the
snapshot is built from a single read-only `View` transaction, held open only
while it's actively streaming. A `View` transaction sees a stable snapshot
of the database that later writers can't touch, so Raft keeps applying log
entries normally the whole time — nothing blocks, and nothing about the
snapshot can be corrupted by writes that land after it started.

```mermaid
flowchart LR
    A[raft.Raft.Snapshot triggered] --> B[bbolt View tx opened]
    B --> C[stream records/namespaces/meta to sink]
    C --> D[sink.Close - atomic completion]
    D --> E[checksum computed from persisted file]
    E --> F[snapshot listed + retained]
    G[InstallSnapshot from leader] --> H[stage into temp bbolt file]
    H --> I{schema + parse OK?}
    I -- no --> J[reject, original state untouched]
    I -- yes --> K[atomically swap into live buckets]
```

Restoring a snapshot stages the incoming payload into a temporary bbolt file
and fully parses and validates it before it ever touches live state. A
malformed or incompatible payload gets rejected and the running node's data
is left exactly as it was. There's no command anywhere that overwrites a
running node's data directory directly.

## Crash recovery

On restart, `quorumkv-server start` checks the data directory against the
configured node and cluster ID, reopens the bbolt stores, and lets Raft
either replay its log or install a snapshot from the leader before the node
starts serving again. `inspect-storage` and `verify-storage` give you
read-only diagnostics — including corruption checks — without the node
running, and without ever silently recreating a database.

## Bootstrapping a cluster

```mermaid
sequenceDiagram
    participant Op as Operator
    participant N1 as node1
    participant N2 as node2
    participant N3 as node3

    Op->>N1: quorumkv-server bootstrap --confirm
    N1->>N1: refuse if raft log already has entries
    N1->>N1: raft.BootstrapCluster(self + configured peers)
    Op->>N1: quorumkv-server start
    Op->>N2: quorumkv-server start
    Op->>N3: quorumkv-server start
    N2->>N1: join via raft AppendEntries once added as a member
    N3->>N1: join via raft AppendEntries once added as a member
```

`bootstrap` refuses to run if this node's Raft log already has entries in
it, so there's no way to accidentally stand up a second cluster from a node
that's already part of one. A single-node cluster bootstraps with no peers
listed; a multi-node one lists the other founding members as
`id@raft-address` pairs so the very first configuration already has a full
quorum in it.

## Changing membership

```mermaid
flowchart TD
    A[member add --voter=false] --> B[node joins as non-voter]
    B --> C[operator watches replication catch up]
    C --> D[member promote]
    D --> E[node is now a voter]
    F[member demote / remove] --> G{would this drop quorum below safe?}
    G -- yes, and no --confirm --> H[rejected with a warning]
    G -- yes, with --confirm --> I[applied, redundancy reduced]
    G -- no --> I
```

Before any membership change, QuorumKV checks the current leader, the
current configuration, node/Raft address uniqueness, and what the voter
count will look like afterward — and only ever applies one change at a
time. Adding a voter directly is discouraged; the safer path is add as a
non-voter, wait for it to catch up on replication, then promote — that way
a brand new node never briefly counts toward quorum before it actually has
any data. Removing the last voter is always rejected outright; removing a
voter that would leave the cluster with no fault tolerance left needs an
explicit `--confirm`.

## When quorum is lost

A node that can't confirm a leader rejects new linearizable writes and
reads with `Unavailable`, still allows stale reads if configured, and keeps
reporting its own process and storage health honestly — a healthy follower
with no quorum will still say its client service is ready while making it
clear that leader-required operations aren't available right now. A node
never elects itself without an actual majority, and never reports
uncommitted data as a successful write. Process health, storage health,
cluster availability, leadership, and quorum are all reported as separate
fields rather than one big boolean that hides what's actually wrong.

## The console

```mermaid
flowchart LR
    P[Page] -- HTTP and server-sent events --> C[quorumkv-console]
    C -- NodeStatus, LogTail every 250 ms --> N1[node1]
    C --> N2[node2]
    C --> N3[node3]
    C -. lab only: kill and start .-> N1
```

Browsers cannot speak plain gRPC, so `quorumkv-console` stands between the
page and the nodes. It asks every node for its state and the end of its Raft
log, works out what changed, and pushes one combined state to the page.

- **Failover time** runs from the moment the leader was killed, or stopped
  answering, until the console first sees a new leader. It is accurate to about
  a quarter of a second.
- **Lost writes** come from a counter. The writer sends one increment at a time
  with an idempotency key and repeats it until a leader confirms it. If the
  counter is ever lower than the number of confirmed increments, the page says
  so in its headline.
- **Live changes** can come from any node. When that node stops, the console
  continues on another one from the last revision that it saw.

![Live changes](docs/changes.png)

To show a cluster that already runs, pass its nodes and an admin token. The
stop buttons and the test writer are off in this mode.

```
quorumkv-console serve --token-file token.txt \
  --node node1=127.0.0.1:9101,127.0.0.1:9102 \
  --node node2=127.0.0.1:9201,127.0.0.1:9202 \
  --node node3=127.0.0.1:9301,127.0.0.1:9302
```

The console has no sign-in of its own: whoever opens it acts with its token.
It therefore listens on 127.0.0.1, refuses unknown host names and refuses
requests from other sites. Put a proxy with a sign-in in front of it before you
let anyone else reach it.

## Auth and TLS

Clients and admins authenticate with bearer tokens — never in a query
string — generated with `crypto/rand`, shown in full exactly once at
creation, and stored afterward only as a SHA-256 hash compared in constant
time. Token records themselves are replicated through Raft, so revoking one
takes effect cluster-wide as soon as that command is applied, not just on
whichever node issued the revoke.

TLS is optional and configured independently for client gRPC, admin gRPC,
and the Raft transport, including mutual TLS with a peer common-name
allowlist for node-to-node traffic. It doesn't generate certificates for
you — see `examples/certs/README.md` for how to make local ones with
`openssl`.

## Building it

```
(cd frontend && npm ci && npm run build)
go build -o bin/ ./cmd/...
```

The first line builds the console page. Skip it if you only need the server and
the CLI.

Version info can be baked in at build time:

```
go build -ldflags "-X quorumkv/internal/buildinfo.Version=1.0.0 -X quorumkv/internal/buildinfo.Commit=$(git rev-parse --short HEAD) -X quorumkv/internal/buildinfo.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o bin/quorumkv-server ./cmd/quorumkv-server
```

## Running a three-node cluster locally

```
quorumkv-server --config examples/node1/node1.yaml init
quorumkv-server --config examples/node2/node2.yaml init
quorumkv-server --config examples/node3/node3.yaml init

quorumkv-server --config examples/node1/node1.yaml bootstrap --confirm

quorumkv-server --config examples/node1/node1.yaml start &
quorumkv-server --config examples/node2/node2.yaml start &
quorumkv-server --config examples/node3/node3.yaml start &

export QUORUMKV_TOKEN=$(cat examples/node*/data/bootstrap-token.txt)
quorumkvctl cluster status
quorumkvctl increment hits
```

`examples/node1/node1.yaml` lists the other two nodes as bootstrap peers, so
all three vote from the start. The first leader writes a one-time admin token
to its `auth.bootstrap_token_file` — pass it to `quorumkvctl` with
`--token-file` or the `QUORUMKV_TOKEN` env var.
`examples/client/client.yaml` shows the equivalent flags for this same
three-node setup.

## Tests

`go test -race ./...` includes tests that run a real three-node cluster: stop
the leader, restart every node, lose the majority, add and promote a node. The
console tests do the same with separate server processes over HTTP.

In `frontend`, `npm test` runs the unit tests and `npm run e2e` starts a lab and
stops its leader from a real browser, on a desktop and a phone screen.

## CLI

`quorumkv-server`: `init`, `bootstrap`, `start`, `inspect-storage`,
`verify-storage`, `version`.

`quorumkvctl`: `put`, `get`, `delete`, `exists`, `list`, `batch`, `cas`,
`increment`, `ttl`, `watch`, `namespace create|list|delete`,
`cluster status`, `node status`, `member add|promote|demote|remove`,
`leadership transfer`, `snapshot create|list|verify`, `export`, `import`,
`token create|list|revoke`, `version`.

Useful global flags: `--servers`, `--admin-servers`, `--token` /
`--token-file`, `--timeout`, `--output text|json`, `--tls-ca`,
`--tls-skip-verify` (local dev only). Destructive commands — namespace
delete, member demote/remove, token revoke — need `--confirm`. Writes that
hit a follower get retried against the next configured address, capped so a
redirect loop can't spin forever. Exit codes distinguish not-found,
already-exists, auth failures, unavailability, failed preconditions, and
bad arguments, so scripts can actually branch on them.

## Export and import

`quorumkvctl export` walks a namespace through the regular `List` RPC and
writes a JSON file with keys, values, revisions, TTL metadata, an export
timestamp, and a SHA-256 checksum over everything. `quorumkvctl import`
verifies that checksum, requires an explicit `--target-namespace`, supports
`--dry-run`, writes in bounded batches through ordinary replicated
`BatchMutate` / `CompareAndSwap` calls — never by touching a database file —
and takes a conflict policy (`overwrite`, `skip`, `fail`). See
`examples/export/` for the file shape.

**Copying a live bbolt file is not a backup strategy.** A `View` transaction
is consistent for reading, but a raw file copy taken while the process is
still writing can end up torn from the OS's point of view. Use
`quorumkvctl snapshot create` (which goes through Raft and bbolt's own
consistency guarantees) or the export above instead.

## Observability

Structured logs (via `slog`) include node ID, cluster ID, request ID,
operation, namespace, a truncated key fingerprint (never the full key or any
value), Raft state, leader ID, applied index, duration, and an error
category. Values, full keys, tokens, and TLS private key material never get
logged.

Prometheus metrics, served on their own address, cover Raft state, term,
commit/applied index, leader changes, entries still to apply, peer status,
operation counts and durations, failures, per-namespace key count and
stored bytes, snapshot count and duration, TTL expirations, watch client
count, slow-consumer disconnects, and bbolt transaction duration. None of
the labels carry keys, values, token IDs, request IDs, or anything else a
client could use to blow up cardinality.

## Operational guardrails

- Two server processes can't open the same node's data directory (exclusive file lock).
- Bootstrap refuses to run against a directory that already has Raft log entries.
- Duplicate node IDs and duplicate Raft addresses get rejected before any membership change is applied.
- The last voter can never be removed; removing one that would leave the cluster with no fault tolerance needs explicit confirmation.
- Forced namespace deletion, voter demotion/removal, and token revocation all need an explicit confirm flag and all go through the replicated state machine — none of them are local shortcuts.

## A few deliberate choices

- The gRPC wire format here is a hand-rolled JSON codec rather than
  generated Protobuf stubs, mainly to keep the repo buildable with nothing
  but the Go toolchain — no protoc step required to get a working binary.
  The `.proto` files under `api/proto/` are still the real interface
  definition, and they compile fine with standard `protoc`/`buf` tooling if
  you want generated clients in another language.
- Watch streams are intentionally servable from any node, not just the
  leader, because their correctness only depends on FSM determinism, not on
  who happens to be leader right now.
- TTL expiration and idempotency both lean on guarantees Raft already gives
  you (leader-term fencing, single-threaded `Apply`) instead of building a
  second layer of coordination on top to get the same result.

## Known limitations

- JSON over gRPC costs more in wire size and CPU than a real binary Protobuf
  encoding would.
- Bounded-staleness reads use Raft's `LastContact` heartbeat freshness as
  the staleness bound, not an exact leader-committed-index comparison.
- Forced namespace deletion and logical import both do bounded but
  potentially long-running work — very large namespaces are better handled
  in smaller batches.
- Raft gives you correct consensus, but that alone doesn't make anything
  production-ready. Treat this as a solid foundation that still wants your
  own load testing, monitoring, and operational runbooks before it holds
  anything you actually care about.
