package audit

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

// Logger writes structured audit entries to an underlying writer.
type Logger struct {
	mu     sync.Mutex
	writer io.Writer
}

// NewLogger creates a new Logger that writes JSON-encoded entries to w.
func NewLogger(w io.Writer) *Logger {
	return &Logger{writer: w}
}

// Log encodes the entry as JSON and writes it to the underlying writer.
// Each entry is written as a single newline-delimited JSON record.
func (l *Logger) Log(entry Entry) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("audit: failed to marshal entry: %w", err)
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	_, err = fmt.Fprintf(l.writer, "%s\n", data)
	if err != nil {
		return fmt.Errorf("audit: failed to write entry: %w", err)
	}
	return nil
}

// LogAction is a convenience method to build and log an entry in one call.
func (l *Logger) LogAction(action Action, key, actor, namespace string, success bool, reason string) error {
	return l.Log(NewEntry(action, key, actor, namespace, success, reason))
}
