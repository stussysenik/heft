package relate

import (
	"math"
	"testing"

	"heft/internal/scan"
)

func proj(name string, langs []string, deps ...string) scan.Project {
	p := scan.Project{Name: name, Langs: map[string]scan.Counts{}, Deps: deps}
	for _, l := range langs {
		p.Langs[l] = scan.Counts{Code: 100}
	}
	return p
}

// corpus: three Flutter apps that share a stack, plus unrelated projects that
// exist only to give the idf weights something to normalize against.
func corpus() []scan.Project {
	return []scan.Project{
		proj("app-flutter", []string{"Dart"}, "riverpod", "drift", "fsrs", "go_router"),
		proj("app-mvp", []string{"Dart"}, "riverpod", "drift", "fsrs"),
		proj("app-kmp", []string{"Kotlin"}, "compose", "sqldelight"),
		proj("site-a", []string{"TypeScript"}, "react", "next", "tailwind"),
		proj("site-b", []string{"TypeScript"}, "react", "next", "vite"),
		proj("solo", []string{"Zig"}, "zap"),
	}
}

func TestSimilarityIsSymmetric(t *testing.T) {
	a := Build(corpus())
	for i := range a.Projects {
		for j := range a.Projects {
			if d := math.Abs(a.Similarity(i, j) - a.Similarity(j, i)); d > 1e-9 {
				t.Fatalf("Similarity(%d,%d) asymmetric by %g", i, j, d)
			}
		}
	}
}

func TestNearestNeighborIsTheSiblingProject(t *testing.T) {
	a := Build(corpus())
	for _, tc := range []struct{ from, want string }{
		{"app-flutter", "app-mvp"},
		{"app-mvp", "app-flutter"},
		{"site-a", "site-b"},
		{"site-b", "site-a"},
	} {
		i := indexOf(t, a, tc.from)
		n := a.Neighbors(i, 1)
		if len(n) == 0 {
			t.Fatalf("%s has no neighbors", tc.from)
		}
		if got := a.Projects[n[0].Index].Name; got != tc.want {
			t.Errorf("nearest to %s = %s, want %s", tc.from, got, tc.want)
		}
	}
}

func TestContainmentIsAsymmetricForSubsets(t *testing.T) {
	a := Build(corpus())
	full, sub := indexOf(t, a, "app-flutter"), indexOf(t, a, "app-mvp")

	// app-mvp's signature is a strict subset of app-flutter's, so it is fully
	// contained; the reverse must not be, or "smaller cut of" means nothing.
	if c := a.Containment(sub, full); c < 0.999 {
		t.Errorf("Containment(mvp, flutter) = %.3f, want ~1.0", c)
	}
	if c := a.Containment(full, sub); c >= 0.999 {
		t.Errorf("Containment(flutter, mvp) = %.3f, want < 1.0", c)
	}
}

func TestSharedTokenFloorRejectsThinEvidence(t *testing.T) {
	// Two projects whose only common ground is one token score 1.0 under plain
	// Jaccard. That was the cc-config ~ eng-journal 100% bug.
	thin := []scan.Project{
		proj("a", []string{"Python"}, "requests"),
		proj("b", []string{"Python"}, "flask"),
		proj("c", []string{"Go"}, "cobra"),
		proj("d", []string{"Rust"}, "serde"),
	}
	a := Build(thin)

	// a and b share exactly one token ("lang:Python") and nothing else. Assert
	// the concrete outcome, not `>= minShared` — that would just restate the
	// constant and pass for any value of it.
	if shared := a.shared(0, 1); len(shared) != 1 {
		t.Fatalf("fixture drift: a and b share %v, want exactly 1 token", shared)
	}
	for i := range a.Projects {
		if n := a.Neighbors(i, 0); len(n) != 0 {
			t.Errorf("%s reported neighbor %s on one shared token (%.0f%%)",
				a.Projects[i].Name, a.Projects[n[0].Index].Name, n[0].Similarity*100)
		}
	}
}

func TestIdfDownweightsUniversalTokens(t *testing.T) {
	a := Build(corpus())
	// "lang:TypeScript" appears in 2 of 6; "dep:zap" in 1 of 6. The rarer token
	// must weigh more, which is what makes distinctive deps drive the ranking.
	if a.weight("dep:zap") <= a.weight("lang:TypeScript") {
		t.Errorf("rare token weight %.3f should exceed common token weight %.3f",
			a.weight("dep:zap"), a.weight("lang:TypeScript"))
	}
	if w := a.weight("dep:nonexistent"); w != 0 {
		t.Errorf("unknown token weight = %.3f, want 0", w)
	}
}

func TestSharedAndOnlyPartitionTheSignature(t *testing.T) {
	a := Build(corpus())
	i, j := indexOf(t, a, "app-flutter"), indexOf(t, a, "app-mvp")

	// shared ∪ only(i,j) must reconstruct i's full feature set exactly.
	got := map[string]bool{}
	for _, tok := range append(a.shared(i, j), a.Only(i, j)...) {
		if got[tok] {
			t.Fatalf("token %q appeared in both shared and only", tok)
		}
		got[tok] = true
	}
	if len(got) != len(a.Feats[i]) {
		t.Fatalf("shared+only = %d tokens, want %d", len(got), len(a.Feats[i]))
	}
}

func TestSmallCorpusStillProducesRelations(t *testing.T) {
	// Regression: with log(N/(df+1)), a corpus this small drives every weight to
	// zero, similarity to zero, and the relations pane to "nothing to compare"
	// even for two projects that share their entire stack.
	small := []scan.Project{
		proj("app", []string{"Dart"}, "riverpod", "drift", "fsrs"),
		proj("app-mvp", []string{"Dart"}, "riverpod", "drift"),
		proj("other", []string{"Go"}, "cobra", "viper"),
	}
	a := Build(small)

	for tok := range a.idf {
		if a.weight(tok) <= 0 {
			t.Errorf("token %q has non-positive weight %.4f", tok, a.weight(tok))
		}
	}
	n := a.Neighbors(0, 0)
	if len(n) == 0 {
		t.Fatal("app has no neighbors despite sharing its whole stack with app-mvp")
	}
	if got := a.Projects[n[0].Index].Name; got != "app-mvp" {
		t.Errorf("nearest to app = %s, want app-mvp", got)
	}
}

func TestEmptyProjectHasNoNeighbors(t *testing.T) {
	a := Build([]scan.Project{proj("empty", nil), proj("also-empty", nil)})
	if n := a.Neighbors(0, 0); len(n) != 0 {
		t.Errorf("featureless project reported %d neighbors", len(n))
	}
}

func indexOf(t *testing.T, a *Atlas, name string) int {
	t.Helper()
	for i, p := range a.Projects {
		if p.Name == name {
			return i
		}
	}
	t.Fatalf("no project named %q", name)
	return -1
}
