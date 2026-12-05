package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/repo"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

func TestGetUnknownID(t *testing.T) {
	t.Parallel()

	svc := newService(t)
	unknown := must(domain.NewComplaintID())

	_, err := svc.Get(context.Background(), unknown)
	if !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestResolve(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("resolves an open complaint", func(t *testing.T) {
		t.Parallel()

		svc := newService(t)
		filed := fileComplaint(t, svc, draft("owner/repo", "task", "missing docs", domain.SeverityHigh))

		resolved := resolveComplaint(t, svc, filed.ID)
		if resolved.Status != domain.StatusResolved {
			t.Fatalf("status: got %q, want resolved", resolved.Status)
		}

		if resolved.ResolvedBy != "lars" {
			t.Fatalf("resolvedBy: got %q, want lars", resolved.ResolvedBy)
		}

		if resolved.ResolvedAt == nil {
			t.Fatal("expected ResolvedAt to be set")
		}

		got := must(svc.Get(ctx, filed.ID))
		if got.Status != domain.StatusResolved {
			t.Fatalf("stored status: got %q, want resolved", got.Status)
		}
	})

	t.Run("resolving twice fails", func(t *testing.T) {
		t.Parallel()

		svc := newService(t)
		filed := fileComplaint(t, svc, draft("owner/repo", "task", "missing docs", domain.SeverityHigh))
		resolveComplaint(t, svc, filed.ID)

		decision := must(service.ParseDecision("resolved", "again", "lars"))

		_, err := svc.Resolve(ctx, filed.ID, decision)
		if err == nil {
			t.Fatal("expected an error for the second resolve")
		}

		if _, ok := errors.AsType[*domain.NotOpenError](err); !ok {
			t.Fatalf("expected a *domain.NotOpenError, got %v", err)
		}
	})

	t.Run("open status is rejected", func(t *testing.T) {
		t.Parallel()

		svc := newService(t)
		filed := fileComplaint(t, svc, draft("owner/repo", "task", "missing docs", domain.SeverityHigh))

		_, err := svc.Resolve(ctx, filed.ID, service.Decision{Status: domain.StatusOpen, By: "lars"})

		if _, ok := errors.AsType[*domain.ValidationError](err); !ok {
			t.Fatalf("expected a *domain.ValidationError, got %v", err)
		}
	})

	t.Run("empty decider is rejected", func(t *testing.T) {
		t.Parallel()

		svc := newService(t)
		filed := fileComplaint(t, svc, draft("owner/repo", "task", "missing docs", domain.SeverityHigh))

		_, err := svc.Resolve(ctx, filed.ID, service.Decision{Status: domain.StatusResolved, By: " "})

		if _, ok := errors.AsType[*domain.ValidationError](err); !ok {
			t.Fatalf("expected a *domain.ValidationError, got %v", err)
		}
	})

	t.Run("unknown id is ErrNotFound", func(t *testing.T) {
		t.Parallel()

		svc := newService(t)
		unknown := must(domain.NewComplaintID())
		decision := must(service.ParseDecision("resolved", "note", "lars"))

		_, err := svc.Resolve(ctx, unknown, decision)
		if !errors.Is(err, repo.ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})
}

func TestNewWithoutStore(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := service.New(nil)
	d := draft("owner/repo", "task", "missing docs", domain.SeverityHigh)

	if _, _, err := svc.File(ctx, d); err == nil {
		t.Fatal("expected File to return an error")
	}

	if _, err := svc.List(ctx, service.Filter{}); err == nil {
		t.Fatal("expected List to return an error")
	}

	if _, err := svc.Get(ctx, must(domain.NewComplaintID())); err == nil {
		t.Fatal("expected Get to return an error")
	}

	decision := must(service.ParseDecision("resolved", "note", "lars"))
	if _, err := svc.Resolve(ctx, must(domain.NewComplaintID()), decision); err == nil {
		t.Fatal("expected Resolve to return an error")
	}
}
