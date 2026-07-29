package scan

import "testing"

func TestCountClassifiesLines(t *testing.T) {
	tests := []struct {
		name string
		lang Lang
		src  string
		want Counts
	}{
		{
			name: "go line and block comments",
			lang: cLike,
			src:  "package main\n\n// why\nfunc main() {}\n/* a\n b */\nx := 1\n",
			want: Counts{Files: 1, Code: 3, Comment: 3, Blank: 1},
		},
		{
			name: "single-line block comment does not open a block",
			lang: cLike,
			src:  "/* one */\ncode()\ncode()\n",
			want: Counts{Files: 1, Code: 2, Comment: 1},
		},
		{
			name: "trailing comment counts as code, not comment",
			lang: cLike,
			src:  "x := 1 // why\n",
			want: Counts{Files: 1, Code: 1},
		},
		{
			name: "comment token inside a string does not fool the counter",
			lang: cLike,
			src:  "url := \"http://x\"\n",
			want: Counts{Files: 1, Code: 1},
		},
		{
			name: "python hash comments",
			lang: hashLike,
			src:  "# note\nimport os\n\n",
			want: Counts{Files: 1, Code: 1, Comment: 1, Blank: 1},
		},
		{
			name: "lua block comments",
			lang: Lang{Line: []string{"--"}, BlockOpen: "--[[", BlockClose: "]]"},
			src:  "--[[\nhidden\n]]\nreturn 1\n",
			want: Counts{Files: 1, Code: 1, Comment: 3},
		},
		{
			name: "file without trailing newline",
			lang: cLike,
			src:  "a()\nb()",
			want: Counts{Files: 1, Code: 2},
		},
		{
			name: "empty file",
			lang: cLike,
			src:  "",
			want: Counts{Files: 1, Blank: 1},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := count([]byte(tc.src), tc.lang); got != tc.want {
				t.Errorf("count() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestIsBinaryDetectsNulByte(t *testing.T) {
	if !isBinary([]byte{'a', 0, 'b'}) {
		t.Error("NUL byte should mark the file binary")
	}
	if isBinary([]byte("plain text\n")) {
		t.Error("text should not be marked binary")
	}
}

func TestGeneratedAndLockFilesAreRecognized(t *testing.T) {
	for _, name := range []string{"db.g.dart", "model.freezed.dart", "api.pb.go"} {
		if !isGenerated(name) {
			t.Errorf("%s should be recognized as generated", name)
		}
	}
	if isGenerated("widget.dart") {
		t.Error("hand-written dart should not be marked generated")
	}
	if !lockFiles["pubspec.lock"] {
		t.Error("pubspec.lock should be a lock file")
	}
}

func TestDataLanguagesAreNotCode(t *testing.T) {
	// The whole ranking depends on this: a vendored JSON dump must never
	// outrank hand-written source.
	if !byExt[".json"].Data || !byExt[".md"].Data || !byExt[".yaml"].Data {
		t.Error("JSON, Markdown, and YAML must be classified as data")
	}
	if byExt[".go"].Data || byExt[".dart"].Data {
		t.Error("Go and Dart must be classified as code")
	}
}

func TestPrimaryPicksLargestLanguageDeterministically(t *testing.T) {
	p := Project{Langs: map[string]Counts{
		"Dart": {Code: 100},
		"Go":   {Code: 100}, // tie: must break on name, not map order
		"CSS":  {Code: 5},
	}}
	for i := 0; i < 50; i++ {
		if got := p.Primary(); got != "Dart" {
			t.Fatalf("Primary() = %q on iteration %d, want stable %q", got, i, "Dart")
		}
	}
}
