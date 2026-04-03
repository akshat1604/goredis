package command

import (
	"github.com/akshatpandey/goredis/internal/resp"
	"github.com/akshatpandey/goredis/internal/store"
)

func cmdHSet(args []resp.Value, s *store.Store) resp.Value {
	// HSET key field value [field value ...]
	if len(args) < 4 || (len(args)-2)%2 != 0 {
		return resp.Err("wrong number of arguments for 'hset' command")
	}
	pairs := make([]string, len(args)-2)
	for i, a := range args[2:] {
		pairs[i] = a.Str
	}
	n, err := s.HSet(args[1].Str, pairs...)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdHGet(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'hget' command")
	}
	val, ok, err := s.HGet(args[1].Str, args[2].Str)
	if err != nil {
		return resp.WrongType()
	}
	if !ok {
		return resp.NilValue()
	}
	return resp.BulkString(val)
}

func cmdHDel(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 3 {
		return resp.Err("wrong number of arguments for 'hdel' command")
	}
	fields := make([]string, len(args)-2)
	for i, a := range args[2:] {
		fields[i] = a.Str
	}
	n, err := s.HDel(args[1].Str, fields...)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdHExists(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'hexists' command")
	}
	ok, err := s.HExists(args[1].Str, args[2].Str)
	if err != nil {
		return resp.WrongType()
	}
	if ok {
		return resp.Integer(1)
	}
	return resp.Integer(0)
}

func cmdHGetAll(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'hgetall' command")
	}
	h, err := s.HGetAll(args[1].Str)
	if err != nil {
		return resp.WrongType()
	}
	// Interleave field, value pairs
	vals := make([]resp.Value, 0, len(h)*2)
	for k, v := range h {
		vals = append(vals, resp.BulkString(k), resp.BulkString(v))
	}
	return resp.Array(vals...)
}

func cmdHMGet(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 3 {
		return resp.Err("wrong number of arguments for 'hmget' command")
	}
	fields := make([]string, len(args)-2)
	for i, a := range args[2:] {
		fields[i] = a.Str
	}
	results, err := s.HMGet(args[1].Str, fields...)
	if err != nil {
		return resp.WrongType()
	}
	vals := make([]resp.Value, len(results))
	for i, r := range results {
		if r.OK {
			vals[i] = resp.BulkString(r.Value)
		} else {
			vals[i] = resp.NilValue()
		}
	}
	return resp.Array(vals...)
}

func cmdHLen(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'hlen' command")
	}
	n, err := s.HLen(args[1].Str)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdHKeys(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'hkeys' command")
	}
	keys, err := s.HKeys(args[1].Str)
	if err != nil {
		return resp.WrongType()
	}
	vals := make([]resp.Value, len(keys))
	for i, k := range keys {
		vals[i] = resp.BulkString(k)
	}
	return resp.Array(vals...)
}

func cmdHVals(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'hvals' command")
	}
	hvals, err := s.HVals(args[1].Str)
	if err != nil {
		return resp.WrongType()
	}
	vals := make([]resp.Value, len(hvals))
	for i, v := range hvals {
		vals[i] = resp.BulkString(v)
	}
	return resp.Array(vals...)
}

func cmdHIncrBy(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 4 {
		return resp.Err("wrong number of arguments for 'hincrby' command")
	}
	delta, err := parseInt(args[3].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	n, err := s.HIncrBy(args[1].Str, args[2].Str, delta)
	if err != nil {
		return resp.Error(err.Error())
	}
	return resp.Integer(n)
}
