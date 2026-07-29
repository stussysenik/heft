package keyword

import (
	"sort"
	"strings"

	"heft/internal/lens"
)

// MatchResult holds one activated concept with the evidence that triggered it.
type MatchResult struct {
	Sheet    Sheet
	Evidence map[string]int
}

// Match runs all registered keyword sheets against the lens profiles and
// returns every concept that has at least one matching pattern in the source.
func Match(profiles lens.Profiles, reg *Registry) []MatchResult {
	if reg == nil {
		reg = Default
	}
	var out []MatchResult
	for _, s := range reg.sheets {
		ev := matchSheet(s, profiles)
		if len(ev) > 0 {
			out = append(out, MatchResult{Sheet: s, Evidence: ev})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Sheet.Name < out[j].Sheet.Name
	})
	return out
}

// matchSheet checks whether at least one pattern in the sheet is present in
// the profiles. A pattern has the form "lensID:key" and matches when
// profiles[lensID][key] > 0.
func matchSheet(s Sheet, profiles lens.Profiles) map[string]int {
	ev := map[string]int{}
	for _, pat := range s.Patterns {
		lensID, key := splitPattern(pat)
		p, ok := profiles[lensID]
		if !ok {
			continue
		}
		if n := p[key]; n > 0 {
			ev[lensID+":"+key] = n
		}
	}
	return ev
}

// splitPattern splits "idiom:goroutine" into "idiom", "goroutine".
func splitPattern(pat string) (string, string) {
	i := strings.IndexByte(pat, ':')
	if i < 0 {
		return "", pat
	}
	return pat[:i], pat[i+1:]
}
