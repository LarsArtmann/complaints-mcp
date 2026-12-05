package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	brandid "github.com/larsartmann/go-branded-id"
)

func validDraft(t *testing.T) domain.Draft {
	t.Helper()

	project, err := domain.ParseProject(" LarsArtmann/complaints-mcp ")
	if err != nil {
		t.Fatalf("ParseProject() error = %v", err)
	}

	agent, err := domain.ParseAgent("crush")
	if err != nil {
		t.Fatalf("ParseAgent() error = %v", err)
	}

	return domain.Draft{
		Project: project,
		Agent:   agent,
		Task:    "  task  ",
		Problem: "readme lacks an example",
	}
}

func newComplaintID(t *testing.T) domain.ComplaintID {
	t.Helper()

	id, err := domain.NewComplaintID()
	if err != nil {
		t.Fatalf("NewComplaintID() error = %v", err)
	}

	return id
}

func openComplaint(t *testing.T, draft domain.Draft, now time.Time) domain.Complaint {
	t.Helper()

	severity := draft.Severity
	if severity.IsZero() {
		severity = domain.DefaultSeverity
	}

	return domain.Complaint{
		ID:          newComplaintID(t),
		Project:     draft.Project,
		Agent:       draft.Agent,
		Task:        draft.Task,
		Problem:     draft.Problem,
		Detail:      draft.Detail,
		Suggestion:  draft.Suggestion,
		Source:      draft.Source,
		Severity:    severity,
		Status:      domain.StatusOpen,
		Occurrences: 1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func TestNewComplaint(t *testing.T) {
	t.Parallel()

	now := time.Now()

	complaint, err := domain.NewComplaint(validDraft(t), now)
	if err != nil {
		t.Fatalf("NewComplaint() error = %v", err)
	}

	if complaint.Status != domain.StatusOpen {
		t.Fatalf("Status = %q, want %q", complaint.Status, domain.StatusOpen)
	}

	if !complaint.IsOpen() {
		t.Fatal("IsOpen() = false, want true")
	}

	if complaint.Occurrences != 1 {
		t.Fatalf("Occurrences = %d, want 1", complaint.Occurrences)
	}

	if complaint.CreatedAt != now {
		t.Fatalf("CreatedAt = %v, want %v", complaint.CreatedAt, now)
	}

	if complaint.UpdatedAt != now {
		t.Fatalf("UpdatedAt = %v, want %v", complaint.UpdatedAt, now)
	}

	if complaint.ResolvedAt != nil {
		t.Fatalf("ResolvedAt = %v, want nil", complaint.ResolvedAt)
	}

	if complaint.Severity != domain.SeverityMedium {
		t.Fatalf("Severity = %q, want %q", complaint.Severity, domain.SeverityMedium)
	}

	if complaint.Task != "task" {
		t.Fatalf("Task = %q, want %q", complaint.Task, "task")
	}
}

func TestNewComplaintErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		mutate       func(*domain.Draft)
		field        string
		wantFragment string
	}{
		{
			name:  "empty task is rejected",
			field: "task",
			mutate: func(d *domain.Draft) {
				d.Task = ""
			},
		},
		{
			name:  "blank problem is rejected",
			field: "problem",
			mutate: func(d *domain.Draft) {
				d.Problem = "   "
			},
		},
		{
			name:  "problem beyond 2000 runes is rejected",
			field: "problem",
			mutate: func(d *domain.Draft) {
				d.Problem = strings.Repeat("p", 2001)
			},
			wantFragment: "2000",
		},
		{
			name:  "detail beyond 2000 runes is rejected",
			field: "detail",
			mutate: func(d *domain.Draft) {
				d.Detail = strings.Repeat("d", 2001)
			},
		},
		{
			name:  "suggestion beyond 2000 runes is rejected",
			field: "suggestion",
			mutate: func(d *domain.Draft) {
				d.Suggestion = strings.Repeat("s", 2001)
			},
		},
		{
			name:  "source beyond 200 runes is rejected",
			field: "source",
			mutate: func(d *domain.Draft) {
				d.Source = strings.Repeat("s", 201)
			},
		},
		{
			name:  "zero project is rejected",
			field: "project",
			mutate: func(d *domain.Draft) {
				d.Project = domain.Project{}
			},
		},
		{
			name:  "zero agent is rejected",
			field: "agent",
			mutate: func(d *domain.Draft) {
				d.Agent = domain.Agent{}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			draft := validDraft(t)
			tc.mutate(&draft)

			complaint, err := domain.NewComplaint(draft, time.Now())
			if complaint != (domain.Complaint{}) {
				t.Fatalf("NewComplaint() = %+v, want the zero complaint", complaint)
			}

			valErr, ok := errors.AsType[*domain.ValidationError](err)
			if !ok {
				t.Fatalf("NewComplaint() error = %T, want *domain.ValidationError", err)
			}

			if valErr.Field != tc.field {
				t.Fatalf("Field = %q, want %q", valErr.Field, tc.field)
			}

			if tc.wantFragment != "" && !strings.Contains(valErr.Error(), tc.wantFragment) {
				t.Fatalf("Error() = %q, want it to contain %q", valErr.Error(), tc.wantFragment)
			}
		})
	}
}

func TestValidateRejectsForeignID(t *testing.T) {
	t.Parallel()

	complaint := openComplaint(t, validDraft(t), time.Now())
	complaint.ID = brandid.NewID[domain.ComplaintBrand]("x")

	err := complaint.Validate()

	valErr, ok := errors.AsType[*domain.ValidationError](err)
	if !ok {
		t.Fatalf("Validate() error = %T, want *domain.ValidationError", err)
	}

	if valErr.Field != "complaint id" {
		t.Fatalf("Field = %q, want %q", valErr.Field, "complaint id")
	}
}

func TestMatchesProblem(t *testing.T) {
	t.Parallel()

	now := time.Now()

	project, err := domain.ParseProject("LarsArtmann/complaints-mcp")
	if err != nil {
		t.Fatalf("ParseProject() error = %v", err)
	}

	agent, err := domain.ParseAgent("crush")
	if err != nil {
		t.Fatalf("ParseAgent() error = %v", err)
	}

	complaint := openComplaint(t, domain.Draft{
		Project: project,
		Agent:   agent,
		Task:    "task",
		Problem: "README   lacks\nan example",
	}, now)

	if !complaint.MatchesProblem("readme lacks an example") {
		t.Fatal("MatchesProblem(\"readme lacks an example\") = false, want true")
	}

	if complaint.MatchesProblem("readme lacks example") {
		t.Fatal("MatchesProblem(\"readme lacks example\") = true, want false")
	}
}

func TestRegisterOccurrence(t *testing.T) {
	t.Parallel()

	now := time.Now()
	complaint := openComplaint(t, validDraft(t), now)
	at := now.Add(time.Minute)

	complaint.RegisterOccurrence(at)

	if complaint.Occurrences != 2 {
		t.Fatalf("Occurrences = %d, want 2", complaint.Occurrences)
	}

	if complaint.UpdatedAt != at {
		t.Fatalf("UpdatedAt = %v, want %v", complaint.UpdatedAt, at)
	}

	if complaint.CreatedAt != now {
		t.Fatalf("CreatedAt = %v, want it unchanged at %v", complaint.CreatedAt, now)
	}
}
