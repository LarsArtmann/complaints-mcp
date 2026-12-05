package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

func TestResolve(t *testing.T) {
	t.Parallel()

	now := time.Now()
	complaint := openComplaint(t, validDraft(t), now)
	at := now.Add(time.Hour)

	err := complaint.Resolve(domain.StatusResolved, " fixed docs ", " lars ", at)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if complaint.Status != domain.StatusResolved {
		t.Fatalf("Status = %q, want %q", complaint.Status, domain.StatusResolved)
	}

	if complaint.IsOpen() {
		t.Fatal("IsOpen() = true, want false")
	}

	if complaint.ResolvedAt == nil || !complaint.ResolvedAt.Equal(at) {
		t.Fatalf("ResolvedAt = %v, want %v", complaint.ResolvedAt, at)
	}

	if complaint.UpdatedAt != at {
		t.Fatalf("UpdatedAt = %v, want %v", complaint.UpdatedAt, at)
	}

	if complaint.Resolution != "fixed docs" {
		t.Fatalf("Resolution = %q, want %q", complaint.Resolution, "fixed docs")
	}

	if complaint.ResolvedBy != "lars" {
		t.Fatalf("ResolvedBy = %q, want %q", complaint.ResolvedBy, "lars")
	}
}

func TestResolveErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status domain.Status
		note   string
		by     string
		field  string
	}{
		{
			name:   "open target status is rejected",
			status: domain.StatusOpen,
			note:   "note",
			by:     "lars",
			field:  "status",
		},
		{
			name:   "unknown target status is rejected",
			status: domain.Status("bogus"),
			note:   "note",
			by:     "lars",
			field:  "status",
		},
		{
			name:   "note beyond 1000 runes is rejected",
			status: domain.StatusResolved,
			note:   strings.Repeat("n", 1001),
			by:     "lars",
			field:  "note",
		},
		{
			name:   "empty decider is rejected",
			status: domain.StatusResolved,
			note:   "note",
			by:     "",
			field:  "resolvedBy",
		},
		{
			name:   "decider beyond 100 runes is rejected",
			status: domain.StatusResolved,
			note:   "note",
			by:     strings.Repeat("l", 101),
			field:  "resolvedBy",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			complaint := openComplaint(t, validDraft(t), time.Now())

			err := complaint.Resolve(tc.status, tc.note, tc.by, time.Now())

			valErr, ok := errors.AsType[*domain.ValidationError](err)
			if !ok {
				t.Fatalf("Resolve() error = %T, want *domain.ValidationError", err)
			}

			if valErr.Field != tc.field {
				t.Fatalf("Field = %q, want %q", valErr.Field, tc.field)
			}
		})
	}

	t.Run("resolving twice reports not open", func(t *testing.T) {
		t.Parallel()

		complaint := openComplaint(t, validDraft(t), time.Now())

		if err := complaint.Resolve(domain.StatusResolved, "note", "lars", time.Now()); err != nil {
			t.Fatalf("first Resolve() error = %v", err)
		}

		id := complaint.ID

		err := complaint.Resolve(domain.StatusRejected, "note", "lars", time.Now())

		notOpenErr, ok := errors.AsType[*domain.NotOpenError](err)
		if !ok {
			t.Fatalf("second Resolve() error = %T, want *domain.NotOpenError", err)
		}

		if !strings.Contains(notOpenErr.Error(), id.String()) {
			t.Fatalf("Error() = %q, want it to contain the id %q", notOpenErr.Error(), id.String())
		}

		if !strings.Contains(notOpenErr.Error(), "resolved") {
			t.Fatalf("Error() = %q, want it to contain \"resolved\"", notOpenErr.Error())
		}
	})
}
