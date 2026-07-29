package keyword

import (
	"testing"

	"heft/internal/lens"
)

func TestMatchFindsErrorHandling(t *testing.T) {
	profiles := lens.Profiles{
		"idiom": {"err != nil": 5, "defer": 2},
	}
	results := Match(profiles, Default)
	found := findByName(results, "error-handling")
	if found == nil {
		t.Fatal("Match did not find error-handling sheet")
	}
	if found.Evidence["idiom:err != nil"] != 5 {
		t.Errorf("evidence count = %d, want 5", found.Evidence["idiom:err != nil"])
	}
}

func TestMatchFindsConcurrency(t *testing.T) {
	profiles := lens.Profiles{
		"idiom": {"goroutine": 3, "channel op": 7},
	}
	results := Match(profiles, Default)
	if found := findByName(results, "concurrency"); found == nil {
		t.Fatal("Match did not find concurrency sheet")
	}
}

func TestMatchFindsGuardClauses(t *testing.T) {
	profiles := lens.Profiles{
		"control": {"early return": 4, "if": 10},
	}
	results := Match(profiles, Default)
	if found := findByName(results, "guard-clauses"); found == nil {
		t.Fatal("Match did not find guard-clauses sheet")
	}
}

func TestMatchFindsDeepNesting(t *testing.T) {
	profiles := lens.Profiles{
		"shape": {"depth:4+": 2, "len:30–79": 1},
	}
	results := Match(profiles, Default)
	if found := findByName(results, "deep-nesting"); found == nil {
		t.Fatal("Match did not find deep-nesting sheet")
	}
}

func TestMatchFindsSimpleFunctions(t *testing.T) {
	profiles := lens.Profiles{
		"shape": {"len:0–9": 12, "fanout:0": 8},
	}
	results := Match(profiles, Default)
	if found := findByName(results, "simple-functions"); found == nil {
		t.Fatal("Match did not find simple-functions sheet")
	}
}

func TestMatchFindsTypeEscapes(t *testing.T) {
	profiles := lens.Profiles{
		"idiom": {"any": 1, "unsafe": 0},
	}
	results := Match(profiles, Default)
	if found := findByName(results, "type-escapes"); found == nil {
		t.Fatal("Match did not find type-escapes sheet")
	}
}

func TestMatchReturnsEmptyForNoMatches(t *testing.T) {
	profiles := lens.Profiles{
		"shape": {"len:30–79": 3},
	}
	results := Match(profiles, Default)
	for _, r := range results {
		t.Errorf("unexpected match %q with no matching patterns", r.Sheet.Name)
	}
}

func TestMatchUsesDefaultRegistryWhenNil(t *testing.T) {
	profiles := lens.Profiles{
		"idiom": {"defer": 1},
	}
	results := Match(profiles, nil)
	if len(results) == 0 {
		t.Error("Match with nil registry returned no results, expected at least defer-usage")
	}
}

func TestMatchAgainstEmptyProfiles(t *testing.T) {
	results := Match(lens.Profiles{}, Default)
	if len(results) != 0 {
		t.Errorf("Match against empty profiles returned %d results, want 0", len(results))
	}
}

func TestSplitPattern(t *testing.T) {
	tests := []struct {
		pat     string
		wantID  string
		wantKey string
	}{
		{"idiom:goroutine", "idiom", "goroutine"},
		{"shape:depth:4+", "shape", "depth:4+"},
		{"control:early return", "control", "early return"},
		{"nocolon", "", "nocolon"},
	}
	for _, tc := range tests {
		t.Run(tc.pat, func(t *testing.T) {
			id, key := splitPattern(tc.pat)
			if id != tc.wantID || key != tc.wantKey {
				t.Errorf("splitPattern(%q) = (%q, %q), want (%q, %q)", tc.pat, id, key, tc.wantID, tc.wantKey)
			}
		})
	}
}

func findByName(results []MatchResult, name string) *MatchResult {
	for i := range results {
		if results[i].Sheet.Name == name {
			return &results[i]
		}
	}
	return nil
}
