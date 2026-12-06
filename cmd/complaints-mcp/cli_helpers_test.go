package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"regexp"
	"strings"
	"testing"

	crerrors "github.com/cockroachdb/errors"
	"github.com/larsartmann/complaints-mcp/internal/config"
	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/spf13/cobra"
)

const (
	testAgent   = "test-agent"
	testProject = "owner/repo"
	testTask    = "write the release notes"
	testProblem = "the changelog is missing"
)

var (
	knownID   = "0190f0aa-7c2b-7cc0-8f3a-2b1d5e6c9a10"
	malformed = "nope"

	errOtherFailure = crerrors.New("other failure")

	uuidInText = regexp.MustCompile(
		`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`,
	)

	longLabel = strings.Repeat("a", domain.MaxLabelLength+1)

	fileArgs = []string{"--task", testTask, "--problem", testProblem, "--project", testProject}
)

func newTestApp(t *testing.T) *app {
	t.Helper()

	return &app{flags: config.FlagValues{
		DataDir:  t.TempDir(),
		Agent:    testAgent,
		LogLevel: "error",
	}}
}

func newTestCommand(t *testing.T, output *bytes.Buffer) *cobra.Command {
	t.Helper()

	command := &cobra.Command{Use: "under-test"}
	command.SetContext(context.Background())
	command.SetOut(output)
	command.SetErr(output)

	return command
}

func executeCommand(t *testing.T, command *cobra.Command, output *bytes.Buffer, args ...string) error {
	t.Helper()

	command.SetOut(output)
	command.SetErr(output)
	command.SetArgs(args)

	return command.Execute()
}

func fileStoredComplaint(t *testing.T, cli *app) domain.Complaint {
	t.Helper()

	inbox, err := cli.inbox()
	if err != nil {
		t.Fatalf("inbox() error = %v", err)
	}

	project, err := domain.ParseProject(testProject)
	if err != nil {
		t.Fatalf("ParseProject() error = %v", err)
	}

	agent, err := domain.ParseAgent(domain.DefaultAgent)
	if err != nil {
		t.Fatalf("ParseAgent() error = %v", err)
	}

	complaint, _, err := inbox.File(context.Background(), domain.Draft{
		Project:  project,
		Agent:    agent,
		Task:     testTask,
		Problem:  testProblem,
		Severity: domain.SeverityHigh,
	})
	if err != nil {
		t.Fatalf("File() error = %v", err)
	}

	return complaint
}

func unmarshalJSONOutput(t *testing.T, output *bytes.Buffer) any {
	t.Helper()

	var decoded any
	if err := json.Unmarshal(output.Bytes(), &decoded); err != nil {
		t.Fatalf("output %q is not JSON: %v", output.String(), err)
	}

	return decoded
}

func requireContains(t *testing.T, text string, wants ...string) {
	t.Helper()

	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("text %q misses %q", text, want)
		}
	}
}

func requireFailure(t *testing.T, err error, wants ...string) {
	t.Helper()

	if err == nil {
		t.Fatalf("error = nil, want one that mentions %q", wants)
	}

	for _, want := range wants {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %v misses %q", err, want)
		}
	}
}
