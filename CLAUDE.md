# heft — Unified Agent Contract (Claude, Gemini & Codex)

An atlas of the projects on your disk: how big they are, what they are written
in, and how they relate to each other. Read this first; it names the decided
stack so you don't re-derive ground truth every session.

## Shared agent entry points

`CLAUDE.md` is the project law — what must be true. `GEMINI.md` is the
Artisan-MTS agent mandate — how the agent operates, which tools it uses, and
the cognitive rules it follows. They are separate files; neither is a symlink
to the other. If they disagree, `CLAUDE.md` wins and `GEMINI.md` is the bug.

## Instruments

Three root entry points make the prose rules below machine-checkable:

- **`./tasks/state.json`** — machine state: wave, active change, gate records,
  next queue, parked items. Every session reads it first and writes to it last.
- **`./status.sh`** — the derived board, read from `state.json`: active change,
  next task, git state. Run it at session start; when it disagrees with an
  assumption, the board wins.
- **`./verify.sh`** — the cumulative binary-truth gate: `go vet`, `go test`,
  build. `--quick` skips tests for the edit loop; a done-claim requires the full
  run, exit 0. Delegates to per-subsystem `verify_*.sh` gates.
- **`./tasks/dispatcher.sh`** — reads state.json and prints the next actionable
  unit. Run this after `status.sh` to confirm what to work on.
- Every gate prints what it did NOT prove. A green run is a claim about exactly
  the listed layers, nothing more.

## Session types — never mixed

A session is exactly one of three lanes. Mixing them is how specs acquire
implementation bias and implementations acquire scope.

- **Scholar session** — study reference code, tools, papers, and UI research
  (Xerox PARC, Tufte, Norman, direct manipulation) → write entries in
  `DOCS/READINGS.md`. No opinions without a source. No spec text. No
  implementation. Dispatched whenever a design decision would otherwise rest on
  confident vibes.
- **Teacher session** — brainstorm → converge → write ONE spec as an OpenSpec
  change (proposal, design, tasks). Zero implementation code. Every non-obvious
  claim cites a READINGS entry. Output is a new change under `openspec/changes/`.
- **Student session** — implement exactly one approved spec. If the spec is
  ambiguous, stop and flag it. Never improvise around a spec — ambiguity is a bug
  in the spec, fixed there, never patched around in code.

| Role | Output | Gate |
|------|--------|------|
| Scholar | `DOCS/READINGS.md` entries | source cited |
| Teacher | one OpenSpec change (proposal + design + tasks) | `openspec --strict` |
| Student | code that ticks the tasks | `verify.sh` green |

## Session start — do this before anything else

0. Identify your session type (Scholar / Teacher / Student). Read
   `DOCS/FACTORY.md` if this is your first session.
1. Run `./status.sh`, then `./tasks/dispatcher.sh` to confirm next action.
2. Run `./verify.sh --quick` if anything will be edited.
3. Read `openspec/changes/` for active work, or the root `README.md` for project
   shape.
4. Only the owner reorders the queue. If a task is owner-gated, stop and surface
   it.

## Canonical product — what heft is

heft is a **code literacy tool**. It makes the structure of source code legible
to people who don't read it for a living — designers, PMs, tech leads, anyone
who needs to understand *how* a codebase was written without reading every line.

The unfair advantage: heft owns the corpus. Every lens reads against the baseline
of every project on the disk, so "this file is unusual" is a factual claim with
evidence, not a vibe.

### The three views

| View | Answer | Mechanism |
|------|--------|-----------|
| **Atlas** (current) | What is on this disk? | Token-set arithmetic: `lang:X`, `dep:Y`, idf-weighted Jaccard |
| **Lenses** (next) | How was it written? | AST extractors → profile monoids → deviation from corpus baseline |
| **Keyword sheets** (planned) | What does it mean? | Named patterns → designer-friendly descriptions → linked references |

### The lens system

Lenses are the core abstraction. A lens reads one alphabet of syntax — shape,
control flow, naming, idiom — and returns a count per key. Profiles are
commutative monoids under Merge, so they fold up a directory tree by addition:
a package's profile is the sum of its files', and no level is ever re-parsed.

The contract: **there is no model here, and nothing that can invent a pattern.**
A lens either found the node or it did not.

Lenses implemented:
- `shape` — declaration length, nesting depth, fan-out (`internal/lens/shape.go`)
- `control` — branch / loop / early-return / goto mix (`internal/lens/control.go`)
- `idiom` — Go-specific: err checks, defer, panic, generics (`internal/lens/goidiom.go`)

Lenses planned (from `DOCS/design/LENSES.md`):
- `naming` — identifier morphemes, casing, length distribution
- `surface` — exported:unexported ratio, arity distribution
- `comment` — density, doc coverage on exported declarations
- `churn` — tokens weighted by git recency

### The keyword sheets vision

Keyword sheets are the bridge between code structure and designer
understanding. A keyword sheet maps a programming concept (e.g. "error
handling", "state machine", "concurrency") to:

1. **The pattern** — AST signature that identifies it
2. **The vocabulary** — the specific tokens a lens extracts for it
3. **The reading** — what it means for code quality (Direction: Better/Worse/Neutral)
4. **The references** — links to literature (Xerox PARC, Norman, Tufte, etc.)

This is "code for designers": not teaching them to read source, but giving them
a vocabulary to discuss code structure with engineers. The keyword sheet is the
Rosetta Stone between the AST and the design critique.

## Non-goals — do NOT build these

- **A linter.** heft reports; linters judge. Direction is an annotation on a key,
  not a verdict on a codebase.
- **A code editor or IDE plugin.** heft is a standalone atlas, not a plugin.
- **A model or inference engine.** No embeddings, no ML, no "AI-powered"
  suggestions. The signal is set arithmetic over discrete tokens.
- **Cross-file semantic resolution in v1.** Syntax only, stated plainly wherever
  a lens would otherwise imply more.

## Canonical stack — LOCKED

| Concern | Ruling |
|---------|--------|
| Language | **Go** (single language, no third) |
| TUI framework | **Bubble Tea** (charmbracelet/bubbletea) |
| Styling | **Lip Gloss** (charmbracelet/lipgloss) |
| AST parsing | **go/ast** (stdlib) — tree-sitter planned for multi-grammar |
| Test style | Render frames at fixed sizes, assert on output |
| Build | `go build -o ~/.local/bin/heft .` |
| Cache | `$XDG_CACHE_HOME/heft/<hash>.json` — timestamped snapshot, manual refresh |

## Docs layout

| Path | Purpose |
|------|---------|
| `CLAUDE.md` | This file — the law |
| `GEMINI.md` | Artisan-MTS agent mandate — tooling, cognition, operation |
| `DOCS/FACTORY.md` | Operating manual — how the law is executed |
| `DOCS/READINGS.md` | Scholar output — evidence for claims |
| `DOCS/DECISIONS.md` | Decision ledger — who decided what, when |
| `DOCS/design/LENSES.md` | Lens system design spec |
| `openspec/changes/` | Active specs |
| `openspec/AGENTS.md` | OpenSpec conventions |
| `tasks/state.json` | Machine state — wave, change, gates, queue, parked |
| `tasks/dispatcher.sh` | Next action resolver |
| `tasks/session.log` | Append-only session trace |
| `tasks/timeline.sh` | Unified timeline (session.log + git log) |
| `README.md` | User-facing docs |
| `internal/` | Product code — scan, relate, lens, tui |

## Naming convention

Short, searchable, no synonyms. The compiler's type tells you what it is; the
name is just a handle.

- IDs: single word, lowercase. `p` not `project`, `m` not `model`.
- Types: PascalCase. `Profile`, `Atlas`, `Neighbor`.
- Functions: short imperative. `Of`, `Build`, `Read`, `Merge`.
- Packages: lowercase, single word. `lens`, `relate`, `scan`, `tui`.

## Git policy

- One-line message. Label only. The diff tells the story.
- Commit boundaries: gate passed, task closed, bug fixed. Not every file saved.
- `--root` is the only flag that matters; everything else is convention.

## Where to look

- **Project shape:** root `README.md`
- **Lens design:** `DOCS/design/LENSES.md`
- **Scan mechanics:** `internal/scan/`
- **Relations:** `internal/relate/`
- **TUI:** `internal/tui/`
- **OpenSpec conventions:** `openspec/AGENTS.md`
- **Factory state:** `tasks/state.json`, `tasks/dispatcher.sh`
- **Session history:** `tasks/session.log`, `tasks/timeline.sh`
