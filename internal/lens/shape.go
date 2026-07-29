package lens

import (
	"go/ast"
	"go/token"
	"strconv"
)

// Shape reads declaration geometry: how long a declaration is, how deeply it
// nests, and how far it reaches. The alphabet answers one question — flat or
// deep — and every key is Neutral. A deep function is not a defect, it is a
// fact about the code, and calling it either is the linter's job.
//
// The unit is one declaration: every function and every closure contributes
// exactly one length, one depth, and one fan-out. Keys are namespaced
// `family:bucket`, the same token grammar the relations already use, so a
// share is read within its family rather than across the whole lens.
type Shape struct{}

func (Shape) ID() string { return "shape" }

// Langs: node-kind counting is language-neutral in principle, but Read is
// typed to a Go tree until a second grammar exists. Claiming otherwise would
// be a promise the code does not keep.
func (Shape) Langs() []string { return []string{"Go"} }

func (Shape) Direction(string) Direction { return Neutral }

func (Shape) Read(f *ast.File, fset *token.FileSet, _ []byte) Profile {
	p := Profile{}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		measure(p, fn, fn.Body, fset)
	}
	// Closures are declarations too: a 200-line callback is exactly the shape
	// this lens exists to surface, and hanging it on its parent hides it.
	ast.Inspect(f, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok {
			measure(p, lit, lit.Body, fset)
		}
		return true
	})
	return p
}

func measure(p Profile, decl ast.Node, body *ast.BlockStmt, fset *token.FileSet) {
	lines := fset.Position(decl.End()).Line - fset.Position(decl.Pos()).Line + 1
	p["len:"+bucket(lines, 10, 30, 80)]++
	p["depth:"+bucket(deepest(body, 0), 2, 3, 4, 5)]++
	p["fanout:"+bucket(fanout(body), 1, 4, 10)]++
}

// deepest returns the deepest control nesting reachable from n, where n itself
// sits at level at.
func deepest(n ast.Node, at int) int {
	if n == nil {
		return at
	}
	best := at
	see := func(c ast.Node, d int) {
		if c == nil {
			return
		}
		if got := deepest(c, d); got > best {
			best = got
		}
	}

	switch s := n.(type) {
	case *ast.FuncLit:
		return at // measured as its own declaration, not as part of this one

	case *ast.IfStmt:
		see(s.Body, at+1)
		// An else-if is the same fork continued, not a deeper one. Reading
		// `if / else if / else if` as depth 3 measures punctuation, not shape.
		if _, chained := s.Else.(*ast.IfStmt); chained {
			see(s.Else, at)
		} else {
			see(s.Else, at+1)
		}
	case *ast.ForStmt:
		see(s.Body, at+1)
	case *ast.RangeStmt:
		see(s.Body, at+1)
	case *ast.SwitchStmt:
		see(s.Body, at+1)
	case *ast.TypeSwitchStmt:
		see(s.Body, at+1)
	case *ast.SelectStmt:
		see(s.Body, at+1)

	default:
		// Descend until the next control node, which is entered at this same
		// level; the recursive call owns everything below it.
		first := true
		ast.Inspect(n, func(c ast.Node) bool {
			if c == nil {
				return false
			}
			if first {
				first = false
				return true
			}
			switch c.(type) {
			case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt,
				*ast.TypeSwitchStmt, *ast.SelectStmt, *ast.FuncLit:
				see(c, at)
				return false
			}
			return true
		})
	}
	return best
}

// fanout counts the distinct things a body calls. Distinct, not total: a loop
// calling one helper a hundred times reaches exactly as far as one that calls
// it once.
func fanout(body *ast.BlockStmt) int {
	seen := map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if name := calleeName(call.Fun); name != "" {
			seen[name] = true
		}
		return true
	})
	return len(seen)
}

func calleeName(fun ast.Expr) string {
	switch f := fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok {
			return x.Name + "." + f.Sel.Name
		}
		return f.Sel.Name
	case *ast.IndexExpr: // generic instantiation: f[T](x)
		return calleeName(f.X)
	case *ast.IndexListExpr:
		return calleeName(f.X)
	case *ast.ParenExpr:
		return calleeName(f.X)
	}
	return ""
}

// bucket labels n against rising cuts: bucket(n, 10, 30, 80) yields "0–9",
// "10–29", "30–79", "80+". Buckets rather than raw values because the eye reads
// a four-bar histogram and cannot read four hundred.
func bucket(n int, cuts ...int) string {
	from := 0
	for _, c := range cuts {
		if n < c {
			return span(from, c-1)
		}
		from = c
	}
	return strconv.Itoa(from) + "+"
}

func span(a, b int) string {
	if a == b {
		return strconv.Itoa(a)
	}
	return strconv.Itoa(a) + "–" + strconv.Itoa(b)
}
