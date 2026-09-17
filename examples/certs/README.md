# Local certificate generation guidance

QuorumKV does not generate TLS certificates automatically, and this directory
intentionally contains no generated key material. For local development you
can create a private CA and per-node certificates with `openssl`:

```
openssl genrsa -out ca-key.pem 4096
openssl req -x509 -new -nodes -key ca-key.pem -sha256 -days 3650 \
  -subj "/CN=quorumkv-local-ca" -out ca-cert.pem

for node in node1 node2 node3; do
  openssl genrsa -out ${node}-key.pem 2048
  openssl req -new -key ${node}-key.pem -subj "/CN=${node}" -out ${node}.csr
  openssl x509 -req -in ${node}.csr -CA ca-cert.pem -CAkey ca-key.pem \
    -CAcreateserial -out ${node}-cert.pem -days 825 -sha256
done
```

Reference each node's `<node>-cert.pem` and `<node>-key.pem` from that node's
`client_tls`, `admin_tls`, and `raft_tls` sections, and point every node's
`ca_file` at the shared `ca-cert.pem`. For mutual TLS on the raft transport,
set `client_auth: true` under `raft_tls` and list each peer's certificate
common name under `allowed_peer_ids`.

Never commit `*-key.pem`, `*-cert.pem`, or `ca-key.pem` to version control;
`.gitignore` at the repository root already excludes common certificate and
key extensions.
