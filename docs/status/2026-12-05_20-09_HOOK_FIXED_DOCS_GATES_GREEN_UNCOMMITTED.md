# Status 2026-12-05 20:09: pre-commit hook fixed, buildflow and docs-gates green, all of it uncommitted

## Scope

Verified in this session (2026-12-05, 18:04 to 20:09 CET), each by a command run in this session:

- `buildflow --build-mode=full` (no `--fix`) exits 0, 1m50s, 61 findings left, all at warning or info.
- `docs-gates run` passes all 10 gates; `docs-gates freshness` and `--audit-all` report 0 unharvested items.
- `go build ./...`, `go vet ./...`, `go test ./... -count=1`: 7 of 7 packages pass.
- The regenerated pre-commit hook runs on the three pending files and exits 0 (about 40 s).
- `BUILDFLOW_NO_RESULT_CACHE=1 buildflow -s go-mod-ignore-check` is clean.
- `gh issue list` (18 open) and `gh pr list` (3 open).

Not verified, and why:

- The full `buildflow` run was not repeated after the last edits to `AGENTS.md` and `TODO_LIST.md` (hook gotcha, removed rows). Only `docs-gates run` and the pre-commit mode ran after those. Markdown-only edits, but unproven.
- `cosign verify-blob` on the v0.2.1 assets: `cosign` is not on PATH.
- The 21 "command X is registered but never mentioned in README.md" warnings the hook prints: listed, not investigated.
- Why the owner's `--fix` run reported "gomod-check 1 fixed" and "go-mod-tidy rewrote: go.sum" while `git status` showed no tracked change afterwards: not investigated.
- Commit pinned: `838185d` (identical to the previous report; nothing was committed in this session).

## State

| Item                   | State                                                                                            |
| ---------------------- | ------------------------------------------------------------------------------------------------ |
| Branch, HEAD           | `master`, `838185d`, same as at 16:11                                                            |
| Working tree           | `AGENTS.md` modified, `TODO_LIST.md` modified, two status reports untracked (16-11 and this one) |
| v0.2.1                 | published, signed, installed in `~/go/bin/complaints-mcp` (unchanged)                            |
| Pre-commit hook        | regenerated, passes                                                                              |
| Open on GitHub         | 18 issues, 3 pull requests (Dependabot #76, #70; review #67), unchanged                          |
| `revive/modern-agents` | still on the remote and locally                                                                  |
| BuildFlow binary       | `478945b`, behind its repo HEAD `a8bb5df` (preflight warning on every run)                       |

## a) Fully done

1. **Diagnosed exit 69.** Not a code failure: the 16-11 report added 25 open follow-ups and the 12-34 report 4 more that appeared nowhere in `TODO_LIST.md`; the findings gate failed on the two docs-gates errors.
2. **Harvested all 29 items** into `TODO_LIST.md` in sections (Owner decisions, Release, Docs, BuildFlow, Housekeeping, Product) and removed the "merge and publish v0.2.0" row, which is done. `docs-gates` went from 29 unharvested to 0.
3. **Added a Releases section to `AGENTS.md`:** CI never runs the release workflow, tags are immutable, the bundle signing format, which artifacts exist, no Homebrew/Nix/Docker channel.
4. **Explained the "directory dist exists" finding:** stale BuildFlow cache; the uncached run is clean. Recorded in the `AGENTS.md` gotchas.
5. **Fixed the pre-commit hook.** The generated script passed `--parallel`, a flag the current binary rejects; `buildflow precommit install --force` regenerated it. Verified by staging, running the hook (exit 0) and unstaging.
6. **Updated the docs for the hook fix:** the `AGENTS.md` gotcha now says how to reinstall, and the bypass-policy question and the upstream hook row left `TODO_LIST.md`.
7. Checked every remaining `buildflow` warning against the deliberate non-fix list in `AGENTS.md`; all map to it or to the stale cache entry.

## b) Partially done

1. **Reports are not annotated.** The 16-11 and 12-34 reports still list items as open that are done today (merge, publish, hook). No commit hash exists for the hook fix yet, so a `done at` marker cannot cite one.
2. **TODO_LIST row "Record the subagent fallback rule in `AGENTS.md`"** was written from the 12-34 report's wording; the rule's actual content was not looked up.
3. **README and FEATURES** were not touched (install section, release state); rows exist.
4. **BuildFlow upstream:** nothing filed. The hook-flag breakage, the Name() auto-fix, the auto-configure problem and the hook's 21 README warnings are all unreported.

## c) Not started

Everything under Owner decisions in `TODO_LIST.md` (install channels, `v0.2.0` note, delete branch, close or rebase PRs and issues, repair policy, auto-commit daemon), the release hardening rows (dry-run trigger, `cosign verify-blob`, asset name, release checklist, `goreleaser check` in CI), `CONTRIBUTING.md`, the stale binary in the repo root, the second live Crush check.

## d) What went wrong in this session

1. **Nothing was committed for four hours.** The daemon committed on the feature branch earlier today but has not picked up anything on `master` since 13:45: the 16-11 report is still untracked. I followed the no-commit rule and did not raise it loudly enough as a risk.
2. **I interpreted "fix it" on my own.** I picked the hook, which turned out right, but I did not state the alternatives before acting and did not ask.
3. **A malformed check command** (`git rev-parse --short HEAD origin/master` with two revisions) failed at report time; harmless, one wasted call.
4. Nothing was broken: no test, build or gate regressed in this session.

## e) What I could have done better, and what to improve

1. Say the commit gap in the first reply, as the top risk, instead of a closing sentence.
2. For a two-word instruction, name the candidates in one line before choosing.
3. Close the loop on BuildFlow problems: the skill requires fixed, filed or documented; the hook README warnings are only observed.
4. Run the full gate once more after the final doc edits before claiming green.
5. Rebuild the BuildFlow binary (`nix build . && nix run .#reinstall` in the BuildFlow repo); every run warns that results may not reflect current code.
6. The stale `cmd/server/main.go` lint diagnostics in the editor come from a deleted file; restarting the LSP would remove about 780 phantom findings that bury real ones.

## f) Next tasks (ranked, most value first)

1. Commit the pending work on `master` (two modified docs, two reports) now that the hook passes. **→ owner decision, TODO_LIST.md**
   ~~2. Annotate the 16-11 report and the 12-34 report with verdicts for the items done today; run `docs-gates` after the status reports are annotated.~~ done — this sweep; docs-gates run passes
2. Decide the repair policy: may `buildflow --fix` and `buildflow format` run unasked? **→ owner decision, TODO_LIST.md**
   ~~4. Close or re-triage the open GitHub issues and the Dependabot updates: most describe the removed caching, tracing and export layers.~~ done — 16 issues and 3 pull requests closed on 2026-12-06
   ~~5. Close or rebase the architecture-review pull request #67 (branch `claude/arch-review-refactor-0175XFVyAWgJsjK6abCT3HTj`).~~ done — closed on 2026-12-06
   ~~6. Delete `revive/modern-agents` on the remote and locally (squash-merged as `995b68e`).~~ done — deleted on 2026-12-06
3. Homebrew formula for v0.2.1 to `LarsArtmann/homebrew-tap` (tap name, not `LarsArtmann/tap`), then restore the footer line with the correct tap name. **→ formula written in ~/projects/homebrew-tap, uncommitted**
4. Decide on Nix and Docker channels: either build them or leave them out for good. **→ owner decision, TODO_LIST.md**
   ~~9. Add a release dry-run trigger (`workflow_dispatch`, draft release) so the pipeline is testable without burning a version.~~ done — dry_run input on release.yml, uncommitted
   ~~10. Verify the v0.2.1 bundles with `cosign verify-blob` (needs cosign on PATH); publish `checksums.txt.sigstore.json` mention in the footer so users know how to verify.~~ done — five bundles verified with cosign; footer updated
   ~~11. Add a release checklist to the repo (the go-release skill phases, shortened) and document the `gh release create` manual path as a fallback when CI signing fails.~~ done — RELEASE.md
   ~~12. Add `goreleaser check` plus a config drift test to CI (catches schema breaks early).~~ done — goreleaser check step in ci.yml; no drift test
   ~~13. Make Dependabot group its updates so 3 PRs do not pile up while a rewrite lands.~~ done — already grouped in dependabot.yml
   ~~14. Fix the asset naming oddity `complaints-mcp_.0.2.1_Linux_x86_64.tar.gz` (underscore before the dot) in `name_template`; confirm Windows arm64 excluded by `ignore: goos: windows, goarch: arm64` is intended.~~ done — single-line name_template; windows arm64 excluded on purpose
   ~~15. Smoke-test the `.deb` and `.rpm` packages on a clean container (built, never installed); check the SBOM files are valid (syft output) and attach the right one per archive.~~ done — deb and rpm unpacked and run; SBOMs are valid SPDX, none for packages
   ~~16. Export check on the committed tree (build from `git archive v0.2.1`); real `go install` after the hook allows it, or document the release-asset path.~~ done — git archive v0.2.1 builds clean; go install blocked by the hook
   ~~17. Add the module to the proxy watch: confirm `go get ...@v0.2.1` works from a clean module; check `pkg.go.dev` renders the module at v0.2.1.~~ done — proxy.golang.org serves v0.2.1; pkg.go.dev lists it; local go get blocked by the hook
   ~~18. Run `govulncheck` against the released binary, not only the source.~~ done — 0 vulnerabilities
5. Decide whether 0.x releases are marked pre-release (`release: prerelease: auto`; v0.2.1 shows `pre=false` on GitHub). **→ owner decision, TODO_LIST.md**
   ~~20. GitHub Release or an explanatory note on `v0.1.0`, and on the empty `v0.2.0` (public tag, red run, no assets).~~ done — GitHub Release notes on v0.1.0 and v0.2.0
   ~~21. Add `CODEOWNERS` or branch protection so tags are not pushed without a green dry run.~~ done — .github/CODEOWNERS; branch protection not set
   ~~22. Shorten the release footer loop: keep only what is true today, add channels one at a time.~~ done — footer rewritten
   ~~23. `README.md` install section: point at the v0.2.1 release assets and `go install`; review the docs for leftover references to Homebrew, Nix or Docker installs.~~ done — README.md Install section
   ~~24. Update `FEATURES.md` with the release state (signed artifacts, SBOMs, package formats).~~ done — FEATURES.md Releases section
   ~~25. Rewrite `CONTRIBUTING.md` or delete it and document why.~~ done — CONTRIBUTING.md rewritten
6. File (repo: BuildFlow): the hook's docs check warns 21 times that BuildFlow's own commands are missing from this repo's README; diagnose before filing. **→ open, TODO_LIST.md**
7. File (repo: BuildFlow): the `--fix` run of brandid-lint inserts `Name()` stubs into brands whose `String()` is a storage key. **→ open, TODO_LIST.md**
8. File (repo: BuildFlow): `golangci-lint-auto-configure` emits a config that fails verification on golangci-lint 2.15.0, and it cannot bootstrap without a config. **→ open, TODO_LIST.md**
   ~~29. File (repo: cosign-installer): the cosign deprecation at the source; pin `cosign-installer` and record the working version pair (goreleaser-action v7.3.0, cosign 2.20.4).~~ **NOT-DO — no deprecation in the v0.2.1 run log.**
9. Rebuild the stale BuildFlow binary, then rerun the full pipeline. **→ open, TODO_LIST.md**
10. Explain the "gomod-check 1 fixed" and "go-mod-tidy rewrote go.sum" messages that left no tracked change. **→ open, TODO_LIST.md**
11. Register the server in the global `crushrc` (recipe in `README.md`), then run `/complaints:triage` once on a real project. **→ open, TODO_LIST.md**
12. Write the second live Crush check (`list_complaints`, `/complaints:triage`) into a short status note so the next session trusts it. **→ open, TODO_LIST.md**
13. Repoint `.crush` to `/mnt/hot/crush/complaints-mcp` (needs sudo). **→ open, TODO_LIST.md (needs sudo)**
14. Confirm the auto-commit daemon is still wanted on `master`; it produced heuristic commits on the branch and may do so again. **→ owner decision, TODO_LIST.md**
    ~~36. Trash or keep the untracked `complaints-mcp` binary in the repo root (ignored by git, stale build artifact).~~ done — the binary was already gone
    ~~37. Remove the session leftovers `~/.cache/complaints-mcp`, `/tmp/cm_crush` and `/tmp/cm_probe*` once no check needs the cache.~~ done — trashed on 2026-12-06
    ~~38. Record the subagent fallback rule in `AGENTS.md`, after looking up what the rule says.~~ done — AGENTS.md Subagents section
15. Commit messages: accept the auto-commit daemon history and squash on merge, or rewrite the branch with real messages. **→ owner decision, TODO_LIST.md**
16. Verify the tool names on Crush v0.105 (`mcp__complaints__<tool>`); v0.104 was verified live. **→ open, TODO_LIST.md (v0.104.0 installed)**
17. Decide whether `resolve_complaint` must require a resolution note (optional today) and whether `list` shows only the current project by default. **→ owner decision, TODO_LIST.md**
    ~~42. An AGENTS.md snippet (or a skill) that tells agents when and how to file an actionable complaint.~~ done — docs/AGENT_SNIPPET.md
18. Import tool for 0.1.0 records that fail validation (report what was skipped and why). **→ open, TODO_LIST.md**
    ~~44. Shell completion for the CLI: `complaints-mcp list --project` completion from the stored labels.~~ done — cmd/complaints-mcp/completion.go with tests
19. Decide on a Streamable HTTP transport for clients that cannot start processes. **→ owner decision, TODO_LIST.md**
    ~~46. Restart the Go language server so the diagnostics for the deleted `cmd/server/main.go` disappear.~~ done — language servers restarted on 2026-12-06

## g) Questions I cannot answer myself

1. May I commit the pending work on `master` myself now (two docs, two reports), or does the auto-commit daemon own commits on this branch? It has not picked anything up since 13:45.
2. Do you want Homebrew, Nix or Docker channels at all, and should `v0.2.0` and `v0.1.0` get a GitHub Release or a "use 0.2.1" note?
3. May `buildflow --fix` and `buildflow format` run without asking, and may I close the 18 issues, the 2 Dependabot pull requests, PR #67 and the merged branch?
