// Package relate turns scanned projects into feature sets and compares them.
//
// Every relation here is set arithmetic over discrete tokens — no embeddings,
// no model. Two projects are alike because they literally share dependencies,
// languages, and ecosystems, and the score says exactly which ones.
package relate

import (
	"math"
	"sort"

	"heft/internal/scan"
)

// Features is a project's discrete signature: a set of namespaced tokens like
// "dep:riverpod", "lang:Dart", "eco:flutter".
type Features map[string]bool

// Of builds the feature set for one project.
func Of(p scan.Project) Features {
	f := Features{}
	for lang := range p.Langs {
		f["lang:"+lang] = true
	}
	for _, d := range p.Deps {
		f["dep:"+d] = true
	}
	for _, m := range p.Manifests {
		f["eco:"+m.Kind] = true
	}
	return f
}

// Atlas holds every project's features plus the corpus statistics needed to
// weight them. A token shared by every project carries no information; a token
// two projects share exclusively carries a lot. That is what idf encodes.
type Atlas struct {
	Projects []scan.Project
	Feats    []Features
	idf      map[string]float64
}

func Build(projects []scan.Project) *Atlas {
	a := &Atlas{
		Projects: projects,
		Feats:    make([]Features, len(projects)),
		idf:      map[string]float64{},
	}
	df := map[string]int{}
	for i, p := range projects {
		a.Feats[i] = Of(p)
		for tok := range a.Feats[i] {
			df[tok]++
		}
	}
	n := float64(len(projects))
	for tok, count := range df {
		// log(1 + N/df), not log(N/df): the textbook form hits zero when a token
		// is in every project, and on a small disk that zeroes *every* weight —
		// similarity collapses to 0 and the atlas reports no relations at all.
		// This variant stays strictly positive while preserving rare > common.
		a.idf[tok] = math.Log(1 + n/float64(count))
	}
	return a
}

func (a *Atlas) weight(tok string) float64 {
	if w, ok := a.idf[tok]; ok {
		return w
	}
	return 0
}

// Similarity is an idf-weighted Jaccard index: shared weight over total weight.
// Unweighted Jaccard would rank every Node project as equally alike, because
// they all share "lang:JavaScript". Weighting lets rare shared deps dominate.
func (a *Atlas) Similarity(i, j int) float64 {
	shared, union := 0.0, 0.0
	for tok := range a.Feats[i] {
		w := a.weight(tok)
		union += w
		if a.Feats[j][tok] {
			shared += w
		}
	}
	for tok := range a.Feats[j] {
		if !a.Feats[i][tok] {
			union += a.weight(tok)
		}
	}
	if union == 0 {
		return 0
	}
	return shared / union
}

// Containment is the asymmetric relation: how much of i's signature lives
// inside j. A value near 1 means i is effectively a subset of j — the honest
// way to say "this project is a smaller cut of that one".
func (a *Atlas) Containment(i, j int) float64 {
	inside, total := 0.0, 0.0
	for tok := range a.Feats[i] {
		w := a.weight(tok)
		total += w
		if a.Feats[j][tok] {
			inside += w
		}
	}
	if total == 0 {
		return 0
	}
	return inside / total
}

// Neighbor is one ranked relation from a fixed project.
type Neighbor struct {
	Index       int
	Similarity  float64
	Containment float64
	Shared      []string // shared tokens, most distinctive first
}

// minShared is the evidence floor. Two projects whose only common ground is a
// single shared token score 1.0 under any Jaccard variant — mathematically
// correct and completely uninformative. Below this, they are simply unrelated.
const minShared = 3

// Neighbors ranks every other project against i, strongest first.
func (a *Atlas) Neighbors(i, limit int) []Neighbor {
	out := make([]Neighbor, 0, len(a.Projects))
	for j := range a.Projects {
		if j == i {
			continue
		}
		shared := a.shared(i, j)
		if len(shared) < minShared {
			continue
		}
		s := a.Similarity(i, j)
		if s <= 0 {
			continue
		}
		out = append(out, Neighbor{
			Index:       j,
			Similarity:  s,
			Containment: a.Containment(i, j),
			Shared:      shared,
		})
	}
	sort.Slice(out, func(x, y int) bool {
		if out[x].Similarity != out[y].Similarity {
			return out[x].Similarity > out[y].Similarity
		}
		return a.Projects[out[x].Index].Name < a.Projects[out[y].Index].Name
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// shared returns the intersection, ordered by how rare each token is.
func (a *Atlas) shared(i, j int) []string {
	var toks []string
	for tok := range a.Feats[i] {
		if a.Feats[j][tok] {
			toks = append(toks, tok)
		}
	}
	sort.Slice(toks, func(x, y int) bool {
		wx, wy := a.weight(toks[x]), a.weight(toks[y])
		if wx != wy {
			return wx > wy
		}
		return toks[x] < toks[y]
	})
	return toks
}

// Only returns the tokens i has that j does not — the set difference, ordered
// by rarity. This is the "what makes this one different" panel.
func (a *Atlas) Only(i, j int) []string {
	var toks []string
	for tok := range a.Feats[i] {
		if !a.Feats[j][tok] {
			toks = append(toks, tok)
		}
	}
	sort.Slice(toks, func(x, y int) bool {
		wx, wy := a.weight(toks[x]), a.weight(toks[y])
		if wx != wy {
			return wx > wy
		}
		return toks[x] < toks[y]
	})
	return toks
}
