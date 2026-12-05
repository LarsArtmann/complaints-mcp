package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/user"
	"strings"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/repo"
)

func TestNotFoundClosedComplaint(t *testing.T) {
	t.Parallel()

	id, err := domain.ParseComplaintID(knownID)
	if err != nil {
		t.Fatalf("ParseComplaintID() error = %v", err)
	}

	notOpen := &domain.NotOpenError{ID: id, Status: domain.StatusResolved}
	got := notFound(knownID, notOpen)

	requireContains(t, got.Error(), knownID, "already resolved")
}

func TestNotFoundUnknownComplaint(t *testing.T) {
	t.Parallel()

	got := notFound(knownID, repo.ErrNotFound)
	want := "no complaint has the id " + knownID

	if got.Error() != want {
		t.Errorf("notFound() error = %q, want %q", got.Error(), want)
	}
}

func TestNotFoundPassesOtherErrorsThrough(t *testing.T) {
	t.Parallel()

	got := notFound(knownID, errOtherFailure)
	if !errors.Is(got, errOtherFailure) {
		t.Errorf("notFound() = %v, want the original error", got)
	}
}

func TestInboxFailsOnInvalidConfiguration(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)
	cli.flags.LogLevel = "bogus"

	_, err := cli.inbox()
	if err == nil {
		t.Fatal("inbox() = nil error, want an error")
	}
}

func TestInboxFailsOnUnusableDataDir(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	blocker, err := os.CreateTemp(dir, "blocker")
	if err != nil {
		t.Fatalf("CreateTemp() error = %v", err)
	}

	path := blocker.Name()
	if err := blocker.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	cli := newTestApp(t)
	cli.flags.DataDir = path

	_, err = cli.inbox()
	if err == nil {
		t.Fatal("inbox() = nil error, want an error")
	}
}

func TestCurrentUserIsNotBlank(t *testing.T) {
	t.Parallel()

	current, err := user.Current()
	if err != nil {
		t.Skipf("no user available: %v", err)
	}

	if got := currentUser(); got != current.Username {
		t.Errorf("currentUser() = %q, want %q", got, current.Username)
	}
}

func TestFirstNonBlank(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		value    string
		fallback string
		want     string
	}{
		{name: "keeps the value", value: "given", fallback: "other", want: "given"},
		{name: "uses the fallback", value: "", fallback: "other", want: "other"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := firstNonBlank(tt.value, tt.fallback); got != tt.want {
				t.Errorf("firstNonBlank(%q, %q) = %q, want %q",
					tt.value, tt.fallback, got, tt.want)
			}
		})
	}
}

func TestStdinIsPiped(t *testing.T) {
	t.Parallel()

	piped := stdinIsPiped()
	t.Logf("stdin is piped: %v", piped)
}

func TestNewRootCommandHasSubcommands(t *testing.T) {
	t.Parallel()

	names := map[string]bool{}
	for _, sub := range newRootCommand().Commands() {
		names[sub.Name()] = true
	}

	for _, want := range []string{"serve", "list", "show", "resolve", "file"} {
		if !names[want] {
			t.Errorf("newRootCommand() misses the %q subcommand", want)
		}
	}
}

func TestRootVersionFlag(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer

	root := newRootCommand()

	if err := executeCommand(t, root, &output, "--version"); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if got := output.String(); !strings.Contains(got, version) {
		t.Errorf("Execute() output = %q, want the version %q", got, version)
	}
}

func TestRunServeReturnsOnCancelledContext(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)
	command := newTestCommand(t, &bytes.Buffer{})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	command.SetContext(ctx)

	if err := runServe(command, cli); err != nil {
		t.Fatalf("runServe() error = %v, want nil on a cancelled context", err)
	}
}

func TestDomainExamplesInErrorMessages(t *testing.T) {
	t.Parallel()

	_, err := domain.ParseComplaintID(malformed)
	if err == nil {
		t.Fatal("ParseComplaintID() = nil error, want an error")
	}

	example := uuidInText.FindString(err.Error())
	if example == "" {
		t.Fatalf("error %q names no example id", err)
	}

	if _, err := domain.ParseComplaintID(example); err != nil {
		t.Errorf("the documented example %q does not parse: %v", example, err)
	}
}
