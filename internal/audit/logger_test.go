package audit_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/yourorg/govenv/internal/audit"
)

func TestLoggerWritesJSONEntry(t *testing.T) {
	var buf bytes.Buffer
	logger := audit.NewLogger(&buf)

	err := logger.LogAction(audit.ActionSet, "DB_PASSWORD", "alice", "production", true, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	line := strings.TrimSpace(buf.String())
	var entry audit.Entry
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		t.Fatalf("failed to parse log output: %v", err)
	}

	if entry.Action != audit.ActionSet {
		t.Errorf("expected action SET, got %s", entry.Action)
	}
	if entry.Key != "DB_PASSWORD" {
		t.Errorf("expected key DB_PASSWORD, got %s", entry.Key)
	}
	if entry.Actor != "alice" {
		t.Errorf("expected actor alice, got %s", entry.Actor)
	}
	if !entry.Success {
		t.Error("expected success to be true")
	}
	if entry.Timestamp.IsZero() {
		t.Error("expected non-zero timestamp")
	}
}

func TestReadEntriesWithFilter(t *testing.T) {
	var buf bytes.Buffer
	logger := audit.NewLogger(&buf)

	_ = logger.LogAction(audit.ActionSet, "KEY1", "alice", "staging", true, "")
	_ = logger.LogAction(audit.ActionGet, "KEY2", "bob", "production", true, "")
	_ = logger.LogAction(audit.ActionDelete, "KEY3", "alice", "production", false, "not found")

	entries, err := audit.ReadEntries(&buf, &audit.Filter{Actor: "alice"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Errorf("expected 2 entries for alice, got %d", len(entries))
	}
}
