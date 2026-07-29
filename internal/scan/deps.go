package scan

import (
	"encoding/json"
	"regexp"
	"strings"
)

// Manifest is a file that declares a project's identity and dependencies. Its
// presence alone is signal ("this is a Flutter project"); its contents give the
// dependency set that drives similarity.
type Manifest struct {
	File string // filename, e.g. "pubspec.yaml"
	Kind string // ecosystem, e.g. "flutter"
}

var manifests = map[string]string{
	"pubspec.yaml":     "flutter",
	"package.json":     "node",
	"go.mod":           "go",
	"Cargo.toml":       "rust",
	"pyproject.toml":   "python",
	"requirements.txt": "python",
	"mix.exs":          "elixir",
	"deps.edn":         "clojure",
	"project.clj":      "clojure",
	"Package.swift":    "swift",
	"Podfile":          "cocoapods",
	"Gemfile":          "ruby",
	"build.gradle":     "gradle",
	"build.gradle.kts": "gradle",
	"haxelib.json":     "haxe",
	"build.hxml":       "haxe",
	"nimble":           "nim",
	"CMakeLists.txt":   "cmake",
	"Dockerfile":       "docker",
	"flake.nix":        "nix",
}

// parseDeps extracts declared dependency names from a manifest. It is
// deliberately shallow: names are all similarity needs, so no manifest format
// justifies pulling in a parser dependency.
func parseDeps(file string, data []byte) []string {
	switch file {
	case "package.json":
		return nodeDeps(data)
	case "pubspec.yaml":
		return yamlSectionKeys(data, "dependencies", "dev_dependencies")
	case "go.mod":
		return goDeps(data)
	case "Cargo.toml", "pyproject.toml":
		return tomlSectionKeys(data)
	case "requirements.txt":
		return requirementsDeps(data)
	case "mix.exs":
		return reNames(data, reMixDep)
	case "Package.swift":
		return reNames(data, rePackageSwift)
	}
	return nil
}

func nodeDeps(data []byte) []string {
	var pkg struct {
		Deps    map[string]string `json:"dependencies"`
		DevDeps map[string]string `json:"devDependencies"`
	}
	if json.Unmarshal(data, &pkg) != nil {
		return nil
	}
	out := make([]string, 0, len(pkg.Deps)+len(pkg.DevDeps))
	for k := range pkg.Deps {
		out = append(out, k)
	}
	for k := range pkg.DevDeps {
		out = append(out, k)
	}
	return out
}

// yamlSectionKeys pulls the indented keys directly under the named top-level
// sections. Real YAML is not needed: pubspec dependency blocks are flat.
func yamlSectionKeys(data []byte, sections ...string) []string {
	want := map[string]bool{}
	for _, s := range sections {
		want[s] = true
	}
	var out []string
	inSection := false
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if line[0] != ' ' && line[0] != '\t' {
			inSection = want[strings.TrimSuffix(strings.TrimSpace(line), ":")]
			continue
		}
		if !inSection {
			continue
		}
		// Only first-level entries are dependency names; deeper lines are that
		// dependency's own config (sdk:, path:, version:).
		if indent := len(line) - len(strings.TrimLeft(line, " ")); indent > 2 {
			continue
		}
		if name, _, ok := strings.Cut(strings.TrimSpace(line), ":"); ok && name != "" {
			out = append(out, name)
		}
	}
	return out
}

var (
	reGoRequire    = regexp.MustCompile(`(?m)^\s*([\w.\-]+\.[\w.\-]+/[^\s]+)\s+v`)
	reTomlSection  = regexp.MustCompile(`(?m)^\[([\w.\-]*dependencies[\w.\-]*)\]`)
	reTomlKey      = regexp.MustCompile(`(?m)^([\w\-]+)\s*=`)
	reMixDep       = regexp.MustCompile(`\{:([\w_]+),`)
	rePackageSwift = regexp.MustCompile(`\.package\([^)]*url:\s*"[^"]*/([\w.\-]+?)(?:\.git)?"`)
	reReqLine      = regexp.MustCompile(`(?m)^([A-Za-z][\w.\-]*)`)
)

func goDeps(data []byte) []string {
	var out []string
	for _, m := range reGoRequire.FindAllStringSubmatch(string(data), -1) {
		out = append(out, m[1])
	}
	return out
}

// tomlSectionKeys collects keys under any [*dependencies*] table, which covers
// Cargo's [dependencies]/[dev-dependencies] and pyproject's tool sections.
func tomlSectionKeys(data []byte) []string {
	text := string(data)
	locs := reTomlSection.FindAllStringIndex(text, -1)
	var out []string
	for i, loc := range locs {
		end := len(text)
		if next := strings.Index(text[loc[1]:], "\n["); next >= 0 {
			end = loc[1] + next
		}
		_ = i
		for _, m := range reTomlKey.FindAllStringSubmatch(text[loc[1]:end], -1) {
			out = append(out, m[1])
		}
	}
	return out
}

func requirementsDeps(data []byte) []string {
	var out []string
	for _, m := range reReqLine.FindAllStringSubmatch(string(data), -1) {
		out = append(out, m[1])
	}
	return out
}

func reNames(data []byte, re *regexp.Regexp) []string {
	var out []string
	for _, m := range re.FindAllStringSubmatch(string(data), -1) {
		out = append(out, m[1])
	}
	return out
}
