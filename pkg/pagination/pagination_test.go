package pagination_test

import (
	"testing"

	"github.com/ravenpair/ravenpair/pkg/pagination"
)

func TestNewDefaults(t *testing.T) {
	p := pagination.New(0, 0)
	if p.Limit != pagination.DefaultLimit {
		t.Errorf("expected default limit %d, got %d", pagination.DefaultLimit, p.Limit)
	}
	if p.Offset != 0 {
		t.Errorf("expected offset 0, got %d", p.Offset)
	}
}

func TestNewCapsLimit(t *testing.T) {
	p := pagination.New(999, 0)
	if p.Limit != pagination.MaxLimit {
		t.Errorf("expected limit capped at %d, got %d", pagination.MaxLimit, p.Limit)
	}
}

func TestNewNegativeOffsetBecomesZero(t *testing.T) {
	p := pagination.New(10, -5)
	if p.Offset != 0 {
		t.Errorf("expected offset 0, got %d", p.Offset)
	}
}

func TestNewPreservesValidValues(t *testing.T) {
	p := pagination.New(25, 50)
	if p.Limit != 25 {
		t.Errorf("expected limit 25, got %d", p.Limit)
	}
	if p.Offset != 50 {
		t.Errorf("expected offset 50, got %d", p.Offset)
	}
}
