package command

import (
	"github.com/akshatpandey/goredis/internal/resp"
	"github.com/akshatpandey/goredis/internal/store"
)

func cmdSAdd(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 3 {
		return resp.Err("wrong number of arguments for 'sadd' command")
	}
	members := make([]string, len(args)-2)
	for i, a := range args[2:] {
		members[i] = a.Str
	}
	n, err := s.SAdd(args[1].Str, members...)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdSRem(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 3 {
		return resp.Err("wrong number of arguments for 'srem' command")
	}
	members := make([]string, len(args)-2)
	for i, a := range args[2:] {
		members[i] = a.Str
	}
	n, err := s.SRem(args[1].Str, members...)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdSIsMember(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'sismember' command")
	}
	ok, err := s.SIsMember(args[1].Str, args[2].Str)
	if err != nil {
		return resp.WrongType()
	}
	if ok {
		return resp.Integer(1)
	}
	return resp.Integer(0)
}

func cmdSMembers(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'smembers' command")
	}
	members, err := s.SMembers(args[1].Str)
	if err != nil {
		return resp.WrongType()
	}
	vals := make([]resp.Value, len(members))
	for i, m := range members {
		vals[i] = resp.BulkString(m)
	}
	return resp.Array(vals...)
}

func cmdSCard(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'scard' command")
	}
	n, err := s.SCard(args[1].Str)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdSInter(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 2 {
		return resp.Err("wrong number of arguments for 'sinter' command")
	}
	keys := make([]string, len(args)-1)
	for i, a := range args[1:] {
		keys[i] = a.Str
	}
	members, err := s.SInter(keys...)
	if err != nil {
		return resp.WrongType()
	}
	vals := make([]resp.Value, len(members))
	for i, m := range members {
		vals[i] = resp.BulkString(m)
	}
	return resp.Array(vals...)
}

func cmdSUnion(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 2 {
		return resp.Err("wrong number of arguments for 'sunion' command")
	}
	keys := make([]string, len(args)-1)
	for i, a := range args[1:] {
		keys[i] = a.Str
	}
	members, err := s.SUnion(keys...)
	if err != nil {
		return resp.WrongType()
	}
	vals := make([]resp.Value, len(members))
	for i, m := range members {
		vals[i] = resp.BulkString(m)
	}
	return resp.Array(vals...)
}

func cmdSDiff(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 2 {
		return resp.Err("wrong number of arguments for 'sdiff' command")
	}
	keys := make([]string, len(args)-1)
	for i, a := range args[1:] {
		keys[i] = a.Str
	}
	members, err := s.SDiff(keys...)
	if err != nil {
		return resp.WrongType()
	}
	vals := make([]resp.Value, len(members))
	for i, m := range members {
		vals[i] = resp.BulkString(m)
	}
	return resp.Array(vals...)
}
