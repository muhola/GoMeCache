# Roadmap — Learning Phases

The plan, organized as belts. Each phase ends with something *running*, not just written.
The command table in [README](../README.md) and the wire spec in [protocol.md](protocol.md)
are the checklist each phase carves away at.

## Phase 0 — Make it build ✅

- [x] `go mod init`, pick `hashicorp/golang-lru/v2`
- [x] One `CacheItem` definition (`[]byte` value, `ExpiresAt`, `CasToken`)
- [x] Fix all syntax/type errors; `go build ./...` green
- [x] `NewCache` returns `(*Cache, error)`; caller handles it
- [x] Server boots and accepts connections on `:11211`

## Phase 1 — Cache core correctness (current)

The in-memory layer speaks real memcached semantics, independent of the network.

- [ ] **Status codes, not errors:** every command answers `STORED / NOT_STORED / EXISTS / NOT_FOUND` (see [protocol.md](protocol.md)) — `NOT_STORED` and `NOT_FOUND` are normal answers
- [ ] **`normalizeExptime()`** — one function owning the expptime rules (0 / ≤30d / >30d); every storage command routes through it
- [ ] **Lazy expiration:** check `ExpiresAt` in `Get`; expired ⇒ remove + `NOT_FOUND`
- [ ] **`replace`, `append`, `prepend`** with true semantics (append/prepend need `[]byte` concatenation)
- [ ] **Concurrency:** `sync.Mutex` around compound ops (check-then-act); `ContainsOrAdd` where it fits; run tests with `-race`
- [ ] **First tests:** table-driven tests per command — before adding more features
- [ ] Wire `gets` + `cas` (the token machinery already exists)
- [ ] **Refactor: split `cache.go` by command category** — `storage.go`, `retrieval.go`, `counters.go`, `delete.go`, `stats.go` (mirrors the categories in [protocol.md](protocol.md)). Deliberately deferred until commands work **and** tests are green — refactor follows tests, never precedes them

## Phase 2 — Protocol layer

The wire format, for real — including the part line-based readers can't do.

- [ ] Split `main.go`: `internal/protocol` (parser + responses), `internal/server` (accept loop, sessions), thin `cmd/server/main.go`
- [ ] **Binary-safe framing:** storage values arrive on the *next* line as exactly `<bytes>` octets and may contain `\r\n` ⇒ `bufio.Reader` / `ReadSlice`, not `Scanner`
- [ ] Correct response codes over the wire (`STORED`, `VALUE ... END` blocks, `CLIENT_ERROR`)
- [ ] Test with `nc` and integration tests over `net.Dial`

## Phase 3 — Operational hardening

- [ ] Graceful shutdown (context + `Close`)
- [ ] **Config loading (`config.yaml`)** — replace hardcoded values (`NewCache(10)`, `:11211`)
  Lib: `gopkg.in/yaml.v3` · lesson: struct tags + defaults
  Schema (real memcached equivalents in comments):
  ```yaml
  server:
    host: "0.0.0.0"
    port: 11211              # memcached: -p
    max_connections: 1024    # memcached: -c
  cache:
    max_entries: 10000       # feeds NewCache() (memcached's -m is memory-based; ours is entry-based)
    max_value_bytes: 1048576 # reject bigger with CLIENT_ERROR (memcached's -I)
    default_ttl: 0           # seconds; 0 = never
  logging:
    level: info              # memcached: -v / -vv
  ```
- [ ] Protocol limits: key ≤ 250 chars, `bytes` sanity checks → `CLIENT_ERROR`
- [ ] `stats` with real atomic counters (`cmd_get`, `cmd_set`, `get_hits`, `get_misses`, `evictions`)

## Phase 4 — Level-ups

- [ ] `touch`, `incr` / `decr`
- [ ] Expiration janitor goroutine (vs. pure lazy expiration — measure the difference)
- [ ] **Build our own LRU** — reading list in [lru.md](lru.md); swap it in behind the same interface
- [ ] Beyond: consistent hashing / sharding, meta commands (`mg`, `ms`, …), binary protocol
