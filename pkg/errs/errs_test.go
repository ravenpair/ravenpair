package errs_test

import (
	"errors"
	"testing"

	"github.com/ravenpair/ravenpair/pkg/errs"
)

func TestErrorKinds(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		checkFn func(error) bool
		want    bool
	}{
		{"NotFound is NotFound", errs.NotFound("thing not found"), errs.IsNotFound, true},
		{"Conflict is Conflict", errs.Conflict("already exists"), errs.IsConflict, true},
		{"Validation is Validation", errs.Validation("bad input"), errs.IsValidation, true},
		{"NotFound is not Conflict", errs.NotFound("x"), errs.IsConflict, false},
		{"plain error is not NotFound", errors.New("plain"), errs.IsNotFound, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.checkFn(tt.err); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestErrorMessage(t *testing.T) {
	err := errs.NotFound("workspace not found")
	if err.Error() != "workspace not found" {
		t.Errorf("unexpected message: %s", err.Error())
	}
}

func TestInternalErrorWraps(t *testing.T) {
	cause := errors.New("connection refused")
	err := errs.Internal("db error", cause)

	if !errors.Is(err, cause) {
		t.Error("expected Internal to wrap cause via Unwrap")
	}
	if err.Error() == "" {
		t.Error("expected non-empty error message")
	}
}
