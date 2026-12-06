package domaintest

import (
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

const (
	firstUUID  = "0190f0aa-7c2b-7cc0-8f3a-2b1d5e6c9a10"
	secondUUID = "0190f0bb-7c2b-7cc0-8f3a-2b1d5e6c9a11"
)

func TestAssertComplaintPassesForEqualComplaints(t *testing.T) {
	t.Parallel()

	want := fullComplaint(t)

	AssertComplaint(t, want, want)
}

func TestComplaintDifferences(t *testing.T) {
	t.Parallel()

	later := closedAt().Add(time.Hour)

	otherID := must[domain.ComplaintID](t)(domain.ParseComplaintID(secondUUID))
	otherProject := must[domain.Project](t)(domain.ParseProject("other/repo"))
	otherAgent := must[domain.Agent](t)(domain.ParseAgent("claude-code"))

	tests := []struct {
		name   string
		field  string
		change func(complaint *domain.Complaint)
	}{
		{name: "id", field: "id", change: func(c *domain.Complaint) { c.ID = otherID }},
		{name: "project", field: "project", change: func(c *domain.Complaint) { c.Project = otherProject }},
		{name: "agent", field: "agent", change: func(c *domain.Complaint) { c.Agent = otherAgent }},
		{name: "task", field: "task", change: func(c *domain.Complaint) { c.Task = "other task" }},
		{name: "problem", field: "problem", change: func(c *domain.Complaint) { c.Problem = "other problem" }},
		{name: "detail", field: "detail", change: func(c *domain.Complaint) { c.Detail = "other detail" }},
		{name: "suggestion", field: "suggestion", change: func(c *domain.Complaint) { c.Suggestion = "other" }},
		{name: "source", field: "source", change: func(c *domain.Complaint) { c.Source = "CONTRIBUTING.md" }},
		{name: "severity", field: "severity", change: func(c *domain.Complaint) { c.Severity = domain.SeverityLow }},
		{name: "status", field: "status", change: func(c *domain.Complaint) { c.Status = domain.StatusRejected }},
		{name: "occurrences", field: "occurrences", change: func(c *domain.Complaint) { c.Occurrences = 3 }},
		{name: "resolvedBy", field: "resolvedBy", change: func(c *domain.Complaint) { c.ResolvedBy = "alice" }},
		{name: "resolution", field: "resolution", change: func(c *domain.Complaint) { c.Resolution = "wont do" }},
		{name: "createdAt", field: "createdAt", change: func(c *domain.Complaint) { c.CreatedAt = later }},
		{name: "updatedAt", field: "updatedAt", change: func(c *domain.Complaint) { c.UpdatedAt = later }},
		{name: "resolvedAt instant", field: "resolvedAt", change: func(c *domain.Complaint) {
			c.ResolvedAt = &later
		}},
		{name: "resolvedAt missing", field: "resolvedAt", change: func(c *domain.Complaint) { c.ResolvedAt = nil }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			want := fullComplaint(t)
			got := want
			tt.change(&got)

			found := complaintDifferences(got, want)
			if len(found) != 1 || !strings.HasPrefix(found[0], tt.field+":") {
				t.Fatalf("complaintDifferences() = %q, want one entry for %s", found, tt.field)
			}
		})
	}
}

func TestComplaintDifferencesReportsAnUnexpectedResolvedAt(t *testing.T) {
	t.Parallel()

	want := fullComplaint(t)
	want.ResolvedAt = nil
	got := want
	later := closedAt()
	got.ResolvedAt = &later

	found := complaintDifferences(got, want)
	if len(found) != 1 || !strings.HasPrefix(found[0], "resolvedAt: got ") {
		t.Fatalf("complaintDifferences() = %q, want one entry for resolvedAt", found)
	}
}

func TestComplaintDifferencesComparesInstants(t *testing.T) {
	t.Parallel()

	want := fullComplaint(t)
	got := want
	got.CreatedAt = got.CreatedAt.In(time.FixedZone("UTC+1", 3600))

	resolved := *got.ResolvedAt
	resolved = resolved.In(time.FixedZone("UTC-5", -5*3600))
	got.ResolvedAt = &resolved

	if found := complaintDifferences(got, want); len(found) != 0 {
		t.Fatalf("complaintDifferences() = %q, want none for the same instants", found)
	}
}

func closedAt() time.Time {
	return time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
}

func fullComplaint(t *testing.T) domain.Complaint {
	t.Helper()

	resolvedAt := closedAt()

	return domain.Complaint{
		ID:          must[domain.ComplaintID](t)(domain.ParseComplaintID(firstUUID)),
		Project:     must[domain.Project](t)(domain.ParseProject("owner/repo")),
		Agent:       must[domain.Agent](t)(domain.ParseAgent("crush")),
		Task:        "write the release notes",
		Problem:     "the changelog is missing",
		Detail:      "section 2 of the changelog",
		Suggestion:  "link the changelog",
		Source:      "README.md",
		Severity:    domain.SeverityHigh,
		Status:      domain.StatusResolved,
		Occurrences: 2,
		CreatedAt:   resolvedAt.Add(-time.Hour),
		UpdatedAt:   resolvedAt,
		ResolvedAt:  &resolvedAt,
		ResolvedBy:  "lars",
		Resolution:  "fixed the docs",
	}
}

func must[T any](t *testing.T) func(value T, err error) T {
	t.Helper()

	return func(value T, err error) T {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		return value
	}
}
