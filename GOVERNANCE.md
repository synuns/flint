# Governance

flint is a single-maintainer project (BDFL model). Final decisions rest
with the maintainer; discussion happens in issues and pull requests, and
decisions that outlive a PR are recorded as ADRs.

## How decisions are recorded

- **ADRs** — architecture and product decisions with lasting effect live
  in [docs/adr/](docs/adr/) as lightweight, numbered records.
- **Plans** — substantial changes start as a dated plan file with a
  `.spec.md` in [docs/plans/](docs/plans/) before implementation (see
  [CONTRIBUTING.md](CONTRIBUTING.md)).
- **HISTORY** — every release's changelog entry is the public record of
  what shipped and why ([docs/HISTORY.md](docs/HISTORY.md)).

## Contribution path

Small fixes go straight to a PR. Substantial changes open an issue or a
plan file first, so the approach is settled before code moves. Security
reports follow [SECURITY.md](SECURITY.md) — never a public issue.

## Versioning

Releases follow the process in [RELEASE.md](RELEASE.md). The version lives
in `VERSION`; breaking changes bump at least the minor version and are
called out in the changelog entry.
