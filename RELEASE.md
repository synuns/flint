# Release process

Releases are frequent and almost fully automated. A release ships when a PR
that bumps `VERSION` merges to `main` — CI creates the tag, builds and
publishes everything, and verifies integrity. `flint update` delivers the
new binary to users.

## The five version artifacts

Every release moves these together.
[scripts/release_gate.sh](scripts/release_gate.sh) fails the release when
any one of them drifts:

| # | Artifact | What must change |
|---|----------|------------------|
| 1 | `VERSION` | the new `X.Y.Z` |
| 2 | release badge | `release-vX.Y.Z-blue` in `README.md` and `README.ko.md` |
| 3 | `flint-plugin/.claude-plugin/plugin.json` | `version` field |
| 4 | `docs/HISTORY.md` | a `### vX.Y.Z` entry |
| 5 | `internal/doclint/versions_test.go` | the `TestVersion0XYZMilestone` contract row (v1.47.2 → `TestVersion01472Milestone`) |

The README highlight line (`> vX.Y.Z · …`) must use a version label no
earlier highlight uses — the gate rejects duplicates.

## Before you push

```bash
make release        # docs-sync → release-gate → build
```

`release-gate` also sweeps gofmt, commentlint, docs contract sync, e2e
(when a local engine is up), and cosign sign-verify of the previous
release's `checksums.txt` against the embedded public key (when cosign
and the key are available).

## What CI does on merge (automatic)

`main` push with a new `VERSION` runs the deploy job in
[ci.yml](.github/workflows/ci.yml):

1. creates and pushes the `vX.Y.Z` tag
2. goreleaser — darwin/linux, arm64/amd64, `.mcpb` bundles, plugin zip,
   `checksums.txt`
3. cosign-signs `checksums.txt` (`.sig` asset) when the signing key is
   configured
4. publishes to the MCP Registry
5. attaches SLSA build provenance (users verify with `gh attestation verify`)
6. updates the in-repo Homebrew formula and pushes to `main`

Manual fallback: pushing a `vX.Y.Z` tag directly runs the same deploy.

## After the release

- watch the run: `gh run watch`
- check the release assets: `checksums.txt`, `checksums.txt.sig`,
  attestations
- `flint update` picks the release up and the update notice reaches users
