package command

import (
	"path"
	"time"

	"github.com/akshatpandey/goredis/internal/resp"
	"github.com/akshatpandey/goredis/internal/store"
)

func cmdPing(args []resp.Value, s *store.Store) resp.Value {
	if len(args) == 2 {
		return resp.BulkString(args[1].Str)
	}
	return resp.SimpleString("PONG")
}

func cmdEcho(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'echo' command")
	}
	return resp.BulkString(args[1].Str)
}

func cmdQuit(args []resp.Value, s *store.Store) resp.Value {
	return resp.SimpleString("OK")
}

func cmdDel(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 2 {
		return resp.Err("wrong number of arguments for 'del' command")
	}
	keys := make([]string, len(args)-1)
	for i, a := range args[1:] {
		keys[i] = a.Str
	}
	return resp.Integer(int64(s.Del(keys...)))
}

func cmdExists(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 2 {
		return resp.Err("wrong number of arguments for 'exists' command")
	}
	keys := make([]string, len(args)-1)
	for i, a := range args[1:] {
		keys[i] = a.Str
	}
	return resp.Integer(int64(s.Exists(keys...)))
}

func cmdType(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'type' command")
	}
	return resp.SimpleString(s.Type(args[1].Str))
}

func cmdKeys(args []resp.Value, s *store.Store) resp.Value {
	pattern := "*"
	if len(args) >= 2 {
		pattern = args[1].Str
	}
	all := s.Keys()
	var matched []resp.Value
	for _, k := range all {
		ok, err := path.Match(pattern, k)
		if err != nil {
			return resp.Err("invalid pattern")
		}
		if ok {
			matched = append(matched, resp.BulkString(k))
		}
	}
	if matched == nil {
		return resp.Array() // empty array
	}
	return resp.Array(matched...)
}

func cmdFlushAll(args []resp.Value, s *store.Store) resp.Value {
	s.FlushAll()
	return resp.OK
}

func cmdExpire(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'expire' command")
	}
	secs, err := parseInt(args[2].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	ok := s.Expire(args[1].Str, time.Duration(secs)*time.Second)
	if ok {
		return resp.Integer(1)
	}
	return resp.Integer(0)
}

func cmdTTL(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'ttl' command")
	}
	d := s.TTL(args[1].Str)
	switch d {
	case -2:
		return resp.Integer(-2) // key does not exist
	case -1:
		return resp.Integer(-1) // no TTL
	default:
		return resp.Integer(int64(d.Seconds()))
	}
}

func cmdPersist(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'persist' command")
	}
	if s.Persist(args[1].Str) {
		return resp.Integer(1)
	}
	return resp.Integer(0)
}

func cmdPExpire(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'pexpire' command")
	}
	ms, err := parseInt(args[2].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	ok := s.Expire(args[1].Str, time.Duration(ms)*time.Millisecond)
	if ok {
		return resp.Integer(1)
	}
	return resp.Integer(0)
}

func cmdPTTL(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'pttl' command")
	}
	d := s.TTL(args[1].Str)
	switch d {
	case -2:
		return resp.Integer(-2)
	case -1:
		return resp.Integer(-1)
	default:
		return resp.Integer(d.Milliseconds())
	}
}
