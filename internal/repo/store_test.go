package repo_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/repo"
)

var errBoom = errors.New("boom")

type workerResult struct {
	worker int
	err    error
}

func must[T any](t *testing.T) func(T, error) T {
	t.Helper()

	return func(v T, err error) T {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		return v
	}
}

func failOn(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func newComplaint(t *testing.T, n int) domain.Complaint {
	t.Helper()

	draft := domain.Draft{
		Project:  must[domain.Project](t)(domain.ParseProject("owner/repo")),
		Agent:    must[domain.Agent](t)(domain.ParseAgent("crush")),
		Task:     "t",
		Problem:  fmt.Sprintf("p %d", n),
		Severity: domain.SeverityHigh,
	}

	return must[domain.Complaint](t)(domain.NewComplaint(draft, time.Now()))
}

func putComplaint(t *testing.T, store *repo.FileStore, complaint domain.Complaint) {
	t.Helper()

	err := store.Update(context.Background(), func(tx repo.Tx) error {
		return tx.Put(complaint)
	})
	if err != nil {
		t.Fatalf("put complaint: %v", err)
	}
}

func jsonFiles(t *testing.T, dir string) []string {
	t.Helper()

	entries := must[[]os.DirEntry](t)(os.ReadDir(dir))

	names := make([]string, 0, len(entries))

	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
			names = append(names, entry.Name())
		}
	}

	return names
}

func TestOpen(t *testing.T) {
	t.Parallel()

	t.Run("creates a missing directory", func(t *testing.T) {
		t.Parallel()

		dir := filepath.Join(t.TempDir(), "store")

		_, err := repo.Open(dir, nil)
		if err != nil {
			t.Fatalf("open: %v", err)
		}

		info := must[os.FileInfo](t)(os.Stat(dir))
		if !info.IsDir() {
			t.Fatalf("expected a directory, got mode %v", info.Mode())
		}

		if perm := info.Mode().Perm(); perm&0o027 != 0 {
			t.Fatalf("expected no group or other bits, got %v", perm)
		}

		if perm := info.Mode().Perm(); perm&0o700 != 0o700 {
			t.Fatalf("expected all owner bits, got %v", perm)
		}
	})

	t.Run("creates a nested path", func(t *testing.T) {
		t.Parallel()

		dir := filepath.Join(t.TempDir(), "a", "b", "store")

		_, err := repo.Open(dir, nil)
		if err != nil {
			t.Fatalf("open: %v", err)
		}

		if info := must[os.FileInfo](t)(os.Stat(dir)); !info.IsDir() {
			t.Fatalf("expected a directory, got mode %v", info.Mode())
		}
	})

	t.Run("accepts a logger", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer

		logger := slog.New(slog.NewTextHandler(&buf, nil))

		_, err := repo.Open(t.TempDir(), logger)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
	})

	t.Run("fails on a file path", func(t *testing.T) {
		t.Parallel()

		dir := filepath.Join(t.TempDir(), "store")
		failOn(t, os.WriteFile(dir, []byte("occupied"), 0o600))

		_, err := repo.Open(dir, nil)
		if err == nil {
			t.Fatal("expected an error for a file path")
		}
	})
}

func TestUpdatePut(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	store := must[*repo.FileStore](t)(repo.Open(dir, nil))
	complaint := newComplaint(t, 1)

	err := store.Update(ctx, func(tx repo.Tx) error {
		return tx.Put(complaint)
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	path := filepath.Join(dir, complaint.ID.String()+".json")

	info := must[os.FileInfo](t)(os.Stat(path))
	if info.IsDir() {
		t.Fatal("expected a file")
	}

	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected file mode 0o600, got %v", perm)
	}

	data := must[[]byte](t)(os.ReadFile(path))
	if !bytes.HasSuffix(data, []byte("\n")) {
		t.Fatal("expected the file content to end with a newline")
	}

	entries := must[[]os.DirEntry](t)(os.ReadDir(dir))
	if len(entries) != 2 {
		t.Fatalf("expected exactly the complaint file and .lock, got %d entries", len(entries))
	}

	for _, entry := range entries {
		switch entry.Name() {
		case complaint.ID.String() + ".json", ".lock":
		default:
			t.Fatalf("unexpected file %q", entry.Name())
		}
	}
}

func TestRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	store := must[*repo.FileStore](t)(repo.Open(dir, nil))

	draft := domain.Draft{
		Project:    must[domain.Project](t)(domain.ParseProject("owner/repo")),
		Agent:      must[domain.Agent](t)(domain.ParseAgent("crush")),
		Task:       "write docs",
		Problem:    "missing api docs",
		Detail:     "the endpoint list is empty",
		Suggestion: "add usage examples",
		Source:     "readme",
		Severity:   domain.SeverityHigh,
	}

	complaint := must[domain.Complaint](t)(domain.NewComplaint(draft, time.Now()))
	putComplaint(t, store, complaint)

	got := must[domain.Complaint](t)(store.Get(ctx, complaint.ID))

	assertComplaintFields(t, got, complaint)
	assertComplaintTimestamps(t, got, complaint)

	listed := must[[]domain.Complaint](t)(store.List(ctx))
	if len(listed) != 1 {
		t.Fatalf("expected exactly one complaint, got %d", len(listed))
	}

	if listed[0].ID.String() != complaint.ID.String() {
		t.Fatalf("list id: got %q, want %q", listed[0].ID.String(), complaint.ID.String())
	}
}

func assertComplaintFields(t *testing.T, got, want domain.Complaint) {
	t.Helper()

	if got.ID.String() != want.ID.String() {
		t.Fatalf("id: got %q, want %q", got.ID.String(), want.ID.String())
	}

	if got.Project.String() != want.Project.String() {
		t.Fatalf("project: got %q, want %q", got.Project.String(), want.Project.String())
	}

	if got.Agent.String() != want.Agent.String() {
		t.Fatalf("agent: got %q, want %q", got.Agent.String(), want.Agent.String())
	}

	if got.Task != want.Task {
		t.Fatalf("task: got %q, want %q", got.Task, want.Task)
	}

	if got.Problem != want.Problem {
		t.Fatalf("problem: got %q, want %q", got.Problem, want.Problem)
	}

	if got.Detail != want.Detail {
		t.Fatalf("detail: got %q, want %q", got.Detail, want.Detail)
	}

	if got.Suggestion != want.Suggestion {
		t.Fatalf("suggestion: got %q, want %q", got.Suggestion, want.Suggestion)
	}

	if got.Source != want.Source {
		t.Fatalf("source: got %q, want %q", got.Source, want.Source)
	}

	if got.Severity != want.Severity {
		t.Fatalf("severity: got %q, want %q", got.Severity, want.Severity)
	}

	if got.Status != want.Status {
		t.Fatalf("status: got %q, want %q", got.Status, want.Status)
	}

	if got.Occurrences != want.Occurrences {
		t.Fatalf("occurrences: got %d, want %d", got.Occurrences, want.Occurrences)
	}

	if got.ResolvedBy != want.ResolvedBy {
		t.Fatalf("resolvedBy: got %q, want %q", got.ResolvedBy, want.ResolvedBy)
	}

	if got.Resolution != want.Resolution {
		t.Fatalf("resolution: got %q, want %q", got.Resolution, want.Resolution)
	}
}

func assertComplaintTimestamps(t *testing.T, got, want domain.Complaint) {
	t.Helper()

	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Fatalf("createdAt: got %v, want %v", got.CreatedAt, want.CreatedAt)
	}

	if !got.UpdatedAt.Equal(want.UpdatedAt) {
		t.Fatalf("updatedAt: got %v, want %v", got.UpdatedAt, want.UpdatedAt)
	}

	if want.ResolvedAt == nil && got.ResolvedAt != nil {
		t.Fatalf("resolvedAt: got %v, want nil", got.ResolvedAt)
	}

	if want.ResolvedAt != nil && (got.ResolvedAt == nil || !got.ResolvedAt.Equal(*want.ResolvedAt)) {
		t.Fatalf("resolvedAt: got %v, want %v", got.ResolvedAt, want.ResolvedAt)
	}
}
