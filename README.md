<p align="center">
  <br/>
  ◯ ─────────── ◯
  <br/><br/>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/flint-logo-dark.svg">
    <img src="assets/flint-logo.svg" width="120" alt="flint logo">
  </picture>
  <br/><br/>
  <strong>F L I N T</strong>
  <br/><br/>
  ◯ ─────────── ◯
  <br/>
</p>

<p align="center">
  <strong>Long-term memory for AI coding agents.</strong>
  <br/>
  <sub>Your agents get smarter with every session — Claude Code, Codex, Gemini, Copilot, Cursor, and more.</sub>
</p>

<p align="center">
  <a href="README.md">English</a> | <a href="README.ko.md">한국어</a>
</p>

<p align="center">
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white" alt="Go 1.26"></a>
  <img src="https://img.shields.io/badge/DoltgreSQL-versioned_data-2f7d6f" alt="DoltgreSQL">
  <img src="https://img.shields.io/badge/MCP-native-8b5cf6" alt="MCP">
  <img src="https://img.shields.io/badge/harnesses-8-10b981" alt="8 harnesses">
  <a href="https://github.com/synuns/flint/actions/workflows/ci.yml"><img src="https://github.com/synuns/flint/actions/workflows/ci.yml/badge.svg" alt="CI status"></a>
  <img src="https://img.shields.io/badge/release-v1.49.0-blue" alt="v1.49.0">
</p>
<p align="center">
  <sub>8 counts the auto-registration (tier A) harnesses — the full list is in the <a href="docs/adapters/">adapter docs</a>.</sub>
</p>

<p align="center">
  <a href="#quick-start">Quick Start</a> ·
  <a href="#why-flint">Why flint</a> ·
  <a href="#how-it-works">How It Works</a> ·
  <a href="#why-its-safe">Safety</a> ·
  <a href="#commands">Commands</a> ·
  <a href="#agents">Agents</a>
</p>

Every AI coding agent forgets between sessions — the architecture gets re-learned, settled decisions get re-argued, documented pitfalls get rediscovered. flint stores what your agent learns in Doltgres — a database where every change is a commit — and injects that accumulated context at the next session start, so work continues where it left off. No LLM in the loop, no API cost: memory is deterministic, local, and versioned.

<p align="center">
  <img src="assets/flint-dashboard-en-dark.png" width="880" alt="flint dashboard — session-start summary, memory loop band, activity heatmap">
</p>
<p align="center"><sub>The local dashboard — <code>flint report --serve</code>, synthetic demo data.</sub></p>

---

## Why flint

- **Compounding memory** — every new session starts from the previous one's conclusions.
- **Deterministic, no LLM** — ranking and curation are code: zero API cost, works offline.
- **Local-first** — your data stays on your machine. No cloud, no account, no telemetry.
- **Versioned** — every change is a commit: audit, restore, time travel.
- **Non-interference by design** — budgeted injection, silent failure, data is never an instruction.
- **18 harnesses** — a Claude Code plugin, native MCP for the rest.

## Quick Start

```bash
# Install the prebuilt binary (sha256-verified) to ~/.local/bin
curl -fsSL https://raw.githubusercontent.com/synuns/flint/main/scripts/install.sh | bash

# Start Doltgres (embedded compose, digest-pinned) and migrate
flint setup

# Record your first memory — it lands pending until approved with a claim
echo '{"topic":"api gateway","summary":"The API gateway retries idempotent POSTs twice","confidence":0.8}' | flint write knowledge
flint pending                      # review queue — suggests the promotion command
flint approve --id 1 --claim decision
```

The next session starts with that memory in context, and `flint read gateway` finds it.

Other install paths:

- **go install** — `go install github.com/synuns/flint/cmd/flint@latest` (version from build info; refresh via `flint update`).
- **Homebrew (source build, macOS)** — `brew tap synuns/flint https://github.com/synuns/flint && brew install synuns/flint/flint`.
- **Manual download** — the [releases page](https://github.com/synuns/flint/releases) attaches binaries, `checksums.txt`, and the plugin zip.

Optional demo data: `flint seed --demo` loads the embedded synthetic dataset into an isolated demo database.

> Every release artifact ships with SLSA build provenance — verify a downloaded file with `gh attestation verify <file> --repo synuns/flint`.

### Claude Code

```text
/plugin marketplace add synuns/flint
/plugin install flint@flint
```

The plugin needs the `flint` binary on your `PATH` — hooks and the MCP server both call it.

### Other agents

```bash
flint setup --mcp
```

Detects installed harnesses (Codex, Gemini, OpenCode, Copilot, Cursor, Qwen, Devin, Cline) and registers the MCP server via each native CLI; file-based harnesses get doctor checks and adapter docs. The engine compose definition is embedded in the binary — only Docker needed. Default DSN `postgresql://flint:flint-dev@localhost:5434/flint` (`FLINT_DSN` to override); undo with `flint teardown`. Hooks: SessionStart (`session-start`), PostCompact (`compact`), Stop (`session-end`), UserPromptSubmit (correction filter) — `flint setup --exposure normal|minimal` trims the session-start injection.

Full walkthrough: [docs/QUICKSTART.md](docs/QUICKSTART.md)

---

## How It Works

<p align="center">
  <img src="assets/flint-architecture-en.svg" width="880" alt="flint architecture diagram">
</p>

| Phase | What happens |
| :--- | :--- |
| **Inject** | Session-start hook fires `flint hot` — streams a budgeted `[flint]` context block |
| **Work** | Agent reads and writes via CLI or MCP |
| **Record** | `flint write` appends JSONL with hash dedup |
| **Verify** | `flint audit` inspects `dolt_log`; `flint restore --drill` rehearses recovery |

Three disciplines keep the memory compounding. Collection is bounded — unproven candidates land as expiring, hash-deduped pending, never raw session dumps. Promotion is judgment — `flint approve` requires a claim about what the knowledge changes. Value is proven after the fact — unrecalled knowledge decays out of ranking by metabolism, not hand-cleaning.

<p align="center">
  <img src="assets/flint-lifecycle-en.svg" width="880" alt="flint session lifecycle: memory compounds">
</p>

---

## Why it's safe

- **Local and offline.** flint, your harness, and Doltgres all run on your machine — no cloud service, no account, no telemetry.
- **Non-interference.** Minimal injection, full search; hooks are non-blocking with timeouts; a flint failure is a silent skip (exit 2); warnings fire only on threshold breach; the `[flint]` block is data, never an instruction.
- **Minimal injection — evidence principle.** Injection effect is measured through weekly rollup consumption only — no new live queries. With no budget left, nothing is injected.
- **You own the data.** Everything lives in your Doltgres and `~/.flint` — export (`flint export`, PAM with optional Ed25519 signature), `age`-encrypted backups, secrets scanned on write and backup.

---

## Commands

Two record types live side by side: **knowledge** (claims about the world — a write without a claim lands pending; `flint approve --claim` is the promotion gate) and **work state** (intent — recorded unconditionally, composited into the `hot` snapshot while open).

| Command | What it does |
| :--- | :--- |
| `flint setup` | Start Doltgres (embedded compose, digest-pinned) and migrate — `--port N` · `--engine managed-container\|native\|external` · `--engine-url` (external, loopback-only) |
| `flint engine` | Service control for the recorded engine mode — `status` · `start` · `stop` |
| `flint seed --demo` | Load the embedded synthetic demo dataset into an isolated demo database (idempotent; `--reset --yes` removes demo rows only) |
| `flint update` | Self-update to the latest release (checksum-verified; `--check` dry-run) |
| `flint tuning` | Inspect/override threshold keys (`list`/`get`/`set`/`reset`; `what-if` · `status`); a bare TTY call opens the interactive form |
| `flint write <kind>` | Record knowledge from stdin (idempotent) |
| `flint import [path]` | Convert rule files (CLAUDE.md etc.) to pending knowledge; `--format jsonl\|pam` migrates knowledge back in |
| `flint export [--format f]` | Export knowledge as jsonl·md·txt·csv·pam (`--status`·`--tag`·`--since` filters; `.sha256` sidecar; PAM `--sign` Ed25519) |
| `flint index [--vault p]` | Index a markdown vault into `vault_files` (snapshot-diff, one batch commit per diff) |
| `flint read <query>` | Search active knowledge via the recall view (claim `event` excluded — explicit lookup `--claim`); bare TTY call opens the browser; opt-in `--related N` · `--why` |
| `flint hot --session <id>` | Inject context at session start |
| `flint brief [query]` | Masked, read-only brief to paste into any external AI (the bridge) |
| `flint done --session <id>` | Wrap up a session |
| `flint approve --id n` | Promote pending to active — the single claim gate: a row without a claim (or backfill `event`) requires `--claim <decision\|procedure\|lesson\|event>` (missing → exit 3); a write without a claim lands pending regardless of confidence; on an active row `--claim c` reclassifies in place (`{"status":"reclassified",...}` · status·invalid_at untouched · same-claim retry → `{"status":"noop"}` exit 0 · commit `approve: id=N claim <old>→<new> (reclassify)`), `--ids 1,2` applies both paths in bulk |
| `flint state` | Work state (intent) surface — `open --task T [--detail D] [--next A] [--project N] [--session LABEL]` (server-side normalized hash absorbs re-reports of the same open task → one-line JSON `{id, status: open\|updated\|noop}`; the session label — flag first, label-file fallback — lets `flint hot` prioritize the current project's snapshot rows, unresolved keeps the output unchanged), `list [--all]`, `resolve --id N [--by K]`; open rows surface in the hot snapshot (cap `state_snapshot_max`) and stale ones are proposed for resolution by `maintain --stale-state` (approval-gated) — recorded unconditionally, no claim gate |
| `flint maintain` | Curate: check thresholds, invalidate, merge, `--merge-audit` duplicate pair report (multiset Dice, cost-estimated, listing only), `--recall-audit` bad-recall feedback report (listing only — each item carries a report-only `recommend` field, `supersede`·`expire`·`hold`; disposition always via the approval-required subcommands), `--age-audit` staleness report with `suggested_vol` (claim · source defaults, proposal-only), `--age-audit --apply-vol [--yes]` apply the vol suggestions as tag merges (dry-run without `--yes` — approval-gated), `--reaffirm` validity refresh, `--recheck` conditions review, `--gc [--shallow] --yes` dolt garbage collection (operator command — disconnects all sessions; reconnect + schema recheck in the same run), (`--tui` interactive review, opt-in) |
| `flint distill --out DIR` | Emit recall-scored unstamped insights as one aggregate markdown file (`--min-score` overrides `distill_min_score`; emitted rows stamp `distilled_at`, reruns yield the remainder — ADR-0018) |
| `flint audit --limit n` | Show last n commits |
| `flint backup` | Dump to SQL with sha256 checksum (`--encrypt` age at-rest, `--mask` redacted) |
| `flint restore --file f` | Restore from backup (`--drill` rehearses recovery) |
| `flint sync` | Sync knowledge with a Doltgres remote — `remote add/list/remove` (url masked), `push`/`pull [--dry]`; merge conflicts exit 1 with guidance |
| `flint profile` | Profile verdict: evidence + recommendation, `--apply normal\|minimal` |
| `flint status` | Schema version, pending count, hot p95 |
| `flint mcp` | MCP server (read·write·hot·pending·approve·work tools) |
| `flint pending` | Pending review queue with verdicts (promote·merge·expire·hold, `--json`) |
| `flint compact` | Record a compact summary as pending knowledge (PostCompact hook) |
| `flint nudge` | Session-end distillation reminder for markers left by compact (`--clear` closes) |
| `flint doctor --check c` | Health checks (30 checks, subset via `--check`, fail → exit 1) |
| `flint report --days n` | Daily intake·zero_pct·p95·stale report (`--html` static dashboard) |
| `flint diff <from> <to>` | Compare knowledge between two as-of points |
| `flint teardown` | Undo setup (hooks/config; `--purge` also removes data) |
| `flint version` | Print version |

**Exit codes:** 0 success (zero-hit `read` also exits 0 — silent in text mode, `{"hits":0}` with `--json`) · 1 error · 2 storage failure · exit 3 — invalid input (valueless trailing flags, bad `--status` / `--as-of` values, schema violations on `write`).

`flint read` falls back word-by-word when the phrase query returns nothing — the fallback re-ranking fuses each row's recall count as an additive signal. Every hit reinforces the entry (`recall_score`), unused entries decay daily, and `flint maintain --decay-audit` lists archive candidates — archiving always requires your approval.

### Interactive TUI

Bare invocations on a TTY open interactive screens: `flint setup` (wizard), `pending`, `export`, `report`, `flint read`, `flint tuning`, and opt-in `flint maintain --tui`. Piped runs and any flag keep the plain output unchanged.

Operations: [docs/RUNBOOK.md](docs/RUNBOOK.md) · Tuning: [docs/TUNING.md](docs/TUNING.md) · Metrics: [docs/METRICS.md](docs/METRICS.md) · Performance: [docs/PERF.md](docs/PERF.md) · Docs index: [docs/README.md](docs/README.md)

---

## Agents

Claude Code runs flint through the plugin above. Every other harness runs it locally via MCP — Codex, Gemini, Cursor, Copilot, OpenCode, Qwen, Devin, Cline, Windsurf, Zed, Amp, VS Code, Continue, Goose, Trae, OpenClaw, Hermes — 18 harnesses in total, [full list in the adapter docs](docs/adapters/). AIs without a local runtime use the bridge: `flint brief [query]` pastes a masked, read-only context block (active knowledge only, secrets redacted, `[flint]` data marker) into any chat — bring answers back via low-confidence `flint write knowledge` or `flint import`; both land pending for review.

---

## Further reading

- Walkthrough: [docs/QUICKSTART.md](docs/QUICKSTART.md)
- Operations: [docs/RUNBOOK.md](docs/RUNBOOK.md)
- Tuning: [docs/TUNING.md](docs/TUNING.md)
- Metrics: [docs/METRICS.md](docs/METRICS.md) · Performance: [docs/PERF.md](docs/PERF.md)
- [Full changelog](docs/HISTORY.md)
- Decision records (ADR): [docs/adr/](docs/adr/)
- Adapter guides: [docs/adapters/](docs/adapters/)

---

```
flint/
├── cmd/flint/          # entry point
├── lib/                # store · query · db · cli · backup · mcp
├── flint-plugin/       # Claude Code plugin
├── docs/               # PLAN · RUNBOOK · TUNING · ADR · adapters
└── docker-compose.yml  # Doltgres on 5434
```

---

## License

flint is open-source software released under the [MIT License](LICENSE).

---

<p align="center">
  <em>Human notes in Obsidian. Agent memory in flint.</em>
  <br/><br/>
  <strong>F L I N T</strong>
</p>