package keyword

import "heft/internal/lens"

// Default is the v1 set of keyword sheets — eight concepts that cover the
// existing lens alphabets (shape, control, goIdiom).
var Default = NewRegistry([]Sheet{
	{
		Name:       "error-handling",
		Patterns:   []string{"idiom:err != nil", "idiom:ignored err", "idiom:panic"},
		Vocabulary: []string{"guard", "error check", "panic", "fail-fast"},
		Reading:    "How errors are checked and propagated. Frequent err checks indicate defensive code; ignored errors and panics outside init are risks.",
		Direction:  lens.Better,
		Refs:       []Ref{{Title: "READ-001"}, {Title: "READ-002"}},
	},
	{
		Name:       "concurrency",
		Patterns:   []string{"idiom:goroutine", "idiom:channel op", "idiom:select", "idiom:sync"},
		Vocabulary: []string{"goroutine", "channel", "select", "mutex", "async"},
		Reading:    "Concurrency model: goroutine and channel counts show how the program decomposes work. Heavy sync/mutex use suggests shared-state coordination.",
		Direction:  lens.Neutral,
		Refs:       []Ref{{Title: "READ-003"}},
	},
	{
		Name:       "guard-clauses",
		Patterns:   []string{"control:early return"},
		Vocabulary: []string{"guard", "early return", "fail-fast", "precondition"},
		Reading:    "Frequency of early returns. A high count means the function validates its inputs up front, which flattens the happy path.",
		Direction:  lens.Better,
		Refs:       []Ref{{Title: "READ-001"}},
	},
	{
		Name:       "deep-nesting",
		Patterns:   []string{"shape:depth:4+", "shape:depth:3"},
		Vocabulary: []string{"nested", "deep", "arrow code", "pyramid"},
		Reading:    "Nesting depth beyond 3 makes control flow hard to follow. Deeply nested code is a candidate for extraction or guard clauses.",
		Direction:  lens.Worse,
		Refs:       nil,
	},
	{
		Name:       "simple-functions",
		Patterns:   []string{"shape:len:0–9", "shape:fanout:0"},
		Vocabulary: []string{"short", "focused", "single-purpose", "leaf"},
		Reading:    "Functions that are short (≤9 lines) and call nothing are pure leaves. High density means the codebase composes well from small units.",
		Direction:  lens.Better,
		Refs:       nil,
	},
	{
		Name:       "type-escapes",
		Patterns:   []string{"idiom:any", "idiom:unsafe"},
		Vocabulary: []string{"any", "interface{}", "unsafe", "untyped", "escape"},
		Reading:    "Uses of `any` and `unsafe` bypass the type system. In Go these are occasionally necessary but high density erodes the confidence static analysis can provide.",
		Direction:  lens.Worse,
		Refs:       nil,
	},
	{
		Name:       "defer-usage",
		Patterns:   []string{"idiom:defer"},
		Vocabulary: []string{"defer", "cleanup", "resource", "finalizer"},
		Reading:    "Defer is Go's idiom for resource cleanup. A function with multiple defers is doing non-trivial resource management.",
		Direction:  lens.Better,
		Refs:       []Ref{{Title: "READ-002"}},
	},
	{
		Name:       "control-complexity",
		Patterns:   []string{"control:goto", "control:label"},
		Vocabulary: []string{"goto", "jump", "label", "spaghetti"},
		Reading:    "Goto and label statements are rare in idiomatic Go. Their presence suggests hand-written state machines or generated code.",
		Direction:  lens.Worse,
		Refs:       []Ref{{Title: "READ-004"}},
	},
})
