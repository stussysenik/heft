package scan

// Lang describes just enough syntax to classify a line as code, comment, or
// blank. Classification is by line prefix, not a full lexer: a line is a
// comment if it *starts* with a comment token. This is what makes the counter
// fast and keeps string literals from producing false comments.
type Lang struct {
	Name       string
	Line       []string // line-comment prefixes
	BlockOpen  string
	BlockClose string
	// Data marks a format that carries content rather than logic — JSON, YAML,
	// Markdown, SVG. It is counted, but never as code: one vendored asset dump
	// otherwise outweighs every hand-written line on the disk.
	Data bool
}

var (
	cLike    = Lang{Line: []string{"//"}, BlockOpen: "/*", BlockClose: "*/"}
	hashLike = Lang{Line: []string{"#"}}
	lispLike = Lang{Line: []string{";"}}
	sgml     = Lang{BlockOpen: "<!--", BlockClose: "-->"}
)

func named(l Lang, name string) Lang { l.Name = name; return l }

func data(l Lang, name string) Lang { l.Name, l.Data = name, true; return l }

// byExt maps a lowercase file extension (with dot) to its language.
var byExt = map[string]Lang{
	".go":     named(cLike, "Go"),
	".dart":   named(cLike, "Dart"),
	".ts":     named(cLike, "TypeScript"),
	".tsx":    named(cLike, "TypeScript"),
	".js":     named(cLike, "JavaScript"),
	".jsx":    named(cLike, "JavaScript"),
	".mjs":    named(cLike, "JavaScript"),
	".cjs":    named(cLike, "JavaScript"),
	".swift":  named(cLike, "Swift"),
	".kt":     named(cLike, "Kotlin"),
	".kts":    named(cLike, "Kotlin"),
	".java":   named(cLike, "Java"),
	".rs":     named(cLike, "Rust"),
	".zig":    named(cLike, "Zig"),
	".c":      named(cLike, "C"),
	".h":      named(cLike, "C"),
	".cc":     named(cLike, "C++"),
	".cpp":    named(cLike, "C++"),
	".hpp":    named(cLike, "C++"),
	".m":      named(cLike, "Objective-C"),
	".mm":     named(cLike, "Objective-C++"),
	".cs":     named(cLike, "C#"),
	".scala":  named(cLike, "Scala"),
	".hx":     named(cLike, "Haxe"),
	".php":    named(cLike, "PHP"),
	".dprj":   named(cLike, "Haxe"),
	".glsl":   named(cLike, "GLSL"),
	".frag":   named(cLike, "GLSL"),
	".vert":   named(cLike, "GLSL"),
	".wgsl":   named(cLike, "WGSL"),
	".proto":  named(cLike, "Protobuf"),
	".gradle": named(cLike, "Gradle"),

	".py":         named(hashLike, "Python"),
	".rb":         named(hashLike, "Ruby"),
	".sh":         named(hashLike, "Shell"),
	".bash":       named(hashLike, "Shell"),
	".zsh":        named(hashLike, "Shell"),
	".fish":       named(hashLike, "Shell"),
	".nim":        named(hashLike, "Nim"),
	".ex":         named(hashLike, "Elixir"),
	".exs":        named(hashLike, "Elixir"),
	".erl":        named(Lang{Line: []string{"%"}}, "Erlang"),
	".r":          named(hashLike, "R"),
	".pl":         named(hashLike, "Perl"),
	".yaml":       data(hashLike, "YAML"),
	".yml":        data(hashLike, "YAML"),
	".toml":       data(hashLike, "TOML"),
	".tf":         named(hashLike, "Terraform"),
	".dockerfile": named(hashLike, "Dockerfile"),

	".clj":  named(lispLike, "Clojure"),
	".cljs": named(lispLike, "Clojure"),
	".cljc": named(lispLike, "Clojure"),
	".edn":  data(lispLike, "EDN"),
	".el":   named(lispLike, "Emacs Lisp"),

	".lua": named(Lang{Line: []string{"--"}, BlockOpen: "--[[", BlockClose: "]]"}, "Lua"),
	".sql": named(Lang{Line: []string{"--"}, BlockOpen: "/*", BlockClose: "*/"}, "SQL"),
	".hs":  named(Lang{Line: []string{"--"}, BlockOpen: "{-", BlockClose: "-}"}, "Haskell"),

	".css":    named(Lang{BlockOpen: "/*", BlockClose: "*/"}, "CSS"),
	".scss":   named(cLike, "SCSS"),
	".html":   named(sgml, "HTML"),
	".htm":    named(sgml, "HTML"),
	".xml":    data(sgml, "XML"),
	".svg":    data(sgml, "SVG"),
	".vue":    named(sgml, "Vue"),
	".svelte": named(sgml, "Svelte"),
	".md":     data(sgml, "Markdown"),
	".mdx":    data(sgml, "MDX"),

	".json":  data(Lang{}, "JSON"),
	".ipynb": data(Lang{}, "Notebook"),
}

// byName maps extensionless filenames that still identify a language.
var byName = map[string]Lang{
	"Dockerfile": named(hashLike, "Dockerfile"),
	"Makefile":   named(hashLike, "Makefile"),
	"Justfile":   named(hashLike, "Just"),
	"Rakefile":   named(hashLike, "Ruby"),
}

// skipDirs are never descended into. They hold dependencies and build output:
// counting them measures the ecosystem, not the project.
var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "Pods": true,
	"build": true, "dist": true, "out": true, "target": true,
	".dart_tool": true, ".next": true, ".nuxt": true, ".svelte-kit": true,
	".venv": true, "venv": true, "__pycache__": true, ".mypy_cache": true,
	".gradle": true, ".idea": true, ".vscode": true, "DerivedData": true,
	"Carthage": true, ".terraform": true, "_build": true, "deps": true,
	".cache": true, "coverage": true, ".turbo": true, "bin": true,
	".pub-cache": true, "Frameworks": true, ".expo": true, ".parcel-cache": true,
}
