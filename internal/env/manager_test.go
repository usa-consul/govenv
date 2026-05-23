package env

import (
	"os"
	"testing"

	"github.com/example/govenv/internal/audit"
)

func newTestManager(t *testing.T) (*Manager, func()) {
	t.Helper()
	f, err := os.CreateTemp("", "govenv-audit-*.jsonl")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	logger, err := audit.NewLogger(f.Name())
	if err != nil {
		t.Fatalf("failed to create logger: %v", err)
	}
	store := NewStore()
	mgr := NewManager(store, logger, "test-actor")
	cleanup := func() {
		logger.Close()
		os.Remove(f.Name())
	}
	return mgr, cleanup
}

func TestManagerSetAndGet(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	if err := mgr.Set("prod", "PORT", "8080"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	v, err := mgr.Get("prod", "PORT")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if v != "8080" {
		t.Errorf("expected '8080', got %q", v)
	}
}

func TestManagerGetNotFound(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	_, err := mgr.Get("prod", "MISSING")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestManagerDelete(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	_ = mgr.Set("staging", "TOKEN", "abc123")
	if err := mgr.Delete("staging", "TOKEN"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	_, err := mgr.Get("staging", "TOKEN")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}
