package lens

import (
	"go/ast"
	"go/token"
)

// GoIdiom reads the hand-written opinions about Go: the constructs that carry
// a direction rather than just a count. `if` density means nothing; escaping
// the type system with `any` means something, and this is the lens that says
// which is which.
//
// Every key here was chosen by hand, never inferred, and Direction is what
// separates the lens from trivia. It still reports rather than judges: a `panic`
// is marked Worse because that is the shared reading of the construct, not
// because the code is wrong.
//
// Syntactic only — tree walking gives syntax, not types. `any` counts what is
// spelled `any` or `interface{}`, and `context` counts parameters spelled
// `context.Context`. Aliases are invisible here, and pretending otherwise
// would be the inference this tool refuses to do.
type GoIdiom struct{}

func (GoIdiom) ID() string { return "idiom" }

func (GoIdiom) Langs() []string { return []string{"Go"} }

func (GoIdiom) Direction(key string) Direction {
	switch key {
	case "err != nil", "defer":
		return Better
	case "any", "panic", "unsafe", "ignored err":
		return Worse
	default:
		return Neutral
	}
}

func (GoIdiom) Read(f *ast.File, _ *token.FileSet, _ []byte) Profile {
	p := Profile{}

	// panic is read against its enclosing function: a panic in init or in a
	// must-style constructor is the language's own idiom, and counting it
	// alongside a panic in request-handling code would flatten the difference.
	inInit := map[ast.Node]bool{}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil && isInitLike(fn.Name.Name) {
			ast.Inspect(fn.Body, func(n ast.Node) bool { inInit[n] = true; return true })
		}
	}

	ast.Inspect(f, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.IfStmt:
			if isErrCheck(s.Cond) {
				p["err != nil"]++
			}
		case *ast.DeferStmt:
			p["defer"]++
		case *ast.GoStmt:
			p["goroutine"]++
		case *ast.SendStmt:
			p["channel op"]++
		case *ast.UnaryExpr:
			if s.Op == token.ARROW {
				p["channel op"]++
			}
		case *ast.SelectStmt:
			p["select"]++
		case *ast.InterfaceType:
			if s.Methods == nil || len(s.Methods.List) == 0 {
				p["any"]++
			}
		case *ast.Ident:
			if s.Name == "any" {
				p["any"]++
			}
		case *ast.SelectorExpr:
			if x, ok := s.X.(*ast.Ident); ok {
				switch x.Name {
				case "unsafe":
					p["unsafe"]++
				case "context":
					if s.Sel.Name == "Context" {
						p["context"]++
					}
				case "sync", "atomic":
					p["sync"]++
				}
			}
			switch s.Sel.Name {
			case "Lock", "Unlock", "RLock", "RUnlock":
				p["sync"]++
			}
		case *ast.CallExpr:
			if id, ok := s.Fun.(*ast.Ident); ok && id.Name == "panic" && !inInit[n] {
				p["panic"]++
			}
		case *ast.FuncDecl:
			if s.Type.TypeParams != nil {
				p["generic"]++
			}
		case *ast.TypeSpec:
			if s.TypeParams != nil {
				p["generic"]++
			}
		case *ast.AssignStmt:
			if blanksErr(s) {
				p["ignored err"]++
			}
		}
		return true
	})
	return p
}

// isErrCheck matches the shape `err != nil`, the single most load-bearing line
// in the language. It matches on the identifier's spelling because that is all
// syntax can see; `e != nil` where e is an error reads as unidiomatic anyway.
func isErrCheck(cond ast.Expr) bool {
	bin, ok := cond.(*ast.BinaryExpr)
	if !ok || bin.Op != token.NEQ {
		return false
	}
	nil_, ok := bin.Y.(*ast.Ident)
	if !ok || nil_.Name != "nil" {
		return false
	}
	name, ok := bin.X.(*ast.Ident)
	return ok && isErrName(name.Name)
}

func isErrName(s string) bool {
	return s == "err" || s == "e" || (len(s) > 3 && (s[len(s)-3:] == "Err" || s[len(s)-3:] == "err"))
}

// blanksErr matches `_ = f()` and `x, _ := f()` where the blank sits in the
// last position — the conventional place an error goes to die.
func blanksErr(a *ast.AssignStmt) bool {
	if len(a.Lhs) == 0 || len(a.Rhs) != 1 {
		return false
	}
	if _, isCall := a.Rhs[0].(*ast.CallExpr); !isCall {
		return false
	}
	last, ok := a.Lhs[len(a.Lhs)-1].(*ast.Ident)
	return ok && last.Name == "_"
}

// isInitLike names the functions where panicking is the language's own idiom
// rather than a choice about error handling.
func isInitLike(name string) bool {
	if name == "init" || name == "main" {
		return true
	}
	return len(name) > 4 && name[:4] == "Must"
}
