# TODO List

Short- and mid-term work. Closed on 2026-12-06: 16 GitHub issues, pull requests 67, 70 and 76, the merged branch, the v0.1.0 and v0.2.0 release notes, the bundle verification, the export check, the annotations, shell completion and the agent snippet (verdicts are in the 2026-12-05 reports).

## Next release

- [ ] Commit and push the working tree on `master` (completion, release dry run, docs), run the `dry_run` workflow of `release.yml` on the commit and wait for green.
- [ ] Tag `v0.2.2` per `RELEASE.md`; it is the first release with `complaints-mcp_<version>_<Os>_<arch>.tar.gz` names and a signed `checksums.txt`.

## Owner decisions

- [ ] Decide the repair policy: may `buildflow --fix` and `buildflow format` run unasked?
- [ ] Commit and push the formula in `~/projects/homebrew-tap` (`Formula/complaints-mcp.rb`, written, syntax checked, not committed), then add the `brew install LarsArtmann/homebrew-tap/complaints-mcp` line to the release footer.
- [ ] Decide on Nix and Docker channels: either build them or leave them out for good.
- [ ] Decide whether 0.x releases are marked pre-release (`release: prerelease: auto`; v0.2.1 shows `pre=false` on GitHub).
- [ ] Confirm the auto-commit daemon is still wanted on `master`; it produced heuristic commits on the branch and may do so again.
- [ ] Decide whether `resolve_complaint` must require a resolution note (optional today) and whether `list` shows only the current project by default.
- [ ] Decide on a Streamable HTTP transport for clients that cannot start processes.

## Release

- [ ] Run `/complaints:triage` once in an interactive Crush session after the server is registered in the global `crushrc` (declared in `modules/home-manager/crush.nix` of the `crush-config` repo, deployed by home-manager); `crush run` cannot invoke MCP prompts.
- [ ] Install the `.deb` and `.rpm` packages in a clean container (they were unpacked and their binaries run on 2026-12-06; this machine has no container runtime).
- [ ] Add a config drift test next to the `goreleaser check` step in `ci.yml`.
- [ ] Add a tag ruleset so a tag cannot be pushed before a green dry run (`.github/CODEOWNERS` exists; it does not block a tag push).
- [ ] Archive the five annotated 2026-12-04 and 2026-12-05 reports under `docs/status/archived/` once every item is routed.
- [ ] Add SBOMs for the `.deb`, `.rpm` and `.apk` packages (`sboms: artifacts: archive` covers the archives only).

## BuildFlow (upstream, repo: BuildFlow)

- [ ] File: the `--fix` run of brandid-lint inserts `Name()` stubs into brands whose `String()` is a storage key (`internal/domain/{complaint_id,labels}.go` reproduce it); the repo now carries in-source ignore directives.
- [ ] File: `golangci-lint-auto-configure` emits a config that fails verification on golangci-lint 2.15.0, and it cannot bootstrap without a config.
- [ ] File: the pre-commit docs check warns 21 times that BuildFlow's own commands are missing from this repo's README; diagnose before filing.
- [ ] Rebuild the stale BuildFlow binary (`478945b`), then rerun the full pipeline.
- [ ] Explain the "gomod-check 1 fixed" and "go-mod-tidy rewrote go.sum" messages that left no tracked change.

## Housekeeping

- [ ] Repoint `.crush` to `/mnt/hot/crush/complaints-mcp` (needs sudo; the directory does not exist yet, the session data is in `/mnt/hot/crush/archived/complaints-mcp`).

## Product

- [ ] Verify the tool names on Crush v0.105 (`mcp__complaints__<tool>`); v0.104.0 is installed and was verified live on 2026-12-06.
- [ ] Import tool for 0.1.0 records: the 0.1.0 schema differs (`task_description`, `missing_info`, `context_info`, `confused_by`, `future_wishes`, `agent_id`, `project_id`, `resolution_state`), so "read when they pass validation" holds for none of them; the tool maps the old fields to a draft and reports what was skipped and why.
