package types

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

// allowedImports is everything a non-test file here may import: the kernel's
// own types and nothing that could tell a type where a number came from.
var allowedImports = map[string]bool{
	"errors":                        true,
	"fmt":                           true,
	"regexp":                        true,
	"slices":                        true,
	module + "internal/dates":       true,
	module + "internal/quantity":    true,
	module + "internal/goals/score": true,
}

// refusedImports are the ones this package must never gain, each by name:
// everything the kernel must not import, and the service and the seam,
// because converting an offer to a type is the service's work.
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
}

// isRefused reports whether path is a refused import, or a package under one
// outside the standard library. Under internal/goals only the package itself
// is refused: score and types live beneath it.
func isRefused(path string) bool {
	for _, refused := range refusedImports {
		if path == refused {
			return true
		}
		if strings.Contains(refused, ".") && refused != module+"internal/goals" && strings.HasPrefix(path, refused+"/") {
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
	for _, path := range []string{module + "internal/home", module + "internal/goals", "github.com/jackc/pgx/v5/pgtype"} {
		if !isRefused(path) {
			t.Errorf("%q is not refused", path)
		}
	}
	for path := range allowedImports {
		if isRefused(path) {
			t.Errorf("%q is allowed and refused", path)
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
				t.Errorf("%s imports %q, which the type registry must never import", name, path)
			case !allowedImports[path]:
				t.Errorf("%s imports %q, which this package may not", name, path)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no source file was read")
	}
}
