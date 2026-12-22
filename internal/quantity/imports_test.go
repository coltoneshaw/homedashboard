package quantity

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// allowedImports is everything a non-test file of this package may import.
// Nothing of this module is in it: quantity is at the bottom, and the kernel
// that stands on it must stay free of the store, the wire and the clock.
var allowedImports = map[string]bool{
	"errors":   true,
	"fmt":      true,
	"log/slog": true,
	"math/big": true,
	"strconv":  true,
	"strings":  true,
}

// TestImports reads the imports of every non-test file here and refuses one
// outside the list.
func TestImports(t *testing.T) {
	t.Parallel()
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
			if !allowedImports[path] {
				t.Errorf("%s imports %q, which this package may not", name, path)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no source file was read")
	}
}
