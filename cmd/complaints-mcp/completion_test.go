package main

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

func completeRoot(t *testing.T, dataDir string, args ...string) ([]string, string) {
	t.Helper()

	root := newRootCommand()
	root.SetContext(context.Background())
	root.SetArgs(append([]string{"--data-dir", dataDir, "--log-level", "error", completionCommand}, args...))
	root.SilenceErrors = true
	root.SilenceUsage = true

	output := &bytes.Buffer{}
	root.SetOut(output)
	root.SetErr(output)

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	end := fmt.Sprintf(":%d", cobra.ShellCompDirectiveNoFileComp)

	lines := strings.Split(strings.TrimRight(output.String(), "\n"), "\n")
	for len(lines) > 0 && strings.HasPrefix(lines[len(lines)-1], "Completion ended with") {
		lines = lines[:len(lines)-1]
	}

	if len(lines) == 0 || lines[len(lines)-1] != end {
		t.Fatalf("completion output %q does not end with %q", output.String(), end)
	}

	return lines[:len(lines)-1], lines[len(lines)-1]
}

func requireCompletions(t *testing.T, dataDir string, want []string, args ...string) {
	t.Helper()

	got, _ := completeRoot(t, dataDir, args...)

	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("completions for %q = %q, want %q", args, got, want)
	}
}

func TestCompletionProjects(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)
	fileStoredComplaint(t, cli)
	fileStoredComplaint(t, cli)

	project, err := domain.ParseProject("second/project")
	if err != nil {
		t.Fatalf("ParseProject() error = %v", err)
	}

	inbox, err := cli.inbox()
	if err != nil {
		t.Fatalf("inbox() error = %v", err)
	}

	agent, _ := domain.ParseAgent(testAgent)

	draft := domain.Draft{Project: project, Agent: agent, Task: testTask, Problem: "second problem"}
	if _, _, err := inbox.File(context.Background(), draft); err != nil {
		t.Fatalf("File() error = %v", err)
	}

	requireCompletions(t, cli.flags.DataDir,
		[]string{"owner/repo", "second/project"}, "list", "--"+projectFlag, "")
	requireCompletions(t, cli.flags.DataDir, []string{"second/project"}, "list", "--"+projectFlag, "sec")
	requireCompletions(t, t.TempDir(), []string{}, "list", "--"+projectFlag, "")
}

func TestCompletionIDs(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)
	complaint := fileStoredComplaint(t, cli)

	requireCompletions(t, cli.flags.DataDir, []string{complaint.ID.String()}, "show", "")
	requireCompletions(
		t,
		cli.flags.DataDir,
		[]string{complaint.ID.String()},
		"resolve",
		"--"+resolveStatusFlag,
		"resolved",
		"",
	)
}

func TestCompletionEnumerations(t *testing.T) {
	t.Parallel()

	dataDir := t.TempDir()

	requireCompletions(t, dataDir, []string{"open", "resolved", "rejected"}, "list", "--"+statusFlag, "")
	requireCompletions(t, dataDir,
		[]string{"low", "medium", "high", "critical"}, "list", "--severity", "")
	requireCompletions(t, dataDir, []string{"resolved", "rejected"}, "resolve", "--"+resolveStatusFlag, "")
}
