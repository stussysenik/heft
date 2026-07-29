# Design: Add Keyword Sheets

## Architecture

Keyword sheets sit on top of the existing lens system. They don't replace or
modify lenses — they read lens output and map it to semantic concepts.

```
Lens (shape/control/goIdiom) → Profile (count per key) → Keyword Matcher → Concept + Reading
```

The key insight: lenses already extract discrete tokens (e.g. `err-check`,
`defer`, `early-return`). Keyword sheets are a *mapping layer* over these tokens,
not a new extraction mechanism.

## Two Implementation Paths

### Path A: Static keyword registry

Define keyword sheets as Go structs with hardcoded pattern→concept mappings.
Each sheet declares which lens keys it reads and what direction they imply.

**Pros:** Simple, no external dependencies, easy to test, deterministic.
**Cons:** Adding new concepts requires code changes, not data changes.

### Path B: Data-driven keyword registry

Define keyword sheets as YAML/JSON files loaded at runtime. Each sheet declares
lens keys, concept descriptions, and direction annotations.

**Pros:** Adding concepts is a data change, not code. Non-programmers can contribute.
**Cons:** More complex loading/validation, runtime overhead, type safety concerns.

### Recommendation: Path A (static)

For v1, Path A is correct. The unfair advantage is set arithmetic over discrete
tokens — we should keep the mapping layer as code, not data. If keyword sheets
prove valuable, Path B is a natural evolution (the data model is identical).

## Integration Points

1. **`internal/lens/`** — existing lens profiles provide the token counts
2. **`internal/tui/`** — new view that renders keyword sheets for selected file/project
3. **`DOCS/design/LENSES.md`** — update with keyword sheet design decisions

## Direction Annotations

Each keyword concept has a Direction (Better/Worse/Neutral) relative to context.
This is NOT a verdict — it's a reading. Example:

- "Error handling is sparse" → Direction: Worse (for production code)
- "Error handling is sparse" → Direction: Neutral (for throwaway scripts)

Direction is always contextualized by the project type, never absolute.
