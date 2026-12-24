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

// TestChainsFollowTheThings reads every Sight.Can, kit.Show and Sight.Prepare call in the
// modules' code and holds the chain it passes to the module's own tree, the
// home.Thing literals its Things lists: each id's next is the Parent its
// thing names, the chain ends at a thing with no Parent, and a literal open
// is the thing's own Open. A chain that skips or stops short of a thing it
// is in would miss that thing's rule, a locked one too. Where the source
// does not say (a chain built at run time, an id from a variable), the call
// is not checked; the test counts what it could.
func TestChainsFollowTheThings(t *testing.T) {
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
		n, wrong := checkChains(t, filepath.Join("..", d.Name()))
		checked += n
		for _, w := range wrong {
			t.Error(w)
		}
	}
	t.Logf("%d chains checked", checked)
	// The example, calendar, chores, tasks, fitness and movies pass their
	// chains literally; fewer than that means the test has stopped reading.
	if checked < 15 {
		t.Fatalf("only %d chains were checked", checked)
	}
}

// The check finds a chain that skips a thing, stops short, runs past the
// top or says the wrong open, and passes a good one.
func TestChainCheckFindsABadChain(t *testing.T) {
	t.Parallel()
	const tree = `const ID = "plants"
const allThing = ID + ".all"
const shedThing = ID + ".shed"
func plantThing(n string) string { return ID + ".plant." + n }
func things() []home.Thing {
	return []home.Thing{
		{ID: allThing, Name: "All", Open: true},
		{ID: shedThing, Name: "Shed", Parent: allThing, Open: true},
		home.Thing{ID: plantThing("x"), Name: "x", Parent: shedThing},
	}
}
`
	tests := []struct {
		name, call  string
		wantChecked int
		wantWrong   int
	}{
		{"the whole chain", `sight.Can(false, plantThing(p), shedThing, allThing)`, 1, 0},
		{"a group", `sight.Can(true, shedThing, allThing)`, 1, 0},
		{"skips the shed", `sight.Can(false, plantThing(p), allThing)`, 1, 1},
		{"stops at the shed", `sight.Can(false, plantThing(p), shedThing)`, 1, 1},
		{"past the top", `sight.Can(true, allThing, "plants.more")`, 1, 1},
		{"the wrong open", `sight.Can(true, plantThing(p), shedThing, allThing)`, 1, 1},
		{"shown the same way", `kit.Show(ctx, tx, a, false, plantThing(p), allThing)`, 1, 1},
		{"prepared whole", `sight.Prepare([]string{plantThing(p), shedThing, allThing})`, 1, 0},
		{"prepared skipping the shed", `sight.Prepare([]string{plantThing(p), allThing}, []string{shedThing, allThing})`, 2, 1},
		{"prepared stopping short", `sight.Prepare([]string{shedThing})`, 1, 1},
		{"prepared at run time", `sight.Prepare(chains...)`, 0, 0},
		{"built at run time", `sight.Can(true, chain...)`, 0, 0},
		{"nothing it lists", `sight.Can(true, "plants.page")`, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			src := "package plants\n" + tree + "func f() {\n\t" + tt.call + "\n}\n"
			if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			checked, wrong := checkChains(t, dir)
			if checked != tt.wantChecked || len(wrong) != tt.wantWrong {
				t.Fatalf("checked %d wrong %v, want %d and %d", checked, wrong, tt.wantChecked, tt.wantWrong)
			}
		})
	}
}

// listedThing is one home.Thing literal as far as the source says: its id
// and parent as patterns, "*" standing for what is worked out at run time.
type listedThing struct {
	id, parent string
	// parentKnown is false when Parent is not something the source says.
	parentKnown bool
	// open is "true", "false" or "" when the source does not say.
	open string
}

// checkChains checks one package: how many calls it could check, and what
// is wrong with them.
func checkChains(t *testing.T, dir string) (checked int, wrong []string) {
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
	things := listedThings(p, parsed)
	if len(things) == 0 {
		return 0, nil
	}
	byID := map[string][]listedThing{}
	for _, th := range things {
		byID[th.id] = append(byID[th.id], th)
	}
	for _, f := range parsed {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || call.Ellipsis.IsValid() {
				return true
			}
			for _, c := range chainsOf(call) {
				pats := make([]string, len(c.chain))
				for i, e := range c.chain {
					pats[i] = p.pattern(e, 0)
				}
				if _, listed := byID[pats[0]]; !listed {
					continue
				}
				checked++
				open := ""
				if c.open != nil {
					open = p.pattern(c.open, 0)
				}
				if why := judgeChain(byID, open, pats); why != "" {
					wrong = append(wrong, fmt.Sprintf("%s: chain %v: %s", fset.Position(call.Pos()), pats, why))
				}
			}
			return true
		})
	}
	return checked, wrong
}

// askedChain is a chain a call hands over, and the open it asks with (nil
// when the call does not ask: Prepare).
type askedChain struct {
	open  ast.Expr
	chain []ast.Expr
}

// chainsOf is the chains a Sight.Can, kit.Show or Sight.Prepare call hands
// over. A Prepare argument that is not a literal []string is not read.
func chainsOf(call *ast.CallExpr) []askedChain {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	switch {
	case sel.Sel.Name == "Can" && len(call.Args) >= 2:
		return []askedChain{{call.Args[0], call.Args[1:]}}
	case sel.Sel.Name == "Show" && len(call.Args) >= 5:
		if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "kit" {
			return []askedChain{{call.Args[3], call.Args[4:]}}
		}
	case sel.Sel.Name == "Prepare":
		var out []askedChain
		for _, arg := range call.Args {
			lit, ok := arg.(*ast.CompositeLit)
			if !ok || len(lit.Elts) == 0 {
				continue
			}
			if arr, ok := lit.Type.(*ast.ArrayType); !ok || !isIdent(arr.Elt, "string") {
				continue
			}
			out = append(out, askedChain{nil, lit.Elts})
		}
		return out
	}
	return nil
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

// judgeChain says what is wrong with a chain, "" for nothing.
func judgeChain(byID map[string][]listedThing, open string, pats []string) string {
	for i, pat := range pats {
		listed, ok := byID[pat]
		if !ok {
			continue
		}
		if i == 0 && (open == "true" || open == "false") && !anyOpen(listed, open) {
			return fmt.Sprintf("open is %s, and %s says otherwise", open, pat)
		}
		next := ""
		if i+1 < len(pats) {
			next = pats[i+1]
		}
		if next == "*" {
			continue // the source does not say what comes next
		}
		if !anyParent(listed, next) {
			if next == "" {
				return fmt.Sprintf("it stops at %s, which is in %s", pat, parentsOf(listed))
			}
			return fmt.Sprintf("after %s comes %s, but %s is in %s", pat, next, pat, parentsOf(listed))
		}
	}
	return ""
}

// anyOpen says whether one of the literals for an id has this open, or does
// not say.
func anyOpen(listed []listedThing, open string) bool {
	for _, th := range listed {
		if th.open == "" || th.open == open {
			return true
		}
	}
	return false
}

// anyParent says whether one of the literals for an id has next as its
// parent ("" for none), or does not say.
func anyParent(listed []listedThing, next string) bool {
	for _, th := range listed {
		if !th.parentKnown || th.parent == next || (next != "" && strings.Contains(th.parent, "*") && matches(th.parent, next)) {
			return true
		}
	}
	return false
}

// matches says whether a pattern with "*" could be the same id as other.
func matches(pattern, other string) bool {
	parts := strings.Split(pattern, "*")
	return strings.HasPrefix(other, parts[0]) && strings.HasSuffix(other, parts[len(parts)-1])
}

func parentsOf(listed []listedThing) string {
	out := make([]string, 0, len(listed))
	for _, th := range listed {
		if th.parent == "" {
			out = append(out, "nothing")
		} else {
			out = append(out, th.parent)
		}
	}
	return strings.Join(out, " or ")
}

// listedThings are the package's home.Thing literals.
func listedThings(p prefixes, files []*ast.File) []listedThing {
	var out []listedThing
	add := func(lit *ast.CompositeLit) {
		th := listedThing{parentKnown: true, open: "false"}
		hasID := false
		for _, el := range lit.Elts {
			kv, ok := el.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			key, _ := kv.Key.(*ast.Ident)
			if key == nil {
				continue
			}
			switch key.Name {
			case "ID":
				th.id, hasID = p.pattern(kv.Value, 0), true
			case "Parent":
				th.parent = p.pattern(kv.Value, 0)
				th.parentKnown = th.parent != "*"
			case "Open":
				th.open = ""
				if id, ok := kv.Value.(*ast.Ident); ok && (id.Name == "true" || id.Name == "false") {
					th.open = id.Name
				}
			}
		}
		if hasID && th.id != "*" {
			out = append(out, th)
		}
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			switch {
			case isHomeThing(lit.Type):
				add(lit)
			case isThingSlice(lit.Type):
				for _, el := range lit.Elts {
					if inner, ok := el.(*ast.CompositeLit); ok && inner.Type == nil {
						add(inner)
					}
				}
			}
			return true
		})
	}
	return out
}

func isHomeThing(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "home" && sel.Sel.Name == "Thing"
}

func isThingSlice(e ast.Expr) bool {
	arr, ok := e.(*ast.ArrayType)
	return ok && isHomeThing(arr.Elt)
}

// pattern is e's value as far as the source says, with "*" for each part
// worked out at run time; "*" alone when the source says nothing.
func (p prefixes) pattern(e ast.Expr, depth int) string {
	if depth > 8 {
		return "*"
	}
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			if s, err := strconv.Unquote(x.Value); err == nil {
				return s
			}
		}
	case *ast.ParenExpr:
		return p.pattern(x.X, depth+1)
	case *ast.Ident:
		if x.Name == "true" || x.Name == "false" {
			return x.Name
		}
		if v, ok := p.consts[x.Name]; ok {
			return p.pattern(v, depth+1)
		}
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			return joinStars(p.pattern(x.X, depth+1) + p.pattern(x.Y, depth+1))
		}
	case *ast.CallExpr:
		if fn, ok := x.Fun.(*ast.Ident); ok {
			if body, ok := p.funcs[fn.Name]; ok {
				return p.pattern(body, depth+1)
			}
		}
	}
	return "*"
}

// joinStars makes each run of "*" one.
func joinStars(s string) string {
	for strings.Contains(s, "**") {
		s = strings.ReplaceAll(s, "**", "*")
	}
	return s
}
