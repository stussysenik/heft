# heft

A terminal atlas that ranks projects on your disk by language, size, and shared tokens.

**Reviewed 2026-11-27** · 2026-07-29 → 2026-07-29 · 2 commits

- **What it is** — Go TUI that scans a directory tree and opens a keyboard-navigable HUD with a relation pane.
- **Focus** — Find which projects overlap by dependency and language instead of guessing from names.
- **Learning outcome** — Move between projects, relations, and keyword sheets without leaving the terminal.
- **Innovation** — Source and manifest tokens drive rarity-weighted Jaccard, so distinctive dependencies decide similarity while universal languages do not.
- **Build** — one-day build, 2 commits

## Screenshots / evidence

Executed `go run . --list` on 2026-11-27:

```
217 projects  22,659,438 lines of code

unsloth_studio                      5,256,809  Python         ~ infinite-checklist (11%)
valoric-svelte                      2,998,702  Rust           ~ valoric-flutter (62%)
```

## Run

```bash
heft
heft -root ~/src
heft -r
heft --list
heft --json
go build -o ~/.local/bin/heft .
go test ./...
```
