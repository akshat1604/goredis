package store

import "fmt"

// HSet sets field-value pairs in the hash at key. Returns the number of new fields added.
func (s *Store) HSet(key string, pairs ...string) (int, error) {
	if len(pairs)%2 != 0 {
		return 0, fmt.Errorf("ERR wrong number of arguments")
	}
	e, ok := s.get(key)
	if !ok {
		e = &entry{vtype: TypeHash, value: make(map[string]string)}
		s.data[key] = e
	}
	if e.vtype != TypeHash {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	h := e.value.(map[string]string)
	added := 0
	for i := 0; i < len(pairs); i += 2 {
		field, val := pairs[i], pairs[i+1]
		if _, exists := h[field]; !exists {
			added++
		}
		h[field] = val
	}
	return added, nil
}

// HGet returns the value of a field in the hash.
func (s *Store) HGet(key, field string) (string, bool, error) {
	e, ok := s.get(key)
	if !ok {
		return "", false, nil
	}
	if e.vtype != TypeHash {
		return "", false, fmt.Errorf("WRONGTYPE")
	}
	val, exists := e.value.(map[string]string)[field]
	return val, exists, nil
}

// HDel removes fields from the hash. Returns the number of fields deleted.
func (s *Store) HDel(key string, fields ...string) (int, error) {
	e, ok := s.get(key)
	if !ok {
		return 0, nil
	}
	if e.vtype != TypeHash {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	h := e.value.(map[string]string)
	deleted := 0
	for _, f := range fields {
		if _, exists := h[f]; exists {
			delete(h, f)
			deleted++
		}
	}
	if len(h) == 0 {
		delete(s.data, key)
	}
	return deleted, nil
}

// HExists returns true if the field exists in the hash.
func (s *Store) HExists(key, field string) (bool, error) {
	e, ok := s.get(key)
	if !ok {
		return false, nil
	}
	if e.vtype != TypeHash {
		return false, fmt.Errorf("WRONGTYPE")
	}
	_, exists := e.value.(map[string]string)[field]
	return exists, nil
}

// HGetAll returns all fields and values in the hash.
func (s *Store) HGetAll(key string) (map[string]string, error) {
	e, ok := s.get(key)
	if !ok {
		return map[string]string{}, nil
	}
	if e.vtype != TypeHash {
		return nil, fmt.Errorf("WRONGTYPE")
	}
	h := e.value.(map[string]string)
	result := make(map[string]string, len(h))
	for k, v := range h {
		result[k] = v
	}
	return result, nil
}

// HMGet returns values for multiple fields. Missing fields return ("", false).
func (s *Store) HMGet(key string, fields ...string) ([]struct {
	Value string
	OK    bool
}, error) {
	e, ok := s.get(key)
	result := make([]struct {
		Value string
		OK    bool
	}, len(fields))
	if !ok {
		return result, nil
	}
	if e.vtype != TypeHash {
		return nil, fmt.Errorf("WRONGTYPE")
	}
	h := e.value.(map[string]string)
	for i, f := range fields {
		if v, exists := h[f]; exists {
			result[i] = struct {
				Value string
				OK    bool
			}{v, true}
		}
	}
	return result, nil
}

// HLen returns the number of fields in the hash.
func (s *Store) HLen(key string) (int, error) {
	e, ok := s.get(key)
	if !ok {
		return 0, nil
	}
	if e.vtype != TypeHash {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	return len(e.value.(map[string]string)), nil
}

// HKeys returns all field names in the hash.
func (s *Store) HKeys(key string) ([]string, error) {
	e, ok := s.get(key)
	if !ok {
		return []string{}, nil
	}
	if e.vtype != TypeHash {
		return nil, fmt.Errorf("WRONGTYPE")
	}
	h := e.value.(map[string]string)
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	return keys, nil
}

// HVals returns all values in the hash.
func (s *Store) HVals(key string) ([]string, error) {
	e, ok := s.get(key)
	if !ok {
		return []string{}, nil
	}
	if e.vtype != TypeHash {
		return nil, fmt.Errorf("WRONGTYPE")
	}
	h := e.value.(map[string]string)
	vals := make([]string, 0, len(h))
	for _, v := range h {
		vals = append(vals, v)
	}
	return vals, nil
}

// HIncrBy increments the integer field value by delta.
func (s *Store) HIncrBy(key, field string, delta int64) (int64, error) {
	e, ok := s.get(key)
	if !ok {
		e = &entry{vtype: TypeHash, value: make(map[string]string)}
		s.data[key] = e
	}
	if e.vtype != TypeHash {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	h := e.value.(map[string]string)
	var cur int64
	if v, exists := h[field]; exists {
		var err error
		cur, err = parseInt64(v)
		if err != nil {
			return 0, fmt.Errorf("ERR hash value is not an integer")
		}
	}
	newVal := cur + delta
	h[field] = formatInt64(newVal)
	return newVal, nil
}
