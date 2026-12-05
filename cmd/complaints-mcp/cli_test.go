package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

func TestListEmptyStore(t *testing.T) {
	t.Parallel()

	t.Run("text output says no match", func(t *testing.T) {
		t.Parallel()

		var output bytes.Buffer

		command := newListCommand(newTestApp(t))

		if err := executeCommand(t, command, &output); err != nil {
			t.Fatalf("list error = %v", err)
		}

		if got := output.String(); got != "No complaint matches.\n" {
			t.Errorf("list output = %q, want the empty notice", got)
		}
	})

	t.Run("JSON output is an empty array", func(t *testing.T) {
		t.Parallel()

		var output bytes.Buffer

		command := newListCommand(newTestApp(t))

		if err := executeCommand(t, command, &output, "--json"); err != nil {
			t.Fatalf("list error = %v", err)
		}

		decoded, ok := unmarshalJSONOutput(t, &output).([]any)
		if !ok {
			t.Fatalf("list JSON = %v, want an array", output.String())
		}

		if len(decoded) != 0 {
			t.Errorf("list returned %d complaints, want 0", len(decoded))
		}
	})
}

func TestListAfterFiling(t *testing.T) {
	t.Parallel()

	t.Run("the complaint appears in the table", func(t *testing.T) {
		t.Parallel()

		cli := newTestApp(t)
		stored := fileStoredComplaint(t, cli)

		var output bytes.Buffer

		command := newListCommand(cli)

		if err := executeCommand(t, command, &output); err != nil {
			t.Fatalf("list error = %v", err)
		}

		requireContains(t, output.String(),
			"1 of 1 complaints",
			stored.ID.String(),
			"open",
			domain.SeverityHigh.String(),
			testProject,
			testProblem,
		)
	})

	t.Run("the complaint appears as JSON", func(t *testing.T) {
		t.Parallel()

		cli := newTestApp(t)
		stored := fileStoredComplaint(t, cli)

		var output bytes.Buffer

		command := newListCommand(cli)

		if err := executeCommand(t, command, &output, "--json"); err != nil {
			t.Fatalf("list error = %v", err)
		}

		decoded, ok := unmarshalJSONOutput(t, &output).([]any)
		if !ok || len(decoded) != 1 {
			t.Fatalf("list JSON = %v, want one complaint", output.String())
		}

		entry, ok := decoded[0].(map[string]any)
		if !ok {
			t.Fatalf("list entry = %v, want an object", decoded[0])
		}

		if entry["problem"] != testProblem {
			t.Errorf("problem = %v, want %q", entry["problem"], testProblem)
		}

		if entry["id"] != stored.ID.String() {
			t.Errorf("id = %v, want %q", entry["id"], stored.ID.String())
		}
	})
}

func TestListRejectsInvalidFilter(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer

	command := newListCommand(newTestApp(t))

	err := executeCommand(t, command, &output, "--severity", "bogus")
	if err == nil {
		t.Fatal("list = nil error, want an error")
	}

	requireMentions(t, err, "severity")
}

func TestShowComplaint(t *testing.T) {
	t.Parallel()

	t.Run("text output shows the stored fields", func(t *testing.T) {
		t.Parallel()

		cli := newTestApp(t)
		stored := fileStoredComplaint(t, cli)

		var output bytes.Buffer

		command := newShowCommand(cli)

		if err := executeCommand(t, command, &output, stored.ID.String()); err != nil {
			t.Fatalf("show error = %v", err)
		}

		requireContains(t, output.String(), stored.ID.String(), testTask, testProblem)
	})

	t.Run("JSON output shows the stored fields", func(t *testing.T) {
		t.Parallel()

		cli := newTestApp(t)
		stored := fileStoredComplaint(t, cli)

		var output bytes.Buffer

		command := newShowCommand(cli)

		args := []string{stored.ID.String(), "--json"}
		if err := executeCommand(t, command, &output, args...); err != nil {
			t.Fatalf("show error = %v", err)
		}

		entry, ok := unmarshalJSONOutput(t, &output).(map[string]any)
		if !ok {
			t.Fatalf("show JSON = %v, want an object", output.String())
		}

		if entry["problem"] != testProblem {
			t.Errorf("problem = %v, want %q", entry["problem"], testProblem)
		}
	})
}

func TestShowUnknownIDMentionsTheID(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer

	command := newShowCommand(newTestApp(t))

	err := executeCommand(t, command, &output, knownID)
	if err == nil {
		t.Fatal("show = nil error, want an error")
	}

	requireMentions(t, err, knownID)
}

func TestShowMalformedIDIsRejected(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer

	command := newShowCommand(newTestApp(t))

	err := executeCommand(t, command, &output, malformed)
	if err == nil {
		t.Fatal("show = nil error, want an error")
	}

	requireMentions(t, err, "complaint id")
}

func TestResolveSuccess(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)
	stored := fileStoredComplaint(t, cli)

	var output bytes.Buffer

	command := newResolveCommand(cli)
	args := []string{stored.ID.String(), "--status", "resolved", "--note", "done"}

	if err := executeCommand(t, command, &output, args...); err != nil {
		t.Fatalf("resolve error = %v", err)
	}

	want := "Complaint " + stored.ID.String() + " is resolved."
	if got := output.String(); !strings.Contains(got, want) {
		t.Errorf("resolve output = %q, want %q", got, want)
	}
}

func TestResolveTwiceFails(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)
	stored := fileStoredComplaint(t, cli)
	args := []string{stored.ID.String(), "--status", "resolved", "--note", "done"}

	if err := executeCommand(t, newResolveCommand(cli), &bytes.Buffer{}, args...); err != nil {
		t.Fatalf("first resolve error = %v", err)
	}

	err := executeCommand(t, newResolveCommand(cli), &bytes.Buffer{}, args...)
	if err == nil {
		t.Fatal("second resolve = nil error, want an error")
	}

	requireMentions(t, err, "already")
	requireMentions(t, err, "resolved")
}

func TestResolveRejectsOpenStatus(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)
	stored := fileStoredComplaint(t, cli)

	args := []string{stored.ID.String(), "--status", "open"}

	err := executeCommand(t, newResolveCommand(cli), &bytes.Buffer{}, args...)
	if err == nil {
		t.Fatal("resolve = nil error, want an error")
	}

	requireMentions(t, err, "invalid status")
}

func TestResolveBlankDeciderFallsBackToUser(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)
	stored := fileStoredComplaint(t, cli)

	args := []string{stored.ID.String(), "--status", "resolved"}
	if err := executeCommand(t, newResolveCommand(cli), &bytes.Buffer{}, args...); err != nil {
		t.Fatalf("resolve error = %v", err)
	}

	inbox, err := cli.inbox()
	if err != nil {
		t.Fatalf("inbox() error = %v", err)
	}

	complaint, err := inbox.Get(context.Background(), stored.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if complaint.ResolvedBy != currentUser() {
		t.Errorf("ResolvedBy = %q, want %q", complaint.ResolvedBy, currentUser())
	}
}
