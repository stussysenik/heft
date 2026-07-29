// Command heft is an atlas of the projects on your disk: how big they are,
// what they are written in, and how they relate to each other.
//
// The relations are set arithmetic over declared dependencies, languages, and
// ecosystems — no model, no inference, nothing that can hallucinate a link.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"heft/internal/relate"
	"heft/internal/scan"
	"heft/internal/tui"
)

func main() {
	root := flag.String("root", defaultRoot(), "directory whose subdirectories are projects")
	asJSON := flag.Bool("json", false, "emit the scan as JSON and exit")
	list := flag.Bool("list", false, "print a plain table and exit")
	fresh := flag.Bool("r", false, "ignore the cache and rescan")
	flag.Parse()

	abs, err := filepath.Abs(*root)
	if err != nil {
		fail(err)
	}

	projects, scannedAt, err := load(abs, *fresh)
	if err != nil {
		fail(err)
	}
	if len(projects) == 0 {
		fmt.Fprintf(os.Stderr, "heft: no projects found under %s\n", abs)
		os.Exit(1)
	}

	switch {
	case *asJSON:
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(projects); err != nil {
			fail(err)
		}
	case *list:
		printList(projects)
	default:
		p := tea.NewProgram(tui.New(abs, projects, scannedAt), tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fail(err)
		}
	}
}

// load prefers the cache and falls back to a scan. Staleness is surfaced in the
// header rather than guessed at with a TTL: the operator decides when the disk
// has moved on, and `r` rescans.
func load(root string, fresh bool) ([]scan.Project, time.Time, error) {
	if !fresh {
		if c, ok := scan.Load(root); ok {
			return c.Projects, c.ScannedAt, nil
		}
	}
	projects, err := scan.All(root, nil)
	if err != nil {
		return nil, time.Time{}, err
	}
	scan.Save(root, projects)
	return projects, time.Now(), nil
}

func defaultRoot() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, "Desktop")
}

func printList(projects []scan.Project) {
	atlas := relate.Build(projects)
	total := 0
	for _, p := range projects {
		total += p.Total.Code
	}
	fmt.Printf("%d projects  %s lines of code\n\n", len(projects), commas(total))

	for i, p := range projects {
		fmt.Printf("%-34s %10s  %-13s", truncate(p.Name, 34), commas(p.Total.Code), p.Primary())
		if n := atlas.Neighbors(i, 1); len(n) > 0 {
			fmt.Printf("  ~ %s (%.0f%%)", projects[n[0].Index].Name, n[0].Similarity*100)
		}
		fmt.Println()
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "heft:", err)
	os.Exit(1)
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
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
