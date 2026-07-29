# heft — Readings

Scholar evidence ledger. Every claim made in a spec, design doc, or decision
must cite an entry here.

Format:

```
## READ-NNN: Title

- **Source:** Author, "Title," Publication, Year. URL if available.
- **Key idea:** One sentence.
- **Relevance to heft:** Why this matters for our work.
```

---

<!-- Entries go below this line. No opinions without a source. -->

## READ-001: Errors are values

- **Source:** Rob Pike, "Errors are values," The Go Blog, 2015. https://go.dev/blog/errors-are-values
- **Key idea:** Go error handling treats errors as ordinary values that should be handled in normal control flow.
- **Relevance to heft:** Supports the `error-handling` and `guard-clauses` keyword readings around explicit checks and early returns.

## READ-002: Defer, Panic, and Recover

- **Source:** Andrew Gerrand, "Defer, Panic, and Recover," The Go Blog, 2010. https://go.dev/blog/defer-panic-and-recover
- **Key idea:** `defer` is used for cleanup after a surrounding function returns, while `panic` and `recover` are less common control mechanisms.
- **Relevance to heft:** Supports the `defer-usage` and `error-handling` keyword readings for cleanup and panic evidence.

## READ-003: Share Memory By Communicating

- **Source:** Andrew Gerrand, "Share Memory By Communicating," The Go Blog, 2010. https://go.dev/blog/codelab-share
- **Key idea:** Go's goroutines and channels encourage communication-based concurrency instead of lock-centered shared memory.
- **Relevance to heft:** Supports the `concurrency` keyword vocabulary around goroutines, channels, select, and shared-state coordination.

## READ-004: Go To Statement Considered Harmful

- **Source:** Edsger W. Dijkstra, "Go To Statement Considered Harmful," Communications of the ACM, 1968. https://homepages.cwi.nl/~storm/teaching/reader/Dijkstra68.pdf
- **Key idea:** Unstructured jumps make program progress harder to reason about.
- **Relevance to heft:** Supports the `control-complexity` keyword reading for `goto` and label-heavy control flow.

## READ-005: Structured Testing and Cyclomatic Complexity

- **Source:** Thomas J. McCabe, "Structured Testing: A Software Testing Methodology Using the Cyclomatic Complexity Metric," National Bureau of Standards, 1982. https://www.mccabe.com/iq_research_nist.htm
- **Key idea:** Control-flow structure can be measured by independent execution paths, which affect testing and understandability.
- **Relevance to heft:** Supports the `deep-nesting` and `simple-functions` keyword readings around local control-flow complexity.

## READ-006: Package unsafe

- **Source:** Go standard library documentation, "Package unsafe." https://pkg.go.dev/unsafe
- **Key idea:** `unsafe` operations step around Go's type safety and portability guarantees.
- **Relevance to heft:** Supports the `type-escapes` keyword reading for syntax that bypasses ordinary static guarantees.
