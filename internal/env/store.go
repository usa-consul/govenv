package env

import (
	"errors"
	"sync"
)

// ErrNotFound is returned when a variable is not found in the store.
var ErrNotFound = errors.New("env: variable not found")

// Store holds environment variables scoped by namespace.
type Store struct {
	mu   sync.RWMutex
	data map[string]map[string]string // namespace -> key -> value
}

// NewStore creates and returns an empty Store.
func NewStore() *Store {
	return &Store{
		data: make(map[string]map[string]string),
	}
}

// Set stores a key-value pair under the given namespace.
func (s *Store) Set(namespace, key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[namespace]; !ok {
		s.data[namespace] = make(map[string]string)
	}
	s.data[namespace][key] = value
}

// Get retrieves a value by namespace and key.
func (s *Store) Get(namespace, key string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ns, ok := s.data[namespace]
	if !ok {
		return "", ErrNotFound
	}
	v, ok := ns[key]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

// Delete removes a key from the given namespace.
// Returns ErrNotFound if the namespace or key does not exist.
func (s *Store) Delete(namespace, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ns, ok := s.data[namespace]
	if !ok {
		return ErrNotFound
	}
	if _, ok := ns[key]; !ok {
		return ErrNotFound
	}
	delete(ns, key)
	return nil
}

// List returns all key-value pairs for a namespace.
func (s *Store) List(namespace string) map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ns, ok := s.data[namespace]
	if !ok {
		return map[string]string{}
	}
	copy := make(map[string]string, len(ns))
	for k, v := range ns {
		copy[k] = v
	}
	return copy
}
