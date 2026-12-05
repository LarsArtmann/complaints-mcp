# TODO List

Short- and mid-term work.

## Owner decisions

- [ ] Merge `revive/modern-agents` into `master` (squash), then tag and publish `v0.2.0`; confirm the release workflow passes.
- [ ] Commit messages: accept the auto-commit daemon history and squash on merge, or rewrite the branch with real messages.
- [ ] Close or re-triage the open GitHub issues and the Dependabot updates: most describe the removed caching, tracing and export layers.
- [ ] Register the server in the global `crushrc` (recipe in `README.md`), then run `/complaints:triage` once on a real project.
- [ ] Repoint `.crush` to `/mnt/hot/crush/complaints-mcp` (needs sudo).
- [ ] Decide whether `resolve_complaint` must require a resolution note (optional today) and whether `list` shows only the current project by default.

## BuildFlow (upstream, repo: BuildFlow)

- [ ] File: the `--fix` run of brandid-lint inserts `Name()` stubs into brands whose `String()` is a storage key (`internal/domain/{complaint_id,labels}.go` reproduce it); the repo now carries in-source ignore directives.
- [ ] File: the pre-commit hook fails with `Unknown flag: --parallel` (binary `478945b`).
- [ ] File: `golangci-lint-auto-configure` emits a config that fails verification on golangci-lint 2.15.0, and it cannot bootstrap without a config.

## Product

- [ ] Verify the tool names on Crush v0.105 (`mcp__complaints__<tool>`); v0.104 was verified live.
- [ ] Second live Crush check of the listing tool and `/complaints:triage`: blocked on 2026-12-04 by the model provider's usage limit (resets 2026-12-05 04:51).
- [ ] An AGENTS.md snippet (or a skill) that tells agents when and how to file an actionable complaint.
- [ ] Remove the session leftovers `~/.cache/complaints-mcp`, `/tmp/cm_crush` and `/tmp/cm_probe*` once no check needs the cache.
- [ ] Import tool for 0.1.0 records that fail validation (report what was skipped and why).
- [ ] `complaints-mcp list --project` completion from the stored labels.
- [ ] Decide on a Streamable HTTP transport for clients that cannot start processes.
