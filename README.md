# GoRedis

A Redis-compatible in-memory key-value store written in Go from scratch. Speaks the **RESP2 wire protocol**, so any standard Redis client (`redis-cli`, `go-redis`, `redis-py`, etc.) works against it unchanged.

> Built as a hands-on learning project for Go and distributed systems concepts — starting from a TCP server and RESP parser and working up through persistence, pub/sub, replication, and eventually cluster + chaos engineering. No external dependencies. Pure stdlib.

---

## Quick Start

**Prerequisites:** Go 1.21+

```bash
git clone https://github.com/akshatpandey/goredis
cd goredis
go run ./cmd/goredis/main.go
```

The server starts on port **6380** (avoids clashing with a real Redis on 6379).

```
time=... level=INFO msg="goredis listening" addr=:6380
```

Connect with `redis-cli`:

```bash
redis-cli -p 6380
127.0.0.1:6380> PING
PONG
```

Or point any Redis client library at `localhost:6380` — no code changes needed.

---

## Configuration

| Environment Variable | Default | Description |
|---|---|---|
| `GOREDIS_ADDR` | `:6380` | TCP address to listen on |
| `GOREDIS_RDB_PATH` | `goredis.rdb` | Path for snapshot persistence |
| `GOREDIS_NO_RDB` | _(unset)_ | Set to any value to disable persistence |

```bash
# Custom port
GOREDIS_ADDR=:6399 go run ./cmd/goredis/main.go

# Disable persistence
GOREDIS_NO_RDB=1 go run ./cmd/goredis/main.go
```

**Graceful shutdown:** `Ctrl+C` or `SIGTERM` — flushes in-flight commands and saves a final RDB snapshot.

---

## Build

```bash
go build -o goredis ./cmd/goredis/main.go
./goredis
```

---

## Supported Commands

### Connection

| Command | Syntax | Description |
|---|---|---|
| `PING` | `PING [message]` | Returns PONG, or echoes message back |
| `ECHO` | `ECHO message` | Returns message |
| `QUIT` | `QUIT` | Closes the connection |

---

### Key Space

| Command | Syntax | Description |
|---|---|---|
| `DEL` | `DEL key [key ...]` | Delete one or more keys. Returns count deleted |
| `EXISTS` | `EXISTS key [key ...]` | Returns count of keys that exist |
| `TYPE` | `TYPE key` | Returns type: `string`, `list`, `set`, `hash`, `zset`, `none` |
| `KEYS` | `KEYS *` | Returns all keys (full scan) |
| `FLUSHALL` | `FLUSHALL` | Delete all keys |
| `EXPIRE` | `EXPIRE key seconds` | Set TTL in seconds |
| `PEXPIRE` | `PEXPIRE key milliseconds` | Set TTL in milliseconds |
| `TTL` | `TTL key` | Remaining TTL in seconds. `-1` = no TTL, `-2` = key not found |
| `PTTL` | `PTTL key` | Remaining TTL in milliseconds |
| `PERSIST` | `PERSIST key` | Remove TTL from a key |

```
> SET session abc123 EX 60
OK
> TTL session
(integer) 59
> PERSIST session
(integer) 1
> TTL session
(integer) -1
```

---

### Strings

| Command | Syntax | Description |
|---|---|---|
| `SET` | `SET key value [EX sec] [PX ms] [NX] [XX] [KEEPTTL]` | Set a string value |
| `GET` | `GET key` | Get string value, nil if not found |
| `GETSET` | `GETSET key value` | Set new value, return old value atomically |
| `MSET` | `MSET key value [key value ...]` | Set multiple key-value pairs |
| `MGET` | `MGET key [key ...]` | Get multiple values |
| `SETNX` | `SETNX key value` | Set only if key does not exist. Returns 1/0 |
| `INCR` | `INCR key` | Increment integer value by 1 |
| `DECR` | `DECR key` | Decrement integer value by 1 |
| `INCRBY` | `INCRBY key delta` | Increment by delta |
| `DECRBY` | `DECRBY key delta` | Decrement by delta |
| `APPEND` | `APPEND key value` | Append to string. Returns new length |
| `STRLEN` | `STRLEN key` | Returns string length |

**SET options:**

| Option | Meaning |
|---|---|
| `EX seconds` | Expire in N seconds |
| `PX milliseconds` | Expire in N milliseconds |
| `NX` | Only set if key does **not** exist |
| `XX` | Only set if key **does** exist |
| `KEEPTTL` | Keep the existing TTL when updating the value |

```
> SET counter 10
OK
> INCR counter
(integer) 11
> INCRBY counter 5
(integer) 16

> SET lock "owner1" NX EX 30
OK
> SET lock "owner2" NX
(nil)

> MSET k1 hello k2 world
OK
> MGET k1 k2 k3
1) "hello"
2) "world"
3) (nil)
```

---

### Lists

Ordered sequences. Index 0 is the head (left), -1 is the tail (right). Negative indices count from the tail.

| Command | Syntax | Description |
|---|---|---|
| `LPUSH` | `LPUSH key value [value ...]` | Prepend values. Returns new length |
| `RPUSH` | `RPUSH key value [value ...]` | Append values. Returns new length |
| `LPOP` | `LPOP key` | Remove and return head element |
| `RPOP` | `RPOP key` | Remove and return tail element |
| `LLEN` | `LLEN key` | Returns list length |
| `LRANGE` | `LRANGE key start stop` | Returns elements in range (inclusive, negatives ok) |
| `LINDEX` | `LINDEX key index` | Returns element at index |
| `LSET` | `LSET key index value` | Set element at index |

```
> RPUSH queue task1 task2 task3
(integer) 3
> LPOP queue
"task1"
> LRANGE queue 0 -1
1) "task2"
2) "task3"

# Stack (LIFO)
> LPUSH stack a b c
(integer) 3
> LPOP stack
"c"
```

> **Note on LPUSH order:** `LPUSH key a b c` results in `[c, b, a]` — each value is prepended in turn, so the last argument ends up at the head. Matches Redis behaviour.

---

### Sets

Unordered collections of unique strings.

| Command | Syntax | Description |
|---|---|---|
| `SADD` | `SADD key member [member ...]` | Add members. Returns count of new members |
| `SREM` | `SREM key member [member ...]` | Remove members. Returns count removed |
| `SISMEMBER` | `SISMEMBER key member` | Returns 1 if member exists, 0 otherwise |
| `SMEMBERS` | `SMEMBERS key` | Returns all members (unordered) |
| `SCARD` | `SCARD key` | Returns number of members |
| `SINTER` | `SINTER key [key ...]` | Intersection of sets |
| `SUNION` | `SUNION key [key ...]` | Union of sets |
| `SDIFF` | `SDIFF key [key ...]` | Members in first set not in any other |

```
> SADD set1 a b c d
> SADD set2 c d e f
> SINTER set1 set2
1) "c"
2) "d"
> SDIFF set1 set2
1) "a"
2) "b"
```

---

### Hashes

Field-value maps stored under a single key.

| Command | Syntax | Description |
|---|---|---|
| `HSET` | `HSET key field value [field value ...]` | Set fields. Returns count of new fields |
| `HGET` | `HGET key field` | Get field value |
| `HDEL` | `HDEL key field [field ...]` | Delete fields. Returns count deleted |
| `HEXISTS` | `HEXISTS key field` | Returns 1 if field exists |
| `HGETALL` | `HGETALL key` | Returns all fields and values interleaved |
| `HMGET` | `HMGET key field [field ...]` | Get multiple fields (nil for missing) |
| `HLEN` | `HLEN key` | Number of fields |
| `HKEYS` | `HKEYS key` | All field names |
| `HVALS` | `HVALS key` | All field values |
| `HINCRBY` | `HINCRBY key field delta` | Increment integer field by delta |

```
> HSET user:1 name Alice age 30 city NYC
(integer) 3
> HGET user:1 name
"Alice"
> HGETALL user:1
1) "name"
2) "Alice"
3) "age"
4) "30"
5) "city"
6) "NYC"
> HINCRBY user:1 age 1
(integer) 31
```

---

### Sorted Sets

Like sets, but every member has a floating-point score. Members are kept sorted by score (ascending). Ties are broken lexicographically.

| Command | Syntax | Description |
|---|---|---|
| `ZADD` | `ZADD key score member [score member ...]` | Add/update members. Returns count of new members |
| `ZSCORE` | `ZSCORE key member` | Returns score of member |
| `ZREM` | `ZREM key member [member ...]` | Remove members. Returns count removed |
| `ZCARD` | `ZCARD key` | Number of members |
| `ZRANGE` | `ZRANGE key start stop [WITHSCORES]` | Members in rank range (ascending) |
| `ZREVRANGE` | `ZREVRANGE key start stop [WITHSCORES]` | Members in rank range (descending) |
| `ZRANK` | `ZRANK key member` | 0-based rank of member (ascending) |
| `ZINCRBY` | `ZINCRBY key delta member` | Increment score. Returns new score |
| `ZCOUNT` | `ZCOUNT key min max` | Count members with score in [min, max] (`-inf`/`+inf` supported) |

```
> ZADD leaderboard 1500 alice 2300 bob 1800 charlie
(integer) 3
> ZRANGE leaderboard 0 -1 WITHSCORES
1) "alice"
2) "1500"
3) "charlie"
4) "1800"
5) "bob"
6) "2300"
> ZREVRANGE leaderboard 0 0 WITHSCORES
1) "bob"
2) "2300"
> ZINCRBY leaderboard 500 alice
"2000"
> ZCOUNT leaderboard -inf +inf
(integer) 3
```

---

### Persistence

| Command | Syntax | Description |
|---|---|---|
| `SAVE` | `SAVE` | Synchronously write snapshot to disk |
| `BGSAVE` | `BGSAVE` | Same as SAVE in this implementation |

GoRedis automatically saves a snapshot on a **60-second interval** and on **graceful shutdown**. On startup, the snapshot is loaded back so data survives restarts.

The snapshot format is a JSON file (not Redis's binary RDB format). Atomic write: data is written to a `.tmp` file first, then renamed into place — so a crash mid-save never corrupts the previous snapshot.

```bash
# Disable persistence
GOREDIS_NO_RDB=1 go run ./cmd/goredis/main.go

# Custom snapshot path
GOREDIS_RDB_PATH=/var/data/goredis.rdb go run ./cmd/goredis/main.go
```

---

## Key Expiry

GoRedis uses two expiry mechanisms — same as real Redis:

- **Lazy expiry:** Expired keys are deleted on first access. Zero overhead for non-expiring keys.
- **Active expiry:** A background goroutine samples up to 20 keys every 100ms and proactively deletes expired ones, reclaiming memory even for keys that are never accessed again.

Both mechanisms run on the single command-processor goroutine (via the internal channel), so no locking is needed.

---

## Error Handling

GoRedis returns standard Redis-compatible error responses:

| Error | Cause |
|---|---|
| `WRONGTYPE Operation against a key holding the wrong kind of value` | Using a list command on a string key, etc. |
| `ERR wrong number of arguments for '...' command` | Missing or extra arguments |
| `ERR value is not an integer or out of range` | INCR/EXPIRE on a non-integer |
| `ERR no such key` | LSET on a non-existent key |
| `ERR index out of range` | LSET/LINDEX with out-of-bounds index |

---

## Tests

```bash
go test ./...
```

---

## Architecture

```
Client (redis-cli / any Redis client)
        │  TCP — RESP2 wire protocol
        ▼
  connHandler goroutine        ← one per connected client, handles I/O only
        │  cmdRequest{args, replyCh}
        ▼
  cmdCh (buffered channel, cap 1024)
        │
        ▼
  commandProcessor goroutine   ← SINGLE goroutine, sole owner of the Store
        │  registry.Dispatch(args, store)
        ▼
      Store (in-memory map, no locks)
```

**The core design choice:** all commands are serialized through one Go channel to one goroutine. The Store is never touched concurrently — no mutexes required. This mirrors Redis's single-threaded execution model while still handling many clients concurrently via per-connection goroutines for network I/O.

Two background goroutines feed into the same channel via internal sentinel commands:

| Goroutine | Sentinel | Interval | Purpose |
|---|---|---|---|
| `expiryLoop` | `_EXPIRE_TICK` | 100ms | Active key expiry |
| `autoSaveLoop` | `_RDB_SAVE` | 60s | Periodic snapshot |

Routing these through `cmdCh` means they always execute on the processor goroutine — no second lock, no data races.

---

## Roadmap

- [x] Phase 1 — RESP2 protocol, core string commands, key expiry
- [x] Phase 2 — Lists, Sets, Hashes, Sorted Sets
- [x] Phase 3 — RDB persistence (snapshots, auto-save, load on startup)
- [ ] Phase 4 — Pub/Sub (`SUBSCRIBE`, `PUBLISH`, `UNSUBSCRIBE`)
- [ ] Phase 5 — Replication (leader/follower, write-ahead log)
- [ ] Phase 6 — Sentinel (automatic failover, leader election, quorum)
- [ ] Phase 7 — Cluster (consistent hashing, hash slots, gossip protocol)
- [ ] Phase 8 — Chaos engineering with [Toxiproxy](https://github.com/Shopify/toxiproxy)

---

## Companion Reading

[Designing Data-Intensive Applications](https://dataintensive.net/) by Martin Kleppmann — the concepts implemented in each phase map directly to chapters in this book.
