package goals

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// module is this module's import path, with its slash.
const module = "github.com/coltoneshaw/homedashboard/"

// allowedOfOurs is every package of this module a non-test file of the
// goals service may import (07-backend-and-api.md section 2): its own
// kernel and registry, the value and day types, and the platform. No other
// module's package is among them, and Goals reaches another module only
// through internal/home.
var allowedOfOurs = map[string]bool{
	module + "internal/goals/score": true,
	module + "internal/goals/types": true,
	module + "internal/quantity":    true,
	module + "internal/dates":       true,
	module + "internal/home":        true,
	module + "internal/kit":         true,
	module + "internal/store":       true,
	module + "internal/wire":        true,
	module + "internal/auth":        true,
	module + "internal/events":      true,
	module + "internal/worker":      true,
	module + "internal/seed":        true,
}

// allowedOutside is the one package from outside the standard library and
// this module a handler needs: the API framework the routes are built with.
const allowedOutside = "github.com/danielgtaylor/huma/v2"

// importAllowed reports whether a non-test file of the package may import
// path. The standard library is allowed whole, database/sql excepted; the
// driver is never allowed, being neither ours nor the framework.
func importAllowed(path string) bool {
	switch {
	case path == "database/sql":
		return false
	case !strings.Contains(strings.Split(path, "/")[0], "."):
		return true // the standard library
	case path == allowedOutside || strings.HasPrefix(path, allowedOutside+"/"):
		return true
	default:
		return allowedOfOurs[path]
	}
}

// TestImports reads the imports of every non-test file of the package and
// refuses one outside the list: no database driver and no other module.
func TestImports(t *testing.T) {
	t.Parallel()
	for path, want := range map[string]bool{
		"context":                        true,
		allowedOutside:                   true,
		module + "internal/store":        true,
		"github.com/jackc/pgx/v5":        false,
		"github.com/jackc/pgx/v5/pgconn": false,
		"database/sql":                   false,
		module + "internal/money":        false,
		module + "internal/example":      false,
		module + "internal/year":         false,
		module + "internal/modules":      false,
		module + "internal/httpapi":      false,
	} {
		if importAllowed(path) != want {
			t.Errorf("importAllowed(%q) = %v, want %v", path, !want, want)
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
			if !importAllowed(path) {
				t.Errorf("%s imports %q, which the goals service may not (07-backend-and-api.md section 2)", name, path)
			}
		}
	}
	if checked < 3 {
		t.Fatalf("read %d files: the test is not seeing the package", checked)
	}
}
