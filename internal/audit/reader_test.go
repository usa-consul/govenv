package audit_test

import (
	"strings"
	"testing"

	"github.com/yourorg/govenv/internal/audit"
)

func TestReadEntriesNoFilter(t *testing.T) {
	raw := `{"timestamp":"2024-01-15T10:00:00Z","action":"SET","key":"API_KEY","actor":"ci-bot","namespace":"prod","success":true}
{"timestamp":"2024-01-15T10:01:00Z","action":"GET","key":"API_KEY","actor":"deploy","namespace":"prod","success":true}
`
	entries, err := audit.ReadEntries(strings.NewReader(raw), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Errorf("expected 2 entries, got %d", len(entries))
	}
}

func TestReadEntriesFilterByNamespaceAndAction(t *testing.T) {
	raw := `{"timestamp":"2024-01-15T10:00:00Z","action":"SET","key":"X","actor":"alice","namespace":"prod","success":true}
{"timestamp":"2024-01-15T10:01:00Z","action":"DELETE","key":"Y","actor":"alice","namespace":"staging","success":true}
{"timestamp":"2024-01-15T10:02:00Z","action":"SET","key":"Z","actor":"bob","namespace":"prod","success":false}
`
	filter := &audit.Filter{Namespace: "prod", Action: audit.ActionSet}
	entries, err := audit.ReadEntries(strings.NewReader(raw), filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Errorf("expected 2 entries, got %d", len(entries))
	}
}

func TestReadEntriesInvalidJSON(t *testing.T) {
	raw := `not valid json\n`
	_, err := audit.ReadEntries(strings.NewReader(raw), nil)
	if err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}
