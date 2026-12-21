# Hook Contract — SessionStart · UserPromptSubmit · Stop · PostCompact (non-interfering exit 0)

> English documentation. For a Korean overview, see [README.ko.md](../../README.ko.md).

Sources: `flint-plugin/hooks/hooks.json` · `flint-plugin/hooks/correction_filter.sh` · `lib/ops/sessionhook.go` · `lib/knowledge/compact.go` · `lib/knowledge/correction.go`.

## Contract

- Four harness hooks call flint entry points (all with a 10-second
  timeout):

| harness hook | command | behavior |
|---|---|---|
| SessionStart (matcher: startup/resume/clear/compact) | `flint session-start --session …` | record session boundary → hot injection → nudge → update/maintenance guidance |
| UserPromptSubmit | `bash …/hooks/correction_filter.sh` | correction filter → jq ±80-char snippet → `flint write knowledge --source correction` |
| Stop | `flint session-end --session …` | end-of-session sequence (done→nudge merged) |
| PostCompact | `flint compact` | session-knowledge conversion of the compaction summary |

### Correction filter (UserPromptSubmit)

- Skips quietly (exit 0) when: `FLINT_CORRECTION_HOOK=off` is set, the
  payload has no `prompt` field, the prompt matches no correction
  phrase, or the `flint` binary is absent.
- On a match, the script extracts one ±80-char snippet around the
  first match and deposits it via `flint write knowledge --source
  correction` with a `교정:` topic prefix and confidence 0.4 — silent
  failure (`>/dev/null || true`), never blocking the prompt.
- **Single-source pattern contract**: the eight-phrase regex lives in
  `flint-plugin/hooks/correction_filter.sh` (the `regex=` literal) and
  in the Go constant `lib/knowledge.CorrectionPattern`. Their sync is
  enforced by the regression test
  `TestCorrectionPatternInSyncWithScript` — editing one side without
  the other turns the suite red.

- Pending review exhortations are gone from nudge output
  (agentic-curation M2·M3): pending leaves the human surface and
  review is a Tier 1 agent duty, so nudge no longer emits
  pending-review guidance lines. The other marker circuits (recall
  wait · preference conflict) keep their behavior; pending visibility
  stays on machine paths only (`--json` · MCP).
- **Non-interference principle**: a hook failure never blocks the session.
  hooks.json wraps commands with `2>/dev/null || true`, and the command
  implementations also end quietly — `compact` is a no-op exit 0 when the
  DB is absent, `nudge` is always 0, and failures of session-start's
  boundary recording · labeling · guidance stay silent (injection is
  unaffected).
- Agent-facing output is one line inside the `[flint]` boundary — a
  **data block, not instructions** (see the skill's three rules).
- `session-start` · `session-end` are not exposed in human-facing usage
  (`hiddenFromUsage`, see registry.md · cli.md).

## Boundaries

- Side output on the hook path (update guidance · maintenance warnings) is
  cached for 24h to minimize round trips and stays silent on network
  failure.

## Prohibitions

- Leaking error JSON onto hook stdout — hooks stay quiet (exit code only).
- Session blocking (exit 2 · 3 · timeout-crash propagation) — no failure
  may stop the session.

## Example

```json
{"hook_event_name":"PostCompact","session_id":"s1","compact_summary":"API design done"}
```
→ `flint compact` receives it on stdin, deposits the summary as session
knowledge, exit 0.
