// Package lens reads source syntax as structural profiles.
//
// A Lens reads one alphabet of syntax — shape, control flow, idiom — and
// returns a count per key. Profiles are commutative monoids under Merge, so
// they fold up a directory tree by addition: a package's profile is the sum of
// its files', and no level is ever re-parsed. That one law is what makes
// toggling a lens cheap and zooming instant.
//
// Frequency is only the raw material. Deviation from the corpus is the signal,
// and Rank is where that measurement happens — a bare count is a line counter
// with extra steps.
//
// Syntax only. A lens either found the node or it did not; there is nothing
// here that can infer a pattern the source does not spell out.
package lens

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
)

// Profile is one lens's reading of one node of the tree: a count per key. It is
// a commutative monoid under Merge with the empty map as identity.
type Profile map[string]int

// Merge adds src into dst and returns it. Folding a directory is Merge over its
// children; commutativity is what makes walk order irrelevant.
func (dst Profile) Merge(src Profile) Profile {
	if len(src) == 0 {
		return dst
	}
	if dst == nil {
		dst = Profile{}
	}
	for k, v := range src {
		dst[k] += v
	}
	return dst
}

// Total is the sum of every key.
func (p Profile) Total() int {
	n := 0
	for _, v := range p {
		n += v
	}
	return n
}

// Profiles is one node read under every lit lens, keyed by lens ID. It is the
// same monoid, one level up: merging two nodes merges each lens pairwise.
type Profiles map[string]Profile

// Merge folds src into dst, lens by lens.
func (dst Profiles) Merge(src Profiles) Profiles {
	if len(src) == 0 {
		return dst
	}
	if dst == nil {
		dst = Profiles{}
	}
	for id, p := range src {
		dst[id] = dst[id].Merge(p)
	}
	return dst
}

// Direction is the editorial act that separates a signal from a statistic:
// whether more of a key reads as better, worse, or neither. It annotates one
// key. It is never a score on a codebase — lenses report, linters judge.
type Direction int

const (
	Neutral Direction = iota
	Better
	Worse
)

// Lens is one alphabet of syntax. A lens that needs two alphabets is two
// lenses: each one owns exactly one question and answers only that.
//
// Read takes a parsed Go file today. Shape and Control are node-kind counting
// and language-neutral in principle; Langs is the seam that will matter when a
// second grammar lands, and it reports the honest answer until then.
type Lens interface {
	ID() string
	Langs() []string
	Read(f *ast.File, fset *token.FileSet, src []byte) Profile
	Direction(key string) Direction
}

// Default is the lit set: the three lenses of the first slice.
var Default = []Lens{Shape{}, Control{}, GoIdiom{}}

// ByID finds a lens in Default.
func ByID(id string) (Lens, bool) {
	for _, l := range Default {
		if l.ID() == id {
			return l, true
		}
	}
	return nil, false
}

// IDs lists the lit lens IDs in display order.
func IDs() []string {
	out := make([]string, len(Default))
	for i, l := range Default {
		out[i] = l.ID()
	}
	return out
}

// Read parses one file and runs every lens that claims its language. The file
// is parsed once and all lenses read the same tree, so the cost of lighting
// another lens is one more walk, never another parse.
//
// A file that will not parse contributes what parsed and nothing more: a
// broken file must never abort a scan, and a partial tree is still evidence.
func Read(name string, src []byte, lenses []Lens) Profiles {
	lang := langOf(name)
	if lang == "" {
		return nil
	}

	fset := token.NewFileSet()
	// Object resolution builds scope links no lens uses and costs more than the
	// parse itself on a disk-wide scan.
	f, err := parser.ParseFile(fset, name, src, parser.SkipObjectResolution)
	if f == nil || (err != nil && f.Name == nil) {
		return nil
	}

	var out Profiles
	for _, l := range lenses {
		if !claims(l, lang) {
			continue
		}
		if p := l.Read(f, fset, src); len(p) > 0 {
			if out == nil {
				out = Profiles{}
			}
			out[l.ID()] = out[l.ID()].Merge(p)
		}
	}
	return out
}

// langOf names the grammar for a file. One entry today; the map is the shape
// the second grammar plugs into.
func langOf(name string) string {
	if filepath.Ext(name) == ".go" {
		return "Go"
	}
	return ""
}

// claims reports whether a lens reads this language. An empty Langs means
// language-neutral.
func claims(l Lens, lang string) bool {
	langs := l.Langs()
	if len(langs) == 0 {
		return true
	}
	for _, want := range langs {
		if want == lang {
			return true
		}
	}
	return false
}

// keys returns a profile's keys in a stable order, largest count first. Every
// consumer sorts anyway; doing it here keeps repeated renders identical.
func keys(p Profile) []string {
	out := make([]string, 0, len(p))
	for k := range p {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		if p[out[i]] != p[out[j]] {
			return p[out[i]] > p[out[j]]
		}
		return out[i] < out[j]
	})
	return out
}
