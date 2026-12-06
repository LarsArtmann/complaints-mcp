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

| Feature                                                      | Status            |
| ------------------------------------------------------------ | ----------------- |
| `serve`, `list`, `show`, `resolve`, `file`                   | DONE              |
| Bare binary serves MCP when stdin is a pipe                  | DONE              |
| `--json` on `list` and `show`                                | DONE              |
| Shell completion: stored projects, ids, statuses, severities | DONE (unreleased) |
| Flags and `COMPLAINTS_MCP_*` environment variables           | DONE              |

## Storage

| Feature                                                       | Status                                             |
| ------------------------------------------------------------- | -------------------------------------------------- |
| One JSON file per complaint, atomic writes, mode `0600`       | DONE                                               |
| Lock file for concurrent writers                              | DONE                                               |
| Tolerant reading of a corrupted file (skipped with a warning) | DONE                                               |
| Import of 0.1.0 records                                       | PARTIALLY DONE (only records that pass validation) |

## Releases

| Feature                                                                                               | Status                                                                                            |
| ----------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| CI on master and pull requests (build, vet, race tests)                                               | DONE                                                                                              |
| Release pipeline on tag push: `.github/workflows/release.yml` (GoReleaser v2), green run on v0.2.1    | DONE                                                                                              |
| Release v0.2.1 published (37 assets)                                                                  | DONE                                                                                              |
| Keyless Sigstore signing, one `.sigstore.json` bundle per asset                                       | DONE (verified with `cosign verify-blob` for the tarball, `checksums.txt`, deb, rpm and one SBOM) |
| SBOM: one syft SPDX JSON `.sbom.json` per archive                                                     | DONE (produced, not yet validated)                                                                |
| Packages: `.deb`, `.rpm`, `.apk` for amd64 and arm64                                                  | DONE (built, never installed in a clean container)                                                |
| Signed `checksums.txt` (sha256)                                                                       | DONE                                                                                              |
| `go install github.com/larsartmann/complaints-mcp/cmd/complaints-mcp@v0.2.1`                          | PARTIALLY DONE (proxy serves v0.2.1, pkg.go.dev lists it; local install unverified)               |
| Archive name fix: v0.2.1 assets have a stray underscore (`complaints-mcp_.0.2.1_Linux_x86_64.tar.gz`) | DONE (unreleased)                                                                                 |
| Release dry run (`workflow_dispatch` on `release.yml` with a `dry_run` input)                         | DONE (unreleased)                                                                                 |
| `goreleaser check` in plain CI                                                                        | DONE (unreleased)                                                                                 |

Windows arm64 has no assets; it is excluded on purpose.

## Distribution

Assets come from the GitHub release page; the module is served by proxy.golang.org for `go install` (README "Install" shows the cosign verification commands). No Homebrew, Nix or Docker channel exists.
