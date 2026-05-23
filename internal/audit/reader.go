package audit

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
)

// Filter defines optional criteria for reading audit entries.
type Filter struct {
	Actor     string
	Namespace string
	Action    Action
}

// ReadEntries reads newline-delimited JSON entries from r, applying an optional filter.
// Returns all matching entries or an error if parsing fails.
func ReadEntries(r io.Reader, f *Filter) ([]Entry, error) {
	var entries []Entry
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var entry Entry
		if err := json.Unmarshal(line, &entry); err != nil {
			return nil, fmt.Errorf("audit: failed to parse entry: %w", err)
		}

		if f != nil && !matchesFilter(entry, f) {
			continue
		}
		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("audit: scanner error: %w", err)
	}
	return entries, nil
}

func matchesFilter(e Entry, f *Filter) bool {
	if f.Actor != "" && e.Actor != f.Actor {
		return false
	}
	if f.Namespace != "" && e.Namespace != f.Namespace {
		return false
	}
	if f.Action != "" && e.Action != f.Action {
		return false
	}
	return true
}
