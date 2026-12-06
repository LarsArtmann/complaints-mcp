package domain_test

import (
	json "encoding/json/v2"
	"testing"
	"time"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/domain/domaintest"
)

func TestComplaintJSONRoundTrip(t *testing.T) {
	t.Parallel()

	now := time.Now()
	draft := validDraft(t)
	draft.Detail = "the install section is missing"
	draft.Suggestion = "link the quick start"
	draft.Source = "README.md"

	complaint := openComplaint(t, draft, now)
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

	domaintest.AssertComplaint(t, decoded, complaint)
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
