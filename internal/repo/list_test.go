package repo_test

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/domain/domaintest"
	"github.com/larsartmann/complaints-mcp/internal/repo"
	brandid "github.com/larsartmann/go-branded-id"
)

func TestListOrderAndIgnoresForeignFiles(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	store := domaintest.Must[*repo.FileStore](t)(repo.Open(dir, nil))

	want := make([]string, 0, 3)

	for i := range 3 {
		complaint := newComplaint(t, i+1)
		putComplaint(t, store, complaint)
		want = append(want, complaint.ID.String()+".json")
	}

	failOn(t, os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("notes"), 0o600))
	failOn(t, os.Mkdir(filepath.Join(dir, "sub"), 0o750))
	failOn(t, os.WriteFile(filepath.Join(dir, "README.md"), []byte("readme"), 0o600))

	listed := domaintest.Must[[]domain.Complaint](t)(store.List(ctx))
	if len(listed) != 3 {
		t.Fatalf("expected 3 complaints, got %d", len(listed))
	}

	for i, complaint := range listed {
		if name := complaint.ID.String() + ".json"; name != want[i] {
			t.Fatalf("position %d: got file name %q, want %q", i, name, want[i])
		}
	}
}

func TestGetErrors(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store := domaintest.Must[*repo.FileStore](t)(repo.Open(t.TempDir(), nil))

	t.Run("unknown but valid id is ErrNotFound", func(t *testing.T) {
		t.Parallel()

		unknown := domaintest.Must[domain.ComplaintID](t)(domain.NewComplaintID())

		_, err := store.Get(ctx, unknown)
		if !errors.Is(err, repo.ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("zero id is not ErrNotFound", func(t *testing.T) {
		t.Parallel()

		zero := brandid.NewID[domain.ComplaintBrand]("")

		_, err := store.Get(ctx, zero)
		if err == nil {
			t.Fatal("expected an error for the zero id")
		}

		if errors.Is(err, repo.ErrNotFound) {
			t.Fatalf("expected an error that is not ErrNotFound, got %v", err)
		}
	})
}

func TestUpdateRollback(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("fn error discards the put", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		store := domaintest.Must[*repo.FileStore](t)(repo.Open(dir, nil))
		complaint := newComplaint(t, 1)

		err := store.Update(ctx, func(tx repo.Tx) error {
			if putErr := tx.Put(complaint); putErr != nil {
				return putErr
			}

			return errBoom
		})
		if err == nil || !strings.Contains(err.Error(), "boom") {
			t.Fatalf("expected an error containing boom, got %v", err)
		}

		if files := jsonFiles(t, dir); len(files) != 0 {
			t.Fatalf("expected no json files, got %v", files)
		}
	})

	t.Run("zero complaint is rejected", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		store := domaintest.Must[*repo.FileStore](t)(repo.Open(dir, nil))

		err := store.Update(ctx, func(tx repo.Tx) error {
			return tx.Put(domain.Complaint{})
		})
		if err == nil {
			t.Fatal("expected an error for the zero complaint")
		}

		if files := jsonFiles(t, dir); len(files) != 0 {
			t.Fatalf("expected no json files, got %v", files)
		}
	})
}

func TestTxReads(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	store := domaintest.Must[*repo.FileStore](t)(repo.Open(dir, nil))
	complaint := newComplaint(t, 1)
	putComplaint(t, store, complaint)

	unknown := domaintest.Must[domain.ComplaintID](t)(domain.NewComplaintID())

	var unknownErr error

	err := store.Update(ctx, func(tx repo.Tx) error {
		listed, listErr := tx.List()
		if listErr != nil {
			return listErr
		}

		if len(listed) != 1 || listed[0].ID.String() != complaint.ID.String() {
			t.Fatalf("tx.List: got %d complaints, want the stored one", len(listed))
		}

		got, getErr := tx.Get(complaint.ID)
		if getErr != nil {
			return getErr
		}

		if got.ID.String() != complaint.ID.String() {
			t.Fatalf("tx.Get: got id %q, want %q", got.ID.String(), complaint.ID.String())
		}

		_, unknownErr = tx.Get(unknown)

		return nil
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	if !errors.Is(unknownErr, repo.ErrNotFound) {
		t.Fatalf("tx.Get with unknown id: expected ErrNotFound, got %v", unknownErr)
	}
}

func TestListSkipsUnreadableFiles(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()

	var buf bytes.Buffer

	store := domaintest.Must[*repo.FileStore](t)(repo.Open(dir, slog.New(slog.NewTextHandler(&buf, nil))))

	complaint := newComplaint(t, 1)
	putComplaint(t, store, complaint)

	corruptPath := filepath.Join(dir, complaint.ID.String()+".json")
	failOn(t, os.WriteFile(corruptPath, []byte("{not json"), 0o600))

	misnamed := domaintest.Must[domain.ComplaintID](t)(domain.NewComplaintID())
	validJSON := domaintest.Must[[]byte](t)(jsonv2.Marshal(complaint))
	failOn(t, os.WriteFile(filepath.Join(dir, misnamed.String()+".json"), validJSON, 0o600))

	listed := domaintest.Must[[]domain.Complaint](t)(store.List(ctx))
	if len(listed) != 0 {
		t.Fatalf("expected no complaints, got %d", len(listed))
	}

	if !strings.Contains(buf.String(), corruptPath) {
		t.Fatalf("expected the logger to mention %q, got %q", corruptPath, buf.String())
	}

	_, err := store.Get(ctx, complaint.ID)
	if err == nil {
		t.Fatal("expected an error for the corrupt file")
	}

	if errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("expected an error that is not ErrNotFound, got %v", err)
	}

	failOn(t, os.Remove(corruptPath))

	listed = domaintest.Must[[]domain.Complaint](t)(store.List(ctx))
	if len(listed) != 0 {
		t.Fatalf("expected the misnamed file to be skipped, got %d complaints", len(listed))
	}
}

func TestListToleratesUnknownJSONField(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	store := domaintest.Must[*repo.FileStore](t)(repo.Open(dir, nil))

	complaint := newComplaint(t, 1)
	putComplaint(t, store, complaint)

	data := domaintest.Must[[]byte](t)(os.ReadFile(filepath.Join(dir, complaint.ID.String()+".json")))

	var fields map[string]jsontext.Value
	failOn(t, jsonv2.Unmarshal(data, &fields))
	fields["futureField"] = jsontext.Value("1")
	mutated := domaintest.Must[[]byte](t)(jsonv2.Marshal(fields))
	failOn(t, os.WriteFile(filepath.Join(dir, complaint.ID.String()+".json"), mutated, 0o600))

	listed := domaintest.Must[[]domain.Complaint](t)(store.List(ctx))
	if len(listed) != 1 {
		t.Fatalf("expected the complaint with the unknown field to load, got %d", len(listed))
	}

	if listed[0].ID.String() != complaint.ID.String() {
		t.Fatalf("id: got %q, want %q", listed[0].ID.String(), complaint.ID.String())
	}
}
