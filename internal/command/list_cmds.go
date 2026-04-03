package command

import (
	"github.com/akshatpandey/goredis/internal/resp"
	"github.com/akshatpandey/goredis/internal/store"
)

func cmdLPush(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 3 {
		return resp.Err("wrong number of arguments for 'lpush' command")
	}
	vals := make([]string, len(args)-2)
	for i, a := range args[2:] {
		vals[i] = a.Str
	}
	n, err := s.LPush(args[1].Str, vals...)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdRPush(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 3 {
		return resp.Err("wrong number of arguments for 'rpush' command")
	}
	vals := make([]string, len(args)-2)
	for i, a := range args[2:] {
		vals[i] = a.Str
	}
	n, err := s.RPush(args[1].Str, vals...)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdLPop(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'lpop' command")
	}
	val, ok, err := s.LPop(args[1].Str)
	if err != nil {
		return resp.WrongType()
	}
	if !ok {
		return resp.NilValue()
	}
	return resp.BulkString(val)
}

func cmdRPop(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'rpop' command")
	}
	val, ok, err := s.RPop(args[1].Str)
	if err != nil {
		return resp.WrongType()
	}
	if !ok {
		return resp.NilValue()
	}
	return resp.BulkString(val)
}

func cmdLLen(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'llen' command")
	}
	n, err := s.LLen(args[1].Str)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdLRange(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 4 {
		return resp.Err("wrong number of arguments for 'lrange' command")
	}
	start, err := parseInt(args[2].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	stop, err := parseInt(args[3].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	items, err := s.LRange(args[1].Str, int(start), int(stop))
	if err != nil {
		return resp.WrongType()
	}
	vals := make([]resp.Value, len(items))
	for i, item := range items {
		vals[i] = resp.BulkString(item)
	}
	return resp.Array(vals...)
}

func cmdLIndex(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'lindex' command")
	}
	idx, err := parseInt(args[2].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	val, ok, err := s.LIndex(args[1].Str, int(idx))
	if err != nil {
		return resp.WrongType()
	}
	if !ok {
		return resp.NilValue()
	}
	return resp.BulkString(val)
}

func cmdLTrim(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 4 {
		return resp.Err("wrong number of arguments for 'ltrim' command")
	}
	start, err := parseInt(args[2].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	stop, err := parseInt(args[3].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	if err := s.LTrim(args[1].Str, int(start), int(stop)); err != nil {
		return resp.WrongType()
	}
	return resp.OK
}

func cmdLSet(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 4 {
		return resp.Err("wrong number of arguments for 'lset' command")
	}
	idx, err := parseInt(args[2].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	if err := s.LSet(args[1].Str, int(idx), args[3].Str); err != nil {
		return resp.Error(err.Error())
	}
	return resp.OK
}
