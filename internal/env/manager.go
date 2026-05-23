package env

import (
	"fmt"

	"github.com/example/govenv/internal/audit"
)

// Manager wraps a Store and emits audit log entries on every mutation.
type Manager struct {
	store  *Store
	logger *audit.Logger
	actor  string
}

// NewManager creates a Manager backed by the given store and audit logger.
// actor identifies the user or service performing operations.
func NewManager(store *Store, logger *audit.Logger, actor string) *Manager {
	return &Manager{store: store, logger: logger, actor: actor}
}

// Set stores a variable and logs the action.
func (m *Manager) Set(namespace, key, value string) error {
	m.store.Set(namespace, key, value)
	entry := audit.NewEntry(m.actor, "set", namespace, fmt.Sprintf("key=%s", key))
	return m.logger.Write(entry)
}

// Get retrieves a variable and logs the read action.
func (m *Manager) Get(namespace, key string) (string, error) {
	v, err := m.store.Get(namespace, key)
	if err != nil {
		return "", err
	}
	entry := audit.NewEntry(m.actor, "get", namespace, fmt.Sprintf("key=%s", key))
	if logErr := m.logger.Write(entry); logErr != nil {
		return v, logErr
	}
	return v, nil
}

// Delete removes a variable and logs the action.
func (m *Manager) Delete(namespace, key string) error {
	if err := m.store.Delete(namespace, key); err != nil {
		return err
	}
	entry := audit.NewEntry(m.actor, "delete", namespace, fmt.Sprintf("key=%s", key))
	return m.logger.Write(entry)
}
