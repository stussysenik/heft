package keyword

import "heft/internal/lens"

// Sheet maps a programming concept to its pattern signatures, vocabulary,
// reading, and literature references. It is the Rosetta Stone between the
// AST and the design critique: a designer does not need to read source,
// only the vocabulary this sheet provides.
type Sheet struct {
	Name       string
	Patterns   []string
	Vocabulary []string
	Reading    string
	Direction  lens.Direction
	Refs       []Ref
}

// Ref links to supporting literature.
type Ref struct {
	Title  string
	Author string
	URL    string
}

// Registry holds the known keyword sheets, keyed by concept name.
type Registry struct {
	sheets map[string]Sheet
	order  []string
}

// NewRegistry builds a registry from a list of sheets.
func NewRegistry(sheets []Sheet) *Registry {
	m := make(map[string]Sheet, len(sheets))
	order := make([]string, 0, len(sheets))
	for _, s := range sheets {
		if _, ok := m[s.Name]; !ok {
			order = append(order, s.Name)
		}
		m[s.Name] = s
	}
	return &Registry{sheets: m, order: order}
}

// Get returns a sheet by name and whether it exists.
func (r *Registry) Get(name string) (Sheet, bool) {
	s, ok := r.sheets[name]
	return s, ok
}

// List returns all sheets in insertion order.
func (r *Registry) List() []Sheet {
	out := make([]Sheet, 0, len(r.order))
	for _, name := range r.order {
		out = append(out, r.sheets[name])
	}
	return out
}

// Count returns the number of registered sheets.
func (r *Registry) Count() int { return len(r.sheets) }
