package modules_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
)

// internalPath is where every package of this repository's server lives.
const internalPath = "github.com/coltoneshaw/homedashboard/internal/"

// moduleDirs maps each directory under internal/ that holds a module's
// service to the module's id. Every package under such a directory is that
// module's: internal/money/ynab is Money's.
func moduleDirs(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, m := range modules.New(home.Deps{}).All() {
		for _, svc := range m.Services {
			typ := reflect.TypeOf(svc)
			if typ.Kind() == reflect.Pointer {
				typ = typ.Elem()
			}
			dir, ok := strings.CutPrefix(typ.PkgPath(), internalPath)
			if !ok {
				t.Fatalf("module %s: service %s is outside internal/", m.ID, typ)
			}
			dir, _, _ = strings.Cut(dir, "/")
			if was, seen := out[dir]; seen && was != m.ID {
				t.Fatalf("internal/%s holds services of %s and %s", dir, was, m.ID)
			}
			out[dir] = m.ID
		}
	}
	if len(out) < 10 {
		t.Fatalf("found %d module directories: the test is not seeing the list", len(out))
	}
	return out
}

// goFile is one parsed Go file of the repository, its path from internal/.
type goFile struct {
	path string
	file *ast.File
}

// parseDir parses every Go file under internal/<dir>, tests included when
// tests is set.
func parseDir(t *testing.T, dir string, tests bool) []goFile {
	t.Helper()
	var out []goFile
	fset := token.NewFileSet()
	root := filepath.Join("..", dir)
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || (!tests && strings.HasSuffix(path, "_test.go")) {
			return err
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel("..", path)
		if err != nil {
			return err
		}
		out = append(out, goFile{path: filepath.ToSlash(rel), file: f})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// importExceptions are the files that import another module's package, each
// with why. A new one needs a reason as good.
var importExceptions = map[string]string{
	"push/send_test.go": "tests a phone's line with a real module's notice type, calendar.LeaveNotice",
}

// No module's package imports another module's (docs/building-a-module.md):
// what one needs of another it asks through the interfaces in internal/home.
// Tests are read too.
func TestNoModuleImportsAnother(t *testing.T) {
	t.Parallel()
	dirs := moduleDirs(t)
	used := map[string]bool{}
	for dir, id := range dirs {
		for _, f := range parseDir(t, dir, true) {
			for _, imp := range f.file.Imports {
				path, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				rest, ok := strings.CutPrefix(path, internalPath)
				if !ok {
					continue
				}
				top, _, _ := strings.Cut(rest, "/")
				other, isModule := dirs[top]
				if !isModule || other == id {
					continue
				}
				if _, ok := importExceptions[f.path]; ok {
					used[f.path] = true
					continue
				}
				t.Errorf("%s: module %s imports %s, module %s's; ask through internal/home", f.path, id, path, other)
			}
		}
	}
	for path := range importExceptions {
		if !used[path] {
			t.Errorf("%s is listed as an exception but imports no other module: take it off the list", path)
		}
	}
}

// sqlTable is a table a statement names: after FROM, JOIN, INTO, UPDATE or
// TABLE.
var sqlTable = regexp.MustCompile(`(?i)\b(?:FROM|JOIN|INTO|UPDATE|TABLE)\s+([a-z_][a-z0-9_]*)`)

// createTable is a table a migration makes.
var createTable = regexp.MustCompile(`(?i)CREATE TABLE (?:IF NOT EXISTS )?([a-z_][a-z0-9_]*)`)

// schemaTables is every table a migration makes.
func schemaTables(t *testing.T) map[string]bool {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "store", "migrations", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, p := range paths {
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range createTable.FindAllStringSubmatch(string(src), -1) {
			out[strings.ToLower(m[1])] = true
		}
	}
	if len(out) < 30 {
		t.Fatalf("found %d tables: the test is not reading the migrations", len(out))
	}
	return out
}

// tablesNamed is every schema table the string literals of the files name in
// a statement, by table, with the files that name it.
func tablesNamed(files []goFile, tables map[string]bool) map[string][]string {
	out := map[string][]string{}
	for _, f := range files {
		ast.Inspect(f.file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			for _, m := range sqlTable.FindAllStringSubmatch(lit.Value, -1) {
				name := strings.ToLower(m[1])
				if tables[name] && !slices.Contains(out[name], f.path) {
					out[name] = append(out[name], f.path)
				}
			}
			return true
		})
	}
	return out
}

// tableExceptions are the tables a module's code names that are not its
// own, by module and table, each with why. A new one needs a reason as good.
var tableExceptions = map[string]string{
	"meals household_settings": "reads the household's zone inside a query, to bound a plan and a prep by the household's day",
	"meals people":             "keeps a recipe's cook only while that person is active, inside the recipe query",
	"movies people":            "joins who asked for a film on the active people, and its seed picks a person",
	"me people":                "locks a person's row while a to-do is added, so none is added for someone being put away",
}

// A module's queries touch only its own tables (docs/sql.md section 1): no
// table is named by two modules, nor by a module and the platform's store.
// What it needs from the platform it asks the store for, and what it needs
// from another module it asks that module for.
func TestAModuleTouchesOnlyItsOwnTables(t *testing.T) {
	t.Parallel()
	tables := schemaTables(t)
	platform := tablesNamed(parseDir(t, "store", false), tables)
	owner := map[string]string{} // table to the first module seen naming it
	dirs := moduleDirs(t)
	ids := slices.Sorted(func(yield func(string) bool) {
		for dir := range dirs {
			if !yield(dir) {
				return
			}
		}
	})
	used := map[string]bool{}
	for _, dir := range ids {
		id := dirs[dir]
		for table, files := range tablesNamed(parseDir(t, dir, false), tables) {
			key := id + " " + table
			switch was, seen := owner[table]; {
			case platform[table] != nil:
			case seen && was != id:
			default:
				owner[table] = id
				continue
			}
			if _, ok := tableExceptions[key]; ok {
				used[key] = true
				continue
			}
			whose := "the platform's store"
			if platform[table] == nil {
				whose = "module " + owner[table]
			}
			t.Errorf("%s: module %s names %s, which %s names too; ask its owner", strings.Join(files, ", "), id, table, whose)
		}
	}
	for key := range tableExceptions {
		if !used[key] {
			t.Errorf("%q is listed as an exception but is not named: take it off the list", key)
		}
	}
}

// platformFamily is the name of a store function or method about the
// platform's boards, lists or rules on who sees a thing: MadeBoard*,
// Visibility* and List* (ListItem*, Lists* included; Listen is not one).
var platformFamily = regexp.MustCompile(`^(?:MadeBoard|Visibility|List)(?:[A-Z]|s|$)`)

// platformReads are the only ones of that family a module may call: they
// read and write nothing. Every other name in the family, now or added
// later, is a writer by default, and a module reaches it only through the
// kit: BoardsKit, ListsKit, Show and their start entries (MakeAtStartTx,
// ShowAtStart), which check whose thing it is and refuse a request where a
// request has no business.
var platformReads = []string{
	"MadeBoardGet", "MadeBoardsList",
	"VisibilityList", "VisibilityRulesOf",
	"ListGet", "ListItemGet", "ListItems", "ListOpenCount", "ListOpenUsing",
	"ListTodoItems", "ListsOpen", "ListsOpenCounts",
}

// platformWriters reads internal/store for every exported function and
// method in the family that is not a named read. A read on the list that
// executes a statement, or that the store no longer has, fails the test,
// so the list cannot hide a writer or go stale.
func platformWriters(t *testing.T) map[string]bool {
	t.Helper()
	writers := map[string]bool{}
	reads := map[string]bool{}
	for _, f := range parseDir(t, "store", false) {
		for _, d := range f.file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || !fn.Name.IsExported() || !platformFamily.MatchString(fn.Name.Name) {
				continue
			}
			name := fn.Name.Name
			if !slices.Contains(platformReads, name) {
				writers[name] = true
				continue
			}
			reads[name] = true
			ast.Inspect(fn, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if id, ok := call.Fun.(*ast.Ident); ok && strings.HasPrefix(id.Name, "Exec") {
						t.Errorf("store.%s is named a read but calls %s", name, id.Name)
					}
				}
				return true
			})
		}
	}
	for _, name := range platformReads {
		if !reads[name] {
			t.Errorf("store.%s is named a read but the store has no such function", name)
		}
	}
	if len(writers) < 20 {
		t.Fatalf("found %d platform writers in internal/store: the test is not reading it", len(writers))
	}
	return writers
}

// No module, seed and start included, calls the store's board, list or rule
// writers itself, by any name, inside a transaction or not.
func TestNoModuleCallsThePlatformsWriters(t *testing.T) {
	t.Parallel()
	writers := platformWriters(t)
	for dir := range moduleDirs(t) {
		for _, f := range parseDir(t, dir, false) {
			ast.Inspect(f.file, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if ok && writers[sel.Sel.Name] {
					t.Errorf("%s: calls %s; use the kit's entry (BoardsKit, ListsKit, kit.Show or ShowAtStart)", f.path, sel.Sel.Name)
				}
				return true
			})
		}
	}
}
