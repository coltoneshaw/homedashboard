package score

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/coltoneshaw/homedashboard/"

// allowedImports is everything a non-test file of the kernel may import. It
// is pure: dates and quantities in, facts out.
var allowedImports = map[string]bool{
	"cmp":                        true,
	"errors":                     true,
	"fmt":                        true,
	"slices":                     true,
	module + "internal/dates":    true,
	module + "internal/quantity": true,
}

// refusedImports are the ones the kernel must never gain, each by name so a
// wider allow-list cannot let one in: the clock, the request, the machine,
// the network, the database, and every package that would make scoring
// depend on where a number came from or how it is shown.
var refusedImports = []string{
	"time",
	"context",
	"os",
	"net/http",
	"github.com/jackc/pgx/v5",
	module + "internal/clock",
	module + "internal/store",
	module + "internal/home",
	module + "internal/kit",
	module + "internal/wire",
	module + "internal/goals",
	module + "internal/goals/types",
}

// isRefused reports whether path is a refused import or a package under one
// that is outside the standard library.
func isRefused(path string) bool {
	for _, refused := range refusedImports {
		if path == refused || (strings.Contains(refused, ".") && refused != module+"internal/goals" && strings.HasPrefix(path, refused+"/")) {
			return true
		}
	}
	return false
}

// TestImports reads the imports of every non-test file here, refuses one
// outside the allow-list, and names the ones refused outright.
func TestImports(t *testing.T) {
	t.Parallel()
	for _, refused := range refusedImports {
		if allowedImports[refused] {
			t.Errorf("%q is both allowed and refused", refused)
		}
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
			switch {
			case isRefused(path):
				t.Errorf("%s imports %q, which the kernel must never import", name, path)
			case !allowedImports[path]:
				t.Errorf("%s imports %q, which this package may not", name, path)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no source file was read")
	}
}

// TestImportsRefusesEachByName holds the refusal itself: every named path is
// refused, the driver's sub-packages with it, and the allowed ones are not.
func TestImportsRefusesEachByName(t *testing.T) {
	t.Parallel()
	for _, path := range refusedImports {
		if !isRefused(path) {
			t.Errorf("%q is not refused", path)
		}
	}
	if !isRefused("github.com/jackc/pgx/v5/pgtype") {
		t.Error("a package of the database driver is not refused")
	}
	for path := range allowedImports {
		if isRefused(path) {
			t.Errorf("%q is allowed and refused", path)
		}
	}
}
