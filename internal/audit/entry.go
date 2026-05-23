package audit

import (
	"time"
)

// Action represents the type of operation performed on an environment variable.
type Action string

const (
	ActionSet    Action = "SET"
	ActionGet    Action = "GET"
	ActionDelete Action = "DELETE"
	ActionList   Action = "LIST"
)

// Entry represents a single audit log record.
type Entry struct {
	Timestamp time.Time `json:"timestamp"`
	Action    Action    `json:"action"`
	Key       string    `json:"key,omitempty"`
	Actor     string    `json:"actor"`
	Namespace string    `json:"namespace"`
	Success   bool      `json:"success"`
	Reason    string    `json:"reason,omitempty"`
}

// NewEntry creates a new audit Entry with the current timestamp.
func NewEntry(action Action, key, actor, namespace string, success bool, reason string) Entry {
	return Entry{
		Timestamp: time.Now().UTC(),
		Action:    action,
		Key:       key,
		Actor:     actor,
		Namespace: namespace,
		Success:   success,
		Reason:    reason,
	}
}
