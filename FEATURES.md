# Features

Status: DONE, PARTIALLY DONE, PLANNED, WORTH CONSIDERING.

## MCP server

| Feature                                                              | Status            |
| -------------------------------------------------------------------- | ----------------- |
| stdio server on the official Go SDK, four tools with typed schemas   | DONE              |
| Server instructions surfaced to the model                            | DONE              |
| Tool annotations (read-only, additive, state changing)               | DONE              |
| `triage` prompt                                                      | DONE              |
| Folding of repeated reports into the open duplicate                  | DONE              |
| Project label from the git remote                                    | DONE              |
| Contract specs over an in-memory transport and real stdio subprocess | DONE              |
| Streamable HTTP transport                                            | WORTH CONSIDERING |

## CLI

| Feature                                            | Status |
| -------------------------------------------------- | ------ |
| `serve`, `list`, `show`, `resolve`, `file`         | DONE   |
| Bare binary serves MCP when stdin is a pipe        | DONE   |
| `--json` on `list` and `show`                      | DONE   |
| Flags and `COMPLAINTS_MCP_*` environment variables | DONE   |

## Storage

| Feature                                                       | Status                                             |
| ------------------------------------------------------------- | -------------------------------------------------- |
| One JSON file per complaint, atomic writes, mode `0600`       | DONE                                               |
| Lock file for concurrent writers                              | DONE                                               |
| Tolerant reading of a corrupted file (skipped with a warning) | DONE                                               |
| Import of 0.1.0 records                                       | PARTIALLY DONE (only records that pass validation) |

## Releases

| Feature                                                | Status                      |
| ------------------------------------------------------ | --------------------------- |
| CI on pull requests (build, vet, race tests)           | DONE                        |
| GoReleaser config validated for linux, darwin, windows | DONE (not yet run on a tag) |
| Published release                                      | PLANNED                     |
