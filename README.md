<p align="center">
  <br/>
  ◯ ─────────── ◯
  <br/><br/>
  <img src="assets/flint-mark.svg" width="120" alt="flint logo">
  <br/><br/>
  <strong>F L I N T</strong>
  <br/><br/>
  ◯ ─────────── ◯
  <br/>
</p>

<p align="center">
  <strong>Version-controlled memory for AI coding agents.</strong>
  <br/>
  <sub>Agents keep memory in flint. A decision you carve stays as a commit — the next session starts from that spark.</sub>
  <br/>
  <sub>Local-first · Deterministic (no LLM) · Auditable · 18 harnesses</sub>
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
  <img src="https://img.shields.io/badge/release-v1.53.0-blue" alt="v1.53.0">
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
  <a href="#agents">Agents</a> ·
  <a href="docs/COMPARE.md">Compare &amp; FAQ</a>
</p>

**What if your agent's memory had Git?**

A coding agent forgets when the session ends. It relearns the architecture, reopens a decision already settled, and walks back into a pitfall you fixed yesterday. Skilled, and amnesiac.

flint does not dump raw session transcripts or spend extra LLM calls summarizing chat logs. It keeps decisions, conventions, and gotchas. Until you say what a candidate changes, it stays `pending`. Once promoted, every change is a commit in local Doltgres — auditable, diffable, and recoverable.

The next session starts from that spark. Injection stays minimal. Search stays complete. flint does not speak first. Memory here is the stone you strike to make fire.

<p align="center">
  <img src="assets/flint-demo.gif" width="880" alt="flint 60-second terminal demo — Learn, Preserve, Recall, Supersede, and Audit">
</p>
<p align="center"><sub>60-second walkthrough — <strong>Learn → Preserve → Recall → Audit</strong> (recorded live on synthetic data).</sub></p>

---

## Quick Start

Go from zero to version-controlled agent memory in under two minutes:

```bash
# 1. Install the prebuilt binary (sha256-verified) to ~/.local/bin
curl -fsSL https://raw.githubusercontent.com/synuns/flint/main/scripts/install.sh | bash

# 2. Start local Doltgres and migrate (embedded Docker compose; no repo clone)
#    No Docker? Run: flint setup --engine native
flint setup

# 3. Record a decision — lands pending until promoted with a claim
echo '{"topic":"api gateway","summary":"The API gateway retries idempotent POSTs twice","confidence":0.8,"tags":["adr"]}' | flint write knowledge
flint pending                             # review queue — interactive TUI or suggested command
flint approve --id 1 --claim decision     # carved as a Doltgres commit

# 4. Next session starts with that spark — and full search recalls it on demand
flint hot --session next                  # minimal budgeted [flint] context block
flint read gateway                        # deterministic recall
flint audit --limit 3                     # inspect the commit trail
```

Want to verify your setup safely without touching real data? Run `flint doctor --check smoke` (exercises connect, hook detection, demo write/read/inject, and cleanup in an isolated `_demo` database) or load synthetic data with `flint seed --demo`.

### Connect Claude Code (recommended first harness)

```text
/plugin marketplace add synuns/flint
/plugin install flint@flint
```

The plugin needs the `flint` binary on your `PATH` — hooks and the MCP server both call it.

### Connect other coding agents

```bash
flint setup --mcp
```

Detects installed harnesses (Codex, Gemini, OpenCode, Copilot, Cursor, Qwen, Devin, Cline) and registers the local MCP server via each native CLI; file-based harnesses get doctor checks and adapter docs. Default DSN `postgresql://flint:flint-dev@localhost:5434/flint` (`FLINT_DSN` to override); undo with `flint teardown`. Hooks: SessionStart (`session-start`), PostCompact (`compact`), Stop (`session-end`), UserPromptSubmit (correction filter) — `flint setup --exposure normal|minimal` trims the session-start injection.

Other install paths:

- **go install** — `go install github.com/synuns/flint/cmd/flint@latest` (version from build info; refresh via `flint update`).
- **Homebrew (source build, macOS)** — `brew tap synuns/flint https://github.com/synuns/flint && brew install synuns/flint/flint`.
- **Manual download** — the [releases page](https://github.com/synuns/flint/releases) attaches binaries, `checksums.txt`, and the plugin zip.

> Every release artifact ships with SLSA build provenance — verify a downloaded file with `gh attestation verify <file> --repo synuns/flint`.

Full walkthrough: [docs/QUICKSTART.md](docs/QUICKSTART.md)

---

## Why flint

- **Versioned like code** — every write, approval, and replacement is a Doltgres commit: `audit`, `diff`, `--as-of` time travel, and `restore --drill`.
- **Curated, not dumped** — raw session transcripts are never saved; candidates stay `pending` until promoted with a claim (`flint approve --claim`).
- **Deterministic, no LLM** — search, ranking, dedup, and decay are pure code: zero API cost, works completely offline.
- **Local-first** — runs on your machine (Docker managed or Docker-free `--engine native`). No cloud, no account, no telemetry.
- **Non-interference by design** — budgeted injection, silent fail-open hooks, data is never an instruction.
- **18 harnesses** — a Claude Code plugin, native MCP for the rest.

### How flint differs from typical agent memory tools

| Typical conversation memory | **flint** |
| :--- | :--- |
| Captures raw chat transcripts | Keeps vetted decisions, conventions, gotchas, and open work state |
| Calls an LLM to summarize & extract | 100% deterministic code — zero LLM API cost, reproducible offline |
| Appends into an opaque store | Commit-level version history in Doltgres (`audit`, `diff`, `restore`) |
| Injects growing summaries | Minimal budgeted `[flint]` spark at session start, full search on demand |
| Cloud or single-tool lock-in | Local-first data ownership across 18 coding harnesses |

Looking for an honest comparison against `CLAUDE.md`, `claude-mem`, `Mem0`, and `Letta` — including **when not to use flint**? Read [docs/COMPARE.md](docs/COMPARE.md).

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

Three disciplines keep memory compounding instead of rotting. **Collection is bounded** — unproven candidates land as expiring, hash-deduped `pending` rows, never raw session dumps. **Promotion is judgment** — `flint approve` requires a claim about what the knowledge changes. **Value is proven after the fact** — unrecalled knowledge decays out of ranking by metabolism, not hand-cleaning.

<p align="center">
  <img src="assets/flint-lifecycle-en.svg" width="880" alt="flint session lifecycle: memory compounds">
</p>

### Local Dashboard

Inspect session-start intake, recall loop health, and activity locally with `flint report --serve` (localhost only):

<p align="center">
  <img src="assets/flint-dashboard-en-dark.png" width="880" alt="flint dashboard — session-start summary, memory loop band, activity heatmap">
</p>
<p align="center"><sub>The local dashboard — <code>flint report --serve</code>, synthetic demo data.</sub></p>

---

## Why it's safe

- **Local and offline.** flint, your harness, and Doltgres all run on your machine — no cloud service, no account, no telemetry.
- **Non-interference.** Minimal injection, full search; hooks are non-blocking with timeouts; a flint failure is a silent skip (exit 2); warnings fire only on threshold breach; the `[flint]` block is data, never an instruction.
- **Minimal injection — evidence principle.** Injection effect is measured through weekly rollup consumption only — no new live queries. With no budget left, nothing is injected.
- **You own the data.** Everything lives in your Doltgres and `~/.flint` — export (`flint export`, PAM with optional Ed25519 signature), `age`-encrypted backups, secrets scanned on write and backup.

---

## Commands

Two record types live side by side: **knowledge** (claims about the world — a write without a claim lands pending; `flint approve --claim` is the promotion gate) and **work state** (intent — recorded unconditionally, composited into the `hot` snapshot while open).

Commands and exit codes are in the [CLI contract](docs/contracts/cli.md). `flint help` prints the live list. `flint sync` moves knowledge to a Doltgres remote; unused entries decay daily.

**Exit codes:** 0 success (zero-hit `read` also exits 0 — silent in text mode, `{"hits":0}` with `--json`) · 1 error · 2 storage failure · exit 3 — invalid input (valueless trailing flags, bad `--status` / `--as-of` values, schema violations on `write`).

`flint read` falls back word-by-word when the phrase query returns nothing — the fallback re-ranking fuses each row's recall count as an additive signal. Every hit reinforces the entry (`recall_score`), unused entries decay daily, and `flint maintain --decay-audit` lists archive candidates — archiving always requires your approval.

### Interactive TUI

Bare invocations on a TTY open interactive screens: `flint setup` (wizard), `pending`, `export`, `report`, `flint read`, `flint tuning`, and opt-in `flint maintain --tui`. Piped runs and any flag keep the plain output unchanged.

Operations: [docs/RUNBOOK.md](docs/RUNBOOK.md) · Tuning: [docs/TUNING.md](docs/TUNING.md) · Metrics: [docs/METRICS.md](docs/METRICS.md) · Benchmark: [docs/BENCHMARK.md](docs/BENCHMARK.md) · Performance: [docs/PERF.md](docs/PERF.md) · Docs index: [docs/README.md](docs/README.md)

---

## Agents

Claude Code runs flint through the plugin above. Every other harness runs it locally via MCP — Codex, Gemini, Cursor, Copilot, OpenCode, Qwen, Devin, Cline, Windsurf, Zed, Amp, VS Code, Continue, Goose, Trae, OpenClaw, Hermes — 18 harnesses in total, [full list in the adapter docs](docs/adapters/). AIs without a local runtime use the bridge: `flint brief [query]` pastes a masked, read-only context block (active knowledge only, secrets redacted, `[flint]` data marker) into any chat — bring answers back via low-confidence `flint write knowledge` or `flint import`; both land pending for review.

---

## Further reading

- Walkthrough: [docs/QUICKSTART.md](docs/QUICKSTART.md)
- Comparison & FAQ: [docs/COMPARE.md](docs/COMPARE.md)
- Operations: [docs/RUNBOOK.md](docs/RUNBOOK.md)
- Tuning: [docs/TUNING.md](docs/TUNING.md)
- Metrics: [docs/METRICS.md](docs/METRICS.md) · Benchmark: [docs/BENCHMARK.md](docs/BENCHMARK.md) · Performance: [docs/PERF.md](docs/PERF.md)
- [Full changelog](docs/HISTORY.md)
- Decision records (ADR): [docs/adr/](docs/adr/)
- Adapter guides: [docs/adapters/](docs/adapters/)

---

```
flint/
├── cmd/flint/          # entry point
├── lib/                # store · query · db · cli · backup · mcp
├── flint-plugin/       # Claude Code plugin
├── docs/               # PLAN · RUNBOOK · TUNING · COMPARE · ADR · adapters
└── docker-compose.yml  # Doltgres on 5434
```

---

## License

flint is open-source software released under the [MIT License](LICENSE).

---

<p align="center">
  <em>Agents keep memory in flint.</em>
  <br/><br/>
  <strong>F L I N T</strong>
</p>
