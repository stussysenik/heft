package lens

import (
	"go/ast"
	"go/token"
)

// Control reads the branching alphabet: which control structures the code
// reaches for, and in what mix. It answers one question — linear or state
// machine — and it deliberately answers no other. A high `if` count is not a
// verdict, so every key here is Neutral except `goto`.
//
// A plain tail return is not counted. Falling off the end of a function is not
// control flow, it is the end; `early return` is the key that carries meaning,
// because it is the one that says the function has guard clauses.
type Control struct{}

func (Control) ID() string { return "control" }

// Langs: see Shape.Langs — node-kind counting, typed to Go until grammar two.
func (Control) Langs() []string { return []string{"Go"} }

func (Control) Direction(key string) Direction {
	if key == "goto" {
		return Worse
	}
	return Neutral
}

func (Control) Read(f *ast.File, _ *token.FileSet, _ []byte) Profile {
	p := Profile{}

	// Tail returns are excluded, so every function body's last statement is
	// gathered up front rather than re-derived at each return.
	tails := map[ast.Node]bool{}
	markTail := func(body *ast.BlockStmt) {
		if body != nil && len(body.List) > 0 {
			tails[body.List[len(body.List)-1]] = true
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch d := n.(type) {
		case *ast.FuncDecl:
			markTail(d.Body)
		case *ast.FuncLit:
			markTail(d.Body)
		}
		return true
	})

	ast.Inspect(f, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.IfStmt:
			p["if"]++
			if s.Else != nil {
				// An else-if chain is one fork, counted once as `else`, for the
				// same reason Shape refuses to call it deeper nesting.
				if _, chained := s.Else.(*ast.IfStmt); !chained {
					p["else"]++
				}
			}
		case *ast.ForStmt:
			p["for"]++
		case *ast.RangeStmt:
			p["range"]++
		case *ast.SwitchStmt:
			p["switch"]++
		case *ast.TypeSwitchStmt:
			p["type switch"]++
		case *ast.SelectStmt:
			p["select"]++
		case *ast.LabeledStmt:
			p["label"]++
		case *ast.ReturnStmt:
			if !tails[ast.Node(s)] {
				p["early return"]++
			}
		case *ast.BranchStmt:
			switch s.Tok {
			case token.GOTO:
				p["goto"]++
			case token.BREAK:
				p["break"]++
			case token.CONTINUE:
				p["continue"]++
			case token.FALLTHROUGH:
				p["fallthrough"]++
			}
		}
		return true
	})
	return p
}
