package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larsartmann/complaints-mcp/internal/domain"
	brandid "github.com/larsartmann/go-branded-id"
)

func TestNewComplaintID(t *testing.T) {
	t.Parallel()

	first, err := domain.NewComplaintID()
	if err != nil {
		t.Fatalf("NewComplaintID() error = %v", err)
	}

	if first.String() == "" {
		t.Fatal("String() is empty, want a non-zero identifier")
	}

	time.Sleep(2 * time.Millisecond)

	second, err := domain.NewComplaintID()
	if err != nil {
		t.Fatalf("NewComplaintID() error = %v", err)
	}

	if second.String() <= first.String() {
		t.Fatalf("second id %q is not lexically greater than first id %q", second.String(), first.String())
	}

	parsed, err := uuid.Parse(first.String())
	if err != nil {
		t.Fatalf("uuid.Parse(%q) error = %v", first.String(), err)
	}

	if parsed.Version() != 7 {
		t.Fatalf("uuid version = %d, want 7", parsed.Version())
	}
}

func TestParseComplaintID(t *testing.T) {
	t.Parallel()

	t.Run("round trips a canonical identifier", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewComplaintID()
		if err != nil {
			t.Fatalf("NewComplaintID() error = %v", err)
		}

		parsed, err := domain.ParseComplaintID(id.String())
		if err != nil {
			t.Fatalf("ParseComplaintID(%q) error = %v", id.String(), err)
		}

		if parsed != id {
			t.Fatalf("ParseComplaintID() = %q, want %q", parsed.String(), id.String())
		}
	})

	tests := []struct {
		name string
		raw  string
	}{
		{name: "non uuid input is rejected", raw: "not-a-uuid"},
		{name: "upper cased uuid is rejected", raw: "0190F0AA-7C2-7CC0-8F3A-2B1D5E6C9A10"},
		{name: "nil uuid is rejected", raw: "00000000-0000-0000-0000-000000000000"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := domain.ParseComplaintID(tc.raw)

			valErr, ok := errors.AsType[*domain.ValidationError](err)
			if !ok {
				t.Fatalf("ParseComplaintID(%q) error = %T, want *domain.ValidationError", tc.raw, err)
			}

			if valErr.Field != "complaint id" {
				t.Fatalf("Field = %q, want %q", valErr.Field, "complaint id")
			}
		})
	}
}

func TestForeignComplaintID(t *testing.T) {
	t.Parallel()

	foreign := brandid.NewID[domain.ComplaintBrand]("x")
	if foreign.String() == "" {
		t.Fatal("brandid.NewID produced an empty identifier")
	}
}
