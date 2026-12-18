# Why flint? — Comparison & FAQ

> English documentation. For a Korean overview, see [README.ko.md](../README.ko.md).

**TL;DR:** Most AI agent memory tools capture raw conversations and ask an LLM to compress them. **flint** treats agent memory like engineered knowledge — bounded intake, claim-gated approval, deterministic code (zero LLM calls), and Git-like commits in local Doltgres.

---

## How flint differs in design philosophy

Tools in this space evolve rapidly. The table below compares **core architectural philosophy**, not an exhaustive feature matrix:

| Dimension | `CLAUDE.md` / static markdown | Transcript memory (e.g. `claude-mem`) | General agent memory layers (e.g. `Mem0`, `Letta`) | **flint** |
| :--- | :--- | :--- | :--- | :--- |
| **What gets stored** | Hand-edited static rules | Raw session transcripts & AI summaries | Extracted user/app facts & embeddings | Curated engineering decisions, conventions, gotchas, open work state |
| **How memory enters** | Manual file edit | Automatic capture & LLM compression | LLM extraction pipeline (ADD/UPDATE/DELETE) | Bounded `pending` queue → explicit `flint approve --claim` gate |
| **Ranking & curation** | None (always loaded in full) | LLM / semantic retrieval | Vector / graph / LLM | **100% deterministic code** — zero LLM API cost, works offline |
| **History & recovery** | Repo git history (file-level) | Limited or opaque | Store-dependent | **Doltgres commits** — row-level `audit`, `diff`, `--as-of` time travel, `restore --drill` |
| **Context budget** | Grows unbounded over time | Variable summary injection | Query-dependent | Minimal budgeted `[flint]` data block at session start (`hot`), full search on demand (`read`) |
| **Staleness handling** | Manual cleanup | Accumulates / re-summarizes | Policy / store-dependent | Automatic recall metabolism — unrecalled entries decay out of ranking |
| **Data locality** | Local repo files | Local or API-backed (LLM calls) | Cloud service or self-hosted stack | **Local-first** — no cloud, no account, no telemetry, `age`-encrypted backups |
| **Agent scope** | Harness-specific file | Harness-specific (typically Claude Code) | SDK / app-level integration | **18 coding harnesses** (Claude Code plugin + native MCP) |

---

## Four core design questions

### 1. How is curated knowledge different from storing session transcripts?

A 2-hour debugging session contains dozens of dead ends, superseded hypotheses, and noisy tool outputs — and maybe **two** conclusions worth keeping next week.

- **Transcript tools** record everything and rely on an LLM to summarize it later. If a wrong guess survives compression, it silently pollutes future sessions.
- **flint** never stores raw transcripts. Candidates enter as expiring, hash-deduplicated `pending` rows and only become active memory when promoted with a claim (`flint approve --claim decision`) stating what the knowledge changes.

### 2. Why deterministic code with no LLM?

- **Zero extra API cost and zero latency tax:** Running hooks on SessionStart or searching via MCP never calls an external model or requires an API key.
- **Offline and private by default:** Your engineering decisions never leave your machine to be summarized or embedded by a third-party provider.
- **Predictable, reproducible behavior:** Given the same database and query, `flint read` returns the same ranked result every time. Phrase search falls back word-by-word and fuses recall frequency as an additive signal; you can even verify baseline behavior locally with `flint bench` ([docs/BENCHMARK.md](BENCHMARK.md)).

### 3. Why version-control agent memory with Doltgres?

Code is version-controlled because mistakes happen and context evolves. Agent memory is no different:

- **Audit:** `flint audit` shows who wrote, approved, superseded, or recalled what — down to exact commits.
- **Diff & time travel:** `flint diff <from> <to>` inspects exactly which rows changed; `--as-of` queries memory as it existed earlier.
- **Safe replacement:** Writing an updated rule automatically flags duplicates (`echo`), and `flint approve --id <new> --claim decision --supersede <old>` atomically replaces the outdated entry while preserving full history.
- **Verifiable recovery:** `flint restore --drill` rehearses backup recovery without touching live data.

### 4. When should you NOT choose flint?

Honest tradeoffs matter more than hype. Pick another tool if:

- **You want zero-touch capture of every chat turn with fuzzy semantic search.** flint intentionally separates capture (`pending`) from promotion (`approve`) and uses deterministic retrieval rather than vector embeddings. A transcript/embedding tool fits better if you want "search anything I vaguely mentioned last month."
- **You only need 30 lines of static repo instructions.** A small `CLAUDE.md` checked into git has zero runtime dependencies and is already ideal for static team conventions. flint complements `CLAUDE.md` once decisions, gotchas, and multi-session work state outgrow a static file.
- **You are building a cloud multi-tenant AI application or consumer chatbot.** General memory layers like Mem0 or stateful runtimes like Letta are designed for application-level user personalization; flint is purpose-built for local coding-agent workflows.

---

## FAQ & Troubleshooting

### Do I need Docker to run flint?

**No.** You have three engine options:

1. **Managed container (default):** `flint setup` runs a digest-pinned Doltgres container from a compose file embedded inside the binary (only Docker required, no repo clone).
2. **Docker-free native engine:** `flint setup --engine native` downloads the verified Doltgres binary, registers it as a local user service (`launchd` on macOS, `systemd --user` on Linux), and initializes credentials automatically.
3. **Bring your own Doltgres:** Point flint at an existing loopback Doltgres instance with `FLINT_ENGINE_URL="postgresql://..." flint setup` (or `--engine-url-file PATH`).

### Isn't `flint approve` extra friction?

It is deliberate friction for **knowledge** (claims about how your codebase works) so unverified guesses never become permanent prompt baggage.

- **Open work state** (`flint state open`) requires no approval — it records immediately and appears in `flint hot` while open.
- **Reviewing pending items** takes seconds: bare `flint pending` opens an interactive TUI (`a` approve, `s` supersede, `e` expire), and non-interactive output prints the exact suggested `flint approve` command.

### Will hooks slow down or break my Claude Code sessions?

No — **non-interference is a hard contract**:

- Hooks are non-blocking with strict timeouts.
- If the local database is stopped or unreachable, flint fails silently (`exit 2`) so your coding session continues uninterrupted.
- The `[flint]` session-start block is character-budgeted (default 2,000 chars, or trimmed further with `flint setup --exposure minimal`) and marked strictly as **data, never instructions**.

### How do I test flint safely before using it on real work?

```bash
flint seed --demo          # loads synthetic demo data into an isolated _demo database
flint doctor --check smoke # runs connect -> hook -> demo write/read/inject -> cleanup on _demo
```

Neither command touches your operational database. You can also run `flint bench` on a test engine to reproduce the 3-way (`flint` vs `naive` vs `none`) deterministic benchmark ([docs/BENCHMARK.md](BENCHMARK.md)).

### Can I share one flint memory store across Claude Code, Codex, and Cursor?

Yes. Install the Claude Code plugin (`/plugin marketplace add synuns/flint` → `/plugin install flint@flint`) and run `flint setup --mcp` to auto-register the local MCP server for Codex, Gemini, OpenCode, Copilot, Cursor, Qwen, Devin, and Cline. All harnesses read and write the same local Doltgres store. See [docs/adapters/](adapters/) for all 18 harnesses.

### Quick install troubleshooting

| Symptom | Check / Fix |
| :--- | :--- |
| `flint: command not found` after `install.sh` | Add `~/.local/bin` to your shell `PATH`: `export PATH="$HOME/.local/bin:$PATH"` (Claude Code hooks also require `flint` on `PATH`). |
| `docker not installed` or Docker Desktop not running | Either start Docker or install without Docker using `flint setup --engine native`. |
| Port `5434` is already in use | `flint setup` automatically probes upward for a free loopback port and saves it to `config.json` (or pass `--port N`). |
| `plugin-version-gap` warning in `flint doctor` | Re-run `/plugin install flint@flint` inside Claude Code (or `flint update`) after upgrading the CLI binary. |
| Want a full health check | Run `flint doctor` (30 checks) or `flint doctor --check db`. Full operations guide: [docs/RUNBOOK.md](RUNBOOK.md). |
