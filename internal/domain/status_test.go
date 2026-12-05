package domain_test

import (
	"errors"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

func TestParseStatus(t *testing.T) {
	t.Parallel()

	t.Run("trims and uppercases valid input", func(t *testing.T) {
		t.Parallel()

		status, err := domain.ParseStatus(" RESOLVED ")
		if err != nil {
			t.Fatalf("ParseStatus() error = %v", err)
		}

		if status != domain.StatusResolved {
			t.Fatalf("ParseStatus() = %q, want %q", status, domain.StatusResolved)
		}
	})

	tests := []struct {
		name  string
		raw   string
		field string
	}{
		{name: "empty input is rejected", raw: "", field: "status"},
		{name: "unknown status is rejected", raw: "done", field: "status"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := domain.ParseStatus(tc.raw)

			valErr, ok := errors.AsType[*domain.ValidationError](err)
			if !ok {
				t.Fatalf("ParseStatus(%q) error = %T, want *domain.ValidationError", tc.raw, err)
			}

			if valErr.Field != tc.field {
				t.Fatalf("Field = %q, want %q", valErr.Field, tc.field)
			}
		})
	}
}

func TestStatuses(t *testing.T) {
	t.Parallel()

	statuses := domain.Statuses()
	want := []domain.Status{domain.StatusOpen, domain.StatusResolved, domain.StatusRejected}

	if len(statuses) != len(want) {
		t.Fatalf("Statuses() length = %d, want %d", len(statuses), len(want))
	}

	for i, status := range statuses {
		if status != want[i] {
			t.Fatalf("Statuses()[%d] = %q, want %q", i, status, want[i])
		}
	}
}

func TestStatusIsOpen(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status domain.Status
		want   bool
	}{
		{name: "open is open", status: domain.StatusOpen, want: true},
		{name: "resolved is not open", status: domain.StatusResolved, want: false},
		{name: "rejected is not open", status: domain.StatusRejected, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.status.IsOpen(); got != tc.want {
				t.Fatalf("IsOpen() = %t, want %t", got, tc.want)
			}
		})
	}
}
