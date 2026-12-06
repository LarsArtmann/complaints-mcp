// Package domaintest holds helpers that compare domain values in the tests
// of other packages.
package domaintest

import (
	"testing"
	"time"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

// AssertComplaint fails the test unless got and want describe the same stored
// complaint. Timestamps are compared by instant, so a round trip through a
// storage layer passes whatever time zone representation it leaves behind.
func AssertComplaint(t *testing.T, got, want domain.Complaint) {
	t.Helper()

	assertEqual(t, "id", got.ID.String(), want.ID.String())
	assertEqual(t, "project", got.Project.String(), want.Project.String())
	assertEqual(t, "agent", got.Agent.String(), want.Agent.String())
	assertEqual(t, "task", got.Task, want.Task)
	assertEqual(t, "problem", got.Problem, want.Problem)
	assertEqual(t, "detail", got.Detail, want.Detail)
	assertEqual(t, "suggestion", got.Suggestion, want.Suggestion)
	assertEqual(t, "source", got.Source, want.Source)
	assertEqual(t, "severity", got.Severity, want.Severity)
	assertEqual(t, "status", got.Status, want.Status)
	assertEqual(t, "occurrences", got.Occurrences, want.Occurrences)
	assertEqual(t, "resolvedBy", got.ResolvedBy, want.ResolvedBy)
	assertEqual(t, "resolution", got.Resolution, want.Resolution)

	assertTime(t, "createdAt", got.CreatedAt, want.CreatedAt)
	assertTime(t, "updatedAt", got.UpdatedAt, want.UpdatedAt)
	assertOptionalTime(t, "resolvedAt", got.ResolvedAt, want.ResolvedAt)
}

func assertEqual[T comparable](t *testing.T, field string, got, want T) {
	t.Helper()

	if got != want {
		t.Fatalf("%s: got %v, want %v", field, got, want)
	}
}

func assertTime(t *testing.T, field string, got, want time.Time) {
	t.Helper()

	if !got.Equal(want) {
		t.Fatalf("%s: got %v, want %v", field, got, want)
	}
}

func assertOptionalTime(t *testing.T, field string, got, want *time.Time) {
	t.Helper()

	switch {
	case want == nil && got != nil:
		t.Fatalf("%s: got %v, want nil", field, got)
	case want != nil && got == nil:
		t.Fatalf("%s: got nil, want %v", field, want)
	case want != nil && !got.Equal(*want):
		t.Fatalf("%s: got %v, want %v", field, got, want)
	}
}
