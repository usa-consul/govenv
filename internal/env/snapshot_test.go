package env

import (
	"os"
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := NewStore()
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	return s
}

func TestTakeAndLoadSnapshot(t *testing.T) {
	s := newTestStore(t)
	ns := "snap-ns"

	_ = s.Set(ns, "KEY_A", "alpha")
	_ = s.Set(ns, "KEY_B", "beta")

	snap, err := TakeSnapshot(s, ns)
	if err != nil {
		t.Fatalf("TakeSnapshot: %v", err)
	}
	if len(snap.Vars) != 2 {
		t.Fatalf("expected 2 vars, got %d", len(snap.Vars))
	}

	tmpFile := filepath.Join(t.TempDir(), "snap.json")
	if err := SaveSnapshot(snap, tmpFile); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}

	loaded, err := LoadSnapshot(tmpFile)
	if err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	if loaded.Namespace != ns {
		t.Errorf("namespace: got %q, want %q", loaded.Namespace, ns)
	}
	if loaded.Vars["KEY_A"] != "alpha" {
		t.Errorf("KEY_A: got %q, want %q", loaded.Vars["KEY_A"], "alpha")
	}
}

func TestLoadSnapshotMissingFile(t *testing.T) {
	_, err := LoadSnapshot("/nonexistent/path/snap.json")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestRestoreSnapshotOverwrite(t *testing.T) {
	s := newTestStore(t)
	ns := "restore-ns"
	_ = s.Set(ns, "KEY_X", "old")

	snap := &Snapshot{
		Namespace: ns,
		Vars:      map[string]string{"KEY_X": "new", "KEY_Y": "added"},
	}

	res, err := RestoreSnapshot(s, snap, RestoreOptions{Overwrite: true})
	if err != nil {
		t.Fatalf("RestoreSnapshot: %v", err)
	}
	if len(res.Restored) != 2 {
		t.Errorf("restored: got %d, want 2", len(res.Restored))
	}
	val, _ := s.Get(ns, "KEY_X")
	if val != "new" {
		t.Errorf("KEY_X: got %q, want %q", val, "new")
	}
}

func TestRestoreSnapshotNoOverwrite(t *testing.T) {
	s := newTestStore(t)
	ns := "restore-skip-ns"
	_ = s.Set(ns, "KEY_EXIST", "keep")

	snap := &Snapshot{
		Namespace: ns,
		Vars:      map[string]string{"KEY_EXIST": "overwritten", "KEY_NEW": "yes"},
	}

	res, err := RestoreSnapshot(s, snap, RestoreOptions{Overwrite: false})
	if err != nil {
		t.Fatalf("RestoreSnapshot: %v", err)
	}
	if len(res.Skipped) != 1 {
		t.Errorf("skipped: got %d, want 1", len(res.Skipped))
	}
	val, _ := s.Get(ns, "KEY_EXIST")
	if val != "keep" {
		t.Errorf("KEY_EXIST should not be overwritten, got %q", val)
	}
}

func TestRestoreSnapshotNil(t *testing.T) {
	s := newTestStore(t)
	_, err := RestoreSnapshot(s, nil, RestoreOptions{})
	if err == nil {
		t.Fatal("expected error for nil snapshot")
	}
}

func init() {
	// Ensure os is imported (used indirectly via TempDir).
	_ = os.Getenv
}
