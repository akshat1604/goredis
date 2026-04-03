// Package command implements the Redis command registry and all command handlers.
//
// Each command handler receives the parsed RESP arguments and a pointer to the Store.
// Handlers return a resp.Value which is sent back to the client.
//
// All handlers run on the single command-processor goroutine -- no locking needed.
package command

import (
	"strings"

	"github.com/akshatpandey/goredis/internal/resp"
	"github.com/akshatpandey/goredis/internal/store"
)

// Handler is a function that executes a Redis command.
// args[0] is the command name, args[1:] are the arguments.
type Handler func(args []resp.Value, s *store.Store) resp.Value

// Registry maps uppercase command names to their handlers.
type Registry struct {
	cmds map[string]Handler
}

func New() *Registry {
	r := &Registry{cmds: make(map[string]Handler)}
	r.register()
	return r
}

// Dispatch looks up and executes a command. Returns an error Value if unknown.
func (r *Registry) Dispatch(args []resp.Value, s *store.Store) resp.Value {
	if len(args) == 0 {
		return resp.Err("empty command")
	}
	name := strings.ToUpper(args[0].Str)
	handler, ok := r.cmds[name]
	if !ok {
		return resp.Error("ERR unknown command '" + name + "'")
	}
	return handler(args, s)
}

func (r *Registry) add(name string, h Handler) {
	r.cmds[strings.ToUpper(name)] = h
}

// register wires all command handlers into the registry.
func (r *Registry) register() {
	// Internal
	r.add("_EXPIRE_TICK", func(args []resp.Value, s *store.Store) resp.Value {
		s.ActiveExpiry()
		return resp.OK
	})
	r.add("_RDB_SAVE", func(args []resp.Value, s *store.Store) resp.Value {
		s.Save(s.RDBPath) // nolint: errors logged inside Save
		return resp.OK
	})

	// Connection
	r.add("PING", cmdPing)
	r.add("ECHO", cmdEcho)
	r.add("QUIT", cmdQuit)

	// Key-space
	r.add("DEL", cmdDel)
	r.add("EXISTS", cmdExists)
	r.add("TYPE", cmdType)
	r.add("KEYS", cmdKeys)
	r.add("FLUSHALL", cmdFlushAll)
	r.add("EXPIRE", cmdExpire)
	r.add("PEXPIRE", cmdPExpire)
	r.add("TTL", cmdTTL)
	r.add("PTTL", cmdPTTL)
	r.add("PERSIST", cmdPersist)

	// Strings
	r.add("SET", cmdSet)
	r.add("GET", cmdGet)
	r.add("GETSET", cmdGetSet)
	r.add("MGET", cmdMGet)
	r.add("MSET", cmdMSet)
	r.add("INCR", cmdIncr)
	r.add("DECR", cmdDecr)
	r.add("INCRBY", cmdIncrBy)
	r.add("DECRBY", cmdDecrBy)
	r.add("APPEND", cmdAppend)
	r.add("STRLEN", cmdStrLen)
	r.add("SETNX", cmdSetNX)

	// Lists
	r.add("LPUSH", cmdLPush)
	r.add("RPUSH", cmdRPush)
	r.add("LPOP", cmdLPop)
	r.add("RPOP", cmdRPop)
	r.add("LLEN", cmdLLen)
	r.add("LRANGE", cmdLRange)
	r.add("LINDEX", cmdLIndex)
	r.add("LSET", cmdLSet)
	r.add("LTRIM", cmdLTrim)

	// Sets
	r.add("SADD", cmdSAdd)
	r.add("SREM", cmdSRem)
	r.add("SISMEMBER", cmdSIsMember)
	r.add("SMEMBERS", cmdSMembers)
	r.add("SCARD", cmdSCard)
	r.add("SINTER", cmdSInter)
	r.add("SUNION", cmdSUnion)
	r.add("SDIFF", cmdSDiff)

	// Hashes
	r.add("HSET", cmdHSet)
	r.add("HGET", cmdHGet)
	r.add("HDEL", cmdHDel)
	r.add("HEXISTS", cmdHExists)
	r.add("HGETALL", cmdHGetAll)
	r.add("HMGET", cmdHMGet)
	r.add("HLEN", cmdHLen)
	r.add("HKEYS", cmdHKeys)
	r.add("HVALS", cmdHVals)
	r.add("HINCRBY", cmdHIncrBy)

	// Persistence
	r.add("SAVE", cmdSave)
	r.add("BGSAVE", cmdBGSave)

	// Sorted Sets
	r.add("ZADD", cmdZAdd)
	r.add("ZSCORE", cmdZScore)
	r.add("ZREM", cmdZRem)
	r.add("ZCARD", cmdZCard)
	r.add("ZRANGE", cmdZRange)
	r.add("ZREVRANGE", cmdZRevRange)
	r.add("ZRANK", cmdZRank)
	r.add("ZINCRBY", cmdZIncrBy)
	r.add("ZCOUNT", cmdZCount)
	r.add("ZREMRANGEBYSCORE", cmdZRemRangeByScore)
}
