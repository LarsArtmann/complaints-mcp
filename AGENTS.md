# Complaints MCP - Agent Instructions

## Project Overview

`complaints-mcp` is a Model Context Protocol (MCP) server for feedback about missing, wrong or unclear information. AI agents file complaints through four MCP tools over stdio; people triage them with the CLI in the same binary. One JSON file per complaint, no network, no daemon.

## Technology Stack

- Go (version from `go.mod`), `encoding/json/v2`
- `github.com/modelcontextprotocol/go-sdk` v1.9.0 for the server, client and in-memory transport
- `github.com/larsartmann/go-branded-id` for `ComplaintID`, `Project`, `Agent`
- `github.com/cockroachdb/errors` for wrapped errors
- `github.com/go-atomic-write` and `github.com/gofrs/flock` for the store
- `github.com/dustin/go-humanize` for plurals; the project label reads the git remote through a `git config` subprocess
- `charm.land/log/v2` for logging, `github.com/spf13/cobra` for the CLI
- `github.com/onsi/ginkgo/v2` for the MCP contract specs; stdlib `testing` elsewhere

## Project Structure

```
cmd/complaints-mcp/       CLI (cobra) and entry point; bare binary serves MCP when stdin is a pipe
internal/
  domain/                 Complaint, Draft, Status, Severity, labels, ValidationError, NotOpenError; text.go and choice.go hold the helpers the CLI and the MCP tools share
  domain/domaintest/      test helpers for other packages: AssertComplaint, Must
  repo/                   FileStore (one JSON file per id, flock, atomic 0600 writes)
  service/                File (with folding), List, Get, Resolve, NewFilter, ParseDecision
  delivery/mcp/           tool definitions, handlers, instructions, triage prompt
  projectdetect/          project label from the git remote or directory name
  config/                 flags and COMPLAINTS_MCP_* environment variables
docs/DOMAIN_LANGUAGE.md   the vocabulary used in code, docs and specs
docs/status/              dated status reports (history, not living docs)
```

## Build & Test

```bash
go build ./...
go vet ./...
go test ./... -race -count=1
buildflow -s golangci-lint          # lint; buildflow (no args) runs the full pipeline
BUILDFLOW_NO_RESULT_CACHE=1 buildflow --build-mode dev --format finding   # uncached findings as JSON
```

Every Go file stays at 350 lines or fewer (file-size-check): split by topic (`filter.go`, `list_test.go`, `concurrency_test.go`) rather than growing a file.

Quality automation belongs to BuildFlow (`.golangci.yml` is generated and verified by it; `dprint.json` too). Run `buildflow`, not the underlying tools.

## Subagents

- Dispatch one subagent first and confirm the provider answers before scaling; at most four at once, the box load makes test runs take minutes.
- On a provider rate limit, move the running agents to another model (`agent_send` with a model) instead of abandoning the fan-out.
- Give each subagent one file or one test, the exact verification command and a five-line report format.

## Key Design Decisions

1. **Phantom types:** `ComplaintID` (UUIDv7), `Project` and `Agent` are branded IDs with unnamed brands, so `String()` is the bare value (file names, wire values).
2. **Pointer receivers on `Complaint`:** every method uses `*Complaint`; `RegisterOccurrence` and `Resolve` mutate in place.
3. **Validation in the domain:** `Draft` and `Complaint` validate themselves; tool schemas repeat the same limits as JSON schema constraints.
4. **Folding:** a report whose normalized problem text equals that of an open complaint of the same project raises the occurrence count instead of creating a record.
5. **View structs at the boundary:** `brandid.ID` has an unexported field, so tool outputs use plain-string views in `internal/delivery/mcp/dto.go`.
6. **Text-only tool results:** Crush reads only text content, so `list_complaints` returns one line per complaint.
7. **No caller-error wrapping:** `service.update` passes `ValidationError`, `NotOpenError` and `repo.ErrNotFound` through unwrapped so callers can match them (one documented `nolint`).
8. **One list of closing states:** `closingStatuses()` in `internal/domain/status.go` feeds `Statuses()`, `IsClosing`, the validation rule, the shell completion and the `resolve_complaint` schema. A new closing state is one entry there plus `closingStatusCount`.
9. **Shared helpers have one copy:** `domain.Labels`, `domain.Shorten`, `domain.FirstNonBlank` and `oneOfRule` serve the domain, the CLI and the MCP tools. `firstNonBlank` once existed in `cmd` and in `internal/delivery/mcp` with different ideas of "blank" (empty only versus whitespace), and `shorten` existed three times; do not add package-local copies.

## Gotchas

- **Never run `buildflow --fix` here without reading the diff before the auto-commit daemon picks it up.** On 2026-12-04 its brandid-lint repair added `Name() string` methods to the three ID brands; a named brand makes `brandid.ID.String()` return `Complaint:<uuid>`, so every stored id and file name was prefixed and 5 of 7 packages failed. The brands now carry in-source `// brandid-lint:ignore(BD001) <reason>` directives (keep the space after `//`, gofumpt requires it), so the repair skips them.
- BuildFlow reports `filesScanned: 0` in its finding JSON even for a real scan; trust a zero only from an uncached run (`BUILDFLOW_NO_RESULT_CACHE=1`). The same cache replays "directory dist exists but is not ignored in go.mod" after a local `goreleaser` snapshot's `dist/` is gone; the uncached run is clean.

- `.gitignore` anchors the binary pattern as `/complaints-mcp`; an unanchored pattern also ignored the `cmd/complaints-mcp/` source directory.
- The pre-commit hook is the one `buildflow precommit install --force` generates (about 40 s per commit). An older generated copy passed the removed `--parallel` flag and failed every commit until 2026-12-05; after a BuildFlow upgrade that changes hook flags, reinstall rather than patch by hand.
- `errors.AsType[E](err)` replaces `errors.As` (Go 1.26+); keep `errors.Is` for sentinel values.
- `encoding/json/v2` has no `MarshalIndent`: use `json.MarshalWrite(w, v, jsontext.WithIndent("\t"))`.
- A Crush session in yolo mode blocks `go install` and `go mod init`; install the release asset instead, and prove the module path with `https://proxy.golang.org/github.com/larsartmann/complaints-mcp/@v/<version>.info`.
- `cosign` is not on PATH; `nix run nixpkgs#cosign -- verify-blob --bundle <asset>.sigstore.json --certificate-identity "https://github.com/LarsArtmann/complaints-mcp/.github/workflows/release.yml@refs/tags/v<version>" --certificate-oidc-issuer https://token.actions.githubusercontent.com <asset>` verifies a release asset (v0.2.1 passed on 2026-12-05).

## BuildFlow findings that are deliberate non-fixes

`buildflow` exits 0 with these warnings; do not "fix" them without a decision:

- brandid-lint BD001: the brands are unnamed on purpose (storage format).
- library-policy "use charm.land/fang/v2 with cobra": the CLI is plain cobra on purpose.
- erraudit `generic_return` (bare `error` returns): Go convention; callers match `ValidationError`, `NotOpenError` and `repo.ErrNotFound` with `errors.AsType` and `errors.Is`.
- branching-flow COMPOSITION_mixin, IFACE_COMPLETE (`repo.Store`, `repo.Tx` have one implementation; the seam is the service boundary), large structs (`Complaint` is one record), PHANTOM-TRANSPOSE and PHANTOM-COLLISION (parsed domain types guard the slots).
- branching-flow INDEX_OUT_OF_RANGE at `internal/projectdetect/detector.go` `ownerRepoFrom`: guarded by the `len(segments) < ownerRepoSegmentCount` check.
- stdlib2lo: `github.com/samber/lo` is not a dependency; plain loops are fine.
- uuid2stdlib: Go 1.27 has no `crypto/uuid`; `github.com/google/uuid` stays.
- golangci-lint-auto-configure "gohumanize is recommended": the linter ships only as a plugin; BuildFlow's own go-humanize-linter step covers it.
- art-dupl (BuildFlow step): 7 warnings in `internal/repo/{concurrency,list,store}_test.go`. Each test opens a store in `t.TempDir()` and stores one complaint through `putComplaint` on purpose; the explicit setup is test symmetry.
- art-dupl run directly (`art-dupl --sort total-tokens -t 1 --suggest-generics --type-aware`): 0 actionable groups since 2026-12-06. What it still labels actionable in tests is visible only with `--show-suppressed --no-actionability` and is accepted: the arrange step in `cmd/complaints-mcp/file_test.go`, the list-and-count assertions in the `repo` and `service` tests, and two-statement field assertions.

## Releases

- Tag `vX.Y.Z` on `master` starts `.github/workflows/release.yml` (GoReleaser, keyless Sigstore bundles). The plain CI workflow never runs it, so a green `ci.yml` proves nothing about the release path; test changes to `.goreleaser.yaml` with a dry run before tagging.
- Tags are immutable: `proxy.golang.org` indexes a tag minutes after the push. A broken release is fixed with a new version, never by moving the tag (`v0.2.0` has no assets; `v0.2.1` is the first signed release).
- Assets carry the `.sigstore.json` bundle format that GoReleaser's own config uses (`cosign sign-blob --bundle`). The older `--output-certificate` flag form is rejected by current cosign.
- Release artifacts: archives, `.deb`, `.rpm`, SBOMs, `checksums.txt`. No Homebrew, Nix or Docker channel exists.
- Before a release: follow `RELEASE.md` (the shortened `go-release` phases), then tag. A dry run of the release workflow must be green first.
- `ci.yml` installs GoReleaser with `install-only: true`. goreleaser-action v7 fails with `args input required` when it is meant to install only and `args` is empty (run 47634170042), because it runs `goreleaser <args>` itself otherwise.

## Common Tasks

### Adding or changing an MCP tool

1. Input and output structs in `internal/delivery/mcp/dto.go` (camelCase JSON, `omitzero`).
2. Definition and schema constraints in `tools.go`; name constant next to `toolFile`.
3. Handler in `handlers.go`; user-facing text in `messages.go` and `descriptions.go`.
4. Register in `mcp_server.go`; add specs in `server_test.go`.
5. Update the instructions if the tool changes when to file.

### Domain changes

1. Types and invariants in `internal/domain/`; keep invalid states unrepresentable.
2. Add or adjust the table tests in the same package.
3. Mirror new limits in the tool schema.
4. In the tests of another package, compare a stored complaint with `domaintest.AssertComplaint(t, got, want)` and build fixtures with `domaintest.Must[T](t)(...)` instead of copying field-by-field assertions.
5. Update `docs/DOMAIN_LANGUAGE.md`, `README.md` and `CHANGELOG.md`.

## Configuration

Flags, then `COMPLAINTS_MCP_DATA_DIR`, `COMPLAINTS_MCP_AGENT`, `COMPLAINTS_MCP_LOG_LEVEL`, then defaults (`internal/config/config.go`). No config files.
