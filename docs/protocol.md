# Memcached Text Protocol — Wire Reference

Reference for the **raw TCP text protocol** (port `11211`). Every client library translates
method calls into these plain-text commands. This is the "wire interface" GoMeCache parses.

> Canonical source of truth:
> [memcached/protocol.txt](https://raw.githubusercontent.com/memcached/memcached/master/doc/protocol.txt)
> Friendly docs: [docs.memcached.org/protocols/basic](https://docs.memcached.org/protocols/basic/)

## Wire basics

- Commands and responses are terminated by `\r\n` (CRLF), not `\n`.
- A key is a string up to **250 characters**, no whitespace or control characters.
- Values are **opaque bytes** — they may contain `\r\n` themselves. Storage commands declare
  the byte length up front, so the server reads exactly that many bytes instead of guessing
  where the value ends. This is why line-based reading (`bufio.Scanner`) is not enough for
  the real protocol.
- expptime rules (seconds):
  - `0` → never expire
  - `≤ 2592000` (30 days) → relative: expire this many seconds from now
  - `> 2592000` → absolute: a Unix timestamp

## Command table

| Category | Command | Syntax | Behavior |
|---|---|---|---|
| Storage | `set` | `set <key> <flags> <exptime> <bytes>\r\n<value>\r\n` | Store unconditionally |
| | `add` | same as `set` | Store **only if key does not exist** |
| | `replace` | same as `set` | Store **only if key already exists** |
| | `append` | same as `set` | Add bytes **after** existing value |
| | `prepend` | same as `set` | Add bytes **before** existing value |
| | `cas` | `cas <key> <flags> <exptime> <bytes> <cas_token>\r\n<value>\r\n` | Store **only if unchanged** since last `gets` |
| Retrieval | `get` | `get <key1> [<key2> ...]\r\n` | Fetch one or more values |
| | `gets` | same as `get` | Also returns each item's CAS token |
| Mutation | `incr` | `incr <key> <amount>\r\n` | Atomically add to a 64-bit integer value |
| | `decr` | `decr <key> <amount>\r\n` | Atomically subtract (clamps at 0) |
| | `touch` | `touch <key> <exptime>\r\n` | Reset TTL without fetching |
| Removal | `delete` | `delete <key>\r\n` | Remove a single key |
| | `flush_all` | `flush_all [<delay>]\r\n` | Invalidate all keys (immediately or after delay) |
| Diagnostics | `stats` | `stats\r\n` | Server metrics (`get_hits`, `cmd_set`, …) |
| | `stats items` | `stats items\r\n` | Per-slab-class item statistics |
| | `stats slabs` | `stats slabs\r\n` | Slab allocator statistics |

## Response vocabulary

The cache layer must answer in this exact vocabulary — these are normal answers, not errors:

| Response | Meaning |
|---|---|
| `STORED` | Value stored successfully |
| `NOT_STORED` | Value not stored (e.g. `add` on an existing key, `replace` on a missing key) |
| `EXISTS` | `cas` failed: the item changed since the client last saw it |
| `NOT_FOUND` | `cas` / `delete` / `incr` targeted a key that does not exist |
| `DELETED` | `delete` succeeded |
| `TOUCHED` | `touch` succeeded |
| `END` | End of a retrieval response (`get` / `gets`) |
| `ERROR` | Command line not parseable |
| `CLIENT_ERROR <msg>` | Caller made a mistake (bad number, key too long, …) |
| `SERVER_ERROR <msg>` | Server-side failure |

Retrieval responses are a block, one line per item, then `END`:

```
VALUE <key> <flags> <bytes> [<cas_token>]\r\n
<data block>\r\n
END\r\n
```

## Example session

```
> set greeting 0 0 5\r\n
> hello\r\n
< STORED\r\n

> get greeting\r\n
< VALUE greeting 0 5\r\n
< hello\r\n
< END\r\n

> add greeting 0 0 2\r\n
> yo\r\n
< NOT_STORED\r\n

> delete greeting\r\n
< DELETED\r\n
```
