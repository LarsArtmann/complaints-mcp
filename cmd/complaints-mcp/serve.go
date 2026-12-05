package main

import (
	"github.com/cockroachdb/errors"
	"github.com/spf13/cobra"

	delivery "github.com/larsartmann/complaints-mcp/internal/delivery/mcp"
)

const serveLong = `Serve the complaint inbox as MCP tools over stdin and stdout, for one client.

Register the binary with an MCP client, for example in a Crush crushrc:

    mcp add complaints --command complaints-mcp --args serve --env COMPLAINTS_MCP_AGENT crush

Logs go to stderr because stdout carries the protocol. The server stops when
the client closes stdin.`

func newServeCommand(cli *app) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Serve the inbox as MCP tools over stdin and stdout",
		Long:  serveLong,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true

			return runServe(cmd, cli)
		},
	}
}

func runServe(cmd *cobra.Command, cli *app) error {
	inbox, err := cli.inbox()
	if err != nil {
		return err
	}

	server, err := delivery.New(delivery.Options{
		Service: inbox,
		Agent:   cli.loaded.Agent,
		Version: version,
		Logger:  cli.logger,
	})
	if err != nil {
		return errors.Wrap(err, "build the MCP server")
	}

	cli.logger.Info("serving complaints-mcp", "version", version, "data_dir", cli.loaded.DataDir)

	if err := server.Run(cmd.Context()); err != nil {
		if cmd.Context().Err() != nil {
			return nil //nolint:nilerr // a closed stdin ends the server without a failure
		}

		return errors.Wrap(err, "serve the MCP tools")
	}

	return nil
}
