# heft — Decisions

Decision ledger. Who decided what, when, and why.

Format:

```
## DEC-NNN: Title

- **Date:** YYYY-MM-DD
- **Decided by:** session type (Scholar/Teacher/Student) or owner
- **Decision:** What was decided.
- **Rationale:** Why. Cite READINGS if applicable.
- **Supersedes:** DEC-XXX if this replaces a prior decision.
```

---

## DEC-001: Canonical stack is locked

- **Date:** 2026-07-29
- **Decided by:** Teacher (session 1)
- **Decision:** Go, Bubble Tea, Lip Gloss, go/ast. No third language. No model/inference/embeddings.
- **Rationale:** The unfair advantage is set arithmetic over discrete tokens, not ML. Keeping one language and one TUI framework eliminates entire categories of friction. See `CLAUDE.md` for full non-goals.

## DEC-002: Workflow adapted from breakdex-flutter/valoric

- **Date:** 2026-07-29
- **Decided by:** Teacher (session 1)
- **Decision:** Adopt the factory pattern (CLAUDE.md+GEMINI.md as separate files, DOCS/ records, tasks/state.json, status.sh+verify.sh instruments, three session types) from the reference repos.
- **Rationale:** Proven pattern across two production projects. Adapted (not copied) for heft's actual nature.

## DEC-004: GEMINI.md is standalone (not symlink)

- **Date:** 2026-07-29
- **Decided by:** Teacher (session 1, corrected)
- **Decision:** GEMINI.md is a standalone Artisan-MTS Mandate file, never a symlink to CLAUDE.md. They serve different purposes: CLAUDE.md is project law, GEMINI.md is agent operation.
- **Rationale:** Valoric reference has GEMINI.md as a standalone file. The symlink approach collapses two concerns that should be separate — what the project is and how the agent operates.

## DEC-005: tasks/state.json as machine state

- **Date:** 2026-07-29
- **Decided by:** Teacher (session 1, corrected)
- **Decision:** Machine state lives in tasks/state.json (wave, change, gates, next queue, parked items), not derived from git timestamps. status.sh reads from state.json.
- **Rationale:** Git timestamps can't represent gating information, wave planning, or user-parked items. A dedicated state file is the single source of truth for the board, matching the valoric pattern.

## DEC-003: Three views, not one

- **Date:** 2026-07-29
- **Decided by:** Teacher (session 1)
- **Decision:** heft has three planned views: Atlas (current, token-set), Lenses (AST profiles), Keyword Sheets (planned, pattern→meaning bridge).
- **Rationale:** Atlas answers "what is on this disk." Lenses answer "how was it written." Keyword sheets answer "what does it mean." Each layer builds on the previous without conflating them.
