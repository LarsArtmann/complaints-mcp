// Command complaints-mcp is a local inbox for complaints about missing, wrong
// or unclear information: an MCP tool server for AI agents and a terminal
// client for triage.
//
// Without a subcommand the binary serves MCP over stdin and stdout when
// another program is connected to stdin, and prints this help in a terminal.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/cockroachdb/errors"
	"github.com/spf13/cobra"

	"github.com/larsartmann/complaints-mcp/internal/config"
	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/repo"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

// Build information, set with -ldflags at release time.
var (
	version = "dev"
	commit  = "unknown" //nolint:gochecknoglobals // set through -ldflags at release time
	date    = "unknown" //nolint:gochecknoglobals // set through -ldflags at release time
)

const exitFailure = 1

const rootLong = `A local inbox for complaints: structured reports about missing, wrong or unclear
information that blocked a task. AI agents file and read complaints through the
MCP tools of "serve"; people triage them with the other commands.

Complaints are stored as JSON files in a directory on this machine and are
never sent anywhere.

Shell completion: run "complaints-mcp completion bash -h" (or zsh, fish,
powershell) for the line that enables it in your shell.`

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := newRootCommand().ExecuteContext(ctx); err != nil {
		return exitFailure
	}

	return 0
}

// app carries the flag values shared by every command and loads the
// configuration on first use.
type app struct {
	flags  config.FlagValues
	loaded config.Config
	logger *slog.Logger
}

func newRootCommand() *cobra.Command {
	cli := &app{}
	root := &cobra.Command{
		Use:     "complaints-mcp",
		Short:   "Local inbox for complaints about missing, wrong or unclear information",
		Long:    rootLong,
		Version: fmt.Sprintf("%s (commit %s, built %s)", version, commit, date),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if stdinIsPiped() {
				return runServe(cmd, cli)
			}

			return cmd.Help()
		},
	}

	flags := root.PersistentFlags()
	flags.StringVar(&cli.flags.DataDir, "data-dir", "",
		fmt.Sprintf("Directory of the stored complaints (environment %sDATA_DIR, default %s)",
			config.EnvPrefix, config.DefaultDataDir()))
	flags.StringVar(&cli.flags.Agent, "agent", "",
		fmt.Sprintf("Agent label used when a caller does not name itself (environment %sAGENT, default %q)",
			config.EnvPrefix, domain.DefaultAgent))
	flags.StringVar(&cli.flags.LogLevel, "log-level", "",
		fmt.Sprintf("Minimum log level on stderr: debug, info, warn or error (environment %sLOG_LEVEL, default warn)",
			config.EnvPrefix))

	root.AddCommand(
		newServeCommand(cli),
		newListCommand(cli),
		newShowCommand(cli),
		newResolveCommand(cli),
		newFileCommand(cli),
	)
	enableCompletion(root, cli)

	return root
}

func (a *app) load() (config.Config, error) {
	if a.logger == nil {
		loaded, err := config.Load(a.flags)
		if err != nil {
			return config.Config{}, errors.Wrap(err, "load the configuration")
		}

		a.loaded = loaded
		a.logger = loaded.NewLogger(os.Stderr)
	}

	return a.loaded, nil
}

func (a *app) inbox() (*service.Service, error) {
	loaded, err := a.load()
	if err != nil {
		return nil, err
	}

	store, err := repo.Open(loaded.DataDir, a.logger)
	if err != nil {
		return nil, errors.Wrap(err, "open the complaint store")
	}

	return service.New(store), nil
}

// inboxFor reads the complaint id and opens the inbox: the steps every
// command that acts on one stored complaint starts with.
func (a *app) inboxFor(rawID string) (domain.ComplaintID, *service.Service, error) {
	id, err := domain.ParseComplaintID(rawID)
	if err != nil {
		return domain.ComplaintID{}, nil, errors.Wrap(err, "read the complaint id")
	}

	inbox, err := a.inbox()
	if err != nil {
		return domain.ComplaintID{}, nil, err
	}

	return id, inbox, nil
}

// stdinIsPiped reports whether another program is connected to stdin, which
// is how MCP clients start the server.
func stdinIsPiped() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}

	return info.Mode()&os.ModeCharDevice == 0
}

func notFound(id string, err error) error {
	var notOpen *domain.NotOpenError

	switch {
	case errors.As(err, &notOpen):
		return errors.Newf(
			"complaint %s is already %s; closed complaints cannot be reopened",
			id,
			notOpen.Status,
		)
	case errors.Is(err, repo.ErrNotFound):
		return errors.Newf("no complaint has the id %s", id)
	default:
		return err
	}
}
