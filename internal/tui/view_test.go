package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"heft/internal/lens"
	"heft/internal/scan"
)

func fixture() []scan.Project {
	return fixtureWithProfiles(false)
}

func fixtureWithProfiles(addProfiles bool) []scan.Project {
	mk := func(name, primary string, code int, deps ...string) scan.Project {
		p := scan.Project{
			Name:      name,
			Path:      "/Users/dev/Desktop/" + name,
			Langs:     map[string]scan.Counts{primary: {Files: 40, Code: code}, "CSS": {Files: 3, Code: code / 10}},
			Data:      map[string]scan.Counts{"JSON": {Files: 9, Code: 4000}},
			Total:     scan.Counts{Files: 43, Code: code + code/10},
			DataTotal: scan.Counts{Files: 9, Code: 4000},
			Generated: scan.Counts{Files: 12, Code: 8800},
			Manifests: []scan.Manifest{{File: "pubspec.yaml", Kind: "flutter"}},
			Deps:      deps,
			Modified:  time.Now().Add(-3 * time.Hour),
		}
		if addProfiles {
			p.Profiles = lens.Profiles{
				"idiom":   {"err != nil": 5, "defer": 2, "goroutine": 3},
				"control": {"early return": 4, "if": 10},
				"shape":   {"len:0–9": 8, "depth:4+": 1},
			}
		}
		return p
	}
	return []scan.Project{
		mk("breakdex-flutter", "Dart", 123716, "riverpod", "drift", "fsrs", "go_router"),
		mk("breakdex-mvp", "Dart", 67971, "riverpod", "drift", "fsrs"),
		mk("fulala-platform", "Svelte", 37884, "sveltekit", "vite", "tailwind"),
	}
}

// render drives the model exactly as the terminal would, then returns the
// frame. This is the cheap channel: real layout, no TTY, no driven session.
func render(t *testing.T, m Model, keys ...string) string {
	t.Helper()
	var tm tea.Model = m
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	for _, k := range keys {
		tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
	}
	return tm.View()
}

func TestViewRendersWithinTerminalBounds(t *testing.T) {
	out := render(t, New("/root", fixture(), time.Now()))

	lines := strings.Split(out, "\n")
	if len(lines) > 30 {
		t.Errorf("frame is %d lines, exceeds the 30-line terminal", len(lines))
	}
	for i, l := range lines {
		if w := lipglossWidth(l); w > 100 {
			t.Errorf("line %d is %d cells wide, exceeds the 100-column terminal:\n%q", i, w, l)
		}
	}
}

func TestViewShowsProjectAndItsStrongestRelation(t *testing.T) {
	out := render(t, New("/root", fixture(), time.Now()))

	for _, want := range []string{"BREAKDEX-FLUTTER", "CODE", "RELATIONS", "Dart", "breakdex-mvp"} {
		if !strings.Contains(out, want) {
			t.Errorf("frame is missing %q:\n%s", want, out)
		}
	}
}

func TestFilterNarrowsTheListBySubsequence(t *testing.T) {
	// "fp" must reach fulala-platform without matching the breakdex projects.
	out := render(t, New("/root", fixture(), time.Now()), "/", "f", "p")

	if !strings.Contains(out, "fulala-platform") {
		t.Errorf("subsequence filter %q did not match fulala-platform:\n%s", "fp", out)
	}
	if strings.Contains(out, "breakdex-mvp") {
		t.Errorf("filter leaked a non-matching project:\n%s", out)
	}
}

func TestComparePanelShowsBothSidesOfTheDifference(t *testing.T) {
	// tab into relations, enter to pin the comparison.
	m := New("/root", fixture(), time.Now())
	var tm tea.Model = m
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyTab})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyEnter})
	out := tm.View()

	for _, want := range []string{"COMPARE", "both", "only"} {
		if !strings.Contains(out, want) {
			t.Errorf("compare panel is missing %q:\n%s", want, out)
		}
	}
	// go_router is in breakdex-flutter but not breakdex-mvp: it must show up as
	// an asymmetric difference, which is the whole point of the panel.
	if !strings.Contains(out, "go_router") {
		t.Errorf("compare panel omitted the distinguishing dep:\n%s", out)
	}
}

func TestEmptyFilterResultDoesNotPanic(t *testing.T) {
	out := render(t, New("/root", fixture(), time.Now()), "/", "z", "z", "z", "z")
	if !strings.Contains(out, "no project matches") {
		t.Errorf("expected an empty-state message, got:\n%s", out)
	}
}

func TestNarrowTerminalStillRenders(t *testing.T) {
	m := New("/root", fixture(), time.Now())
	var tm tea.Model = m
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 60, Height: 12})
	out := tm.View()

	for i, l := range strings.Split(out, "\n") {
		if w := lipglossWidth(l); w > 60 {
			t.Errorf("line %d is %d cells at width 60:\n%q", i, w, l)
		}
	}
}

func TestLanguageBarsKeepTheirPercentage(t *testing.T) {
	// The bar is the flexible element; the percentage that explains it is not.
	// Sizing the bar off the pane width instead of the leftover space sheared
	// "90.9%" into "9" at the right edge.
	for _, width := range []int{60, 80, 100, 140, 200} {
		var tm tea.Model = New("/root", fixture(), time.Now())
		tm, _ = tm.Update(tea.WindowSizeMsg{Width: width, Height: 30})
		out := tm.View()

		for _, line := range strings.Split(out, "\n") {
			if !strings.Contains(line, "Dart") || !strings.Contains(line, "█") {
				continue
			}
			if !strings.Contains(line, "%") {
				t.Errorf("at width %d the Dart bar lost its percentage:\n%q", width, line)
			}
		}
	}
}

func TestGutterIsStraight(t *testing.T) {
	var tm tea.Model = New("/root", fixture(), time.Now())
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	var columns []int
	for _, line := range strings.Split(tm.View(), "\n") {
		if i := strings.Index(line, "│"); i >= 0 {
			columns = append(columns, lipglossWidth(line[:i]))
		}
	}
	if len(columns) < 5 {
		t.Fatalf("expected a gutter on most rows, found %d", len(columns))
	}
	for i, c := range columns {
		if c != columns[0] {
			t.Errorf("gutter jumps from column %d to %d on row %d", columns[0], c, i)
		}
	}
}

func TestKeywordSheetAppearsWhenProfilesPresent(t *testing.T) {
	m := New("/root", fixtureWithProfiles(true), time.Now())
	var tm tea.Model = m
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 100, Height: 55})
	out := tm.View()

	for _, want := range []string{"KEYWORDS", "concurrency", "error-handling", "guard-clauses", "simple-functions"} {
		if !strings.Contains(out, want) {
			t.Errorf("keyword view is missing %q:\n%s", want, out)
		}
	}
}

func TestTabCyclesToKeywordPaneWhenProfilesPresent(t *testing.T) {
	var tm tea.Model = New("/root", fixtureWithProfiles(true), time.Now())
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 100, Height: 55})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyTab})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyTab})

	m := tm.(Model)
	if m.focus != paneKeywords {
		t.Fatalf("focus = %v, want paneKeywords", m.focus)
	}

	before := m.kCursor
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m = tm.(Model)
	if m.kCursor != before+1 {
		t.Fatalf("keyword cursor = %d, want %d", m.kCursor, before+1)
	}
	if !strings.Contains(tm.View(), "▸") {
		t.Errorf("focused keyword pane did not render selected marker:\n%s", tm.View())
	}
}

func TestKeywordSheetHiddenWhenNoProfiles(t *testing.T) {
	out := render(t, New("/root", fixture(), time.Now()))

	if strings.Contains(out, "KEYWORDS") {
		t.Errorf("KEYWORDS header appeared on project without profiles:\n%s", out)
	}
}

// TestDumpFrame is not an assertion — it prints the real frame under `go test
// -v -run DumpFrame` so the layout can be reviewed without launching the app.
func TestDumpFrame(t *testing.T) {
	t.Log("\n" + render(t, New("/root", fixture(), time.Now())))
}
