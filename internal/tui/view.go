package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"heft/internal/lens"
	"heft/internal/scan"
)

// The palette is deliberately narrow: one accent for structure, one highlight
// for the active row, and grey for everything the eye should skip.
var (
	accent = lipgloss.AdaptiveColor{Light: "#0B7285", Dark: "#5FD7FF"}
	warm   = lipgloss.AdaptiveColor{Light: "#B75C00", Dark: "#FFB454"}
	dim    = lipgloss.AdaptiveColor{Light: "#868E96", Dark: "#6C7086"}
	faint  = lipgloss.AdaptiveColor{Light: "#ADB5BD", Dark: "#45475A"}

	sAccent = lipgloss.NewStyle().Foreground(accent)
	sWarm   = lipgloss.NewStyle().Foreground(warm)
	sDim    = lipgloss.NewStyle().Foreground(dim)
	sFaint  = lipgloss.NewStyle().Foreground(faint)
	sHead   = lipgloss.NewStyle().Foreground(accent).Bold(true)
	sSel    = lipgloss.NewStyle().Foreground(lipgloss.Color("#11111B")).Background(accent).Bold(true)
	sSelDim = lipgloss.NewStyle().Foreground(warm).Bold(true)
)

// langColor keeps a language the same colour everywhere it appears, so the
// bars read as one legend across every project.
var langColor = map[string]lipgloss.TerminalColor{
	"Dart": lipgloss.Color("#41B6E6"), "Go": lipgloss.Color("#00ADD8"),
	"TypeScript": lipgloss.Color("#3178C6"), "JavaScript": lipgloss.Color("#F1E05A"),
	"Python": lipgloss.Color("#3572A5"), "Rust": lipgloss.Color("#DEA584"),
	"Swift": lipgloss.Color("#F05138"), "Kotlin": lipgloss.Color("#A97BFF"),
	"Haxe": lipgloss.Color("#DF7900"), "Elixir": lipgloss.Color("#A06BC1"),
	"Clojure": lipgloss.Color("#5881D8"), "Nim": lipgloss.Color("#FFE953"),
	"Lua": lipgloss.Color("#5A7CF6"), "Svelte": lipgloss.Color("#FF3E00"),
	"Vue": lipgloss.Color("#41B883"), "PHP": lipgloss.Color("#9B7BB8"),
	"Ruby": lipgloss.Color("#CC342D"), "Zig": lipgloss.Color("#EC915C"),
	"HTML": lipgloss.Color("#E34C26"), "CSS": lipgloss.Color("#563D7C"),
	"SCSS": lipgloss.Color("#C6538C"), "Shell": lipgloss.Color("#89E051"),
	"Java": lipgloss.Color("#B07219"), "C": lipgloss.Color("#555555"),
	"C++": lipgloss.Color("#F34B7D"), "Objective-C": lipgloss.Color("#438EFF"),
	"GLSL": lipgloss.Color("#5686A5"), "Scala": lipgloss.Color("#C22D40"),
}

func colorFor(lang string) lipgloss.TerminalColor {
	if c, ok := langColor[lang]; ok {
		return c
	}
	return dim
}

// listWidthFor keeps the project list to a third of the terminal so the detail
// pane never gets squeezed out on a narrow window.
func listWidthFor(total int) int { return clamp(total/3, 16, 36) }

func (m Model) View() string {
	if m.width == 0 {
		return "\n  starting…\n"
	}
	if m.err != nil {
		return "\n  " + sWarm.Render("heft: "+m.err.Error()) + "\n"
	}

	bodyHeight := m.height - 4 // header, divider, footer, trailing newline
	if bodyHeight < 3 {
		bodyHeight = 3
	}

	listW := listWidthFor(m.width)
	detailW := m.width - listW - 3

	left := m.viewList(listW, bodyHeight)
	right := m.viewDetail(detailW, bodyHeight)
	// The gutter must be padded per line, not per block: " "+col+" " would only
	// space the first and last rows and shear the whole column by one cell.
	gutter := strings.TrimRight(strings.Repeat(" "+sFaint.Render("│")+" \n", bodyHeight), "\n")

	frame := strings.Join([]string{
		m.viewHeader(),
		lipgloss.JoinHorizontal(lipgloss.Top, left, gutter, right),
		m.viewFooter(),
	}, "\n")

	// Final guarantee: no line may exceed the terminal, whatever the panes did.
	return fit(frame, m.width)
}

func (m Model) viewHeader() string {
	code := 0
	for _, p := range m.projects {
		code += p.Total.Code
	}
	title := sHead.Render("HEFT")
	stats := sDim.Render(fmt.Sprintf("%d projects · %s loc · scanned %s",
		len(m.projects), compact(code), ago(m.scannedAt)))
	if m.scanning {
		stats = sWarm.Render(m.spinner.View() + " rescanning")
	}

	stats = fit(stats, max(m.width-lipgloss.Width(title)-3, 0))
	gap := m.width - lipgloss.Width(title) - lipgloss.Width(stats) - 2
	if gap < 1 {
		gap = 1
	}
	head := " " + title + strings.Repeat(" ", gap) + stats + " "
	return head + "\n" + sFaint.Render(strings.Repeat("─", m.width))
}

func (m Model) viewList(listWidth, height int) string {
	var b strings.Builder

	label := sHead.Render("PROJECTS")
	if m.filtering || m.filter.Value() != "" {
		label = sHead.Render("/") + m.filter.View()
	}
	b.WriteString(pad(fit(label, listWidth), listWidth) + "\n")

	rows := height - 1
	start := 0
	if m.cursor >= rows {
		start = m.cursor - rows + 1
	}

	for row := 0; row < rows; row++ {
		i := start + row
		if i >= len(m.order) {
			b.WriteString("\n")
			continue
		}
		p := m.projects[m.order[i]]

		nameW := max(listWidth-11, 4)
		line := fmt.Sprintf(" %-*s %8s", nameW, trunc(p.Name, nameW), compact(p.Total.Code))
		line = fit(line, listWidth)

		switch {
		case i == m.cursor && m.focus == paneList:
			b.WriteString(sSel.Render(pad(line, listWidth)))
		case i == m.cursor:
			b.WriteString(sSelDim.Render(pad(line, listWidth)))
		default:
			b.WriteString(pad(sDim.Render(line), listWidth))
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m Model) viewDetail(width, height int) string {
	idx, ok := m.current()
	if !ok {
		return sDim.Render("no project matches")
	}
	p := m.projects[idx]

	var b strings.Builder
	b.WriteString(sHead.Render(strings.ToUpper(p.Name)) + "\n")
	b.WriteString(sFaint.Render(trunc(p.Path, width)) + "\n")

	var tags []string
	for _, mf := range p.Manifests {
		tags = append(tags, mf.Kind)
	}
	b.WriteString(sDim.Render(join(dedupe(tags), " · ")+"  ·  touched "+ago(p.Modified)) + "\n\n")

	b.WriteString(m.viewLangs(p, width) + "\n")
	b.WriteString(m.viewBuckets(p) + "\n\n")

	if m.compareWith >= 0 {
		b.WriteString(m.viewCompare(idx, m.compareWith, width))
	} else {
		b.WriteString(m.viewRelations(width))
	}

	if prof := m.viewProfiles(width); prof != "" {
		b.WriteString("\n" + prof)
	}

	if kw := m.viewKeywords(width); kw != "" {
		b.WriteString("\n" + kw)
	}

	return clip(fit(b.String(), width), height)
}

// langRowChrome is the fixed cost of a language row: indent, name column,
// count column, separators, and the trailing percentage. The bar gets what is
// left, so it can never push the percentage off the edge.
const langRowChrome = 2 + 14 + 1 + 9 + 2 + 1 + 5

func (m Model) viewLangs(p scan.Project, width int) string {
	// Below a usable bar the row drops it entirely rather than clamping to a
	// minimum that would overflow: the number is the fact, the bar is the aid.
	barWidth := min(width-langRowChrome, 30)
	var b strings.Builder

	b.WriteString(sHead.Render("CODE") +
		sDim.Render(fmt.Sprintf("  %s lines · %s files", commas(p.Total.Code), commas(p.Total.Files))) + "\n")

	langs := p.LangsByCode()
	if len(langs) > 6 {
		langs = langs[:6]
	}
	for _, name := range langs {
		c := p.Langs[name]
		frac := float64(c.Code) / float64(max(p.Total.Code, 1))
		pct := sFaint.Render(fmt.Sprintf("%4.1f%%", frac*100))

		if barWidth < 6 {
			b.WriteString(fmt.Sprintf("  %-14s %9s %s\n", trunc(name, 14), commas(c.Code), pct))
			continue
		}
		style := lipgloss.NewStyle().Foreground(colorFor(name))
		b.WriteString(fmt.Sprintf("  %-14s %9s  %s %s\n",
			trunc(name, 14), commas(c.Code), style.Render(bar(frac, barWidth)), pct))
	}
	return b.String()
}

func (m Model) viewBuckets(p scan.Project) string {
	cell := func(label string, c scan.Counts) string {
		if c.Code+c.Comment == 0 {
			return ""
		}
		return sFaint.Render(label+" ") + sDim.Render(compact(c.Total()))
	}
	parts := []string{
		cell("data", p.DataTotal),
		cell("generated", p.Generated),
		cell("locks", p.Locks),
	}
	if n := len(p.Deps); n > 0 {
		parts = append(parts, sFaint.Render("deps ")+sDim.Render(fmt.Sprint(n)))
	}
	return "  " + join(nonEmpty(parts), sFaint.Render("  ·  "))
}

func (m Model) viewRelations(width int) string {
	var b strings.Builder
	head := sHead.Render("RELATIONS")
	if m.focus == paneRelations {
		head = sSel.Render(" RELATIONS ")
	}
	b.WriteString(head + sDim.Render("  shared signature, rarest first") + "\n")

	if len(m.neighbors) == 0 {
		b.WriteString(sFaint.Render("  nothing else on disk shares enough to compare") + "\n")
		return b.String()
	}

	for i, n := range m.neighbors {
		if i >= 8 {
			break
		}
		other := m.projects[n.Index]
		marker := "  "
		if i == m.nCursor && m.focus == paneRelations {
			marker = sAccent.Render("▸ ")
		}

		score := sWarm.Render(fmt.Sprintf("%3.0f%%", n.Similarity*100))
		name := pad(trunc(other.Name, 26), 26)
		if i == m.nCursor && m.focus == paneRelations {
			name = sSelDim.Render(name)
		} else {
			name = sDim.Render(name)
		}
		b.WriteString(marker + score + " " + name + " " +
			sFaint.Render(trunc(tokens(n.Shared, 3), max(width-40, 10))) + "\n")
	}
	return b.String()
}

func (m Model) viewCompare(a, bIdx, width int) string {
	left, right := m.projects[a], m.projects[bIdx]
	var b strings.Builder

	b.WriteString(sSel.Render(" COMPARE ") + " " +
		sAccent.Render(left.Name) + sFaint.Render(" ⟷ ") + sWarm.Render(right.Name) + "\n")
	b.WriteString(sDim.Render(fmt.Sprintf("  similar %.0f%%   %s ⊂ %s %.0f%%   %s ⊂ %s %.0f%%",
		m.atlas.Similarity(a, bIdx)*100,
		trunc(left.Name, 14), trunc(right.Name, 14), m.atlas.Containment(a, bIdx)*100,
		trunc(right.Name, 14), trunc(left.Name, 14), m.atlas.Containment(bIdx, a)*100)) + "\n\n")

	row := func(label string, style lipgloss.Style, toks []string) {
		b.WriteString(style.Render("  "+label) +
			sFaint.Render(fmt.Sprintf(" (%d)", len(toks))) + "\n")
		b.WriteString("    " + sDim.Render(trunc(tokens(toks, 8), max(width-6, 20))) + "\n")
	}
	shared := []string{}
	for _, n := range m.neighbors {
		if n.Index == bIdx {
			shared = n.Shared
		}
	}
	row("both", sHead, shared)
	row("only "+trunc(left.Name, 20), sAccent, m.atlas.Only(a, bIdx))
	row("only "+trunc(right.Name, 20), sWarm, m.atlas.Only(bIdx, a))
	return b.String()
}

// profileRowChrome is the fixed cost of a profile row: indent, key column,
// count column, separators, and trailing percentage. Same grammar as langRowChrome.
const profileRowChrome = 2 + 14 + 1 + 9 + 2 + 1 + 5

func (m Model) viewProfiles(width int) string {
	idx, ok := m.current()
	if !ok {
		return ""
	}
	p := m.projects[idx]
	if len(p.Profiles) == 0 {
		return ""
	}

	barWidth := min(width-profileRowChrome, 30)
	var b strings.Builder
	b.WriteString(sHead.Render("PROFILE") + "\n")

	for _, id := range lens.IDs() {
		prof, ok := p.Profiles[id]
		if !ok || len(prof) == 0 {
			continue
		}
		total := prof.Total()
		b.WriteString(sAccent.Render("  "+id) + "\n")

		keys := profileKeys(prof)
		for _, k := range keys {
			count := prof[k]
			frac := float64(count) / float64(max(total, 1))
			pct := sFaint.Render(fmt.Sprintf("%4.1f%%", frac*100))
			if barWidth < 6 {
				b.WriteString(fmt.Sprintf("    %-14s %9s %s\n", trunc(k, 14), commas(count), pct))
				continue
			}
			style := sDim
			b.WriteString(fmt.Sprintf("    %-14s %9s  %s %s\n",
				trunc(k, 14), commas(count), style.Render(bar(frac, barWidth)), pct))
		}
	}
	return b.String()
}

// directionStyle returns a style for the given Direction.
func directionStyle(d lens.Direction) lipgloss.Style {
	switch d {
	case lens.Better:
		return sAccent
	case lens.Worse:
		return sWarm
	default:
		return sDim
	}
}

// directionLabel is a compact label for the direction.
func directionLabel(d lens.Direction) string {
	switch d {
	case lens.Better:
		return "better"
	case lens.Worse:
		return "worse"
	default:
		return "neutral"
	}
}

func (m Model) viewKeywords(width int) string {
	if len(m.keywords) == 0 {
		return ""
	}

	var b strings.Builder
	head := sHead.Render("KEYWORDS")
	if m.focus == paneKeywords {
		head = sSel.Render(" KEYWORDS ")
	}
	b.WriteString(head + sDim.Render(" concept sheets, deterministic profile matches") + "\n")

	for i, r := range m.keywords {
		if i > 0 {
			b.WriteString("\n")
		}
		s := r.Sheet
		dirStyle := directionStyle(s.Direction)
		dirLabel := directionLabel(s.Direction)
		selected := i == m.kCursor

		badge := dirStyle.Render(fmt.Sprintf("[%s]", dirLabel))
		marker := "  "
		name := dirStyle.Render(pad(trunc(s.Name, 18), 18))
		if selected && m.focus == paneKeywords {
			marker = sAccent.Render("▸ ")
			name = sSelDim.Render(pad(trunc(s.Name, 18), 18))
		}
		b.WriteString(fmt.Sprintf("%s%s %s\n", marker, name, badge))

		if !selected {
			continue
		}
		readingW := width - 4
		if readingW > 8 {
			b.WriteString("    " + sDim.Render(trunc(s.Reading, readingW-4)) + "\n")
		}

		if len(s.Vocabulary) > 0 {
			n := min(len(s.Vocabulary), 5)
			terms := make([]string, n)
			for i := 0; i < n; i++ {
				terms[i] = sFaint.Render(s.Vocabulary[i])
			}
			vocabW := width - 6
			if vocabW > 4 {
				b.WriteString("    " + trunc(strings.Join(terms, " "), vocabW) + "\n")
			}
		}
		if len(r.Evidence) > 0 {
			ev := make([]string, 0, len(r.Evidence))
			for k, n := range r.Evidence {
				ev = append(ev, fmt.Sprintf("%s=%d", k, n))
			}
			sort.Strings(ev)
			evidenceW := width - 6
			if evidenceW > 4 {
				b.WriteString("    " + sFaint.Render(trunc(strings.Join(ev, " "), evidenceW)) + "\n")
			}
		}
	}

	return b.String()
}

// profileKeys returns a profile's keys sorted by count descending, then alpha.
func profileKeys(p lens.Profile) []string {
	out := make([]string, 0, len(p))
	for k := range p {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		if p[out[i]] != p[out[j]] {
			return p[out[i]] > p[out[j]]
		}
		return out[i] < out[j]
	})
	return out
}

func (m Model) viewFooter() string {
	keys := []string{"↑↓ move", "/ filter", "⇥ pane", "⏎ compare", "r rescan", "q quit"}
	if m.filtering {
		keys = []string{"type to filter", "⏎ accept", "esc clear"}
	}
	// Drop hints from the right until the row fits rather than letting it wrap.
	sep := sFaint.Render("  ·  ")
	for len(keys) > 1 && lipgloss.Width(strings.Join(keys, sep))+1 > m.width {
		keys = keys[:len(keys)-1]
	}
	return sFaint.Render(strings.Repeat("─", m.width)) + "\n " +
		sDim.Render(strings.Join(keys, sep))
}

// ── rendering primitives ───────────────────────────────────────────────────

func bar(frac float64, width int) string {
	filled := int(frac*float64(width) + 0.5)
	if filled < 1 && frac > 0 {
		filled = 1 // never render a non-zero share as empty
	}
	return strings.Repeat("█", clamp(filled, 0, width)) +
		sFaint.Render(strings.Repeat("░", width-clamp(filled, 0, width)))
}

func tokens(toks []string, n int) string {
	if len(toks) > n {
		toks = toks[:n]
	}
	out := make([]string, len(toks))
	for i, t := range toks {
		if _, name, ok := strings.Cut(t, ":"); ok {
			out[i] = name
		} else {
			out[i] = t
		}
	}
	return strings.Join(out, " ")
}

// pad right-pads to width using the *visible* width, so ANSI styling does not
// shift the column.
func pad(s string, width int) string {
	if gap := width - lipgloss.Width(s); gap > 0 {
		return s + strings.Repeat(" ", gap)
	}
	return s
}

func trunc(s string, n int) string {
	if n <= 1 {
		return ""
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// fit truncates every line to width visible cells, preserving ANSI styling.
// It is the layout backstop: any pane that miscalculates is cut here rather
// than wrapping and shearing the whole frame.
func fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	rows := strings.Split(s, "\n")
	for i, r := range rows {
		if lipgloss.Width(r) > width {
			rows[i] = ansi.Truncate(r, width, "")
		}
	}
	return strings.Join(rows, "\n")
}

func clip(s string, lines int) string {
	rows := strings.Split(s, "\n")
	if len(rows) > lines {
		rows = rows[:lines]
	}
	return strings.Join(rows, "\n")
}

func commas(n int) string {
	s := fmt.Sprint(n)
	if len(s) <= 3 {
		return s
	}
	out := make([]byte, 0, len(s)+len(s)/3)
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, c)
	}
	return string(out)
}

// compact keeps the list column narrow: 123716 becomes 124k.
func compact(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 10_000:
		return fmt.Sprintf("%dk", n/1000)
	default:
		return commas(n)
	}
}

func ago(t time.Time) string {
	if t.IsZero() {
		return "never"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 365*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return fmt.Sprintf("%dy ago", int(d.Hours()/24/365))
	}
}

func join(parts []string, sep string) string { return strings.Join(parts, sep) }

func nonEmpty(in []string) []string {
	out := in[:0]
	for _, s := range in {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := in[:0]
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// lipglossWidth exposes visible cell width for layout tests.
func lipglossWidth(s string) int { return lipgloss.Width(s) }
