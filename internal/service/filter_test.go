package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

func TestFilter(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := newService(t)

	fileComplaint(t, svc, fullDraft("owner/repo", "write docs", "missing api docs",
		"endpoint list", "add examples", "readme", domain.SeverityHigh))
	fileComplaint(t, svc, fullDraft("other/repo", "fix bug", "null pointer",
		"", "", "", domain.SeverityMedium))
	resolved := fileComplaint(t, svc, fullDraft("owner/repo", "review pr", "flaky test",
		"ci fails", "retry ci", "ci log", domain.SeverityLow))
	resolveComplaint(t, svc, resolved.ID)

	tests := []struct {
		name   string
		filter service.Filter
		want   int
	}{
		{name: "no filter matches all", filter: service.Filter{}, want: 3},
		{name: "status open", filter: service.Filter{Status: domain.StatusOpen}, want: 2},
		{name: "status resolved", filter: service.Filter{Status: domain.StatusResolved}, want: 1},
		{name: "severity high", filter: service.Filter{Severity: domain.SeverityHigh}, want: 1},
		{name: "severity low", filter: service.Filter{Severity: domain.SeverityLow}, want: 1},
		{name: "project case insensitive", filter: must(service.NewFilter("Owner/Repo", "", "", "", 0)), want: 2},
		{name: "query task", filter: service.Filter{Query: "write"}, want: 1},
		{name: "query problem", filter: service.Filter{Query: "null"}, want: 1},
		{name: "query detail", filter: service.Filter{Query: "endpoint"}, want: 1},
		{name: "query suggestion", filter: service.Filter{Query: "examples"}, want: 1},
		{name: "query source", filter: service.Filter{Query: "readme"}, want: 1},
		{name: "query resolution", filter: service.Filter{Query: "flaky"}, want: 1},
		{name: "query resolution only matches resolved", filter: service.Filter{Query: "fixed the cause"}, want: 1},
		{name: "resolved query with open status", filter: service.Filter{
			Status: domain.StatusOpen,
			Query:  "fixed the cause",
		}, want: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			page := must(svc.List(ctx, test.filter))
			if len(page.Complaints) != test.want {
				t.Fatalf("matches: got %d, want %d", len(page.Complaints), test.want)
			}

			if page.Total != test.want {
				t.Fatalf("total: got %d, want %d", page.Total, test.want)
			}
		})
	}
}

func TestLimits(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	tests := []struct {
		name      string
		limit     int
		wantLimit int
	}{
		{name: "zero means default", limit: 0, wantLimit: service.DefaultLimit},
		{name: "negative means default", limit: -5, wantLimit: service.DefaultLimit},
		{name: "positive is kept", limit: 2, wantLimit: 2},
		{name: "above max is capped", limit: 1000, wantLimit: service.MaxLimit},
		{name: "max is kept", limit: service.MaxLimit, wantLimit: service.MaxLimit},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			filter := service.Filter{Limit: test.limit}
			if got := filter.Limited(); got != test.wantLimit {
				t.Fatalf("Limited: got %d, want %d", got, test.wantLimit)
			}
		})
	}

	t.Run("total counts all matches", func(t *testing.T) {
		t.Parallel()

		svc := newService(t)
		for i := range 3 {
			fileComplaint(t, svc, draft("owner/repo", "task", "problem "+string(rune('a'+i)), domain.SeverityHigh))
		}

		page := must(svc.List(ctx, service.Filter{Limit: 0}))
		if len(page.Complaints) != 3 {
			t.Fatalf("rows: got %d, want 3 of 3", len(page.Complaints))
		}

		if page.Total != 3 {
			t.Fatalf("total: got %d, want 3", page.Total)
		}

		page = must(svc.List(ctx, service.Filter{Limit: 2}))
		if len(page.Complaints) != 2 {
			t.Fatalf("rows: got %d, want 2", len(page.Complaints))
		}

		if page.Total != 3 {
			t.Fatalf("total: got %d, want 3", page.Total)
		}

		page = must(svc.List(ctx, service.Filter{Limit: -5}))
		if len(page.Complaints) != 3 {
			t.Fatalf("rows: got %d, want the default limit applied to 3 complaints", len(page.Complaints))
		}
	})

	t.Run("max limit caps rows but not total", func(t *testing.T) {
		t.Parallel()

		svc := newService(t)
		for i := range service.MaxLimit + 5 {
			fileComplaint(
				t,
				svc,
				draft("owner/repo", "task", "problem "+time.Unix(int64(i), 0).String(), domain.SeverityHigh),
			)
		}

		page := must(svc.List(ctx, service.Filter{Limit: 1000}))
		if len(page.Complaints) != service.MaxLimit {
			t.Fatalf("rows: got %d, want %d", len(page.Complaints), service.MaxLimit)
		}

		if page.Total != service.MaxLimit+5 {
			t.Fatalf("total: got %d, want %d", page.Total, service.MaxLimit+5)
		}
	})
}

func TestNewFilter(t *testing.T) {
	t.Parallel()

	t.Run("blank values mean any", func(t *testing.T) {
		t.Parallel()

		filter := must(service.NewFilter("", "", "", "query", 5))
		if !filter.Project.IsZero() {
			t.Fatalf("project: got %q, want any", filter.Project.String())
		}

		if filter.Status != "" {
			t.Fatalf("status: got %q, want any", filter.Status)
		}

		if !filter.Severity.IsZero() {
			t.Fatalf("severity: got %q, want any", filter.Severity)
		}
	})

	t.Run("blank project with spaces means any", func(t *testing.T) {
		t.Parallel()

		filter := must(service.NewFilter("   ", "", "", "", 0))
		if !filter.Project.IsZero() {
			t.Fatalf("project: got %q, want any", filter.Project.String())
		}
	})

	t.Run("invalid status", func(t *testing.T) {
		t.Parallel()

		_, err := service.NewFilter("", "done", "", "", 0)
		if err == nil {
			t.Fatal("expected an error")
		}

		validation, ok := errors.AsType[*domain.ValidationError](err)
		if !ok {
			t.Fatalf("expected a *domain.ValidationError, got %v", err)
		}

		if validation.Field != "status" {
			t.Fatalf("field: got %q, want status", validation.Field)
		}
	})

	t.Run("invalid severity", func(t *testing.T) {
		t.Parallel()

		_, err := service.NewFilter("", "", "urgent", "", 0)
		if err == nil {
			t.Fatal("expected an error")
		}

		validation, ok := errors.AsType[*domain.ValidationError](err)
		if !ok {
			t.Fatalf("expected a *domain.ValidationError, got %v", err)
		}

		if validation.Field != "severity" {
			t.Fatalf("field: got %q, want severity", validation.Field)
		}
	})
}

func TestParseDecision(t *testing.T) {
	t.Parallel()

	t.Run("valid decision", func(t *testing.T) {
		t.Parallel()

		decision := must(service.ParseDecision("resolved", "note", "lars"))
		if decision.Status != domain.StatusResolved {
			t.Fatalf("status: got %q, want resolved", decision.Status)
		}

		if decision.Resolution != "note" {
			t.Fatalf("resolution: got %q, want note", decision.Resolution)
		}

		if decision.By != "lars" {
			t.Fatalf("by: got %q, want lars", decision.By)
		}
	})

	t.Run("trims the decider", func(t *testing.T) {
		t.Parallel()

		decision := must(service.ParseDecision("resolved", "note", "  lars  "))
		if decision.By != "lars" {
			t.Fatalf("by: got %q, want lars", decision.By)
		}
	})

	t.Run("open status is rejected", func(t *testing.T) {
		t.Parallel()

		_, err := service.ParseDecision("open", "", "lars")

		if _, ok := errors.AsType[*domain.ValidationError](err); !ok {
			t.Fatalf("expected a *domain.ValidationError, got %v", err)
		}
	})

	t.Run("empty decider is rejected", func(t *testing.T) {
		t.Parallel()

		_, err := service.ParseDecision("resolved", "", "")

		validation, ok := errors.AsType[*domain.ValidationError](err)
		if !ok {
			t.Fatalf("expected a *domain.ValidationError, got %v", err)
		}

		if validation.Field != "resolvedBy" {
			t.Fatalf("field: got %q, want resolvedBy", validation.Field)
		}
	})

	t.Run("bogus status is rejected", func(t *testing.T) {
		t.Parallel()

		_, err := service.ParseDecision("bogus", "", "lars")

		if _, ok := errors.AsType[*domain.ValidationError](err); !ok {
			t.Fatalf("expected a *domain.ValidationError, got %v", err)
		}
	})
}
