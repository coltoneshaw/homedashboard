package kit_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A route marked kit.Reads leaves no audit row for what it does, so what it
// does must be reading. The platform runs it with store.ReadOnly (a store
// write fails, tested in httpapi); this walk is the other half: it reads
// every package's source, finds each handler registered with a Reads op, and
// follows the calls it makes inside its own package for a write.

// writeCalls are the names that write, whoever the receiver is.
var writeCalls = []string{"Exec", "ExecOne", "ExecCount", "InTx", "Publish"}

// kitWrites are what the kit does that writes: a notice, a log row, a sync.
var kitWrites = []string{"Raise", "Clear", "Record", "Sync"}

// writeVerb is the start of a store.DB method that changes a row.
var writeVerb = regexp.MustCompile(`^(Set|Add|Delete|Insert|Update|Upsert|Save|Create|Remove|Put|Mark|Open|Close|Touch|Revoke|Clear)([A-Z]|$)`)

func TestAReadsHandlerReachesNoWrite(t *testing.T) {
	t.Parallel()
	pkgs := parseTree(t, "..")
	var all []string
	reads := 0
	for dir, files := range pkgs {
		bad, n := readsViolations(files)
		reads += n
		for _, v := range bad {
			all = append(all, dir+": "+v)
		}
	}
	if reads == 0 {
		t.Fatal("found no handler registered with kit.Reads: the walk is broken")
	}
	for _, v := range all {
		t.Error(v)
	}
}

// TestTheReadsWalkFindsAWrite holds the walk to what it claims, on source it
// is given: a write in the handler, one a call away, through a kit helper, on
// a store.DB method, and the same handler written clean.
func TestTheReadsWalkFindsAWrite(t *testing.T) {
	t.Parallel()
	const head = "package p\nimport (\n\t\"github.com/danielgtaylor/huma/v2\"\n\t\"x/kit\"\n\t\"x/store\"\n)\n"
	register := `func (s *S) Routes(api huma.API) {
	op := kit.Op("a", "POST", "/a", "A", "A", 1, kit.Reads("why"))
	huma.Register(api, op, s.handle)
}
`
	for _, tc := range []struct {
		name string
		body string
		want int
	}{
		{"clean", `func (s *S) handle(ctx C) error { _, err := store.QueryOne(ctx, s.db, "x"); return err }`, 0},
		{"an exec", `func (s *S) handle(ctx C) error { return store.Exec(ctx, s.db, "x") }`, 1},
		{"a transaction", `func (s *S) handle(ctx C) error { return s.db.InTx(ctx, nil) }`, 1},
		{"a publish", `func (s *S) handle(ctx C) error { s.bus.Publish(ctx, e); return nil }`, 1},
		{"a notice", `func (s *S) handle(ctx C) error { _, err := kit.Raise(ctx, s.deps, p); return err }`, 1},
		{"a log row", `func (s *S) handle(ctx C) error { return kit.Record(ctx, s.deps, e) }`, 1},
		{"a store method with a name the walk does not know for a write", `func (s *S) handle(ctx C) error { return s.deps.DB.ModuleSwitch(ctx, "x", true) }`, 0},
		{"a store method named for a write", `func (s *S) handle(ctx C) error { return s.deps.DB.SetThing(ctx, 1) }`, 1},
		{"one call away", "func (s *S) handle(ctx C) error { return s.save(ctx) }\nfunc (s *S) save(ctx C) error { return store.Exec(ctx, s.db, \"x\") }", 1},
		{"two calls away", "func (s *S) handle(ctx C) error { return s.a(ctx) }\nfunc (s *S) a(ctx C) error { return b(ctx) }\nfunc b(ctx C) error { return store.ExecOne(ctx, nil, \"x\") }", 1},
		{"a write nobody calls", "func (s *S) handle(ctx C) error { return nil }\nfunc (s *S) unused(ctx C) error { return store.Exec(ctx, s.db, \"x\") }", 0},
		{"a literal handler", "func (s *S) Other(api huma.API) {\n\thuma.Register(api, kit.Op(\"b\", \"POST\", \"/b\", \"B\", \"B\", 1, kit.Reads(\"why\")), func(ctx C) error { return store.Exec(ctx, s.db, \"x\") })\n}\nfunc (s *S) handle(ctx C) error { return nil }", 1},
		{"a route that is not Reads", "func (s *S) Other(api huma.API) {\n\thuma.Register(api, kit.Op(\"b\", \"POST\", \"/b\", \"B\", \"B\", 1, kit.Tells(\"e\")), s.other)\n}\nfunc (s *S) handle(ctx C) error { return nil }\nfunc (s *S) other(ctx C) error { return store.Exec(ctx, s.db, \"x\") }", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			file, err := parser.ParseFile(token.NewFileSet(), "p.go", head+register+tc.body+"\n", 0)
			if err != nil {
				t.Fatal(err)
			}
			bad, n := readsViolations([]*ast.File{file})
			if len(bad) != tc.want || n < 1 && tc.name != "a route that is not Reads" {
				t.Errorf("found %d violations %v over %d Reads routes, want %d", len(bad), bad, n, tc.want)
			}
		})
	}
}

// readsViolations walks one package's files: each handler registered with a
// kit.Reads op, and every function of the package it calls by name, for a
// write. n is how many Reads handlers there were.
func readsViolations(files []*ast.File) (bad []string, n int) {
	funcs := map[string][]*ast.FuncDecl{}
	for _, f := range files {
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
				funcs[fn.Name.Name] = append(funcs[fn.Name.Name], fn)
			}
		}
	}
	for _, f := range files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			// The ops built in this function and kept in a variable.
			ops := map[string]*ast.CallExpr{}
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				if as, ok := node.(*ast.AssignStmt); ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
					if id, ok := as.Lhs[0].(*ast.Ident); ok {
						if call, ok := as.Rhs[0].(*ast.CallExpr); ok && isCall(call, "kit", "Op") {
							ops[id.Name] = call
						}
					}
				}
				return true
			})
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok || !isCall(call, "huma", "Register") || len(call.Args) < 3 {
					return true
				}
				op, _ := call.Args[1].(*ast.CallExpr)
				if id, isVar := call.Args[1].(*ast.Ident); isVar {
					op = ops[id.Name]
				}
				if op == nil || !hasReads(op) {
					return true
				}
				n++
				var body []ast.Node
				switch h := call.Args[2].(type) {
				case *ast.FuncLit:
					body = append(body, h.Body)
				case *ast.SelectorExpr:
					body = append(body, bodiesOf(funcs[h.Sel.Name])...)
				case *ast.Ident:
					body = append(body, bodiesOf(funcs[h.Name])...)
				}
				for _, why := range writesIn(body, funcs) {
					bad = append(bad, "a handler registered with kit.Reads "+why)
				}
				return true
			})
		}
	}
	slices.Sort(bad)
	return slices.Compact(bad), n
}

func bodiesOf(decls []*ast.FuncDecl) []ast.Node {
	out := make([]ast.Node, 0, len(decls))
	for _, d := range decls {
		out = append(out, d.Body)
	}
	return out
}

// writesIn follows the calls of the bodies it is given, through the package's
// own functions by name, and says each write it finds.
func writesIn(start []ast.Node, funcs map[string][]*ast.FuncDecl) []string {
	var found []string
	seen := map[ast.Node]bool{}
	queue := slices.Clone(start)
	for len(queue) > 0 {
		body := queue[0]
		queue = queue[1:]
		if seen[body] {
			continue
		}
		seen[body] = true
		ast.Inspect(body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, pkg, recv := calledName(call)
			switch {
			case name == "":
			case pkg == "kit" && slices.Contains(kitWrites, name):
				found = append(found, "calls kit."+name)
			case slices.Contains(writeCalls, name):
				found = append(found, "calls "+name)
			case strings.HasSuffix(recv, "DB") && writeVerb.MatchString(name), strings.HasSuffix(recv, ".db") && writeVerb.MatchString(name):
				found = append(found, "calls "+recv+"."+name)
			}
			if name != "" {
				queue = append(queue, bodiesOf(funcs[name])...)
			}
			return true
		})
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// calledName is the name a call is made by, the package when it is a plain
// `pkg.Name(...)`, and the text of the receiver when it is `x.y.Name(...)`.
func calledName(call *ast.CallExpr) (name, pkg, recv string) {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return fun.Name, "", ""
	case *ast.SelectorExpr:
		recv = exprText(fun.X)
		if id, ok := fun.X.(*ast.Ident); ok {
			pkg = id.Name
		}
		return fun.Sel.Name, pkg, recv
	}
	return "", "", ""
}

func exprText(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return exprText(e.X) + "." + e.Sel.Name
	}
	return ""
}

func isCall(call *ast.CallExpr, pkg, name string) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg
}

func hasReads(op *ast.CallExpr) bool {
	for _, a := range op.Args {
		if c, ok := a.(*ast.CallExpr); ok && isCall(c, "kit", "Reads") {
			return true
		}
	}
	return false
}

// parseTree reads every non-test Go file under root, by directory.
func parseTree(t *testing.T, root string) map[string][]*ast.File {
	t.Helper()
	fset := token.NewFileSet()
	out := map[string][]*ast.File{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return perr
		}
		out[filepath.Dir(path)] = append(out[filepath.Dir(path)], f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
