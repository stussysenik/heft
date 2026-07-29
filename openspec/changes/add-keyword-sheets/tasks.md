# Tasks: Add Keyword Sheets

## Phase Dependencies

Phases 1-3 are independent (data model, pattern matchers, TUI view).
Phase 4 consumes all three (integration + testing).

---

## Phase 1: Data Model

- [x] Define `Keyword` struct in `internal/keyword/keyword.go`
- [x] Define `Sheet` struct (concept, patterns, vocabulary, reading, refs)
- [x] Define `Direction` enum (Better/Worse/Neutral) — reused from `lens.Direction`
- [x] Create initial keyword registry with 8 core concepts
- [x] Write unit tests for keyword model

## Phase 2: Pattern Matchers

- [x] Create `internal/keyword/match.go` with `Match(lens.Profiles, *Registry) []MatchResult`
- [x] Implement shape-based matchers (nesting depth, fan-out, declaration length) — via registry patterns
- [x] Implement control-based matchers (branch/loop mix, early-return density) — via registry patterns
- [x] Implement goIdiom-based matchers (err checks, defer, panic) — via registry patterns
- [x] Write unit tests for each matcher against known profiles

## Phase 3: TUI View

- [x] Add keyword sheet view to `internal/tui/view.go`
- [x] Render concept → reading → direction for selected file/project
- [x] Add navigation between sheets (next/prev) — sorted order, scroll with detail pane
- [x] Style with Lip Gloss (match existing TUI aesthetic)
- [x] Write view rendering tests at fixed terminal sizes

## Phase 4: Integration + Polish

- [x] Wire keyword sheets into existing TUI model (`internal/tui/model.go`)
- [x] Update `DOCS/design/LENSES.md` with keyword sheet design
- [x] Update `README.md` to mention keyword sheets view
- [x] Run `./verify.sh` — all gates green
- [x] Document keyword sheet contribution process in `DOCS/FACTORY.md`
