package goals

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestOnlyTheReadingReadsTheKernel reads every non-test file of the package
// and refuses any but reading.go that touches a track's kernel facts or the
// chip the kernel's status makes: every reader takes a goal's state first,
// through readTrack, so no reader can show the kernel's judgment of a goal
// that is not open.
func TestOnlyTheReadingReadsTheKernel(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") || path == "reading.go" {
			continue
		}
		src, err := os.ReadFile(path) //nolint:gosec // G304: a file of this package, by glob
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				if n.Sel.Name == "kernel" {
					t.Errorf("%s reads a track's kernel facts; take them from readTrack", path)
				}
			case *ast.CallExpr:
				if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "chip" {
					t.Errorf("%s words the kernel's status; take the chip from readTrack", path)
				}
			}
			return true
		})
	}
}
