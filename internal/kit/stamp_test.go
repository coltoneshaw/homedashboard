package kit_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// The module stamp kit.WithLogLines puts on a write is what Show, Forget and
// the module-managed list entries trust to say which module is writing. Only
// the platform's handler wrapper in internal/httpapi may set it: a module
// that could stamp itself could write as another. This reads every non-test
// file of the repository and refuses a call anywhere else.
func TestOnlyTheHTTPAPIStampsAModule(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	var callers []string
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch fn := call.Fun.(type) {
				case *ast.SelectorExpr:
					if fn.Sel.Name == "WithLogLines" {
						callers = append(callers, filepath.ToSlash(path))
					}
				case *ast.Ident:
					if fn.Name == "WithLogLines" && f.Name.Name == "kit" {
						callers = append(callers, filepath.ToSlash(path))
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(callers) == 0 {
		t.Fatal("no call to WithLogLines found: the test reads the wrong place")
	}
	for _, c := range callers {
		if !strings.HasPrefix(c, "../../internal/httpapi/") {
			t.Errorf("%s calls WithLogLines; only internal/httpapi stamps a module", c)
		}
	}
}
