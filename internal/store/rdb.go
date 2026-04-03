package store

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"
)

type rdbFile struct {
	Version int        `json:"version"`
	SavedAt time.Time  `json:"saved_at"`
	Entries []rdbEntry `json:"entries"`
}

type rdbEntry struct {
	Key       string          `json:"key"`
	Type      string          `json:"type"`
	Value     json.RawMessage `json:"value"`
	ExpiresAt *time.Time      `json:"expires_at,omitempty"`
}

// Save writes all non-expired keys to the RDB file at path.
// It writes atomically: to path+".tmp" first, then renames into place.
// If path is empty, Save is a no-op.
func (s *Store) Save(path string) error {
	if path == "" {
		return nil
	}
	now := s.now()
	entries := make([]rdbEntry, 0, len(s.data))

	for key, e := range s.data {
		if e.expired(now) {
			continue
		}

		var raw json.RawMessage
		var typeName string
		var err error

		switch e.vtype {
		case TypeString:
			typeName = "string"
			raw, err = json.Marshal(e.value.(string))
		case TypeList:
			typeName = "list"
			raw, err = json.Marshal(e.value.([]string))
		case TypeSet:
			typeName = "set"
			members := e.value.(map[string]struct{})
			keys := make([]string, 0, len(members))
			for m := range members {
				keys = append(keys, m)
			}
			raw, err = json.Marshal(keys)
		case TypeHash:
			typeName = "hash"
			raw, err = json.Marshal(e.value.(map[string]string))
		case TypeZSet:
			typeName = "zset"
			z := e.value.(*ZSet)
			raw, err = json.Marshal(z.scores)
		default:
			continue
		}

		if err != nil {
			return fmt.Errorf("save: marshal key %q: %w", key, err)
		}

		re := rdbEntry{Key: key, Type: typeName, Value: raw}
		if !e.expiresAt.IsZero() {
			t := e.expiresAt
			re.ExpiresAt = &t
		}
		entries = append(entries, re)
	}

	f := rdbFile{
		Version: 1,
		SavedAt: now,
		Entries: entries,
	}

	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return fmt.Errorf("save: marshal: %w", err)
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("save: write tmp: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("save: rename: %w", err)
	}

	slog.Info("RDB saved", "path", path, "keys", len(entries))
	return nil
}

// Load reads the RDB file at path and restores keys into the store.
// If the file does not exist, Load returns (0, nil) — no-op.
// Expired entries are skipped automatically.
// Returns the number of keys loaded.
func (s *Store) Load(path string) (int, error) {
	if path == "" {
		return 0, nil
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("load: read file: %w", err)
	}

	var f rdbFile
	if err := json.Unmarshal(data, &f); err != nil {
		return 0, fmt.Errorf("load: unmarshal: %w", err)
	}

	now := s.now()
	loaded := 0

	for _, re := range f.Entries {
		// Skip already-expired entries
		if re.ExpiresAt != nil && now.After(*re.ExpiresAt) {
			continue
		}

		var e entry
		if re.ExpiresAt != nil {
			e.expiresAt = *re.ExpiresAt
		}

		switch re.Type {
		case "string":
			var v string
			if err := json.Unmarshal(re.Value, &v); err != nil {
				return loaded, fmt.Errorf("load: key %q: %w", re.Key, err)
			}
			e.vtype = TypeString
			e.value = v
		case "list":
			var v []string
			if err := json.Unmarshal(re.Value, &v); err != nil {
				return loaded, fmt.Errorf("load: key %q: %w", re.Key, err)
			}
			e.vtype = TypeList
			e.value = v
		case "set":
			var members []string
			if err := json.Unmarshal(re.Value, &members); err != nil {
				return loaded, fmt.Errorf("load: key %q: %w", re.Key, err)
			}
			m := make(map[string]struct{}, len(members))
			for _, member := range members {
				m[member] = struct{}{}
			}
			e.vtype = TypeSet
			e.value = m
		case "hash":
			var v map[string]string
			if err := json.Unmarshal(re.Value, &v); err != nil {
				return loaded, fmt.Errorf("load: key %q: %w", re.Key, err)
			}
			e.vtype = TypeHash
			e.value = v
		case "zset":
			var scores map[string]float64
			if err := json.Unmarshal(re.Value, &scores); err != nil {
				return loaded, fmt.Errorf("load: key %q: %w", re.Key, err)
			}
			z := newZSet()
			z.scores = scores
			z.rebuild()
			e.vtype = TypeZSet
			e.value = z
		default:
			slog.Warn("RDB load: unknown type, skipping", "key", re.Key, "type", re.Type)
			continue
		}

		copied := e
		s.data[re.Key] = &copied
		loaded++
	}

	return loaded, nil
}
