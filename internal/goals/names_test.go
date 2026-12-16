package goals_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
)

// sourceFiles parses the non-test Go files of a directory.
func sourceFiles(t *testing.T, dir string) map[string]*ast.File {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	out := map[string]*ast.File{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		out[path] = f
	}
	return out
}

// TestOnlyPresentReveals holds the one place a quantity becomes a number
// for the wire: present.go. Anything else that reveals one could send an
// amount a reader's screen hides without its words.
func TestOnlyPresentReveals(t *testing.T) {
	t.Parallel()
	callers := map[string]bool{}
	for path, f := range sourceFiles(t, ".") {
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Reveal" {
				callers[filepath.Base(path)] = true
			}
			return true
		})
	}
	for file := range callers {
		if file != "present.go" {
			t.Errorf("%s reveals a quantity; only present.go may", file)
		}
	}
	if !callers["present.go"] {
		t.Error("present.go reveals nothing: the test no longer finds the call it guards")
	}
}

// TestGoalsNamesNoModule holds that Goals knows no other module by name: no
// string literal in the service, its kernel or its registry is another
// module's id, or one followed by a dot (a type key a module offers). The
// ids come from the list of modules; this test names none.
func TestGoalsNamesNoModule(t *testing.T) {
	t.Parallel()
	var ids []string
	for _, m := range modules.New(home.Deps{}).All() {
		if m.ID != "goals" {
			ids = append(ids, m.ID)
		}
	}
	if len(ids) == 0 {
		t.Fatal("no other module is listed: the test would hold nothing")
	}

	for _, dir := range []string{".", "score", "types"} {
		for path, f := range sourceFiles(t, dir) {
			ast.Inspect(f, func(n ast.Node) bool {
				// The topics a write tells are the platform's words, and one
				// of them is spelled as a module's id. Phase 5 writes the
				// first; they are not names of a module.
				if call, ok := n.(*ast.CallExpr); ok && isTopicCall(call) {
					return false
				}
				// A unit kind is the kind of an amount, stored in
				// goals.unit_kind, and one of them is spelled as a module's
				// id. It names no module and no rule reads it.
				if spec, ok := n.(*ast.ValueSpec); ok && isUnitKind(spec) {
					return false
				}
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				value, err := strconv.Unquote(lit.Value)
				if err != nil {
					return true
				}
				for _, id := range ids {
					if value == id || strings.HasPrefix(value, id+".") {
						t.Errorf("%s names the module %q in %s", path, id, lit.Value)
					}
				}
				return true
			})
		}
	}
}

// isTopicCall reports whether a call is kit.Tells or kit.Touches.
func isTopicCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "kit" && (sel.Sel.Name == "Tells" || sel.Sel.Name == "Touches")
}

// isUnitKind reports whether a declaration is of a types.UnitKind constant.
func isUnitKind(spec *ast.ValueSpec) bool {
	switch typ := spec.Type.(type) {
	case *ast.Ident:
		return typ.Name == "UnitKind"
	case *ast.SelectorExpr:
		return typ.Sel.Name == "UnitKind"
	default:
		return false
	}
}
