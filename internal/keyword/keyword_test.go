package keyword

import (
	"testing"

	"heft/internal/lens"
)

func TestRegistryGetReturnsSheet(t *testing.T) {
	s, ok := Default.Get("error-handling")
	if !ok {
		t.Fatal("Default.Get('error-handling') returned false")
	}
	if s.Name != "error-handling" {
		t.Errorf("got name %q, want 'error-handling'", s.Name)
	}
}

func TestRegistryGetMissingReturnsFalse(t *testing.T) {
	_, ok := Default.Get("nonexistent")
	if ok {
		t.Error("Default.Get('nonexistent') returned true, want false")
	}
}

func TestRegistryListReturnsAllSheets(t *testing.T) {
	got := Default.List()
	if len(got) != 8 {
		t.Errorf("Default.List() returned %d sheets, want 8", len(got))
	}
}

func TestRegistryListPreservesInsertionOrder(t *testing.T) {
	r := NewRegistry([]Sheet{
		{Name: "first"},
		{Name: "second"},
		{Name: "third"},
	})
	got := r.List()
	for i, want := range []string{"first", "second", "third"} {
		if got[i].Name != want {
			t.Fatalf("List()[%d].Name = %q, want %q", i, got[i].Name, want)
		}
	}
}

func TestRegistryCount(t *testing.T) {
	if got := Default.Count(); got != 8 {
		t.Errorf("Default.Count() = %d, want 8", got)
	}
}

func TestSheetHasPatterns(t *testing.T) {
	tests := []struct {
		name     string
		minPats  int
		minVocab int
	}{
		{"error-handling", 1, 1},
		{"concurrency", 1, 1},
		{"guard-clauses", 1, 1},
		{"deep-nesting", 1, 1},
		{"simple-functions", 1, 1},
		{"type-escapes", 1, 1},
		{"defer-usage", 1, 1},
		{"control-complexity", 1, 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, ok := Default.Get(tc.name)
			if !ok {
				t.Fatalf("sheet %q not found", tc.name)
			}
			if len(s.Patterns) < tc.minPats {
				t.Errorf("sheet %q has %d patterns, want >= %d", tc.name, len(s.Patterns), tc.minPats)
			}
			if len(s.Vocabulary) < tc.minVocab {
				t.Errorf("sheet %q has %d vocabulary terms, want >= %d", tc.name, len(s.Vocabulary), tc.minVocab)
			}
			if s.Reading == "" {
				t.Errorf("sheet %q has empty reading", tc.name)
			}
		})
	}
}

func TestSheetDirectionIsValidValue(t *testing.T) {
	tests := []struct {
		name      string
		wantBetter bool
		wantWorse  bool
	}{
		{"error-handling", true, false},
		{"concurrency", false, false},
		{"guard-clauses", true, false},
		{"deep-nesting", false, true},
		{"simple-functions", true, false},
		{"type-escapes", false, true},
		{"defer-usage", true, false},
		{"control-complexity", false, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, ok := Default.Get(tc.name)
			if !ok {
				t.Fatalf("sheet %q not found", tc.name)
			}
			isBetter := s.Direction == lens.Better
			isWorse := s.Direction == lens.Worse
			if isBetter != tc.wantBetter {
				t.Errorf("sheet %q Better=%v, want %v", tc.name, isBetter, tc.wantBetter)
			}
			if isWorse != tc.wantWorse {
				t.Errorf("sheet %q Worse=%v, want %v", tc.name, isWorse, tc.wantWorse)
			}
		})
	}
}

func TestNewRegistryRoundTrips(t *testing.T) {
	sheets := []Sheet{
		{Name: "a", Patterns: []string{"x"}, Vocabulary: []string{"y"}, Reading: "z", Direction: lens.Neutral},
		{Name: "b", Patterns: []string{"x"}, Vocabulary: []string{"y"}, Reading: "z", Direction: lens.Better},
	}
	r := NewRegistry(sheets)
	if got := r.Count(); got != 2 {
		t.Errorf("NewRegistry count = %d, want 2", got)
	}
}
