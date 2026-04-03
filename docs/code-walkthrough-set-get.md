# Code Walkthrough: `SET foo bar EX 10` and `GET foo`

> A complete trace through every file, function, and line number touched when
> a client runs these two commands. Read this to understand the entire request
> lifecycle from TCP bytes to in-memory store and back.

---

## Step 0 — Startup (`cmd/goredis/main.go`)

Before any command runs, `main()` boots the whole system.

```
main.go:14-17   slog logger set up (structured logging, DEBUG level)
main.go:19-22   addr = ":6380", overridable via GOREDIS_ADDR env var
main.go:24-25   context.WithCancel — this ctx is the kill switch for everything
main.go:28-33   SIGINT/SIGTERM → cancel() → all goroutines that watch ctx will exit
main.go:36      server.New(addr) — constructs the server
main.go:37      srv.Run(ctx) — blocks here until shutdown
```

`server.New` (`server.go:43-50`) builds:
- a `store.New()` — the in-memory map
- a `command.New()` — the registry with all handlers wired up
- `cmdCh` — the buffered channel (capacity 1024) that serializes all commands

`srv.Run` (`server.go:53-85`) then starts three goroutines and the accept loop:

```
server.go:61    go s.commandProcessor(ctx)   ← the brain
server.go:64    go s.expiryLoop(ctx)         ← the janitor
server.go:67-70 go func() { <-ctx.Done(); ln.Close() }()  ← shuts down listener on signal
server.go:72-84 for { conn, _ := ln.Accept(); go s.connHandler(ctx, conn) }
```

---

## Step 1 — TCP connection arrives

You type `redis-cli -p 6380`. The OS completes the TCP handshake, `ln.Accept()` returns a `net.Conn`, and the server spawns a goroutine:

```
server.go:83    go s.connHandler(ctx, conn)
```

`connHandler` (`server.go:125-173`) runs entirely in that goroutine:

```
server.go:126   defer conn.Close()
server.go:131   reader := resp.NewReader(conn)
server.go:132   writer := resp.NewWriter(conn)
```

`resp.NewReader` (`reader.go:56-58`) wraps the TCP connection in a `bufio.Reader`
— a 4096-byte read buffer. Without this, every `ReadByte()` call would make a
syscall. With it, reads are batched.

`resp.NewWriter` (`writer.go:15-17`) wraps the connection in a `bufio.Writer`.
Writes accumulate in memory and are sent all at once on `Flush()`.

---

## Step 2 — Parsing `SET foo bar EX 10`

redis-cli sends this over TCP:

```
*5\r\n$3\r\nSET\r\n$3\r\nfoo\r\n$3\r\nbar\r\n$2\r\nEX\r\n$2\r\n10\r\n
```

`*5` = array of 5 elements. Each `$N` is a bulk string of N bytes.

The `connHandler` loop calls `reader.Read()` (`server.go:142`, `reader.go:61`):

**`reader.Read()` — `reader.go:61-84`**
```
reader.go:63    b, _ := r.r.ReadByte()   → reads '*'
reader.go:78    case '*': return r.readArray()
```

**`readArray()` — `reader.go:147-167`**
```
reader.go:149-151   readLine() → "5"
reader.go:152       count = 5
reader.go:159       arr := make([]Value, 5)
reader.go:160-165   loop 5 times, each calls r.Read() recursively
```

Each recursive call hits `readBulkString()`:

**`readBulkString()` — `reader.go:126-145`**
```
reader.go:128-130   readLine() → "3"   (the length)
reader.go:131       length = 3
reader.go:140       buf := make([]byte, 5)   (3 bytes + \r\n)
reader.go:141       io.ReadFull(r.r, buf)    → reads exactly "SET\r\n"
reader.go:144       return Value{Type: '$', Str: "SET"}
```

End result after parsing all 5 elements:

```go
Value{
    Type: '*',
    Array: []Value{
        {Type: '$', Str: "SET"},
        {Type: '$', Str: "foo"},
        {Type: '$', Str: "bar"},
        {Type: '$', Str: "EX"},
        {Type: '$', Str: "10"},
    }
}
```

Back in `connHandler`:
```
server.go:152-157   val.Type == '*', so args = val.Array
```

---

## Step 3 — Sending to the command processor

```
server.go:163   replyCh := make(chan resp.Value, 1)
server.go:164   s.cmdCh <- cmdRequest{args: args, replyCh: replyCh}
server.go:166   result := <-replyCh       ← connHandler BLOCKS here
```

The goroutine is now suspended by the Go scheduler. It won't wake until something
puts a value into `replyCh`.

---

## Step 4 — commandProcessor receives it (`server.go:89-99`)

```go
select {
case <-ctx.Done(): return
case req := <-s.cmdCh:                        // unblocks now
    result := s.registry.Dispatch(req.args, s.store)
    req.replyCh <- result                     // wakes up connHandler
}
```

---

## Step 5 — Dispatch (`command/registry.go:32-42`)

```
registry.go:36  name := strings.ToUpper(args[0].Str)  → "SET"
registry.go:37  handler, ok := r.cmds["SET"]          → cmdSet
registry.go:41  return handler(args, s)
```

`r.cmds` was populated by `r.register()` (`registry.go:49`), which calls
`r.add("SET", cmdSet)` and so on for every command.

---

## Step 6 — `cmdSet` executes (`command/string_cmds.go:26-72`)

```
string_cmds.go:28-30
    if len(args) < 3 { return resp.Err(...) }   ← 5 args, passes
    key   = args[1].Str  → "foo"
    value = args[2].Str  → "bar"
    opts  = store.SetOptions{}

string_cmds.go:34   for i := 3; i < 5; i++
```

**i=3, args[3].Str = "EX"**
```
string_cmds.go:43   case "EX":
string_cmds.go:45       i++                          → i=4
string_cmds.go:46       secs = parseInt("10")        → 10
string_cmds.go:51       opts.EX = 10 * time.Second
```

**`parseInt` — `string_cmds.go:207-209`**
```go
func parseInt(s string) (int64, error) {
    return strconv.ParseInt(s, 10, 64)
}
```

Loop ends (i becomes 5, condition `5 < 5` is false).

```
string_cmds.go:68   ok := s.Set("foo", "bar", opts)
string_cmds.go:71   return resp.OK
```

---

## Step 7 — `store.Set` (`store/string.go:31-55`)

```
string.go:32    existing, exists := s.get("foo")
```

**`store.get` — `store/store.go:54-64`** (the lazy-expiry-aware private getter)
```
store.go:55     e, ok := s.data["foo"]   ← not in map yet
store.go:56-58  if !ok { return nil, false }
```

Back in `Set`:
```
string.go:34    opts.NX && exists   → false, skip
string.go:37    opts.XX && !exists  → false, skip

string.go:41    e := &entry{vtype: TypeString, value: "bar"}

string.go:47    case opts.EX > 0:          ← true
string.go:48        e.expiresAt = s.now().Add(10s)
                    s.now() → s.clock() → time.Now()
                    expiresAt = now + 10 seconds

string.go:53    s.data["foo"] = e
string.go:54    return true
```

The `entry` struct (`store/store.go:20-24`):
```go
type entry struct {
    vtype     ValueType   // TypeString
    value     any         // "bar"
    expiresAt time.Time   // time.Now() + 10s
}
```

---

## Step 8 — Response travels back

`cmdSet` returns `resp.OK` = `Value{Type: '+', Str: "OK"}`.

```
server.go:96    req.replyCh <- result     ← processor sends
server.go:166   result := <-replyCh      ← connHandler wakes up
server.go:168   writer.Write(result)
```

**`writer.Write` — `writer.go:19-24`**
```
writer.go:20    w.writeValue(v)
writer.go:23    w.w.Flush()              ← sends bytes over TCP
```

**`writeSimpleString` — `writer.go:49-52`**
```go
fmt.Fprintf(w.w, "+%s\r\n", "OK")   → writes "+OK\r\n" into buffer
```

After `Flush()`, the bytes `+OK\r\n` go over TCP. redis-cli prints `OK`.

---

## `GET foo` — what's different

redis-cli sends:
```
*2\r\n$3\r\nGET\r\n$3\r\nfoo\r\n
```

Steps 1–5 are identical. The only change is which handler runs.

**`cmdGet` — `string_cmds.go:12-24`**
```
string_cmds.go:16   val, ok, err := s.Get("foo")
```

**`store.Get` — `store/string.go:10-19`**
```
string.go:11    e, ok := s.get("foo")   ← calls store.go:54
```

**`store.get` — `store/store.go:54-64`**
```
store.go:55     e, ok := s.data["foo"]   ← found
store.go:57-60  e.expired(s.now())
```

**`entry.expired` — `store/store.go:26-28`**
```go
func (e *entry) expired(now time.Time) bool {
    return !e.expiresAt.IsZero() && now.After(e.expiresAt)
}
```

`expiresAt` is 10 seconds in the future. Not expired. Entry returned.

```
string.go:14    e.vtype != TypeString   ← false, passes
string.go:18    return e.value.(string), true, nil   → "bar", true, nil
```

`.(string)` is a Go type assertion — pulls the concrete type out of the `any` interface.

```
string_cmds.go:23   return resp.BulkString("bar")   → Value{Type: '$', Str: "bar"}
```

Writer sends `$3\r\nbar\r\n`. redis-cli prints `"bar"`.

---

## What happens after 10 seconds

### Lazy expiry — triggered by the next GET

`store.get` runs again:
```
store.go:58     e.expired(s.now())
                → !e.expiresAt.IsZero() = true
                → now.After(e.expiresAt) = true   ← expired
store.go:59     delete(s.data, "foo")
store.go:60     return nil, false
```

`cmdGet` gets `ok=false`:
```
string_cmds.go:21   return resp.NilValue()   → Value{Type: '$', IsNil: true}
```

Writer sends `$-1\r\n`. redis-cli prints `(nil)`.

### Active expiry — background tick fires first

`expiryLoop` (`server.go:104-121`) ticks every 100ms:
```
server.go:113-118
    s.cmdCh <- cmdRequest{
        args:    []Value{{Str: "_EXPIRE_TICK"}},
        replyCh: replyCh,
    }
```

Processor dispatches `_EXPIRE_TICK` (`registry.go:51-54`):
```go
r.add("_EXPIRE_TICK", func(args []resp.Value, s *store.Store) resp.Value {
    s.ActiveExpiry()
    return resp.OK
})
```

**`ActiveExpiry` — `store/store.go:156-172`**
```
store.go:161-170
    for key, e := range s.data {
        if count >= 20 { break }        ← samples max 20 keys per tick
        if e.expired(now) {
            delete(s.data, key)         ← deletes "foo"
        }
        count++
    }
```

---

## Every file touched — summary table

| File | Role |
|---|---|
| `cmd/goredis/main.go` | Boots everything. Creates context (kill switch), server, calls Run. |
| `internal/server/server.go` | The hub. `connHandler` reads/writes TCP. `commandProcessor` owns the store exclusively. `expiryLoop` drives active expiry. |
| `internal/resp/reader.go` | Converts raw TCP bytes → `Value` structs. `Read` → `readArray` → `readBulkString`. |
| `internal/resp/writer.go` | Converts `Value` structs → bytes. Defines constructor helpers (`BulkString`, `OK`, `NilValue`, etc.). |
| `internal/command/registry.go` | Maps command names → handler functions. `Dispatch` uppercases and looks up. |
| `internal/command/string_cmds.go` | `cmdSet` parses EX/NX/XX flags, calls `store.Set`. `cmdGet` calls `store.Get`, handles nil. |
| `internal/store/store.go` | `Store` struct, `entry` struct. Private `get()` does lazy expiry. `ActiveExpiry()` does background expiry. |
| `internal/store/string.go` | `Get` type-asserts `entry.value` to string. `Set` builds entry, sets `expiresAt`, writes to map. |

**Files NOT touched for SET/GET:**
`store/list.go`, `store/set.go`, `store/hash.go`, `store/zset.go` and their
corresponding command files — only called when those specific data type commands run.
