package store

import (
	"fmt"
	"strconv"
	"time"
)

// Get returns the string value for key, or ("", false) if not found or wrong type.
func (s *Store) Get(key string) (string, bool, error) {
	e, ok := s.get(key)
	if !ok {
		return "", false, nil
	}
	if e.vtype != TypeString {
		return "", false, fmt.Errorf("WRONGTYPE")
	}
	return e.value.(string), true, nil
}

// SetOptions controls optional SET behaviour.
type SetOptions struct {
	EX      time.Duration // absolute TTL via EX/PX
	ExpiresAt time.Time   // absolute TTL via EXAT/PXAT
	NX      bool          // only set if key does NOT exist
	XX      bool          // only set if key DOES exist
	KeepTTL bool          // keep existing TTL
}

// Set stores a string value, returning false if NX/XX conditions are not met.
func (s *Store) Set(key, value string, opts SetOptions) bool {
	existing, exists := s.get(key)

	if opts.NX && exists {
		return false
	}
	if opts.XX && !exists {
		return false
	}

	e := &entry{vtype: TypeString, value: value}

	// Determine TTL
	switch {
	case opts.KeepTTL && exists:
		e.expiresAt = existing.expiresAt
	case opts.EX > 0:
		e.expiresAt = s.now().Add(opts.EX)
	case !opts.ExpiresAt.IsZero():
		e.expiresAt = opts.ExpiresAt
	}

	s.data[key] = e
	return true
}

// Incr increments the integer value of key by delta.
// Returns the new value, or an error if the value is not an integer.
func (s *Store) Incr(key string, delta int64) (int64, error) {
	val := int64(0)

	if e, ok := s.get(key); ok {
		if e.vtype != TypeString {
			return 0, fmt.Errorf("WRONGTYPE")
		}
		n, err := strconv.ParseInt(e.value.(string), 10, 64)
		if err != nil {
			return 0, fmt.Errorf("ERR value is not an integer or out of range")
		}
		val = n
	}

	newVal := val + delta
	s.data[key] = &entry{vtype: TypeString, value: strconv.FormatInt(newVal, 10)}
	return newVal, nil
}

// Append appends a string to the value of key. Returns new length.
func (s *Store) Append(key, value string) (int, error) {
	e, ok := s.get(key)
	if !ok {
		s.data[key] = &entry{vtype: TypeString, value: value}
		return len(value), nil
	}
	if e.vtype != TypeString {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	newVal := e.value.(string) + value
	e.value = newVal
	return len(newVal), nil
}

// StrLen returns the length of the string value at key.
func (s *Store) StrLen(key string) (int, error) {
	e, ok := s.get(key)
	if !ok {
		return 0, nil
	}
	if e.vtype != TypeString {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	return len(e.value.(string)), nil
}

// GetSet atomically sets a new value and returns the old one.
func (s *Store) GetSet(key, value string) (string, bool, error) {
	old, exists, err := s.Get(key)
	if err != nil {
		return "", false, err
	}
	s.Set(key, value, SetOptions{})
	return old, exists, nil
}

// MGet returns values for multiple keys (nil string + false for missing keys).
func (s *Store) MGet(keys []string) []struct {
	Value string
	OK    bool
} {
	result := make([]struct {
		Value string
		OK    bool
	}, len(keys))
	for i, key := range keys {
		v, ok, _ := s.Get(key)
		result[i] = struct {
			Value string
			OK    bool
		}{v, ok}
	}
	return result
}

// MSet sets multiple key-value pairs atomically.
func (s *Store) MSet(pairs []struct{ Key, Value string }) {
	for _, p := range pairs {
		s.Set(p.Key, p.Value, SetOptions{})
	}
}
