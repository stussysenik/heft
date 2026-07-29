# OpenSpec Conventions — heft

This folder IS the task queue (owner ruling). Repo contract: `/CLAUDE.md` (root). This file
governs how changes are written and executed here. Teacher devises changes; Student
attacks tasks — the split only works if every change is executable without re-deriving intent.

## Product doctrine (the moat — encode it, never dilute it)

- **Set arithmetic over tokens**: the unfair advantage is that heft owns the corpus. Every
  lens reads against the baseline of every project on the disk, so "this file is unusual" is
  a factual claim with evidence, not a vibe. No model, no inference, no embeddings.
- **Three views, each building on the last**: Atlas (what is on this disk) → Lenses (how was
  it written) → Keyword Sheets (what does it mean). Each layer is a distinct abstraction;
  never conflate them.
- **Code for designers**: not teaching designers to read source, but giving them a vocabulary
  to discuss code structure with engineers. The keyword sheet is the Rosetta Stone between
  the AST and the design critique.
- **Direction, not verdict**: heft reports; linters judge. Direction is an annotation on a key,
  not a verdict on a codebase. "Error handling is sparse" is a fact; "error handling is bad"
  is an opinion.

## Change anatomy

```
openspec/changes/<verb-led-id>/
  proposal.md   # Why / What Changes / Capabilities / Footprint estimate / Non-goals
  design.md     # only when architecture needs trade-off discussion
  tasks.md      # phased checkboxes; the executor's contract
  specs/<capability>/spec.md  # ## ADDED|MODIFIED|REMOVED Requirements, ≥1 #### Scenario: each
```

- **Footprint estimate** is required in proposals: quantize the expected file/LOC state
  (current → target per surface). Grounded numbers beat adjectives.
- Validate before sharing: `openspec validate <id> --strict --no-interactive`.

## Execution discipline

- Every `tasks.md` declares phase dependencies at the top (e.g. "Phases 1–3 independent;
  Phase 4 consumes all three"). An executor may fan out independent phases across sessions;
  dependent phases run in order. If it isn't stated, assume sequential.
- **Ledger rule (same-commit ticking)**: checkboxes tick in the same commit that lands the
  work. Cross-change overlaps name the other change and tick both ledgers in whichever
  commit lands first.
- **Binary truth**: no box ticks without terminal-verified evidence (go vet, go build, go
  test output, or a named TUI session). "Compiles" is not "works".
- Sequencing authority: `status.sh` board → the most recently touched change is the queue
  head → everything else is backlog. Ticking a task updates the board automatically.

## Non-negotiables

- Go only. No third language. No model/inference/embeddings.
- Additive over invasive; never delete/orphan existing lens profiles or scan data.
- Every lens must have a corresponding test that renders profiles at fixed sizes and
  asserts on output.
- Keyword sheets must cite at least one READINGS entry for non-obvious pattern descriptions.
- Verify on a real build before claiming done (`./verify.sh` green).
