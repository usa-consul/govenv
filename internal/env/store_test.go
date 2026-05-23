package env

import (
	"testing"
)

func TestStoreSetAndGet(t *testing.T) {
	s := NewStore()
	s.Set("prod", "DB_HOST", "localhost")

	v, err := s.Get("prod", "DB_HOST")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if v != "localhost" {
		t.Errorf("expected 'localhost', got %q", v)
	}
}

func TestStoreGetNotFound(t *testing.T) {
	s := NewStore()
	_, err := s.Get("prod", "MISSING")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestStoreDelete(t *testing.T) {
	s := NewStore()
	s.Set("staging", "API_KEY", "secret")

	if err := s.Delete("staging", "API_KEY"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, err := s.Get("staging", "API_KEY")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestStoreDeleteNotFound(t *testing.T) {
	s := NewStore()
	err := s.Delete("prod", "GHOST")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestStoreList(t *testing.T) {
	s := NewStore()
	s.Set("dev", "FOO", "bar")
	s.Set("dev", "BAZ", "qux")

	vars := s.List("dev")
	if len(vars) != 2 {
		t.Errorf("expected 2 entries, got %d", len(vars))
	}
	if vars["FOO"] != "bar" {
		t.Errorf("expected FOO=bar, got %q", vars["FOO"])
	}
}

func TestStoreListEmptyNamespace(t *testing.T) {
	s := NewStore()
	vars := s.List("nonexistent")
	if len(vars) != 0 {
		t.Errorf("expected empty map, got %v", vars)
	}
}
