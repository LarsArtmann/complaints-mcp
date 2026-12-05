package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/repo"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}

	return v
}

func project(raw string) domain.Project {
	return must(domain.ParseProject(raw))
}

func agent(raw string) domain.Agent {
	return must(domain.ParseAgent(raw))
}

func draft(projectRaw, task, problem string, severity domain.Severity) domain.Draft {
	return domain.Draft{
		Project:  project(projectRaw),
		Agent:    agent("crush"),
		Task:     task,
		Problem:  problem,
		Severity: severity,
	}
}

func fullDraft(
	projectRaw, task, problem, detail, suggestion, source string,
	severity domain.Severity,
) domain.Draft {
	result := draft(projectRaw, task, problem, severity)
	result.Detail = detail
	result.Suggestion = suggestion
	result.Source = source

	return result
}

func newService(t *testing.T) *service.Service {
	t.Helper()

	store := must(repo.Open(t.TempDir(), nil))

	return service.New(store)
}

func fileComplaint(t *testing.T, svc *service.Service, d domain.Draft) domain.Complaint {
	t.Helper()

	complaint, folded, err := svc.File(context.Background(), d)
	if err != nil {
		t.Fatalf("file: %v", err)
	}

	if folded {
		t.Fatal("expected a new complaint, not a folded occurrence")
	}

	return complaint
}

func resolveComplaint(t *testing.T, svc *service.Service, id domain.ComplaintID) domain.Complaint {
	t.Helper()

	decision := must(service.ParseDecision("resolved", "fixed the cause", "lars"))

	return must(svc.Resolve(context.Background(), id, decision))
}

func TestFileValidDraft(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := newService(t)
	d := draft("owner/repo", "task", "missing docs", domain.SeverityHigh)

	complaint, folded, err := svc.File(ctx, d)
	if err != nil {
		t.Fatalf("file: %v", err)
	}

	if folded {
		t.Fatal("expected a new complaint, not a folded occurrence")
	}

	if complaint.Status != domain.StatusOpen {
		t.Fatalf("status: got %q, want open", complaint.Status)
	}

	if complaint.Occurrences != 1 {
		t.Fatalf("occurrences: got %d, want 1", complaint.Occurrences)
	}

	got := must(svc.Get(ctx, complaint.ID))
	if got.ID.String() != complaint.ID.String() {
		t.Fatalf("get id: got %q, want %q", got.ID.String(), complaint.ID.String())
	}
}

func TestFileFoldsSameProblem(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := newService(t)

	first, _, err := svc.File(ctx, draft("owner/repo", "task", "missing docs", domain.SeverityHigh))
	if err != nil {
		t.Fatalf("file: %v", err)
	}

	repeat := draft("owner/repo", "task", "  MISSING   docs ", domain.SeverityHigh)

	second, folded, err := svc.File(ctx, repeat)
	if err != nil {
		t.Fatalf("file: %v", err)
	}

	if !folded {
		t.Fatal("expected the repeated report to fold")
	}

	if second.ID.String() != first.ID.String() {
		t.Fatalf("expected the same id, got %q and %q", second.ID.String(), first.ID.String())
	}

	if second.Occurrences != 2 {
		t.Fatalf("occurrences: got %d, want 2", second.Occurrences)
	}

	page := must(svc.List(ctx, service.Filter{}))
	if len(page.Complaints) != 1 {
		t.Fatalf("expected exactly one complaint, got %d", len(page.Complaints))
	}
}

func TestFileDoesNotFoldAcrossProjects(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := newService(t)
	fileComplaint(t, svc, draft("owner/repo", "task", "missing docs", domain.SeverityHigh))

	other, folded, err := svc.File(ctx, draft("other/repo", "task", "missing docs", domain.SeverityHigh))
	if err != nil {
		t.Fatalf("file: %v", err)
	}

	if folded {
		t.Fatal("expected a new complaint for the other project")
	}

	page := must(svc.List(ctx, service.Filter{}))
	if len(page.Complaints) != 2 {
		t.Fatalf("expected two complaints, got %d", len(page.Complaints))
	}

	if page.Complaints[0].ID.String() != other.ID.String() {
		t.Fatal("expected the new complaint in the list")
	}
}

func TestFileDoesNotFoldIntoResolved(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := newService(t)
	first := fileComplaint(t, svc, draft("owner/repo", "task", "missing docs", domain.SeverityHigh))
	resolveComplaint(t, svc, first.ID)

	second, folded, err := svc.File(ctx, draft("owner/repo", "task", "missing docs", domain.SeverityHigh))
	if err != nil {
		t.Fatalf("file: %v", err)
	}

	if folded {
		t.Fatal("expected a new complaint after the first was resolved")
	}

	if !second.IsOpen() {
		t.Fatalf("expected an open complaint, got %q", second.Status)
	}

	if second.ID.String() == first.ID.String() {
		t.Fatal("expected a new id")
	}
}

func TestFileRejectsInvalidDraft(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := newService(t)
	invalid := draft("owner/repo", "   ", "missing docs", domain.SeverityHigh)

	_, _, err := svc.File(ctx, invalid)
	if err == nil {
		t.Fatal("expected an error for an empty task")
	}

	if _, ok := errors.AsType[*domain.ValidationError](err); !ok {
		t.Fatalf("expected a *domain.ValidationError, got %v", err)
	}

	page := must(svc.List(ctx, service.Filter{}))
	if len(page.Complaints) != 0 {
		t.Fatalf("expected nothing stored, got %d complaints", len(page.Complaints))
	}
}

func TestListNewestFirst(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := newService(t)

	var last domain.Complaint

	for i := range 3 {
		d := draft("owner/repo", "task", string(rune('a'+i))+" problem", domain.SeverityHigh)
		complaint := fileComplaint(t, svc, d)
		last = complaint
	}

	page := must(svc.List(ctx, service.Filter{}))
	if page.Total != 3 {
		t.Fatalf("total: got %d, want 3", page.Total)
	}

	if len(page.Complaints) != 3 {
		t.Fatalf("expected 3 complaints, got %d", len(page.Complaints))
	}

	if page.Complaints[0].ID.String() != last.ID.String() {
		t.Fatalf("expected the last filed complaint first, got %q", page.Complaints[0].ID.String())
	}
}
