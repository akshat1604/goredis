package command

import (
	"math"
	"strconv"
	"strings"

	"github.com/akshatpandey/goredis/internal/resp"
	"github.com/akshatpandey/goredis/internal/store"
)

func cmdZAdd(args []resp.Value, s *store.Store) resp.Value {
	// ZADD key score member [score member ...]
	if len(args) < 4 || (len(args)-2)%2 != 0 {
		return resp.Err("wrong number of arguments for 'zadd' command")
	}
	members := make(map[string]float64)
	for i := 2; i < len(args); i += 2 {
		score, err := parseFloat(args[i].Str)
		if err != nil {
			return resp.Err("value is not a valid float")
		}
		members[args[i+1].Str] = score
	}
	n, err := s.ZAdd(args[1].Str, members)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdZScore(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'zscore' command")
	}
	score, ok, err := s.ZScore(args[1].Str, args[2].Str)
	if err != nil {
		return resp.WrongType()
	}
	if !ok {
		return resp.NilValue()
	}
	return resp.BulkString(formatFloat(score))
}

func cmdZRem(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 3 {
		return resp.Err("wrong number of arguments for 'zrem' command")
	}
	members := make([]string, len(args)-2)
	for i, a := range args[2:] {
		members[i] = a.Str
	}
	n, err := s.ZRem(args[1].Str, members...)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdZCard(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 2 {
		return resp.Err("wrong number of arguments for 'zcard' command")
	}
	n, err := s.ZCard(args[1].Str)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdZRange(args []resp.Value, s *store.Store) resp.Value {
	// ZRANGE key start stop [WITHSCORES]
	if len(args) < 4 {
		return resp.Err("wrong number of arguments for 'zrange' command")
	}
	start, err := parseInt(args[2].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	stop, err := parseInt(args[3].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	withScores := len(args) == 5 && strings.ToUpper(args[4].Str) == "WITHSCORES"
	items, err := s.ZRange(args[1].Str, int(start), int(stop), withScores)
	if err != nil {
		return resp.WrongType()
	}
	vals := make([]resp.Value, len(items))
	for i, item := range items {
		vals[i] = resp.BulkString(item)
	}
	return resp.Array(vals...)
}

func cmdZRevRange(args []resp.Value, s *store.Store) resp.Value {
	if len(args) < 4 {
		return resp.Err("wrong number of arguments for 'zrevrange' command")
	}
	start, err := parseInt(args[2].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	stop, err := parseInt(args[3].Str)
	if err != nil {
		return resp.Err("value is not an integer or out of range")
	}
	withScores := len(args) == 5 && strings.ToUpper(args[4].Str) == "WITHSCORES"
	items, err := s.ZRevRange(args[1].Str, int(start), int(stop), withScores)
	if err != nil {
		return resp.WrongType()
	}
	vals := make([]resp.Value, len(items))
	for i, item := range items {
		vals[i] = resp.BulkString(item)
	}
	return resp.Array(vals...)
}

func cmdZRank(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 3 {
		return resp.Err("wrong number of arguments for 'zrank' command")
	}
	rank, ok, err := s.ZRank(args[1].Str, args[2].Str)
	if err != nil {
		return resp.WrongType()
	}
	if !ok {
		return resp.NilValue()
	}
	return resp.Integer(int64(rank))
}

func cmdZIncrBy(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 4 {
		return resp.Err("wrong number of arguments for 'zincrby' command")
	}
	delta, err := parseFloat(args[2].Str)
	if err != nil {
		return resp.Err("value is not a valid float")
	}
	score, err := s.ZIncrBy(args[1].Str, args[3].Str, delta)
	if err != nil {
		return resp.WrongType()
	}
	return resp.BulkString(formatFloat(score))
}

func cmdZRemRangeByScore(args []resp.Value, s *store.Store) resp.Value {
	// ZREMRANGEBYSCORE key min max
	if len(args) != 4 {
		return resp.Err("wrong number of arguments for 'zremrangebyscore' command")
	}
	min, err := parseScoreBound(args[2].Str)
	if err != nil {
		return resp.Err("min or max is not a float")
	}
	max, err := parseScoreBound(args[3].Str)
	if err != nil {
		return resp.Err("min or max is not a float")
	}
	n, err := s.ZRemRangeByScore(args[1].Str, min, max)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

func cmdZCount(args []resp.Value, s *store.Store) resp.Value {
	if len(args) != 4 {
		return resp.Err("wrong number of arguments for 'zcount' command")
	}
	min, err := parseScoreBound(args[2].Str)
	if err != nil {
		return resp.Err("min or max is not a float")
	}
	max, err := parseScoreBound(args[3].Str)
	if err != nil {
		return resp.Err("min or max is not a float")
	}
	n, err := s.ZCount(args[1].Str, min, max)
	if err != nil {
		return resp.WrongType()
	}
	return resp.Integer(int64(n))
}

// parseFloat parses a float64 from string.
func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}

// parseScoreBound parses -inf, +inf, inf, or a float.
func parseScoreBound(s string) (float64, error) {
	switch strings.ToLower(s) {
	case "-inf":
		return math.Inf(-1), nil
	case "+inf", "inf":
		return math.Inf(1), nil
	}
	return strconv.ParseFloat(s, 64)
}

// formatFloat is defined in store/zset.go and re-exported here for command use.
func formatFloat(f float64) string {
	if math.IsInf(f, 1) {
		return "inf"
	}
	if math.IsInf(f, -1) {
		return "-inf"
	}
	if f == math.Trunc(f) {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}
