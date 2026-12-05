package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

func TestFileMinimalFlags(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)

	var output bytes.Buffer

	if err := executeCommand(t, newFileCommand(cli), &output, fileArgs...); err != nil {
		t.Fatalf("file error = %v", err)
	}

	filed := output.String()
	if !strings.Contains(filed, "Filed complaint ") {
		t.Errorf("file output = %q, want the filed notice", filed)
	}

	filedID := uuidInText.FindString(filed)
	if _, err := domain.ParseComplaintID(filedID); err != nil {
		t.Errorf("file output %q has no usable id: %v", filed, err)
	}
}

func TestFileSeverityDefaultsToMedium(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)

	if err := executeCommand(t, newFileCommand(cli), &bytes.Buffer{}, fileArgs...); err != nil {
		t.Fatalf("file error = %v", err)
	}

	inbox, err := cli.inbox()
	if err != nil {
		t.Fatalf("inbox() error = %v", err)
	}

	page, err := inbox.List(context.Background(), service.Filter{Limit: 1})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(page.Complaints) != 1 {
		t.Fatalf("List() returned %d complaints, want 1", len(page.Complaints))
	}

	if page.Complaints[0].Severity != domain.DefaultSeverity {
		t.Errorf("Severity = %q, want %q",
			page.Complaints[0].Severity, domain.DefaultSeverity)
	}
}

func TestFileRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	t.Run("invalid project", func(t *testing.T) {
		t.Parallel()

		args := append([]string{}, fileArgs...)
		args[len(args)-1] = longLabel

		err := executeCommand(t, newFileCommand(newTestApp(t)), &bytes.Buffer{}, args...)
		if err == nil {
			t.Fatal("file = nil error, want an error")
		}

		requireMentions(t, err, "project")
	})

	t.Run("invalid severity", func(t *testing.T) {
		t.Parallel()

		args := append(append([]string{}, fileArgs...), "--severity", "bogus")

		err := executeCommand(t, newFileCommand(newTestApp(t)), &bytes.Buffer{}, args...)
		if err == nil {
			t.Fatal("file = nil error, want an error")
		}

		requireMentions(t, err, "severity")
	})

	t.Run("invalid agent", func(t *testing.T) {
		t.Parallel()

		cli := newTestApp(t)
		cli.flags.Agent = longLabel

		err := executeCommand(t, newFileCommand(cli), &bytes.Buffer{}, fileArgs...)
		if err == nil {
			t.Fatal("file = nil error, want an error")
		}

		requireMentions(t, err, "agent")
	})
}

func TestFileFoldsRepeatedProblem(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)

	if err := executeCommand(t, newFileCommand(cli), &bytes.Buffer{}, fileArgs...); err != nil {
		t.Fatalf("first file error = %v", err)
	}

	var output bytes.Buffer

	if err := executeCommand(t, newFileCommand(cli), &output, fileArgs...); err != nil {
		t.Fatalf("second file error = %v", err)
	}

	requireContains(t, output.String(), "Folded into complaint", "reported 2 times")
}

func TestFilingAgentDefaultsToUser(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)
	cli.flags.Agent = ""

	agent, err := filingAgent(cli)
	if err != nil {
		t.Fatalf("filingAgent() error = %v", err)
	}

	if agent.Get() != currentUser() {
		t.Errorf("filingAgent() = %q, want %q", agent.Get(), currentUser())
	}
}

func TestFilingAgentUsesTheFlag(t *testing.T) {
	t.Parallel()

	agent, err := filingAgent(newTestApp(t))
	if err != nil {
		t.Fatalf("filingAgent() error = %v", err)
	}

	if agent.Get() != testAgent {
		t.Errorf("filingAgent() = %q, want %q", agent.Get(), testAgent)
	}
}

func TestFilingAgentRejectsInvalidFlag(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)
	cli.flags.Agent = longLabel

	_, err := filingAgent(cli)
	if err == nil {
		t.Fatal("filingAgent() = nil error, want an error")
	}

	requireMentions(t, err, "agent")
}
