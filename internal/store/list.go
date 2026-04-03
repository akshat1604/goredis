package store

import "fmt"

// LPush prepends one or more values to a list. Returns the new length.
// Values are pushed left-to-right, so the last value ends up at the head.
func (s *Store) LPush(key string, values ...string) (int, error) {
	e, ok := s.get(key)
	if !ok {
		e = &entry{vtype: TypeList, value: []string{}}
		s.data[key] = e
	}
	if e.vtype != TypeList {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	list := e.value.([]string)
	// Prepend each value: LPUSH key a b c → list becomes [c, b, a, ...]
	for _, v := range values {
		list = append([]string{v}, list...)
	}
	e.value = list
	return len(list), nil
}

// RPush appends one or more values to a list. Returns the new length.
func (s *Store) RPush(key string, values ...string) (int, error) {
	e, ok := s.get(key)
	if !ok {
		e = &entry{vtype: TypeList, value: []string{}}
		s.data[key] = e
	}
	if e.vtype != TypeList {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	list := e.value.([]string)
	list = append(list, values...)
	e.value = list
	return len(list), nil
}

// LPop removes and returns the first element of the list.
// Returns ("", false, nil) if the list is empty or doesn't exist.
func (s *Store) LPop(key string) (string, bool, error) {
	e, ok := s.get(key)
	if !ok {
		return "", false, nil
	}
	if e.vtype != TypeList {
		return "", false, fmt.Errorf("WRONGTYPE")
	}
	list := e.value.([]string)
	if len(list) == 0 {
		return "", false, nil
	}
	val := list[0]
	e.value = list[1:]
	if len(list)-1 == 0 {
		delete(s.data, key)
	}
	return val, true, nil
}

// RPop removes and returns the last element of the list.
func (s *Store) RPop(key string) (string, bool, error) {
	e, ok := s.get(key)
	if !ok {
		return "", false, nil
	}
	if e.vtype != TypeList {
		return "", false, fmt.Errorf("WRONGTYPE")
	}
	list := e.value.([]string)
	if len(list) == 0 {
		return "", false, nil
	}
	val := list[len(list)-1]
	e.value = list[:len(list)-1]
	if len(list)-1 == 0 {
		delete(s.data, key)
	}
	return val, true, nil
}

// LLen returns the length of the list at key. Returns 0 for non-existent keys.
func (s *Store) LLen(key string) (int, error) {
	e, ok := s.get(key)
	if !ok {
		return 0, nil
	}
	if e.vtype != TypeList {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	return len(e.value.([]string)), nil
}

// LRange returns a slice of the list between start and stop (inclusive).
// Negative indices count from the tail: -1 is last, -2 is second to last, etc.
func (s *Store) LRange(key string, start, stop int) ([]string, error) {
	e, ok := s.get(key)
	if !ok {
		return []string{}, nil
	}
	if e.vtype != TypeList {
		return nil, fmt.Errorf("WRONGTYPE")
	}
	list := e.value.([]string)
	n := len(list)
	if n == 0 {
		return []string{}, nil
	}

	// Resolve negative indices
	if start < 0 {
		start = n + start
	}
	if stop < 0 {
		stop = n + stop
	}

	// Clamp
	if start < 0 {
		start = 0
	}
	if stop >= n {
		stop = n - 1
	}
	if start > stop {
		return []string{}, nil
	}

	// Return a copy so callers can't mutate our internal slice
	result := make([]string, stop-start+1)
	copy(result, list[start:stop+1])
	return result, nil
}

// LIndex returns the element at index in the list. Negative indices count from tail.
// Returns ("", false, nil) if the index is out of range.
func (s *Store) LIndex(key string, index int) (string, bool, error) {
	e, ok := s.get(key)
	if !ok {
		return "", false, nil
	}
	if e.vtype != TypeList {
		return "", false, fmt.Errorf("WRONGTYPE")
	}
	list := e.value.([]string)
	n := len(list)
	if index < 0 {
		index = n + index
	}
	if index < 0 || index >= n {
		return "", false, nil
	}
	return list[index], true, nil
}

// LTrim trims the list so it contains only elements in [start, stop].
// Elements outside the range are removed. If start > stop, the list is deleted.
func (s *Store) LTrim(key string, start, stop int) error {
	e, ok := s.get(key)
	if !ok {
		return nil
	}
	if e.vtype != TypeList {
		return fmt.Errorf("WRONGTYPE")
	}
	list := e.value.([]string)
	n := len(list)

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
		delete(s.data, key)
		return nil
	}

	e.value = list[start : stop+1]
	return nil
}

// LSet sets the element at index to value. Returns error if out of range or wrong type.
func (s *Store) LSet(key string, index int, value string) error {
	e, ok := s.get(key)
	if !ok {
		return fmt.Errorf("ERR no such key")
	}
	if e.vtype != TypeList {
		return fmt.Errorf("WRONGTYPE")
	}
	list := e.value.([]string)
	n := len(list)
	if index < 0 {
		index = n + index
	}
	if index < 0 || index >= n {
		return fmt.Errorf("ERR index out of range")
	}
	list[index] = value
	return nil
}
