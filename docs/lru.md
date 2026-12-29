# LRU Notes — Concept + golang-lru/v2 Cheat Sheet

Two parts: the concept (what LRU is and why), and the API of the library GoMeCache uses
today. The third section is the bridge to a future phase: building our own.

## What is LRU?

**Least Recently Used** — an eviction policy for a cache with a fixed size. When the cache
is full and a new item arrives, throw away the item that hasn't been touched for the
longest time.

The assumption: recently accessed data is likely to be accessed again soon (temporal
locality). That assumption is what makes caching work at all.

### The classic implementation shape

O(1) `Get` and `Put` with two structures glued together:

```
map[key] → node        ← O(1) lookup
doubly-linked list     ← recency order, head = most recent
```

- On **Get/Add**: move the node to the head of the list (recency update).
- On **Add when full**: evict the node at the tail.
- Both operations touch only a constant number of pointers → O(1).

In Go, that linked list is `container/list` — which is exactly what hashicorp's
`simplelru` uses (~200 lines total; it is our reading material when we build our own).

## hashicorp/golang-lru v2 — API cheat sheet

Docs: <https://pkg.go.dev/github.com/hashicorp/golang-lru/v2>

v2 is **generic**: the cache is typed, no `interface{}` casting anywhere.

```go
import lru "github.com/hashicorp/golang-lru/v2"

c, err := lru.New[string, *CacheItem](size)   // keys: string, values: *CacheItem
```

`New` returns an error (e.g. negative size) — the constructor pattern is a plain
package-level function, not a method: a method needs an instance; a constructor creates one.

### Methods

| Method | Signature | Promotes recency? | Notes |
|---|---|---|---|
| `Add` | `Add(key, value) (evicted bool)` | ✅ | Insert or update; `evicted=true` if an old item was pushed out |
| `Get` | `Get(key) (value V, ok bool)` | ✅ | Miss = `(zero, false)` |
| `Contains` | `Contains(key) bool` | ❌ | Check existence without promoting |
| `Peek` | `Peek(key) (value V, ok bool)` | ❌ | "Look, don't touch" — get without promoting |
| `ContainsOrAdd` | `ContainsOrAdd(key, value) (ok, added bool)` | ✅ | One lock around both ops; useful for check-then-store |
| `Remove` | `Remove(key) bool` | — | Remove one key |
| `RemoveOldest` | `RemoveOldest() (key, value, ok)` | — | Evict one explicitly |
| `Purge` | `Purge()` | — | Clear everything (our `flush_all`) |
| `Len` | `Len() int` | — | Current item count |
| `Keys` / `Values` | | — | Snapshots, oldest-first / newest-last |

⚠️ **The concurrency trap** (the reason we wrap it): the cache is internally locked, so
*single* calls are atomic — but *compound* sequences like
`Get` → (decide) → `Add` are **not**. Two goroutines can interleave between the calls
(race: two `add`s for the same key both pass the "not exists" check). Compound operations
need our own `sync.Mutex` in the `Cache` wrapper.

### Why wrap it at all?

The LRU library is the *engine*; GoMeCache's `cache.Cache` is the *car* around it:

- CAS tokens stamped on every store (`casCounter` + `nextCasToken()`)
- Expiration checks (`ExpiresAt`) — the LRU knows nothing about TTL
- Memcached response semantics (`STORED` / `NOT_STORED` / `EXISTS` / `NOT_FOUND`)
- Atomic compound operations (see trap above)

## Later: building our own LRU

Phase 4 in the [roadmap](roadmap.md). Prep reading, in order:

1. `simplelru/simplelru.go` in the hashicorp repo — the ~200-line reference implementation
2. Implement the same shape with `container/list` + `map`
3. Extend with generics so callers stay type-safe
4. Explore beyond LRU: [LRU vs 2Q](https://github.com/hashicorp/golang-lru/blob/main/docs/difference-between-simple-and-2q.md),
   LFU, ARC, TinyLFU — and why real Memcached uses **slab allocation** instead
