# Release Checklist

Tagging `vX.Y.Z` on `master` starts `.github/workflows/release.yml` (GoReleaser, keyless Sigstore bundles). The plain CI workflow never runs the release path, so a green CI run proves nothing about the release. Tags are immutable: proxy.golang.org indexes them minutes after the push, so a broken release is fixed with a new version, never by moving a tag (v0.2.0 has no assets, v0.2.1 is the first signed release).

## 1. Before the tag

Read first, then run the gates.

- [ ] Read `.github/workflows/release.yml` and `.goreleaser.yaml` end to end.
- [ ] Compare each third-party tool's config with its canonical upstream config (cosign installer, syft action, goreleaser-action, the `cosign sign-blob` flags). A dead Nix publisher and an outdated cosign flag form were only found after a failed release.
- [ ] Cut the `CHANGELOG.md` section: `## [X.Y.Z] - YYYY-MM-DD` in Keep a Changelog format, `[Unreleased]` emptied.

```sh
go build ./...
go vet ./...
go test ./... -race -count=1
goreleaser check
```

- [ ] A green CI run exists for the exact commit that will be tagged.
- [ ] Run the dry run of release.yml and wait for green (a workflow_dispatch run with `dry_run=true`).
- [ ] Confirm every channel named in the release footer exists (today the footer only points at the asset downloads; no Homebrew, Nix or Docker channel exists).

## 2. Tag and publish

```sh
git switch master
git pull --ff-only
git tag -a "vX.Y.Z" -m "complaints-mcp vX.Y.Z"   # on a green, clean commit
git push origin master "vX.Y.Z"
gh run watch   # the Release workflow run created by the tag push
```

- [ ] The Release workflow for the tag is green. If signing fails, do not touch the tag, go to section 4.
- [ ] Check assets with `gh release view vX.Y.Z`: archives for linux, darwin and windows on amd64 and arm64 (windows arm64 excluded), `.deb`, `.rpm`, `.apk`, one `.sigstore.json` bundle per asset, one syft SBOM per archive, `checksums.txt`.

## 3. After publishing

```sh
gh release view "vX.Y.Z"
gh release download "vX.Y.Z" --dir "/tmp/complaints-mcp-vX.Y.Z"
cd "/tmp/complaints-mcp-vX.Y.Z"
sha256sum -c --ignore-missing checksums.txt

cosign verify-blob \
  --bundle 'complaints-mcp_X.Y.Z_Linux_x86_64.tar.gz.sigstore.json' \
  --certificate-identity-regexp '^https://github\.com/LarsArtmann/complaints-mcp/\.github/workflows/release\.yml@' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' \
  'complaints-mcp_X.Y.Z_Linux_x86_64.tar.gz'
```

```sh
cd "$(mktemp -d)" && go mod init verify
go get github.com/larsartmann/complaints-mcp@vX.Y.Z
```

- [ ] pkg.go.dev renders the version: https://pkg.go.dev/github.com/larsartmann/complaints-mcp@vX.Y.Z (first visit triggers generation once the proxy has indexed the tag).
- [ ] If the version is a pre-release (an rc or beta suffix), mark it: `gh release edit "vX.Y.Z" --prerelease` (the config uses `prerelease: auto`, which only catches suffixed tags).

## 4. Manual fallback (CI signing failed)

- [ ] Never move the tag. Fix the cause on `master` and cut a new patch version through this checklist.
- [ ] Last resort only: build and sign locally, publish by hand, and say so in the release notes (assets signed locally, not by CI).

```sh
goreleaser release --clean   # fills dist/ with locally signed assets
gh release create "vX.Y.Z" \
  --title "complaints-mcp vX.Y.Z" \
  --notes-file release-notes.md \
  dist/**
```

## 5. What NOT to do

- [ ] Do not tag before the dry run of release.yml is green. The tag push is the release.
- [ ] Do not move or recreate a tag (`git tag -f`, delete and re-push). The proxy keeps the first content forever.
- [ ] Do not trust a local `goreleaser release --snapshot` as release proof. It skips publishing, signing and the CI environment.
- [ ] Do not use `git commit --no-verify` to skip the pre-commit hook without the owner's explicit approval.
