package scan

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"heft/internal/lens"
)

// maxFileBytes skips minified bundles and data dumps. Nothing a human wrote
// lives past this line, and reading them dominates the scan.
const maxFileBytes = 4 << 20

// Project is one scanned directory. It is an immutable result value: the
// scanner builds it once and every consumer downstream only reads it.
type Project struct {
	Name      string            `json:"name"`
	Path      string            `json:"path"`
	Langs     map[string]Counts `json:"langs"`     // authored code, by language
	Data      map[string]Counts `json:"data"`      // JSON/YAML/Markdown/SVG, by format
	Total     Counts            `json:"total"`     // sum of Langs only
	DataTotal Counts            `json:"dataTotal"` // sum of Data only
	Generated Counts            `json:"generated"`
	Locks     Counts            `json:"locks"`
	Manifests []Manifest        `json:"manifests"`
	Deps      []string          `json:"deps"`
	Modified  time.Time         `json:"modified"`
	Profiles  lens.Profiles     `json:"profiles,omitempty"`
}

// Primary returns the language with the most code, or "" for an empty project.
func (p Project) Primary() string {
	best, bestCode := "", -1
	for name, c := range p.Langs {
		// Ties break on name so repeated scans render identically.
		if c.Code > bestCode || (c.Code == bestCode && name < best) {
			best, bestCode = name, c.Code
		}
	}
	return best
}

// LangsByCode returns languages ordered by code lines, largest first.
func (p Project) LangsByCode() []string {
	out := make([]string, 0, len(p.Langs))
	for name := range p.Langs {
		out = append(out, name)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := p.Langs[out[i]], p.Langs[out[j]]
		if a.Code != b.Code {
			return a.Code > b.Code
		}
		return out[i] < out[j]
	})
	return out
}

// All scans every immediate subdirectory of root as a candidate project,
// concurrently. Directories with no recognized source are dropped.
//
// progress, if non-nil, receives each project's name as it completes.
func All(root string, progress func(string)) ([]Project, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	var candidates []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && !skipDirs[e.Name()] {
			candidates = append(candidates, filepath.Join(root, e.Name()))
		}
	}

	results := make([]Project, len(candidates))
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	var mu sync.Mutex

	for i, dir := range candidates {
		wg.Add(1)
		go func(i int, dir string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			results[i] = One(dir)
			if progress != nil {
				mu.Lock()
				progress(results[i].Name)
				mu.Unlock()
			}
		}(i, dir)
	}
	wg.Wait()

	out := make([]Project, 0, len(results))
	for _, p := range results {
		if p.Total.Code > 0 {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Total.Code > out[j].Total.Code })
	return out, nil
}

// One scans a single project directory.
func One(dir string) Project {
	p := Project{
		Name:  filepath.Base(dir),
		Path:  dir,
		Langs: map[string]Counts{},
		Data:  map[string]Counts{},
	}
	seenDep := map[string]bool{}

	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // unreadable subtree: skip it, never abort the scan
		}
		if d.IsDir() {
			if path != dir && (skipDirs[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}

		name := d.Name()
		info, err := d.Info()
		if err != nil || info.Size() > maxFileBytes {
			return nil
		}
		if mod := info.ModTime(); mod.After(p.Modified) {
			p.Modified = mod
		}

		// Manifests are read even when their extension is uncounted (go.mod,
		// Podfile), because they carry the dependency set.
		if kind, ok := manifests[name]; ok {
			p.Manifests = append(p.Manifests, Manifest{File: name, Kind: kind})
			if data, err := os.ReadFile(path); err == nil {
				for _, dep := range parseDeps(name, data) {
					if !seenDep[dep] {
						seenDep[dep] = true
						p.Deps = append(p.Deps, dep)
					}
				}
			}
		}

		lang, ok := langOf(name)
		if !ok {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil || isBinary(data) {
			return nil
		}

		c := count(data, lang)
		switch {
		case lockFiles[name]:
			p.Locks = p.Locks.Add(c)
		case isGenerated(name):
			p.Generated = p.Generated.Add(c)
		case lang.Data:
			p.Data[lang.Name] = p.Data[lang.Name].Add(c)
			p.DataTotal = p.DataTotal.Add(c)
		default:
			p.Langs[lang.Name] = p.Langs[lang.Name].Add(c)
			p.Total = p.Total.Add(c)
			if lang.Name == "Go" {
				p.Profiles = p.Profiles.Merge(lens.Read(path, data, lens.Default))
			}
		}
		return nil
	})

	sort.Strings(p.Deps)
	sort.Slice(p.Manifests, func(i, j int) bool { return p.Manifests[i].File < p.Manifests[j].File })
	return p
}

func langOf(name string) (Lang, bool) {
	if l, ok := byName[name]; ok {
		return l, true
	}
	l, ok := byExt[strings.ToLower(filepath.Ext(name))]
	return l, ok
}
