package store

import "fmt"

// SAdd adds members to the set at key. Returns the number of new members added.
func (s *Store) SAdd(key string, members ...string) (int, error) {
	e, ok := s.get(key)
	if !ok {
		e = &entry{vtype: TypeSet, value: make(map[string]struct{})}
		s.data[key] = e
	}
	if e.vtype != TypeSet {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	set := e.value.(map[string]struct{})
	added := 0
	for _, m := range members {
		if _, exists := set[m]; !exists {
			set[m] = struct{}{}
			added++
		}
	}
	return added, nil
}

// SRem removes members from the set. Returns the number of members removed.
func (s *Store) SRem(key string, members ...string) (int, error) {
	e, ok := s.get(key)
	if !ok {
		return 0, nil
	}
	if e.vtype != TypeSet {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	set := e.value.(map[string]struct{})
	removed := 0
	for _, m := range members {
		if _, exists := set[m]; exists {
			delete(set, m)
			removed++
		}
	}
	if len(set) == 0 {
		delete(s.data, key)
	}
	return removed, nil
}

// SIsMember returns true if member is in the set.
func (s *Store) SIsMember(key, member string) (bool, error) {
	e, ok := s.get(key)
	if !ok {
		return false, nil
	}
	if e.vtype != TypeSet {
		return false, fmt.Errorf("WRONGTYPE")
	}
	set := e.value.(map[string]struct{})
	_, exists := set[member]
	return exists, nil
}

// SMembers returns all members of the set.
func (s *Store) SMembers(key string) ([]string, error) {
	e, ok := s.get(key)
	if !ok {
		return []string{}, nil
	}
	if e.vtype != TypeSet {
		return nil, fmt.Errorf("WRONGTYPE")
	}
	set := e.value.(map[string]struct{})
	members := make([]string, 0, len(set))
	for m := range set {
		members = append(members, m)
	}
	return members, nil
}

// SCard returns the cardinality (number of members) of the set.
func (s *Store) SCard(key string) (int, error) {
	e, ok := s.get(key)
	if !ok {
		return 0, nil
	}
	if e.vtype != TypeSet {
		return 0, fmt.Errorf("WRONGTYPE")
	}
	return len(e.value.(map[string]struct{})), nil
}

// SInter returns the intersection of all sets at the given keys.
func (s *Store) SInter(keys ...string) ([]string, error) {
	if len(keys) == 0 {
		return []string{}, nil
	}
	// Start with first set
	first, err := s.SMembers(keys[0])
	if err != nil {
		return nil, err
	}
	if len(first) == 0 {
		return []string{}, nil
	}

	result := make(map[string]struct{}, len(first))
	for _, m := range first {
		result[m] = struct{}{}
	}

	for _, key := range keys[1:] {
		e, ok := s.get(key)
		if !ok {
			return []string{}, nil // intersection with empty set is empty
		}
		if e.vtype != TypeSet {
			return nil, fmt.Errorf("WRONGTYPE")
		}
		other := e.value.(map[string]struct{})
		for m := range result {
			if _, in := other[m]; !in {
				delete(result, m)
			}
		}
	}

	out := make([]string, 0, len(result))
	for m := range result {
		out = append(out, m)
	}
	return out, nil
}

// SUnion returns the union of all sets at the given keys.
func (s *Store) SUnion(keys ...string) ([]string, error) {
	result := make(map[string]struct{})
	for _, key := range keys {
		e, ok := s.get(key)
		if !ok {
			continue
		}
		if e.vtype != TypeSet {
			return nil, fmt.Errorf("WRONGTYPE")
		}
		for m := range e.value.(map[string]struct{}) {
			result[m] = struct{}{}
		}
	}
	out := make([]string, 0, len(result))
	for m := range result {
		out = append(out, m)
	}
	return out, nil
}

// SDiff returns members of the first set not present in any other set.
func (s *Store) SDiff(keys ...string) ([]string, error) {
	if len(keys) == 0 {
		return []string{}, nil
	}
	e, ok := s.get(keys[0])
	if !ok {
		return []string{}, nil
	}
	if e.vtype != TypeSet {
		return nil, fmt.Errorf("WRONGTYPE")
	}
	result := make(map[string]struct{})
	for m := range e.value.(map[string]struct{}) {
		result[m] = struct{}{}
	}

	for _, key := range keys[1:] {
		e2, ok := s.get(key)
		if !ok {
			continue
		}
		if e2.vtype != TypeSet {
			return nil, fmt.Errorf("WRONGTYPE")
		}
		for m := range e2.value.(map[string]struct{}) {
			delete(result, m)
		}
	}

	out := make([]string, 0, len(result))
	for m := range result {
		out = append(out, m)
	}
	return out, nil
}
