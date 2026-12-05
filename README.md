# complaints-mcp

A local inbox for complaints about missing, wrong or unclear information. AI agents file complaints through MCP tools when a task was blocked by bad documentation; people triage them from the terminal.

- One binary, no daemon, no network: `complaints-mcp` speaks MCP over stdin and stdout and stores each complaint as a JSON file on your machine.
- Four tools with typed schemas, read-only and destructive annotations, and server instructions that tell the model when to file.
- A `triage` prompt that walks the owner through the open complaints one at a time.
- Repeated reports of the same problem fold into the open complaint instead of duplicating it.

## Why

Agents hit unclear docs constantly and the feedback evaporates with the session. complaints-mcp turns each hit into a short structured record: the task, what was missing, where it lives, and what would have prevented it. The owner reads the inbox between tasks and fixes the named documents.

## Install

```sh
go install github.com/larsartmann/complaints-mcp/cmd/complaints-mcp@latest
```

Prebuilt binaries for Linux, macOS and Windows are attached to each [release](https://github.com/LarsArtmann/complaints-mcp/releases).

## Register with an MCP client

The server is client-agnostic. Any client that starts stdio servers works; the examples use [Crush](https://github.com/charmbracelet/crush).

Crush has no `mcp` shell command; the line goes into a `crushrc` (global, or `.crushrc` in a project):

```sh
mcp add complaints --command complaints-mcp --args serve --env COMPLAINTS_MCP_AGENT crush
# MCP tools prompt for permission by default; allow the read-only ones
permissions allow mcp__complaints__list_complaints mcp__complaints__get_complaint
```

Crush v0.104 (verified live) names the tools `mcp_complaints_<tool>` with single underscores; v0.105 changes the separator to `mcp__complaints__<tool>` as written above (read from its source, not yet tested). Check the names your client shows and use those.

What you get in Crush:

| Where         | What                                                                      |
| ------------- | ------------------------------------------------------------------------- |
| System prompt | The server instructions, inside `<mcp-instructions>`                      |
| Tools         | `file_complaint`, `list_complaints`, `get_complaint`, `resolve_complaint` |
| Slash command | `/complaints:triage` (every MCP prompt becomes `<server>:<prompt>`)       |

The server starts in the workspace directory, so the project label is detected from the git remote of the project you have open.

Other clients: point their MCP configuration at the command `complaints-mcp` with the argument `serve`.

## Tools

| Tool                | Purpose                                                                                              | Annotation                |
| ------------------- | ---------------------------------------------------------------------------------------------------- | ------------------------- |
| `file_complaint`    | Record that missing or unclear information blocked a task                                            | additive, not destructive |
| `list_complaints`   | Newest first; filter by status, severity, project, free-text query; limit 20 by default, 100 at most | read-only                 |
| `get_complaint`     | One complaint in full                                                                                | read-only                 |
| `resolve_complaint` | Close an open complaint as `resolved` or `rejected` with a note                                      | changes state             |

A complaint has a task, a problem, an optional detail, suggestion and source, a severity from `low` to `critical`, a project label, an agent label and an occurrence count. Text limits are part of the JSON schema, so invalid input is rejected before it reaches the model as an error.

Filing the same problem text again for the same project and the same open complaint raises the occurrence count. Closed complaints cannot be reopened; filing the same problem again opens a new complaint.

## Triage from the terminal

```sh
complaints-mcp list                      # every complaint, newest first
complaints-mcp list --status open        # the inbox
complaints-mcp show <id>                 # one complaint in full
complaints-mcp resolve <id> --status resolved --note "Fixed the README"
complaints-mcp file --task "deploy" --problem "flake output path is undocumented"
complaints-mcp serve                     # what MCP clients run
```

`list` and `show` take `--json` to print the stored record. Run `complaints-mcp --help` or `<command> --help` for every flag.

## Configuration

Flags win over environment variables, which win over defaults.

| Flag          | Environment                | Default                                                           |
| ------------- | -------------------------- | ----------------------------------------------------------------- |
| `--data-dir`  | `COMPLAINTS_MCP_DATA_DIR`  | `$XDG_DATA_HOME/complaints-mcp` (`~/.local/share/complaints-mcp`) |
| `--agent`     | `COMPLAINTS_MCP_AGENT`     | `unknown`                                                         |
| `--log-level` | `COMPLAINTS_MCP_LOG_LEVEL` | `warn`                                                            |

The project label is `owner/repo` when the working directory is inside a git repository with a usable remote, otherwise the name of the repository root or of the directory.

## Storage and privacy

- One JSON file per complaint in the data directory, written atomically with mode `0600`.
- A lock file serializes concurrent writers, so several agents can share one inbox.
- Nothing leaves the machine. Keep secrets and long code excerpts out of complaints; they are plain text.

## Development

```sh
go build ./...
go test ./... -race -count=1
buildflow            # lint, format and checks; see the BuildFlow skill
```

Layout: `internal/domain` (model and validation), `internal/repo` (file store), `internal/service` (filing, folding, listing, resolving), `internal/delivery/mcp` (tools and prompt), `internal/projectdetect`, `internal/config`, `cmd/complaints-mcp` (CLI and entry point).

## License

MIT, see [LICENSE](LICENSE).
