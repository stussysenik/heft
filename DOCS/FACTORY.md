# heft — Factory Model

heft is an atlas of the projects on your disk: how big they are, what they are written
in, and how they relate to each other.

`CLAUDE.md` is the law — what must be true. `GEMINI.md` is the Artisan-MTS agent mandate.
This file is the mechanism — how the law is executed and how to verify it was. Where
`CLAUDE.md` and this disagree, `CLAUDE.md` wins and this file is the bug.

## Roles

| Role | Scope |
|------|-------|
| **Scholar** | Study reference code, tools, papers, and UI research → write entries in `DOCS/READINGS.md`. No opinions without a source. No spec text. No implementation. |
| **Teacher** | Brainstorm → converge → write ONE spec as an OpenSpec change (proposal, design, tasks). Zero implementation code. Every non-obvious claim cites a READINGS entry. |
| **Student** | Implement exactly one approved spec. If the spec is ambiguous, stop and flag it. Never improvise around a spec. |

## Loop

1. Identify session type (Scholar / Teacher / Student).
2. Read this file, then `status.sh` + `tasks/dispatcher.sh` to confirm next action.
3. Run `verify.sh --quick` if editing.
4. Read `openspec/changes/` for active work, or `README.md` for project shape.
5. Work the session type to completion.
6. Append one line to `tasks/session.log`.
7. Run `status.sh` to confirm the board reflects reality.
8. Save, then ask for next instructions.

## Records

| Record | Path | Purpose |
|--------|------|---------|
| The law | `CLAUDE.md` | Canonical product, session protocol, gates, stack. Never a copy. |
| Agent mandate | `GEMINI.md` | Artisan-MTS operation, tools, cognition. Never a symlink. |
| Factory | `DOCS/FACTORY.md` | This file. Roles, loop, records. |
| Readings | `DOCS/READINGS.md` | Scholar evidence ledger. Every claim cites a source. |
| Decisions | `DOCS/DECISIONS.md` | Decision ledger. Who decided what, when, and why. |
| Session log | `tasks/session.log` | Append-only thought-trace. One line per session. |
| Lens design | `DOCS/design/LENSES.md` | Lens system design spec. |
| OpenSpec changes | `openspec/changes/` | Active specs. One directory per change. |
| Instruments | `status.sh`, `verify.sh` | Derived board and cumulative gate. |
| Machine state | `tasks/state.json` | Wave, change, gates, next, parked. Every session writes to it last. |
| Dispatcher | `tasks/dispatcher.sh` | Reads state.json, prints next actionable item. |

## Trace

Append one line to `tasks/session.log` at session end:

```
YYYY-MM-DDThh:mm+TZ ROLE summary of what happened
```

## Gates

- `./status.sh` — derived board from `tasks/state.json`: active change, next task, git state.
- `./verify.sh --quick` — `go vet` + `go build`. Done-claim requires full run (`./verify.sh`).
- `./tasks/dispatcher.sh` — reads state.json, confirms what to work on.
- Every gate prints what it did NOT prove. A green run is a claim about exactly the listed layers, nothing more.

## Keyword Sheet Contributions

Keyword sheets live in `internal/keyword` and are changed only through an
OpenSpec Student task. A contribution must:

1. Add or edit a `Sheet` in the static registry with concept name, profile
   patterns, vocabulary, reading, Direction, and references when the reading is
   non-obvious.
2. Match existing lens keys exactly. Sheets read `lens.Profiles`; they do not
   parse source and do not invent patterns.
3. Add matcher tests showing the concept appears for known profile counts and
   stays absent for unrelated profiles.
4. Add or update TUI rendering tests when the visible keyword output changes.
5. Run `./verify.sh` before ticking the OpenSpec ledger.

## Continue Protocol

1. Read `tasks/state.json` — determines current wave, change, task, and any blockers.
2. Run `tasks/dispatcher.sh` — confirms next action.
3. Run `status.sh` — see the full horizon.

After any work (teacher or student):
- Update `tasks/state.json` with results.
- Append one line to `tasks/session.log`: `YYYY-MM-DDThh:mm+TZ ROLE summary`.
- Run `verify.sh` if applicable and record gate results in `state.json`.
- Run `status.sh` to confirm the board reflects reality, run `timeline.sh` to see the full story.
