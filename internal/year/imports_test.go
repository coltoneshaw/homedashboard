package year

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestImports holds that no non-test file of the package imports another
// module's package: Goals' year pages reach a module through internal/home
// and nothing else. The platform, Goals itself and the standard library are
// allowed.
func TestImports(t *testing.T) {
	t.Parallel()
	const root = "github.com/coltoneshaw/homedashboard/"
	allowed := map[string]bool{}
	for _, p := range []string{"auth", "dates", "goals", "home", "kit", "seed", "store", "wire", "worker", "events", "quantity"} {
		allowed[root+"internal/"+p] = true
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(path, root) && !allowed[path] {
				t.Errorf("%s imports %q, which the year pages may not", name, path)
			}
			if path == "database/sql" || strings.HasPrefix(path, "github.com/jackc/") {
				t.Errorf("%s imports the database driver %q", name, path)
			}
		}
	}
	if checked < 3 {
		t.Fatalf("read %d files: the test is not seeing the package", checked)
	}
}
