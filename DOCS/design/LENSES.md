# Lenses — reading source as design

heft today reads a project as one flat token set (`lang:Dart`, `dep:riverpod`)
and does set arithmetic on it. Lenses apply the same move one level down: read
the *source itself* as a token set, keep the hierarchy, and let the viewer
choose which alphabet of tokens is in play.

Frequency is the raw material. **Deviation from the corpus is the signal.** That
distinction is the whole feature. A tool that reports `if: 412` is a line
counter with extra steps; a tool that reports `if — 2.3× your median` is telling
you something about how this code was written.

The contract from the README holds unchanged: there is no model here, and
nothing that can invent a pattern. A lens either found the syntax node or it
didn't.

---

## 1. The primitive

A **lens** is a named extractor that turns a parse tree into a bag of typed
tokens.

```
Lens : AST → Multiset(Token)
Token = (lens, key, weight)
```

`control` over a Go file emits `{if:41, for:12, switch:6, select:2, goto:0}`.
`shape` emits a nesting-depth histogram. `naming` emits identifier morpheme
frequencies. Each lens owns exactly one alphabet and answers exactly one
question. A lens that needs two alphabets is two lenses.

```go
// Package lens extracts structural profiles from source syntax trees.
//
// A Lens reads one alphabet of syntax — control flow, naming, nesting — and
// returns a count per key. Profiles are monoids: they fold up the directory
// tree by addition, so a package profile is the sum of its files and no level
// is ever re-parsed.
package lens

// Profile is one lens's reading of one node of the tree. It is a commutative
// monoid under Merge, with the empty map as identity.
type Profile map[string]int

// Merge adds src into dst. Folding a directory is Merge over its children.
func (dst Profile) Merge(src Profile) Profile

// Lens is one alphabet. Direction states whether more is better, worse, or
// neither — the editorial act that separates a signal from a statistic.
type Lens interface {
	ID() string
	Langs() []string // empty means language-neutral
	Read(t *sitter.Tree, src []byte) Profile
	Direction(key string) Direction // Better | Worse | Neutral
}
```

## 2. Why it composes

The hierarchy is already a tree: repo ⊃ package ⊃ file ⊃ declaration. Requiring
every lens to return a value in a **commutative monoid** (multisets under `⊎`,
identity `∅`) buys the whole UI:

- **Folding commutes with the tree.** `profile(dir) = ⊎ profile(children)`.
  Leaves are computed once and every zoom level is free — walking up or down
  never re-parses. This is the reason the monoid law is a hard constraint on the
  interface rather than a convention.
- **Lenses compose by product.** Lighting `{control, naming}` is `Lens₁ × Lens₂`
  — still a monoid, still folds. Toggling is selecting a sub-product; there is
  no special case to write.
- **Diff is the same operator.** heft's `both / only A / only B` on relations
  generalises verbatim to profiles. New alphabet, existing arithmetic.
- **Ranking is a weighting on the free monoid.** idf over the local corpus,
  already implemented in `internal/relate`.

The honest scope: this is a monoid-valued functor over a tree. Nothing more
categorical is claimed, and nothing more is needed — that one law is what makes
toggling cheap and zooming instant.

## 3. What makes this design and not `cloc --verbose`

Four rules. This is where the taste lives.

1. **Signature, not census.** Never a bare count. Show this node's shape against
   the baseline of every project on the disk. heft already owns that corpus;
   that is the unfair advantage and no general-purpose tool has it.
2. **Rarest first.** The same idf instinct as relations. `context.Context` in Go
   is noise. `unsafe.Pointer` is the headline.
3. **One alphabet at a time, ranked bars, absolute and relative.** The existing
   language-breakdown block is already the right visual grammar. Reuse it
   wholesale so the eye learns one form and reads every lens with it.
4. **Every number is addressable.** Any bar can be pressed to reach the lines
   underneath it. A profile you cannot fall into is a poster, not an instrument.

## 4. The catalogue

### Language-neutral

Node-kind counting over any tree-sitter grammar.

| Lens | Emits | Reads as |
|---|---|---|
| `shape` | declaration length, fan-out, nesting-depth histogram | flat or deep |
| `control` | branch / loop / early-return / `goto` mix | linear vs. state machine |
| `naming` | identifier morphemes, casing, length distribution | the house dialect |
| `surface` | exported:unexported ratio, arity distribution | API discipline |
| `comment` | density, doc coverage on exported declarations | |
| `churn` | tokens weighted by git recency | where the code is alive |

`surface` is syntactic only — tree-sitter gives syntax, not types. It counts
what is spelled exported, not what is reachable.

### Per-language idiom

The "what's good for each language" half. These are hand-written opinions per
grammar, never inferred, and each key carries a `Direction`.

- **Go** — `err != nil` density, `defer`, channel/`select`/mutex mix,
  `interface{}`/`any` escapes, `panic` outside `init`, generic instantiation.
- **Swift** — `guard` vs. nested `if let`, force-unwrap `!` density,
  `@MainActor`, `async let` vs. bare `Task {}`, protocol:class ratio.
- **Dart / Flutter** — `StatefulWidget`:`StatelessWidget`, `setState` density
  vs. provider count, `const` constructor coverage, `build()` length.
- **TypeScript** — `any` escapes, `as` assertions, discriminated-union density,
  hook call shape.

Direction is what separates this from trivia. Force-unwrap density means
something. `if` count does not, and is marked `Neutral`.

## 5. The view model

```
View = (Scope, LensSet, Ordering, Baseline)

  Scope    ⊂ tree                                     where you are standing
  LensSet  ⊂ lenses                                   which alphabets are lit
  Ordering ∈ {rarity, count, deviation}
  Baseline ∈ {corpus, language-cohort, sibling, none}
```

Four orthogonal dials; everything on screen is derived from them. `Baseline` is
the one that carries the most weight — "this file against every other Dart file
you have written" is a sharper and more useful question than "this file against
all code," and the language-cohort baseline is what makes idiom lenses legible.

## 5.1 Keyword sheets

Keyword sheets are the semantic layer above profiles:

```
Profiles + Registry → []MatchResult
```

They do not parse source and they do not infer intent. A sheet is a static
mapping from profile keys to a concept name, designer vocabulary, a reading, a
Direction, and optional references. Matching is deterministic set arithmetic:
`shape:depth:4+` either appears in the profile or it does not.

The v1 registry lives in `internal/keyword` and covers the existing lens
alphabets: shape, control, and Go idiom. The TUI renders matching sheets in the
detail pane after `PROFILE`; `tab` focuses the keyword pane when matches exist,
and `j/k` moves through the selected concept sheet. The expanded sheet shows
the concept, direction, reading, vocabulary, and concrete evidence counts.

Direction remains contextual, not a verdict. A `Worse` keyword is a reading
relative to the code's intended use, not a linter failure.

## 6. Unit of interest — decision

**The unit is the package (directory), with the file as the leaf you can fall
into.** A profile over a whole 124k-line project regresses to the corpus mean
and says almost nothing; the interesting variance lives between packages of the
same project.

This does mean heft grows a third pane and stops being purely a project atlas.
That is the cost, and it is worth paying: the atlas answers *what is on this
disk*, lenses answer *how was it written*, and they share one navigation model
(scope down, fold up). Project-level profiles remain available as the top fold —
they are the same computation at depth zero.

## 7. Boundaries

- No verdicts. Lenses report; linters judge. Direction is an annotation on a
  key, not a score on a codebase.
- No cross-file semantic resolution in v1. Syntax only, stated plainly wherever
  a lens would otherwise imply more.
- No model, no embeddings, no inference. Unchanged from relations.

## 8. First slice

`internal/lens` with the `Lens` interface and monoid fold, tree-sitter Go
grammar only, three lenses — `shape`, `control`, and Go `idiom`. Corpus baseline
computed alongside the existing scan cache in `internal/scan/cache.go`. Rendered
into the detail pane below `RELATIONS` as a `PROFILE` block, reusing the
language-breakdown bar grammar.

Profiles are pure functions of a parse tree, so the whole slice is unit-testable
end to end with no fixtures beyond a few source snippets — the same shape as
`internal/scan/count_test.go` and `internal/relate/relate_test.go`.

Deferred until that slice reads well: additional grammars, the `churn` lens
(needs git plumbing), and the language-cohort baseline.
