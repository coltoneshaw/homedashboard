package kit_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestShowNamesItsOwnModule reads every call of kit.Show and kit.Forget in
// the modules' code and works out as much of the thing's id as the source
// says: a literal, a constant, a sum of them, or a small function of the
// package that returns one. Where that reaches past the module's id, it
// must be the id of the module the package is (its folder): a module never
// names another's thing. The server refuses it anyway (ErrNotYours); this
// finds it before anyone runs it.
func TestShowNamesItsOwnModule(t *testing.T) {
	t.Parallel()
	dirs, err := os.ReadDir("..")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, d := range dirs {
		if !d.IsDir() || d.Name() == "kit" {
			continue
		}
		n, wrong := checkShowCalls(t, filepath.Join("..", d.Name()), d.Name())
		checked += n
		for _, w := range wrong {
			t.Error(w)
		}
	}
	if checked == 0 {
		t.Fatal("no call of kit.Show was worked out: the example's should be")
	}
}

// The check finds a module naming another's thing, through a constant and
// a function of its package, and passes its own.
func TestShowSourceCheckFindsAnotherModule(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, src              string
		wantChecked, wantWrong int
	}{
		{"its own, through a function", `const ID = "plants"
func thing(n string) string { return ID + ".plant." + n }
func f() { kit.Show(ctx, tx, a, true, thing("x")) }`, 1, 0},
		{"another's, through a constant", `const other = "money"
func f() { kit.Show(ctx, tx, a, true, other+".group.1", "plants.all") }`, 1, 1},
		{"another's, forgotten", `func f() { kit.Forget(ctx, tx, "money.group.1") }`, 1, 1},
		{"nothing to work out", `func f(id string) { kit.Show(ctx, tx, a, true, id) }`, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join(t.TempDir(), "plants")
			if err := os.Mkdir(dir, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package plants\n"+tt.src+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			checked, wrong := checkShowCalls(t, dir, "plants")
			if checked != tt.wantChecked || len(wrong) != tt.wantWrong {
				t.Fatalf("checked %d wrong %v, want %d and %d", checked, wrong, tt.wantChecked, tt.wantWrong)
			}
		})
	}
}

// checkShowCalls checks one package: how many calls it worked out, and what
// is wrong with them.
func checkShowCalls(t *testing.T, dir, module string) (checked int, wrong []string) {
	t.Helper()
	fset := token.NewFileSet()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var parsed []*ast.File
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, f)
	}
	p := newPrefixes(parsed)
	for _, f := range parsed {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "kit" {
				return true
			}
			at := map[string]int{"Show": 4, "Forget": 2}[sel.Sel.Name]
			if at == 0 || len(call.Args) <= at {
				return true
			}
			prefix, _ := p.eval(call.Args[at], 0)
			if len(prefix) <= len(module) {
				return true
			}
			checked++
			if !strings.HasPrefix(prefix, module+".") {
				wrong = append(wrong, fmt.Sprintf("%s: kit.%s names %q, not a thing of %q",
					fset.Position(call.Pos()), sel.Sel.Name, prefix, module))
			}
			return true
		})
	}
	return checked, wrong
}

// prefixes works out the start of a string from a package's source.
type prefixes struct {
	consts map[string]ast.Expr
	funcs  map[string]ast.Expr
}

func newPrefixes(files []*ast.File) prefixes {
	p := prefixes{consts: map[string]ast.Expr{}, funcs: map[string]ast.Expr{}}
	for _, f := range files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok != token.CONST {
					continue
				}
				for _, spec := range d.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, name := range vs.Names {
						if i < len(vs.Values) {
							p.consts[name.Name] = vs.Values[i]
						}
					}
				}
			case *ast.FuncDecl:
				if d.Recv != nil || d.Body == nil || len(d.Body.List) != 1 {
					continue
				}
				if ret, ok := d.Body.List[0].(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
					p.funcs[d.Name.Name] = ret.Results[0]
				}
			}
		}
	}
	return p
}

// eval is the start of e and whether that is the whole of it.
func (p prefixes) eval(e ast.Expr, depth int) (string, bool) {
	if depth > 8 {
		return "", false
	}
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(x.Value)
		return s, err == nil
	case *ast.ParenExpr:
		return p.eval(x.X, depth+1)
	case *ast.Ident:
		if v, ok := p.consts[x.Name]; ok {
			return p.eval(v, depth+1)
		}
	case *ast.BinaryExpr:
		if x.Op != token.ADD {
			return "", false
		}
		left, whole := p.eval(x.X, depth+1)
		if !whole {
			return left, false
		}
		right, whole := p.eval(x.Y, depth+1)
		return left + right, whole
	case *ast.CallExpr:
		if fn, ok := x.Fun.(*ast.Ident); ok {
			if body, ok := p.funcs[fn.Name]; ok {
				s, _ := p.eval(body, depth+1)
				return s, false
			}
		}
	}
	return "", false
}
