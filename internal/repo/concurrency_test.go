package repo_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/domain/domaintest"
	"github.com/larsartmann/complaints-mcp/internal/repo"
)

func TestConcurrentStores(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()

	const workers = 20

	complaints := make([]domain.Complaint, 0, workers)
	for i := range workers {
		complaints = append(complaints, newComplaint(t, i+1))
	}

	errs := make(chan workerResult, workers)

	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() {
			store, err := repo.Open(dir, nil)
			if err != nil {
				errs <- workerResult{worker: i, err: err}

				return
			}

			errs <- workerResult{worker: i, err: store.Update(ctx, func(tx repo.Tx) error {
				return tx.Put(complaints[i])
			})}
		})
	}

	wg.Wait()
	close(errs)

	for result := range errs {
		if result.err != nil {
			t.Fatalf("worker %d: %v", result.worker, result.err)
		}
	}

	store := domaintest.Must[*repo.FileStore](t)(repo.Open(dir, nil))

	listed := domaintest.Must[[]domain.Complaint](t)(store.List(ctx))
	if len(listed) != workers {
		t.Fatalf("expected %d complaints, got %d", workers, len(listed))
	}
}

func TestConcurrentUpdatesNoLostUpdate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	store := domaintest.Must[*repo.FileStore](t)(repo.Open(dir, nil))
	complaint := newComplaint(t, 1)
	putComplaint(t, store, complaint)

	const workers = 20

	errs := make(chan workerResult, workers)

	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() {
			workerStore, err := repo.Open(dir, nil)
			if err != nil {
				errs <- workerResult{worker: i, err: err}

				return
			}

			errs <- workerResult{worker: i, err: workerStore.Update(ctx, func(tx repo.Tx) error {
				current, getErr := tx.Get(complaint.ID)
				if getErr != nil {
					return getErr
				}

				current.RegisterOccurrence(time.Now())

				return tx.Put(current)
			})}
		})
	}

	wg.Wait()
	close(errs)

	for result := range errs {
		if result.err != nil {
			t.Fatalf("worker %d: %v", result.worker, result.err)
		}
	}

	got := domaintest.Must[domain.Complaint](t)(store.Get(ctx, complaint.ID))
	if got.Occurrences != workers+1 {
		t.Fatalf("expected %d occurrences, got %d", workers+1, got.Occurrences)
	}
}

func TestCancelledContext(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	store := domaintest.Must[*repo.FileStore](t)(repo.Open(dir, nil))
	complaint := newComplaint(t, 1)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := store.Update(ctx, func(tx repo.Tx) error {
		return tx.Put(complaint)
	}); err == nil {
		t.Fatal("expected an error for Update with a cancelled context")
	}

	if _, err := store.List(ctx); err == nil {
		t.Fatal("expected an error for List with a cancelled context")
	}

	if _, err := store.Get(ctx, complaint.ID); err == nil {
		t.Fatal("expected an error for Get with a cancelled context")
	}

	if files := jsonFiles(t, dir); len(files) != 0 {
		t.Fatalf("expected no json files, got %v", files)
	}
}
