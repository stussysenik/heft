package tui

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"heft/internal/keyword"
	"heft/internal/relate"
	"heft/internal/scan"
)

type pane int

const (
	paneList pane = iota
	paneRelations
	paneKeywords
)

// Model is the whole atlas UI. Its fields are derived state recomputed from
// projects + cursor; nothing is cached that cannot be rebuilt by resync.
type Model struct {
	root      string
	projects  []scan.Project
	atlas     *relate.Atlas
	scannedAt time.Time

	order     []int // indices into projects, after filtering
	cursor    int   // index into order
	neighbors []relate.Neighbor
	nCursor   int
	keywords  []keyword.MatchResult
	kCursor   int

	focus       pane
	compareWith int // index into projects, or -1
	filtering   bool
	filter      textinput.Model

	scanning bool
	spinner  spinner.Model
	err      error

	width, height int
}

type scanDoneMsg struct {
	projects  []scan.Project
	scannedAt time.Time
	err       error
}

func New(root string, projects []scan.Project, scannedAt time.Time) Model {
	ti := textinput.New()
	ti.Prompt = ""
	ti.CharLimit = 40

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	m := Model{
		root:        root,
		projects:    projects,
		scannedAt:   scannedAt,
		filter:      ti,
		spinner:     sp,
		compareWith: -1,
	}
	m.resync()
	return m
}

// resync rebuilds every derived field from projects + filter text. It is the
// single place ordering, neighbors, and cursor clamping are decided, so no
// update path can leave the model internally inconsistent.
func (m *Model) resync() {
	m.atlas = relate.Build(m.projects)

	query := strings.ToLower(m.filter.Value())
	m.order = m.order[:0]
	for i, p := range m.projects {
		if query == "" || subsequence(query, strings.ToLower(p.Name+" "+p.Primary())) {
			m.order = append(m.order, i)
		}
	}

	if m.cursor >= len(m.order) {
		m.cursor = len(m.order) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}

	m.neighbors = nil
	m.keywords = nil
	if idx, ok := m.current(); ok {
		m.neighbors = m.atlas.Neighbors(idx, 12)
		m.keywords = keyword.Match(m.projects[idx].Profiles, nil)
	}
	if m.nCursor >= len(m.neighbors) {
		m.nCursor = len(m.neighbors) - 1
	}
	if m.nCursor < 0 {
		m.nCursor = 0
	}
	if m.kCursor >= len(m.keywords) {
		m.kCursor = len(m.keywords) - 1
	}
	if m.kCursor < 0 {
		m.kCursor = 0
	}
	if !m.canFocus(m.focus) {
		m.focus = paneList
	}
}

// current returns the index into projects of the highlighted row.
func (m Model) current() (int, bool) {
	if m.cursor < 0 || m.cursor >= len(m.order) {
		return 0, false
	}
	return m.order[m.cursor], true
}

func (m Model) Init() tea.Cmd { return m.spinner.Tick }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case scanDoneMsg:
		m.scanning = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.projects, m.scannedAt, m.err = msg.projects, msg.scannedAt, nil
		m.compareWith = -1
		m.resync()
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case tea.KeyMsg:
		if m.filtering {
			return m.updateFilter(msg)
		}
		return m.updateBrowse(msg)
	}
	return m, nil
}

func (m Model) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.filtering = false
		m.filter.SetValue("")
		m.filter.Blur()
		m.resync()
		return m, nil
	case "enter":
		m.filtering = false
		m.filter.Blur()
		return m, nil
	}
	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	m.cursor = 0
	m.resync()
	return m, cmd
}

func (m Model) updateBrowse(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "/":
		m.filtering = true
		m.filter.Focus()
		return m, textinput.Blink

	case "esc":
		if m.compareWith >= 0 {
			m.compareWith = -1
		} else if m.filter.Value() != "" {
			m.filter.SetValue("")
			m.resync()
		}
		return m, nil

	case "tab":
		m.focus = m.nextPane()
		return m, nil

	case "j", "down":
		m.move(1)
		return m, nil

	case "k", "up":
		m.move(-1)
		return m, nil

	case "g", "home":
		m.set(0)
		return m, nil

	case "G", "end":
		m.set(1 << 30)
		return m, nil

	case "enter":
		return m.activate(), nil

	case "r":
		m.scanning = true
		return m, tea.Batch(rescan(m.root), m.spinner.Tick)
	}
	return m, nil
}

// activate is context-dependent: on the relations pane it pins a comparison;
// on the list it clears one.
func (m Model) activate() Model {
	if m.focus == paneRelations && m.nCursor < len(m.neighbors) {
		m.compareWith = m.neighbors[m.nCursor].Index
		return m
	}
	m.compareWith = -1
	return m
}

func (m *Model) move(delta int) {
	if m.focus == paneRelations {
		m.nCursor = clamp(m.nCursor+delta, 0, len(m.neighbors)-1)
		return
	}
	if m.focus == paneKeywords {
		m.kCursor = clamp(m.kCursor+delta, 0, len(m.keywords)-1)
		return
	}
	m.set(m.cursor + delta)
}

func (m *Model) set(pos int) {
	if m.focus == paneRelations {
		m.nCursor = clamp(pos, 0, len(m.neighbors)-1)
		return
	}
	if m.focus == paneKeywords {
		m.kCursor = clamp(pos, 0, len(m.keywords)-1)
		return
	}
	m.cursor = clamp(pos, 0, len(m.order)-1)
	m.nCursor = 0
	m.kCursor = 0
	m.compareWith = -1
	m.resync()
}

func (m Model) canFocus(p pane) bool {
	switch p {
	case paneRelations:
		return len(m.neighbors) > 0
	case paneKeywords:
		return len(m.keywords) > 0
	default:
		return true
	}
}

func (m Model) nextPane() pane {
	order := []pane{paneList, paneRelations, paneKeywords}
	for i, p := range order {
		if p != m.focus {
			continue
		}
		for step := 1; step < len(order); step++ {
			next := order[(i+step)%len(order)]
			if m.canFocus(next) {
				return next
			}
		}
	}
	return paneList
}

func rescan(root string) tea.Cmd {
	return func() tea.Msg {
		projects, err := scan.All(root, nil)
		if err == nil {
			scan.Save(root, projects)
		}
		return scanDoneMsg{projects: projects, scannedAt: time.Now(), err: err}
	}
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// subsequence reports whether every rune of needle appears in haystack in
// order. It makes "bdf" match "breakdex-flutter" without a fuzzy library.
func subsequence(needle, haystack string) bool {
	want := []rune(needle)
	if len(want) == 0 {
		return true
	}
	i := 0
	for _, c := range haystack {
		if want[i] == c {
			if i++; i == len(want) {
				return true
			}
		}
	}
	return false
}
