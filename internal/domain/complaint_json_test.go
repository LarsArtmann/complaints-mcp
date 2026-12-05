package domain_test

import (
	json "encoding/json/v2"
	"testing"
	"time"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

func TestNormalizeText(t *testing.T) {
	t.Parallel()

	if got := domain.NormalizeText("  A   b\nC "); got != "a b c" {
		t.Fatalf("NormalizeText() = %q, want %q", got, "a b c")
	}
}

func assertRoundTripScalars(t *testing.T, decoded, want domain.Complaint) {
	t.Helper()

	if decoded.ID != want.ID {
		t.Fatalf("ID = %q, want %q", decoded.ID, want.ID)
	}

	if decoded.Project != want.Project {
		t.Fatalf("Project = %q, want %q", decoded.Project, want.Project)
	}

	if decoded.Agent != want.Agent {
		t.Fatalf("Agent = %q, want %q", decoded.Agent, want.Agent)
	}

	if decoded.Task != want.Task {
		t.Fatalf("Task = %q, want %q", decoded.Task, want.Task)
	}

	if decoded.Problem != want.Problem {
		t.Fatalf("Problem = %q, want %q", decoded.Problem, want.Problem)
	}

	if decoded.Severity != want.Severity {
		t.Fatalf("Severity = %q, want %q", decoded.Severity, want.Severity)
	}

	if decoded.Status != want.Status {
		t.Fatalf("Status = %q, want %q", decoded.Status, want.Status)
	}

	if decoded.Occurrences != want.Occurrences {
		t.Fatalf("Occurrences = %d, want %d", decoded.Occurrences, want.Occurrences)
	}

	if decoded.Resolution != want.Resolution {
		t.Fatalf("Resolution = %q, want %q", decoded.Resolution, want.Resolution)
	}

	if decoded.ResolvedBy != want.ResolvedBy {
		t.Fatalf("ResolvedBy = %q, want %q", decoded.ResolvedBy, want.ResolvedBy)
	}
}

func assertRoundTripTimestamps(t *testing.T, decoded, want domain.Complaint) {
	t.Helper()

	if !decoded.CreatedAt.Equal(want.CreatedAt) {
		t.Fatalf("CreatedAt = %v, want %v", decoded.CreatedAt, want.CreatedAt)
	}

	if !decoded.UpdatedAt.Equal(want.UpdatedAt) {
		t.Fatalf("UpdatedAt = %v, want %v", decoded.UpdatedAt, want.UpdatedAt)
	}

	if decoded.ResolvedAt == nil || !decoded.ResolvedAt.Equal(*want.ResolvedAt) {
		t.Fatalf("ResolvedAt = %v, want %v", decoded.ResolvedAt, want.ResolvedAt)
	}
}

func TestComplaintJSONRoundTrip(t *testing.T) {
	t.Parallel()

	now := time.Now()
	complaint := openComplaint(t, validDraft(t), now)
	at := now.Add(time.Hour)

	if err := complaint.Resolve(domain.StatusResolved, "fixed docs", "lars", at); err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	data, err := json.Marshal(complaint)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var decoded domain.Complaint
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	assertRoundTripScalars(t, decoded, complaint)
	assertRoundTripTimestamps(t, decoded, complaint)
}

func TestComplaintJSONTriageKeys(t *testing.T) {
	t.Parallel()

	now := time.Now()
	complaint := openComplaint(t, validDraft(t), now)

	if err := complaint.Resolve(domain.StatusResolved, "fixed docs", "lars", now.Add(time.Hour)); err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	data, err := json.Marshal(complaint)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	for _, key := range []string{"createdAt", "updatedAt", "resolvedAt", "resolvedBy"} {
		if _, ok := fields[key]; !ok {
			t.Fatalf("key %q is missing, want it present in %v", key, fields)
		}
	}
}

func TestComplaintJSONOmitsOptionalKeys(t *testing.T) {
	t.Parallel()

	open := openComplaint(t, validDraft(t), time.Now())

	data, err := json.Marshal(open)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	for _, key := range []string{"detail", "suggestion", "source", "resolvedAt", "resolvedBy", "resolution"} {
		if _, ok := fields[key]; ok {
			t.Fatalf("key %q is present, want it omitted in %v", key, fields)
		}
	}
}
