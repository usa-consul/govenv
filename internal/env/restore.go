package env

import "fmt"

// RestoreResult summarises the outcome of a snapshot restore operation.
type RestoreResult struct {
	Restored []string
	Skipped  []string
	Errors   []string
}

// RestoreOptions controls the behaviour of RestoreSnapshot.
type RestoreOptions struct {
	// Overwrite existing keys when true; skip them when false.
	Overwrite bool
}

// RestoreSnapshot applies all variables from snap into the store.
// It returns a RestoreResult describing what happened to each key.
func RestoreSnapshot(s *Store, snap *Snapshot, opts RestoreOptions) (*RestoreResult, error) {
	if snap == nil {
		return nil, fmt.Errorf("restore: snapshot must not be nil")
	}

	result := &RestoreResult{}

	for k, v := range snap.Vars {
		if !opts.Overwrite {
			_, err := s.Get(snap.Namespace, k)
			if err == nil {
				// Key already exists and overwrite is disabled.
				result.Skipped = append(result.Skipped, k)
				continue
			}
		}

		if err := s.Set(snap.Namespace, k, v); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", k, err))
			continue
		}
		result.Restored = append(result.Restored, k)
	}

	return result, nil
}
