package main

import (
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

const (
	projectFlag = "project"
	statusFlag  = "status"

	completionCommand = cobra.ShellCompRequestCmd
)

func enableCompletion(root *cobra.Command, cli *app) {
	root.CompletionOptions.DisableDefaultCmd = false
	root.CompletionOptions.DisableNoDescFlag = false
	root.CompletionOptions.HiddenDefaultCmd = false
	root.InitDefaultCompletionCmd()

	for _, command := range root.Commands() {
		registerCompletions(command, cli)
	}
}

func registerCompletions(command *cobra.Command, cli *app) {
	registerProjectFlag(command, cli)

	switch command.Name() {
	case listUse:
		registerFixedFlag(command, statusFlag, labelAll(domain.Statuses()))
		registerFixedFlag(command, "severity", labelAll(domain.Severities()))
	case fileUse:
		registerFixedFlag(command, "severity", labelAll(domain.Severities()))
	case "show", showUse:
		command.ValidArgsFunction = completeIDs(cli, false)
	case "resolve", resolveUse:
		registerFixedFlag(command, resolveStatusFlag, labelAll(closingStatuses()))
		command.ValidArgsFunction = completeIDs(cli, true)
	}
}

func closingStatuses() []domain.Status {
	return []domain.Status{domain.StatusResolved, domain.StatusRejected}
}

func labelAll[T ~string](values []T) []string {
	labels := make([]string, 0, len(values))
	for _, value := range values {
		labels = append(labels, string(value))
	}

	return labels
}

func registerFixedFlag(command *cobra.Command, name string, choices []string) {
	flag := command.Flags().Lookup(name)
	if flag == nil {
		return
	}

	completions := make([]cobra.Completion, 0, len(choices))
	completions = append(completions, choices...)

	_ = command.RegisterFlagCompletionFunc(
		name,
		cobra.FixedCompletions(completions, cobra.ShellCompDirectiveNoFileComp),
	)
}

func registerProjectFlag(command *cobra.Command, cli *app) {
	flag := command.Flags().Lookup(projectFlag)
	if flag == nil {
		return
	}

	_ = command.RegisterFlagCompletionFunc(projectFlag, func(
		cmd *cobra.Command,
		_ []string,
		toComplete string,
	) ([]cobra.Completion, cobra.ShellCompDirective) {
		return filterPrefix(storedProjects(cmd, cli), toComplete), cobra.ShellCompDirectiveNoFileComp
	})
}

func completeIDs(cli *app, openOnly bool) cobra.CompletionFunc {
	return func(
		cmd *cobra.Command,
		_ []string,
		toComplete string,
	) ([]cobra.Completion, cobra.ShellCompDirective) {
		return filterPrefix(storedIDs(cmd, cli, openOnly), toComplete), cobra.ShellCompDirectiveNoFileComp
	}
}

func storedProjects(cmd *cobra.Command, cli *app) []string {
	complaints := stored(cmd, cli, false)

	seen := map[string]bool{}

	labels := make([]string, 0, len(complaints))
	for _, complaint := range complaints {
		label := complaint.Project.String()
		if !seen[label] {
			seen[label] = true
			labels = append(labels, label)
		}
	}

	sort.Strings(labels)

	return labels
}

func storedIDs(cmd *cobra.Command, cli *app, openOnly bool) []string {
	complaints := stored(cmd, cli, openOnly)

	ids := make([]string, 0, len(complaints))
	for _, complaint := range complaints {
		ids = append(ids, complaint.ID.String())
	}

	return ids
}

func stored(cmd *cobra.Command, cli *app, openOnly bool) []domain.Complaint {
	inbox, err := cli.inbox()
	if err != nil {
		return nil
	}

	page, err := inbox.List(cmd.Context(), service.Filter{Status: statusOf(openOnly), Limit: service.MaxLimit})
	if err != nil {
		return nil
	}

	return page.Complaints
}

func statusOf(openOnly bool) domain.Status {
	if openOnly {
		return domain.StatusOpen
	}

	return ""
}

func filterPrefix(values []string, prefix string) []string {
	matches := make([]string, 0, len(values))
	for _, value := range values {
		if strings.HasPrefix(value, prefix) {
			matches = append(matches, value)
		}
	}

	return matches
}
