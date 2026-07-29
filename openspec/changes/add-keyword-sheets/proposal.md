# Proposal: Add Keyword Sheets

## Why

heft currently has two views: Atlas (token-set arithmetic across projects) and
Lenses (AST profiles per project). Both answer structural questions ("what is
here?" and "how was it written?"). Neither answers the semantic question: "what
does this code *mean* for code quality?"

Designers, PMs, and tech leads need a vocabulary to discuss code structure with
engineers. They don't need to read source — they need a Rosetta Stone that maps
programming concepts to designer-friendly descriptions with evidence.

## What Changes

Add a third view: **Keyword Sheets**. A keyword sheet maps a programming concept
(e.g. "error handling", "state machine", "concurrency") to:

1. **The pattern** — AST signature that identifies it (using existing lens
   infrastructure)
2. **The vocabulary** — the specific tokens a lens extracts for it
3. **The reading** — what it means for code quality (Direction: Better/Worse/Neutral)
4. **The references** — links to literature (Xerox PARC, Norman, Tufte, etc.)

This is "code for designers": not teaching them to read source, but giving them
a vocabulary to discuss code structure with engineers.

## Capabilities

- C1: Keyword sheet data model (concept → pattern → vocabulary → reading → refs)
- C2: AST pattern matchers that identify concepts from lens profiles
- C3: TUI view that renders keyword sheets for a selected file/project
- C4: Integration with existing lens system (shape, control, goIdiom)

## Footprint Estimate

- Current: 0 keyword sheet files
- Target: ~5-8 files (model, matchers, view, integration)
- ~800-1200 LOC added across internal/keyword/

## Non-goals

- Teaching designers to read source code
- ML-based pattern detection (set arithmetic only)
- Cross-file semantic resolution (syntax only, stated plainly)
- Keyword sheets for non-Go languages (Go-only per locked stack)
