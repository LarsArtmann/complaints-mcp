package domain_test

import (
	"errors"
	"slices"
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

func TestClosingStatuses(t *testing.T) {
	t.Parallel()

	closing := domain.ClosingStatuses()
	want := []domain.Status{domain.StatusResolved, domain.StatusRejected}

	if !slices.Equal(closing, want) {
		t.Fatalf("ClosingStatuses() = %q, want %q", closing, want)
	}
}

func TestStatusIsClosing(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status domain.Status
		want   bool
	}{
		{name: "open is not a decision", status: domain.StatusOpen, want: false},
		{name: "resolved closes", status: domain.StatusResolved, want: true},
		{name: "rejected closes", status: domain.StatusRejected, want: true},
		{name: "unknown does not close", status: domain.Status("done"), want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.status.IsClosing(); got != tc.want {
				t.Fatalf("IsClosing() = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestParseClosingStatus(t *testing.T) {
	t.Parallel()

	t.Run("accepts a closing state", func(t *testing.T) {
		t.Parallel()

		status, err := domain.ParseClosingStatus(" rejected ")
		if err != nil {
			t.Fatalf("ParseClosingStatus() error = %v", err)
		}

		if status != domain.StatusRejected {
			t.Fatalf("ParseClosingStatus() = %q, want %q", status, domain.StatusRejected)
		}
	})

	t.Run("open names the accepted states", func(t *testing.T) {
		t.Parallel()

		_, err := domain.ParseClosingStatus("open")

		valErr, ok := errors.AsType[*domain.ValidationError](err)
		if !ok {
			t.Fatalf("ParseClosingStatus() error = %T, want *domain.ValidationError", err)
		}

		want := `invalid status "open": must be one of: resolved, rejected`
		if valErr.Error() != want {
			t.Fatalf("Error() = %q, want %q", valErr.Error(), want)
		}
	})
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
