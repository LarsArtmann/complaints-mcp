package main

import (
	"os/user"

	"github.com/cockroachdb/errors"
	"github.com/spf13/cobra"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/projectdetect"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

const (
	listUse    = "list"
	showUse    = "show <id>"
	resolveUse = "resolve <id>"
	fileUse    = "file"

	resolveStatusFlag = "status"
	fileTaskFlag      = "task"
	fileProblemFlag   = "problem"

	fallbackUser = "cli"
)

type listOptions struct {
	Project  string
	Status   string
	Severity string
	Query    string
	Limit    int
	JSON     bool
}

type resolveOptions struct {
	Status string
	Note   string
	By     string
}

type fileOptions struct {
	Task       string
	Problem    string
	Detail     string
	Suggestion string
	Source     string
	Severity   string
	Project    string
}

func newListCommand(cli *app) *cobra.Command {
	var options listOptions

	command := &cobra.Command{
		Use:     listUse,
		Aliases: []string{"ls"},
		Short:   "List complaints, newest first",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true

			return runList(cmd, cli, options)
		},
	}

	flags := command.Flags()
	flags.StringVar(&options.Project, projectFlag, "", `Only complaints of this project, for example "owner/repo"`)
	flags.StringVar(&options.Status, "status", "", "Only complaints in this state: open, resolved or rejected")
	flags.StringVar(
		&options.Severity,
		"severity",
		"",
		"Only complaints with this severity: low, medium, high or critical",
	)
	flags.StringVar(&options.Query, "query", "", "Only complaints whose text contains this")
	flags.IntVar(&options.Limit, "limit", service.DefaultLimit, "Maximum number of complaints to show")
	flags.BoolVar(&options.JSON, "json", false, "Print the stored JSON instead of a table")

	return command
}

func runList(cmd *cobra.Command, cli *app, options listOptions) error {
	inbox, err := cli.inbox()
	if err != nil {
		return err
	}

	filter, err := service.NewFilter(options.Project, options.Status, options.Severity, options.Query, options.Limit)
	if err != nil {
		return errors.Wrap(err, "build the listing filter")
	}

	page, err := inbox.List(cmd.Context(), filter)
	if err != nil {
		return errors.Wrap(err, "list complaints")
	}

	if options.JSON {
		return writeJSON(cmd.OutOrStdout(), page.Complaints)
	}

	return writeListing(cmd.OutOrStdout(), page)
}

func newShowCommand(cli *app) *cobra.Command {
	var asJSON bool

	command := &cobra.Command{
		Use:   showUse,
		Short: "Read one complaint in full",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true

			return runShow(cmd, cli, args[0], asJSON)
		},
	}
	command.Flags().BoolVar(&asJSON, "json", false, "Print the stored JSON instead of a form")

	return command
}

func runShow(cmd *cobra.Command, cli *app, rawID string, asJSON bool) error {
	id, err := domain.ParseComplaintID(rawID)
	if err != nil {
		return errors.Wrap(err, "read the complaint id")
	}

	inbox, err := cli.inbox()
	if err != nil {
		return err
	}

	complaint, err := inbox.Get(cmd.Context(), id)
	if err != nil {
		return notFound(rawID, err)
	}

	if asJSON {
		return writeJSON(cmd.OutOrStdout(), complaint)
	}

	return writeComplaint(cmd.OutOrStdout(), complaint)
}

func newResolveCommand(cli *app) *cobra.Command {
	var options resolveOptions

	command := &cobra.Command{
		Use:   resolveUse,
		Short: `Close an open complaint with the decision "resolved" or "rejected"`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true

			return runResolve(cmd, cli, args[0], options)
		},
	}

	flags := command.Flags()
	flags.StringVar(
		&options.Status,
		resolveStatusFlag,
		"",
		`Decision: "resolved" when the cause was fixed, "rejected" when it will not be acted on`,
	)
	flags.StringVar(&options.Note, "note", "", "What was done, or why the complaint is rejected")
	flags.StringVar(&options.By, "by", "", "Who decided (default: the logged-in user)")

	_ = command.MarkFlagRequired(resolveStatusFlag)

	return command
}

func runResolve(cmd *cobra.Command, cli *app, rawID string, options resolveOptions) error {
	id, err := domain.ParseComplaintID(rawID)
	if err != nil {
		return errors.Wrap(err, "read the complaint id")
	}

	inbox, err := cli.inbox()
	if err != nil {
		return err
	}

	decision, err := service.ParseDecision(options.Status, options.Note, firstNonBlank(options.By, currentUser()))
	if err != nil {
		return errors.Wrap(err, "read the resolution")
	}

	complaint, err := inbox.Resolve(cmd.Context(), id, decision)
	if err != nil {
		return notFound(rawID, err)
	}

	return writeLine(cmd.OutOrStdout(), "Complaint "+complaint.ID.String()+" is "+complaint.Status.String()+".")
}

func newFileCommand(cli *app) *cobra.Command {
	var options fileOptions

	command := &cobra.Command{
		Use:   fileUse,
		Short: "Record a complaint",
		Long: `Record a complaint about missing, wrong or unclear information. The same problem
reported again for the same open complaint raises its occurrence count.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true

			return runFile(cmd, cli, options)
		},
	}

	flags := command.Flags()
	flags.StringVar(&options.Task, fileTaskFlag, "", "What you were doing when the problem hit you")
	flags.StringVar(
		&options.Problem,
		fileProblemFlag,
		"",
		"The missing, wrong or unclear information, and how it blocked you",
	)
	flags.StringVar(&options.Detail, "detail", "", "Context that helps reproduce the problem")
	flags.StringVar(
		&options.Suggestion,
		"suggestion",
		"",
		"The information or change that would have prevented the problem",
	)
	flags.StringVar(&options.Source, "source", "", "Where the problem lives: a file path, a document name or a URL")
	flags.StringVar(
		&options.Severity,
		"severity",
		"",
		"How much the problem blocked you: low, medium, high or critical (default medium)",
	)
	flags.StringVar(
		&options.Project,
		projectFlag,
		"",
		`Project label such as "owner/repo" (default: detected from the current directory)`,
	)

	_ = command.MarkFlagRequired(fileTaskFlag)
	_ = command.MarkFlagRequired(fileProblemFlag)

	return command
}

func runFile(cmd *cobra.Command, cli *app, options fileOptions) error {
	label := options.Project
	if label == "" {
		detected, err := projectdetect.Detect(".")
		if err != nil {
			return errors.Wrap(err, "pass --project to name it explicitly")
		}

		label = detected
	}

	project, err := domain.ParseProject(label)
	if err != nil {
		return errors.Wrap(err, "read the project label")
	}

	agent, err := filingAgent(cli)
	if err != nil {
		return err
	}

	severity, err := domain.ParseSeverity(options.Severity)
	if err != nil {
		return errors.Wrap(err, "read the severity")
	}

	inbox, err := cli.inbox()
	if err != nil {
		return err
	}

	complaint, folded, err := inbox.File(cmd.Context(), domain.Draft{
		Project:    project,
		Agent:      agent,
		Task:       options.Task,
		Problem:    options.Problem,
		Detail:     options.Detail,
		Suggestion: options.Suggestion,
		Source:     options.Source,
		Severity:   severity,
	})
	if err != nil {
		return errors.Wrap(err, "file the complaint")
	}

	if folded {
		return writeLine(cmd.OutOrStdout(), "Folded into complaint "+complaint.ID.String()+
			", reported "+times(complaint.Occurrences)+".")
	}

	return writeLine(cmd.OutOrStdout(), "Filed complaint "+complaint.ID.String()+".")
}

func filingAgent(cli *app) (domain.Agent, error) {
	label := currentUser()

	if cli.flags.Agent != "" {
		if _, err := cli.load(); err != nil {
			return domain.Agent{}, err
		}

		label = cli.loaded.Agent
	}

	agent, err := domain.ParseAgent(label)
	if err != nil {
		return domain.Agent{}, errors.Wrap(err, "read the agent label")
	}

	return agent, nil
}

func currentUser() string {
	current, err := user.Current()
	if err != nil || current.Username == "" {
		return fallbackUser
	}

	return current.Username
}

func firstNonBlank(value, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}
