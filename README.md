# heft

An atlas of the projects on your disk. How big they are, what they're written
in, and — the part that isn't just a line counter — **how they relate to each
other**.

```
heft
```

That's it. It scans `~/Desktop` by default and opens a HUD you navigate with the
keyboard.

```
 HEFT                                        115 projects · 7.8M loc · scanned 2m ago
────────────────────────────────────────────────────────────────────────────────────
PROJECTS                        │ BREAKDEX-FLUTTER
 breakdex-flutter         124k  │ /Users/you/Desktop/breakdex-flutter
 breakdex-mvp              68k  │ flutter · touched 3h ago
 fulala-platform           38k  │
                                │ CODE  123,878 lines · 1,204 files
                                │   Dart            110,404  ██████████████████░░ 89.1%
                                │   Swift             6,102  █░░░░░░░░░░░░░░░░░░░  4.9%
                                │
                                │   data 41k  ·  generated 22k  ·  locks 8k  ·  deps 63
                                │
                                │ RELATIONS  shared signature, rarest first
                                │  ▸ 59% breakdex-mvp          drift fsrs riverpod
                                │    35% clojure-breakdex       drift go_router
                                │
                                │ PROFILE
                                │   shape
                                │     len:0-9          118  ███████░░░░░░░░ 42.1%
                                │
                                │ KEYWORDS concept sheets, deterministic profile matches
                                │   guard-clauses      [better]
                                │     Frequency of early returns. A high count means...
────────────────────────────────────────────────────────────────────────────────────
 ↑↓ move  ·  / filter  ·  ⇥ pane  ·  ⏎ compare  ·  r rescan  ·  q quit
```

## How the relations work

There is no model here, and nothing that can invent a connection. Each project
becomes a **set of discrete tokens** — `lang:Dart`, `dep:riverpod`, `eco:flutter`
— read straight out of its source tree and manifests. Everything else is set
arithmetic:

- **Similarity** — idf-weighted Jaccard: shared weight over total weight. Plain
  Jaccard would rank every Node project as equally alike, because they all share
  `lang:JavaScript`. Weighting by rarity lets the distinctive dependencies decide.
- **Containment** — the asymmetric relation. `A ⊂ B` near 1.0 is the honest way
  to say "A is a smaller cut of B", which symmetric similarity can't express.
- **Difference** — press `⏎` on a relation to see `both` / `only A` / `only B`.

A pair needs at least 3 shared tokens to count as related. Two projects whose
only common ground is one token score 1.0 under any Jaccard variant —
mathematically correct, completely uninformative.

## Lenses and keyword sheets

When Go source profiles are present, heft renders `PROFILE` and `KEYWORDS`
blocks in the detail pane. Lenses count syntax as discrete tokens such as
`shape:depth:4+`, `control:early return`, and `idiom:defer`. Keyword sheets map
those tokens to designer-facing concepts like `guard-clauses`,
`deep-nesting`, and `type-escapes`.

There is still no model or inference engine. A keyword sheet matches only when
its profile key appears in the scanned source. Direction labels (`better`,
`worse`, `neutral`) are readings, not verdicts.

Use `tab` to move focus from projects to relations and keyword sheets when they
exist; `j/k` or arrow keys move through the focused pane.

## What counts as a line

Counting is deliberately opinionated, because the naive version lies:

- **Data is not code.** JSON, YAML, Markdown, SVG, and friends are counted, but
  in their own bucket. One vendored asset dump otherwise outweighs every
  hand-written line on the disk — on a real run that was 32M "lines of code"
  from a single directory.
- **Generated is not authored.** `*.g.dart`, `*.freezed.dart`, `*.pb.go` and
  similar are tracked separately.
- **Lock files are neither.** Separate bucket again.
- **Dependencies and build output are skipped entirely** — `node_modules`,
  `vendor`, `Pods`, `build`, `.dart_tool`, `target`, and the rest.
- A line is a comment when it *starts* with a comment token. `x := 1 // why`
  counts as code, because the line carries logic.

## Usage

```
heft                 # open the atlas over ~/Desktop
heft -root ~/src     # somewhere else
heft -r              # ignore the cache and rescan
heft --list          # plain table, no TUI
heft --json          # full scan as JSON, for piping
```

The scan is cached under your user cache dir. Cold scan of 115 projects and
7.8M lines takes ~4.6s; warm start is ~50ms. The header always shows how stale
the snapshot is, and `r` rescans in place — no TTL guessing.

## Install

```
go build -o ~/.local/bin/heft .
```

## Tests

```
go test ./...
```

The TUI is tested by rendering real frames at fixed terminal sizes and asserting
on them — no driven terminal session. `go test ./internal/tui -v -run DumpFrame`
prints a frame to look at.
