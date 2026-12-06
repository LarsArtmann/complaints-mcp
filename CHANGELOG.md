# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [Unreleased]

### Added

- Shell completion for the CLI: `complaints-mcp completion bash|zsh|fish|powershell`; `list --project` completes the stored project labels, `show` and `resolve` complete stored ids, `--status` and `--severity` complete their values.
- `docs/AGENT_SNIPPET.md`, a snippet for a project's `AGENTS.md` that tells agents when and how to file.
- `RELEASE.md`, the release checklist with the manual fallback.
- Release dry run: `workflow_dispatch` on the release workflow with a `dry_run` input (snapshot: build, SBOM and sign, publish nothing).
- `goreleaser check` in CI and `.github/CODEOWNERS`.

### Changed

- Archive names lose the stray underscore: `complaints-mcp_0.2.2_Linux_x86_64.tar.gz` instead of `complaints-mcp_.0.2.1_Linux_x86_64.tar.gz`.
- The release footer carries the `cosign verify-blob` and `sha256sum` commands.
- A decision status other than `resolved` or `rejected` is reported as `must be one of: resolved, rejected`, the wording the status and severity rules already use.
- `resolve --by` with only whitespace falls back to the logged-in user, as an empty `--by` does.

### Fixed

- `CONTRIBUTING.md` described nothing; it now documents the commands, rules and release path of this repository.

## [0.2.1] - 2026-12-05

Rewritten for modern MCP clients. Records written by 0.1.0 are read when they pass validation; the storage layout (one JSON file per complaint id) is unchanged.

### Added

- Server instructions that tell the model when to file and to check for duplicates first.
- A `triage` prompt that walks the owner through the open complaints.
- Tool annotations: `list_complaints` and `get_complaint` are read-only, `file_complaint` is additive.
- JSON schema constraints on every tool input, derived from the domain limits.
- Repeated reports of the same problem fold into the open complaint and raise its occurrence count.
- `complaints-mcp serve`, `list`, `show`, `resolve` and `file` commands; the bare binary serves MCP when stdin is a pipe.
- Project label detection from the git remote (`owner/repo`).
- Atomic writes with file mode `0600` and a lock file for concurrent writers.
- A CI workflow that builds, vets and tests on every pull request.
- Release artifacts are signed with a Sigstore bundle (one `.sigstore.json` file per asset).

Version 0.2.0 has no artifacts: its release workflow failed at signing before anything was published. Use 0.2.1.

### Changed

- `golang.org/x/text` updated to v0.44.0 (no known vulnerabilities).
- The tools are `file_complaint`, `list_complaints`, `get_complaint` and `resolve_complaint`.
- `list_complaints` returns every status by default, newest first, 20 at a time (100 at most).
- Configuration comes from flags and `COMPLAINTS_MCP_*` environment variables only; config files are no longer read.
- The data directory defaults to `$XDG_DATA_HOME/complaints-mcp`.
- Closed complaints are `resolved` or `rejected` and cannot be reopened.

### Removed

- Caching, tracing, HTML and Markdown export, the LLM enhancement pipeline and the dual project and global stores.
- The config file layer, `validator`, `testify`, OpenTelemetry and several other dependencies. `go-git` is replaced by a `git` subprocess, so `git` must be installed for project labels.

## [0.1.0] - 2026-01-01

- Initial release.
