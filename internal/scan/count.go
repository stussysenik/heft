package scan

import (
	"bytes"
	"strings"
)

// Counts is the line breakdown for one file, language, or project. It is a
// plain value: everything downstream sums these rather than mutating state.
type Counts struct {
	Files   int `json:"files"`
	Code    int `json:"code"`
	Comment int `json:"comment"`
	Blank   int `json:"blank"`
}

func (c Counts) Total() int { return c.Code + c.Comment + c.Blank }

// Add returns the sum of two Counts. Counts are never mutated in place.
func (c Counts) Add(o Counts) Counts {
	return Counts{c.Files + o.Files, c.Code + o.Code, c.Comment + o.Comment, c.Blank + o.Blank}
}

// isBinary reports whether data looks like a binary file. A NUL byte in the
// first 8KB is the same heuristic git uses, and it is right often enough.
func isBinary(data []byte) bool {
	head := data
	if len(head) > 8192 {
		head = head[:8192]
	}
	return bytes.IndexByte(head, 0) >= 0
}

// count classifies every line of data as code, comment, or blank.
//
// A line is a comment when its first non-space token is a comment opener. This
// misses trailing comments (`x := 1 // why`) and counts them as code, which is
// the correct answer anyway: the line carries logic.
func count(data []byte, l Lang) Counts {
	c := Counts{Files: 1}
	inBlock := false

	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)

		if inBlock {
			c.Comment++
			if l.BlockClose != "" && strings.Contains(line, l.BlockClose) {
				inBlock = false
			}
			continue
		}
		if line == "" {
			c.Blank++
			continue
		}
		if l.BlockOpen != "" && strings.HasPrefix(line, l.BlockOpen) {
			c.Comment++
			// A single-line /* ... */ opens and closes on the same line.
			rest := line[len(l.BlockOpen):]
			if !strings.Contains(rest, l.BlockClose) {
				inBlock = true
			}
			continue
		}
		if hasCommentPrefix(line, l.Line) {
			c.Comment++
			continue
		}
		c.Code++
	}

	// strings.Split always yields a trailing empty element for a file ending in
	// a newline. That is not a blank line.
	if len(data) > 0 && data[len(data)-1] == '\n' && c.Blank > 0 {
		c.Blank--
	}
	return c
}

func hasCommentPrefix(line string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(line, p) {
			return true
		}
	}
	return false
}

// generatedMarkers identify files a machine wrote. Counting them as authored
// work overstates every codegen-heavy project (Drift, freezed, protobuf).
var generatedMarkers = []string{
	".g.dart", ".freezed.dart", ".pb.go", ".pb.dart", "_pb2.py",
	".generated.ts", ".gen.go", ".g.ts", "_generated.dart",
}

func isGenerated(name string) bool {
	for _, m := range generatedMarkers {
		if strings.HasSuffix(name, m) {
			return true
		}
	}
	return false
}

// lockFiles are machine-maintained dependency records. They are neither
// authored code nor generated source, and they dwarf both when counted.
var lockFiles = map[string]bool{
	"package-lock.json": true, "yarn.lock": true, "pnpm-lock.yaml": true,
	"pubspec.lock": true, "Cargo.lock": true, "Podfile.lock": true,
	"go.sum": true, "poetry.lock": true, "mix.lock": true, "bun.lockb": true,
	"Package.resolved": true, "composer.lock": true,
}
