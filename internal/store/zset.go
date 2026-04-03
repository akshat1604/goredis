package store

import (
	"fmt"
	"math"
	"sort"
	"strconv"
)

// ZSet is a sorted set: each member has a float64 score.
// We maintain both a map (O(1) member lookup) and a sorted slice (O(log n) range queries).
type ZSet struct {
	scores  map[string]float64 // member → score
	members []zMember          // sorted by score, then lexicographically
}

type zMember struct {
	member string
	score  float64
}

func newZSet() *ZSet {
	return &ZSet{scores: make(map[string]float64)}
}

// add inserts or updates a member. Returns true if the member is new.
func (z *ZSet) add(member string, score float64) bool {
	_, exists := z.scores[member]
	z.scores[member] = score

	// Rebuild the sorted slice (simple approach — fine for now)
	z.rebuild()
	return !exists
}

// remove deletes a member. Returns true if it existed.
func (z *ZSet) remove(member string) bool {
	if _, exists := z.scores[member]; !exists {
		return false
	}
	delete(z.scores, member)
	z.rebuild()
	return true
}

func (z *ZSet) rebuild() {
	z.members = make([]zMember, 0, len(z.scores))
	for m, s := range z.scores {
		z.members = append(z.members, zMember{m, s})
	}
	sort.Slice(z.members, func(i, j int) bool {
		if z.members[i].score != z.members[j].score {
			return z.members[i].score < z.members[j].score
		}
		return z.members[i].member < z.members[j].member
	})
}

// ZAdd adds or updates members. Returns the number of new members added.
func (s *Store) ZAdd(key string, members map[string]float64) (int, error) {
	e, ok := s.get(key)
	if !ok {
		e = &entry{vtype: TypeZSet, value: newZSet()}
		s.data[key] = e
	}
	if e.vtype != TypeZSet {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	z := e.value.(*ZSet)
	added := 0
	for member, score := range members {
		if z.add(member, score) {
			added++
		}
	}
	return added, nil
}

// ZScore returns the score of a member. Returns (0, false, nil) if not found.
func (s *Store) ZScore(key, member string) (float64, bool, error) {
	e, ok := s.get(key)
	if !ok {
		return 0, false, nil
	}
	if e.vtype != TypeZSet {
		return 0, false, fmt.Errorf("WRONGTYPE")
	}
	z := e.value.(*ZSet)
	score, exists := z.scores[member]
	return score, exists, nil
}

// ZRem removes members from the sorted set. Returns the number removed.
func (s *Store) ZRem(key string, members ...string) (int, error) {
	e, ok := s.get(key)
	if !ok {
		return 0, nil
	}
	if e.vtype != TypeZSet {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	z := e.value.(*ZSet)
	removed := 0
	for _, m := range members {
		if z.remove(m) {
			removed++
		}
	}
	if len(z.scores) == 0 {
		delete(s.data, key)
	}
	return removed, nil
}

// ZCard returns the number of members in the sorted set.
func (s *Store) ZCard(key string) (int, error) {
	e, ok := s.get(key)
	if !ok {
		return 0, nil
	}
	if e.vtype != TypeZSet {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	return len(e.value.(*ZSet).scores), nil
}

// ZRange returns members in index range [start, stop] ordered by score (ascending).
// If withScores is true, returns interleaved member/score pairs.
func (s *Store) ZRange(key string, start, stop int, withScores bool) ([]string, error) {
	e, ok := s.get(key)
	if !ok {
		return []string{}, nil
	}
	if e.vtype != TypeZSet {
		return nil, fmt.Errorf("WRONGTYPE")
	}
	z := e.value.(*ZSet)
	n := len(z.members)
	if n == 0 {
		return []string{}, nil
	}

	if start < 0 {
		start = n + start
	}
	if stop < 0 {
		stop = n + stop
	}
	if start < 0 {
		start = 0
	}
	if stop >= n {
		stop = n - 1
	}
	if start > stop {
		return []string{}, nil
	}

	slice := z.members[start : stop+1]
	if !withScores {
		result := make([]string, len(slice))
		for i, m := range slice {
			result[i] = m.member
		}
		return result, nil
	}
	result := make([]string, 0, len(slice)*2)
	for _, m := range slice {
		result = append(result, m.member, formatFloat(m.score))
	}
	return result, nil
}

// ZRevRange returns members in reverse order (highest score first).
func (s *Store) ZRevRange(key string, start, stop int, withScores bool) ([]string, error) {
	e, ok := s.get(key)
	if !ok {
		return []string{}, nil
	}
	if e.vtype != TypeZSet {
		return nil, fmt.Errorf("WRONGTYPE")
	}
	z := e.value.(*ZSet)
	n := len(z.members)
	if n == 0 {
		return []string{}, nil
	}

	// For ZREVRANGE, indices refer to reverse-sorted order
	if start < 0 {
		start = n + start
	}
	if stop < 0 {
		stop = n + stop
	}
	if start < 0 {
		start = 0
	}
	if stop >= n {
		stop = n - 1
	}
	if start > stop {
		return []string{}, nil
	}

	// Build reversed slice
	reversed := make([]zMember, n)
	for i, m := range z.members {
		reversed[n-1-i] = m
	}
	slice := reversed[start : stop+1]

	if !withScores {
		result := make([]string, len(slice))
		for i, m := range slice {
			result[i] = m.member
		}
		return result, nil
	}
	result := make([]string, 0, len(slice)*2)
	for _, m := range slice {
		result = append(result, m.member, formatFloat(m.score))
	}
	return result, nil
}

// ZRank returns the rank (0-based index) of member in the sorted set (ascending).
// Returns (-1, false, nil) if the member doesn't exist.
func (s *Store) ZRank(key, member string) (int, bool, error) {
	e, ok := s.get(key)
	if !ok {
		return -1, false, nil
	}
	if e.vtype != TypeZSet {
		return -1, false, fmt.Errorf("WRONGTYPE")
	}
	z := e.value.(*ZSet)
	for i, m := range z.members {
		if m.member == member {
			return i, true, nil
		}
	}
	return -1, false, nil
}

// ZIncrBy increments a member's score by delta. Returns new score.
func (s *Store) ZIncrBy(key, member string, delta float64) (float64, error) {
	e, ok := s.get(key)
	if !ok {
		e = &entry{vtype: TypeZSet, value: newZSet()}
		s.data[key] = e
	}
	if e.vtype != TypeZSet {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	z := e.value.(*ZSet)
	cur := z.scores[member] // 0 if not exists
	newScore := cur + delta
	z.add(member, newScore)
	return newScore, nil
}

// ZRemRangeByScore removes all members with scores in [min, max].
// Returns the number of members removed.
func (s *Store) ZRemRangeByScore(key string, min, max float64) (int, error) {
	e, ok := s.get(key)
	if !ok {
		return 0, nil
	}
	if e.vtype != TypeZSet {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	z := e.value.(*ZSet)
	removed := 0
	for _, m := range z.members {
		if m.score >= min && m.score <= max {
			delete(z.scores, m.member)
			removed++
		}
	}
	if removed > 0 {
		z.rebuild()
	}
	if len(z.scores) == 0 {
		delete(s.data, key)
	}
	return removed, nil
}

// ZCount returns the number of members with scores in [min, max].
// Use math.Inf(-1) and math.Inf(1) for -inf/+inf.
func (s *Store) ZCount(key string, min, max float64) (int, error) {
	e, ok := s.get(key)
	if !ok {
		return 0, nil
	}
	if e.vtype != TypeZSet {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	z := e.value.(*ZSet)
	count := 0
	for _, m := range z.members {
		if m.score >= min && m.score <= max {
			count++
		}
	}
	return count, nil
}

// formatFloat formats a float64 for RESP output.
// Integers are printed without decimal point (like Redis does).
func formatFloat(f float64) string {
	if math.IsInf(f, 1) {
		return "inf"
	}
	if math.IsInf(f, -1) {
		return "-inf"
	}
	if f == math.Trunc(f) && !math.IsNaN(f) {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// parseInt64 and formatInt64 are shared helpers for hash and zset
func parseInt64(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

func formatInt64(n int64) string {
	return strconv.FormatInt(n, 10)
}
