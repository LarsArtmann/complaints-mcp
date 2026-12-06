// Package domaintest holds helpers for the tests of other packages that build
// and compare domain values.
package domaintest

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

// AssertComplaint fails the test unless got and want describe the same stored
// complaint. Timestamps are compared by instant, so a round trip through a
// storage layer passes whatever time zone representation it leaves behind.
func AssertComplaint(t *testing.T, got, want domain.Complaint) {
	t.Helper()

	if found := complaintDifferences(got, want); len(found) > 0 {
		t.Fatalf("%s", strings.Join(found, "; "))
	}
}

// complaintDifferences describes every field in which got and want differ.
func complaintDifferences(got, want domain.Complaint) []string {
	var found differences

	found.value("id", got.ID.String(), want.ID.String())
	found.value("project", got.Project.String(), want.Project.String())
	found.value("agent", got.Agent.String(), want.Agent.String())
	found.value("task", got.Task, want.Task)
	found.value("problem", got.Problem, want.Problem)
	found.value("detail", got.Detail, want.Detail)
	found.value("suggestion", got.Suggestion, want.Suggestion)
	found.value("source", got.Source, want.Source)
	found.value("severity", got.Severity, want.Severity)
	found.value("status", got.Status, want.Status)
	found.value("occurrences", got.Occurrences, want.Occurrences)
	found.value("resolvedBy", got.ResolvedBy, want.ResolvedBy)
	found.value("resolution", got.Resolution, want.Resolution)
	found.time("createdAt", got.CreatedAt, want.CreatedAt)
	found.time("updatedAt", got.UpdatedAt, want.UpdatedAt)
	found.optionalTime("resolvedAt", got.ResolvedAt, want.ResolvedAt)

	return found
}

// differences collects the fields in which two values differ.
type differences []string

func (d *differences) value(field string, got, want any) {
	if got != want {
		*d = append(*d, fmt.Sprintf("%s: got %v, want %v", field, got, want))
	}
}

func (d *differences) time(field string, got, want time.Time) {
	if !got.Equal(want) {
		*d = append(*d, fmt.Sprintf("%s: got %v, want %v", field, got, want))
	}
}

func (d *differences) optionalTime(field string, got, want *time.Time) {
	switch {
	case want == nil && got != nil:
		*d = append(*d, fmt.Sprintf("%s: got %v, want nil", field, got))
	case want != nil && got == nil:
		*d = append(*d, fmt.Sprintf("%s: got nil, want %v", field, want))
	case want != nil && got != nil && !got.Equal(*want):
		*d = append(*d, fmt.Sprintf("%s: got %v, want %v", field, got, want))
	}
}
