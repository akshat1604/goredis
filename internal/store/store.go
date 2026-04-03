// Package store is the in-memory data store.
//
// CONCURRENCY MODEL: Store is NOT thread-safe by design.
// It must only ever be accessed from a single goroutine -- the command processor.
// This mirrors Redis's single-threaded execution model and eliminates the need for locks.
package store

import "time"

type ValueType int

const (
	TypeString ValueType = iota
	TypeList
	TypeSet
	TypeHash
	TypeZSet
)

type entry struct {
	vtype     ValueType
	value     any       // string | []string | map[string]struct{} | map[string]string | *ZSet
	expiresAt time.Time // zero value means no expiry
}

func (e *entry) expired(now time.Time) bool {
	return !e.expiresAt.IsZero() && now.After(e.expiresAt)
}

// Store is the central in-memory key-value store.
// Access must be single-goroutine only.
type Store struct {
	data    map[string]*entry
	clock   func() time.Time // injectable for testing
	RDBPath string           // path to persist RDB file; empty disables persistence
}

func New() *Store {
	return &Store{
		data:  make(map[string]*entry),
		clock: time.Now,
	}
}

// WithClock replaces the clock function (for tests that need to control time).
func (s *Store) WithClock(fn func() time.Time) *Store {
	s.clock = fn
	return s
}

func (s *Store) now() time.Time { return s.clock() }

// get returns the entry for key if it exists and has not expired.
// It performs lazy expiry: expired keys are deleted on read.
func (s *Store) get(key string) (*entry, bool) {
	e, ok := s.data[key]
	if !ok {
		return nil, false
	}
	if e.expired(s.now()) {
		delete(s.data, key)
		return nil, false
	}
	return e, true
}

// Del removes keys and returns the count of keys that existed.
func (s *Store) Del(keys ...string) int {
	count := 0
	for _, key := range keys {
		if _, ok := s.get(key); ok {
			delete(s.data, key)
			count++
		}
	}
	return count
}

// Exists returns the number of keys that exist.
func (s *Store) Exists(keys ...string) int {
	count := 0
	for _, key := range keys {
		if _, ok := s.get(key); ok {
			count++
		}
	}
	return count
}

// Type returns the type of the value stored at key, or "" if not found.
func (s *Store) Type(key string) string {
	e, ok := s.get(key)
	if !ok {
		return "none"
	}
	switch e.vtype {
	case TypeString:
		return "string"
	case TypeList:
		return "list"
	case TypeSet:
		return "set"
	case TypeHash:
		return "hash"
	case TypeZSet:
		return "zset"
	}
	return "none"
}

// Expire sets TTL on a key. Returns false if key does not exist.
func (s *Store) Expire(key string, d time.Duration) bool {
	e, ok := s.get(key)
	if !ok {
		return false
	}
	e.expiresAt = s.now().Add(d)
	return true
}

// ExpireAt sets expiry to an absolute time. Returns false if key does not exist.
func (s *Store) ExpireAt(key string, t time.Time) bool {
	e, ok := s.get(key)
	if !ok {
		return false
	}
	e.expiresAt = t
	return true
}

// TTL returns the remaining time-to-live for a key.
// Returns -2 if key does not exist, -1 if key exists but has no TTL.
func (s *Store) TTL(key string) time.Duration {
	e, ok := s.get(key)
	if !ok {
		return -2
	}
	if e.expiresAt.IsZero() {
		return -1
	}
	return time.Until(e.expiresAt)
}

// Persist removes the TTL from a key. Returns false if key doesn't exist or has no TTL.
func (s *Store) Persist(key string) bool {
	e, ok := s.get(key)
	if !ok || e.expiresAt.IsZero() {
		return false
	}
	e.expiresAt = time.Time{}
	return true
}

// ActiveExpiry scans a sample of keys and deletes those that have expired.
// Called periodically by a background goroutine.
// Returns the number of keys deleted.
func (s *Store) ActiveExpiry() int {
	now := s.now()
	deleted := 0
	// Sample up to 20 keys (Redis-style: random sample, not full scan)
	count := 0
	for key, e := range s.data {
		if count >= 20 {
			break
		}
		if e.expired(now) {
			delete(s.data, key)
			deleted++
		}
		count++
	}
	return deleted
}

// Keys returns all non-expired keys (for DEBUG / KEYS command).
func (s *Store) Keys() []string {
	now := s.now()
	keys := make([]string, 0, len(s.data))
	for k, e := range s.data {
		if !e.expired(now) {
			keys = append(keys, k)
		}
	}
	return keys
}

// FlushAll removes all keys.
func (s *Store) FlushAll() {
	s.data = make(map[string]*entry)
}
