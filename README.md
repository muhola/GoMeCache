# GoMeCache

A [Memcached](https://memcached.org/)-compatible cache server written in Go, built as a **learning project**.

GoMeCache speaks the Memcached text protocol over raw TCP (`:11211`), so real Memcached
clients — or just `nc` / `telnet` — can talk to it.

## Why this project exists

The goal is not to replace Memcached. The goal is to learn, by rebuilding the real thing:

- **Network programming** — raw TCP, line-based protocols, binary-safe framing
- **Wire protocols** — parsing text commands, honoring the exact Memcached response vocabulary
- **Cache semantics** — TTL / expiration rules, CAS (optimistic concurrency), LRU eviction
- **Concurrency in Go** — goroutine-per-connection, atomic operations, race-free compound operations
- **Go idioms** — generics, interfaces, error contracts, table-driven tests

**Learning strategy:** use [`hashicorp/golang-lru/v2`](https://pkg.go.dev/github.com/hashicorp/golang-lru/v2)
as the eviction engine for now, and focus on the layers around it — the storage procedures,
the protocol, the interfaces. Building an LRU from scratch is a deliberate later phase
(see [roadmap](docs/roadmap.md)); the prep for that lives in [docs/lru.md](docs/lru.md).

## Architecture

```
GoMeCache/
├── cmd/server/         # thin entrypoint: listen on :11211, accept connections
├── internal/
│   └── cache/          # cache core: LRU-backed storage + memcached semantics
│       ├── cache.go    # Cache wrapper around golang-lru, CAS tokens
│       └── model.go    # CacheItem
└── docs/
    ├── protocol.md     # Memcached text protocol reference (the wire format)
    ├── lru.md          # LRU concept + golang-lru v2 cheat sheet
    └── roadmap.md      # learning phases and next steps
```

Planned structure (protocol and server split out of `main.go`):

```
internal/protocol/   # text commands  ⇄  cache method calls + response codes
internal/server/     # TCP plumbing: accept loop, per-connection sessions
```

## Quick start

```bash
go run ./cmd/server
```

In a second terminal:

```bash
nc localhost 11211
GET foo
```

## The command surface

GoMeCache aims to implement the Memcached text protocol command set.
The full wire-format reference lives in [docs/protocol.md](docs/protocol.md).

| Category | Commands | Status |
|---|---|---|
| Storage | `set`, `add`, `replace`, `append`, `prepend`, `cas` | 🚧 core set/add working |
| Retrieval | `get`, `gets` | 🚧 get working |
| Mutation | `incr`, `decr`, `touch` | ⬜ |
| Removal | `delete`, `flush_all` | 🚧 working |
| Diagnostics | `stats`, `stats items`, `stats slabs` | ⬜ |

## References

- **Canonical protocol spec** — [memcached/protocol.txt](https://raw.githubusercontent.com/memcached/memcached/master/doc/protocol.txt)
- Friendly protocol docs — [docs.memcached.org/protocols/basic](https://docs.memcached.org/protocols/basic/)
- **golang-lru v2 API** — [pkg.go.dev/github.com/hashicorp/golang-lru/v2](https://pkg.go.dev/github.com/hashicorp/golang-lru/v2)
- golang-lru source (future reading) — [github.com/hashicorp/golang-lru](https://github.com/hashicorp/golang-lru)

## License

MIT — see [LICENSE](LICENSE).
