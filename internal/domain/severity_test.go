package domain_test

import (
	"errors"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

func TestParseSeverity(t *testing.T) {
	t.Parallel()

	t.Run("trims and lowercases valid input", func(t *testing.T) {
		t.Parallel()

		severity, err := domain.ParseSeverity(" Medium ")
		if err != nil {
			t.Fatalf("ParseSeverity() error = %v", err)
		}

		if severity != domain.SeverityMedium {
			t.Fatalf("ParseSeverity() = %q, want %q", severity, domain.SeverityMedium)
		}
	})

	t.Run("blank input yields default severity", func(t *testing.T) {
		t.Parallel()

		for _, raw := range []string{"", "   "} {
			severity, err := domain.ParseSeverity(raw)
			if err != nil {
				t.Fatalf("ParseSeverity(%q) error = %v", raw, err)
			}

			if severity != domain.DefaultSeverity {
				t.Fatalf("ParseSeverity(%q) = %q, want %q", raw, severity, domain.DefaultSeverity)
			}
		}
	})

	t.Run("default severity is medium", func(t *testing.T) {
		t.Parallel()

		if domain.DefaultSeverity != domain.SeverityMedium {
			t.Fatalf("DefaultSeverity = %q, want %q", domain.DefaultSeverity, domain.SeverityMedium)
		}
	})

	t.Run("unknown severity is rejected", func(t *testing.T) {
		t.Parallel()

		_, err := domain.ParseSeverity("urgent")

		valErr, ok := errors.AsType[*domain.ValidationError](err)
		if !ok {
			t.Fatalf("ParseSeverity() error = %T, want *domain.ValidationError", err)
		}

		if valErr.Field != "severity" {
			t.Fatalf("Field = %q, want %q", valErr.Field, "severity")
		}

		want := `invalid severity "urgent": must be one of: low, medium, high, critical`
		if valErr.Error() != want {
			t.Fatalf("Error() = %q, want %q", valErr.Error(), want)
		}
	})
}

func TestSeverities(t *testing.T) {
	t.Parallel()

	levels := domain.Severities()
	want := []domain.Severity{domain.SeverityLow, domain.SeverityMedium, domain.SeverityHigh, domain.SeverityCritical}

	if len(levels) != len(want) {
		t.Fatalf("Severities() length = %d, want %d", len(levels), len(want))
	}

	for i, level := range levels {
		if level != want[i] {
			t.Fatalf("Severities()[%d] = %q, want %q", i, level, want[i])
		}

		if !level.IsValid() {
			t.Fatalf("Severities()[%d] = %q is not valid", i, level)
		}
	}
}

func TestSeverityIsValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value domain.Severity
		want  bool
	}{
		{name: "empty is invalid", value: domain.Severity(""), want: false},
		{name: "urgent is invalid", value: domain.Severity("urgent"), want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.value.IsValid(); got != tc.want {
				t.Fatalf("IsValid() = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestSeverityIsZero(t *testing.T) {
	t.Parallel()

	t.Run("empty severity is zero", func(t *testing.T) {
		t.Parallel()

		if !domain.Severity("").IsZero() {
			t.Fatal("Severity(\"\").IsZero() = false, want true")
		}
	})

	t.Run("medium severity is not zero", func(t *testing.T) {
		t.Parallel()

		if domain.SeverityMedium.IsZero() {
			t.Fatal("SeverityMedium.IsZero() = true, want false")
		}
	})
}
