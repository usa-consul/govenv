package env

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Snapshot represents a point-in-time capture of all environment variables
// within a namespace.
type Snapshot struct {
	Namespace string            `json:"namespace"`
	CapturedAt time.Time        `json:"captured_at"`
	Vars       map[string]string `json:"vars"`
}

// TakeSnapshot captures all current variables in the given namespace.
func TakeSnapshot(s *Store, namespace string) (*Snapshot, error) {
	keys, err := s.List(namespace)
	if err != nil {
		return nil, fmt.Errorf("snapshot: list keys: %w", err)
	}

	vars := make(map[string]string, len(keys))
	for _, k := range keys {
		val, err := s.Get(namespace, k)
		if err != nil {
			return nil, fmt.Errorf("snapshot: get %q: %w", k, err)
		}
		vars[k] = val
	}

	return &Snapshot{
		Namespace:  namespace,
		CapturedAt: time.Now().UTC(),
		Vars:       vars,
	}, nil
}

// SaveSnapshot writes a snapshot to a JSON file at the given path.
func SaveSnapshot(snap *Snapshot, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("snapshot: create file: %w", err)
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(snap); err != nil {
		return fmt.Errorf("snapshot: encode: %w", err)
	}
	return nil
}

// LoadSnapshot reads a snapshot from a JSON file at the given path.
func LoadSnapshot(path string) (*Snapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("snapshot: open file: %w", err)
	}
	defer f.Close()

	var snap Snapshot
	if err := json.NewDecoder(f).Decode(&snap); err != nil {
		return nil, fmt.Errorf("snapshot: decode: %w", err)
	}
	return &snap, nil
}
