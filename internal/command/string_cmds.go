package command

import (
	"strconv"
	"strings"
	"time"

	"github.com/akshatpandey/goredis/internal/resp"
	"github.com/akshatpandey/goredis/internal/store"
)

func cmdGet(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'get' command")
	}
	val, ok, err := s.Get(args[1].Str)
	if err != nil {
		return resp.WrongType()
	}
	if !ok {
		return resp.NilValue()
	}
	return resp.BulkString(val)
}

func cmdSet(args []resp.Value, s *store.Store) resp.Value {
	// SET key value [EX seconds] [PX milliseconds] [NX] [XX] [KEEPTTL]
	if len(args) < 3 {
		return resp.Err("wrong number of arguments for 'set' command")
	}
	key, value := args[1].Str, args[2].Str
	opts := store.SetOptions{}

	for i := 3; i < len(args); i++ {
		flag := strings.ToUpper(args[i].Str)
		switch flag {
		case "NX":
			opts.NX = true
		case "XX":
			opts.XX = true
		case "KEEPTTL":
			opts.KeepTTL = true
		case "EX":
			if i+1 >= len(args) {
				return resp.Err("syntax error")
			}
			i++
			secs, err := parseInt(args[i].Str)
			if err != nil || secs <= 0 {
				return resp.Err("invalid expire time in 'set' command")
			}
			opts.EX = time.Duration(secs) * time.Second
		case "PX":
			if i+1 >= len(args) {
				return resp.Err("syntax error")
			}
			i++
			ms, err := parseInt(args[i].Str)
			if err != nil || ms <= 0 {
				return resp.Err("invalid expire time in 'set' command")
			}
			opts.EX = time.Duration(ms) * time.Millisecond
		default:
			return resp.Err("syntax error")
		}
	}

	if ok := s.Set(key, value, opts); !ok {
		return resp.NilValue()
	}
	return resp.OK
}

func cmdGetSet(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'getset' command")
	}
	old, ok, err := s.GetSet(args[1].Str, args[2].Str)
	if err != nil {
		return resp.WrongType()
	}
	if !ok {
		return resp.NilValue()
	}
	return resp.BulkString(old)
}

func cmdMGet(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 2 {
		return resp.Err("wrong number of arguments for 'mget' command")
	}
	keys := make([]string, len(args)-1)
	for i, a := range args[1:] {
		keys[i] = a.Str
	}
	results := s.MGet(keys)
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

func cmdMSet(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 3 || (len(args)-1)%2 != 0 {
		return resp.Err("wrong number of arguments for 'mset' command")
	}
	pairs := make([]struct{ Key, Value string }, (len(args)-1)/2)
	for i := range pairs {
		pairs[i].Key = args[1+i*2].Str
		pairs[i].Value = args[2+i*2].Str
	}
	s.MSet(pairs)
	return resp.OK
}

func cmdIncr(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'incr' command")
	}
	n, err := s.Incr(args[1].Str, 1)
	if err != nil {
		return resp.Error(err.Error())
	}
	return resp.Integer(n)
}

func cmdDecr(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'decr' command")
	}
	n, err := s.Incr(args[1].Str, -1)
	if err != nil {
		return resp.Error(err.Error())
	}
	return resp.Integer(n)
}

func cmdIncrBy(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'incrby' command")
	}
	delta, err := parseInt(args[2].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	n, err := s.Incr(args[1].Str, delta)
	if err != nil {
		return resp.Error(err.Error())
	}
	return resp.Integer(n)
}

func cmdDecrBy(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'decrby' command")
	}
	delta, err := parseInt(args[2].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	n, err := s.Incr(args[1].Str, -delta)
	if err != nil {
		return resp.Error(err.Error())
	}
	return resp.Integer(n)
}

func cmdAppend(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'append' command")
	}
	n, err := s.Append(args[1].Str, args[2].Str)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdStrLen(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'strlen' command")
	}
	n, err := s.StrLen(args[1].Str)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdSetNX(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'setnx' command")
	}
	ok := s.Set(args[1].Str, args[2].Str, store.SetOptions{NX: true})
	if ok {
		return resp.Integer(1)
	}
	return resp.Integer(0)
}

// parseInt is a helper used across command files.
func parseInt(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}
