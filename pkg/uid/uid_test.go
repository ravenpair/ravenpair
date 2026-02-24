package uid_test

import (
	"strings"
	"testing"

	"github.com/ravenpair/ravenpair/pkg/uid"
)

func TestNewReturnsNonEmpty(t *testing.T) {
	id := uid.New()
	if id == "" {
		t.Fatal("expected non-empty uid")
	}
}

func TestNewReturnsUUIDFormat(t *testing.T) {
	id := uid.New()
	parts := strings.Split(id, "-")
	if len(parts) != 5 {
		t.Errorf("expected UUID format with 5 parts, got %d: %s", len(parts), id)
	}
}

func TestNewReturnsUniqueValues(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := uid.New()
		if seen[id] {
			t.Fatalf("duplicate uid generated: %s", id)
		}
		seen[id] = true
	}
}

func TestNewIsTimeOrdered(t *testing.T) {
	// UUID v7 is time-ordered: lexicographic order == chronological order
	ids := make([]string, 10)
	for i := range ids {
		ids[i] = uid.New()
	}
	for i := 1; i < len(ids); i++ {
		if ids[i] < ids[i-1] {
			t.Errorf("uid[%d] %s < uid[%d] %s: not time-ordered", i, ids[i], i-1, ids[i-1])
		}
	}
}
