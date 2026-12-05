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
  domain/                 Complaint, Draft, Status, Severity, labels, ValidationError, NotOpenError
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

## Key Design Decisions

1. **Phantom types:** `ComplaintID` (UUIDv7), `Project` and `Agent` are branded IDs with unnamed brands, so `String()` is the bare value (file names, wire values).
2. **Pointer receivers on `Complaint`:** every method uses `*Complaint`; `RegisterOccurrence` and `Resolve` mutate in place.
3. **Validation in the domain:** `Draft` and `Complaint` validate themselves; tool schemas repeat the same limits as JSON schema constraints.
4. **Folding:** a report whose normalized problem text equals that of an open complaint of the same project raises the occurrence count instead of creating a record.
5. **View structs at the boundary:** `brandid.ID` has an unexported field, so tool outputs use plain-string views in `internal/delivery/mcp/dto.go`.
6. **Text-only tool results:** Crush reads only text content, so `list_complaints` returns one line per complaint.
7. **No caller-error wrapping:** `service.update` passes `ValidationError`, `NotOpenError` and `repo.ErrNotFound` through unwrapped so callers can match them (one documented `nolint`).

## Gotchas

- **Never run `buildflow --fix` here without reading the diff before the auto-commit daemon picks it up.** On 2026-12-04 its brandid-lint repair added `Name() string` methods to the three ID brands; a named brand makes `brandid.ID.String()` return `Complaint:<uuid>`, so every stored id and file name was prefixed and 5 of 7 packages failed. The brands now carry in-source `// brandid-lint:ignore(BD001) <reason>` directives (keep the space after `//`, gofumpt requires it), so the repair skips them.
- BuildFlow reports `filesScanned: 0` in its finding JSON even for a real scan; trust a zero only from an uncached run (`BUILDFLOW_NO_RESULT_CACHE=1`).

- `.gitignore` anchors the binary pattern as `/complaints-mcp`; an unanchored pattern also ignored the `cmd/complaints-mcp/` source directory.
- The BuildFlow pre-commit hook currently fails with `Unknown flag: --parallel` (BuildFlow binary `478945b`); the auto-commit daemon is how work lands on the branch.
- `errors.AsType[E](err)` replaces `errors.As` (Go 1.26+); keep `errors.Is` for sentinel values.
- `encoding/json/v2` has no `MarshalIndent`: use `json.MarshalWrite(w, v, jsontext.WithIndent("\t"))`.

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
- art-dupl in `internal/repo` tests: repeated store setup is intentional test symmetry.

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
4. Update `docs/DOMAIN_LANGUAGE.md`, `README.md` and `CHANGELOG.md`.

## Configuration

Flags, then `COMPLAINTS_MCP_DATA_DIR`, `COMPLAINTS_MCP_AGENT`, `COMPLAINTS_MCP_LOG_LEVEL`, then defaults (`internal/config/config.go`). No config files.
