package buildtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const humaPath = "github.com/danielgtaylor/huma/v2"

// humaErrorName matches the huma functions that make an error answer.
var humaErrorName = regexp.MustCompile(`^(NewError|NewErrorWithContext|Error[0-9]{3}[A-Za-z]*)$`)

// knownHumaErrors are the places that build a huma error themselves today,
// as "path:name", one named exception so it cannot grow. Each is a fault to
// fix with kit.Refuse, kit.Invalid, kit.When or kit.RefuseAs, then delete here.
var knownHumaErrors = map[string]bool{
	// Removed by the Meals copy-a-week pull request (task t355).
	"internal/meals/prep.go:Error403Forbidden": true,
}

// Only internal/kit and internal/httpapi build an error answer: a module
// refuses through kit.Refuse, kit.Invalid, kit.When or kit.RefuseAs and ends
// in kit.Fail, so one voice says no and a 500 never carries the cause.
func TestOnlyKitAndHTTPAPIBuildHumaErrors(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	found := map[string]bool{}
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			if strings.HasPrefix(rel, "internal/kit/") || strings.HasPrefix(rel, "internal/httpapi/") {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, o := range humaErrorsIn(t, rel, src) {
				if knownHumaErrors[rel+":"+o.name] {
					found[rel+":"+o.name] = true
					continue
				}
				t.Errorf("%s builds a huma error (%s): use kit.Refuse, kit.Invalid, kit.When or kit.RefuseAs", o.at, o.name)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for k := range knownHumaErrors {
		if !found[k] {
			t.Errorf("%s is fixed: take it out of knownHumaErrors", k)
		}
	}
}

// The check finds each way of building a huma error and passes the rest.
func TestHumaErrorCheckFindsOne(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, body string
		want       int
	}{
		{"a helper", `return huma.Error403Forbidden("no")`, 1},
		{"NewError", `return huma.NewError(409, "no")`, 1},
		{"a literal with a type", `return &huma.ErrorModel{Type: "x", Status: 400}`, 1},
		{"a renamed import", `return h.Error422UnprocessableEntity("no")`, 1},
		{"kit instead", `return kit.Refuse("no")`, 0},
		{"another package's name", `return other.Error403Forbidden("no")`, 0},
		{"a huma type that is not an error", `var _ huma.Context`, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			src := "package m\nimport (\n\th \"" + humaPath + "\"\n\t\"" + humaPath + "\"\n\t\"example.com/other\"\n)\nfunc f() error {\n\t" + tt.body + "\n}\n"
			if tt.name == "a renamed import" {
				src = strings.Replace(src, "\t\""+humaPath+"\"\n", "", 1)
			}
			got := humaErrorsIn(t, "m/a.go", []byte(src))
			if len(got) != tt.want {
				t.Fatalf("found %v, want %d", got, tt.want)
			}
		})
	}
}

type humaError struct{ at, name string }

func (h humaError) String() string { return h.at + " " + h.name }

// humaErrorsIn lists the huma error builders a source file uses: a call to
// NewError or an Error4xx/5xx helper, or an ErrorModel literal.
func humaErrorsIn(t *testing.T, name string, src []byte) []humaError {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, 0)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	local := ""
	for _, imp := range f.Imports {
		if strings.Trim(imp.Path.Value, `"`) != humaPath {
			continue
		}
		local = "huma"
		if imp.Name != nil {
			local = imp.Name.Name
		}
	}
	if local == "" {
		return nil
	}
	var out []humaError
	isHuma := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)
		return ok && id.Name == local
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if isHuma(x.X) && humaErrorName.MatchString(x.Sel.Name) {
				out = append(out, humaError{fset.Position(x.Pos()).String(), x.Sel.Name})
			}
		case *ast.CompositeLit:
			if sel, ok := x.Type.(*ast.SelectorExpr); ok && isHuma(sel.X) && sel.Sel.Name == "ErrorModel" {
				out = append(out, humaError{fset.Position(x.Pos()).String(), "ErrorModel"})
			}
		}
		return true
	})
	return out
}
