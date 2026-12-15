package httpapi_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

// huma reads an input's parameters by reflection, and reflection cannot set
// the fields of an embedded struct whose type is not exported: its query
// parameters are accepted and never read. A filter that silently does
// nothing is worse than one that is refused, so no input may embed one.
func TestNoInputEmbedsAnUnexportedStructOfParameters(t *testing.T) {
	t.Parallel()
	files := token.NewFileSet()
	type found struct {
		pkg, name string
	}
	carriers := map[found]bool{}
	embeds := map[found][]string{}
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		pkg := filepath.Dir(path)
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			body, ok := spec.Type.(*ast.StructType)
			if !ok {
				return true
			}
			here := found{pkg, spec.Name.Name}
			for _, field := range body.Fields.List {
				if field.Tag != nil && (strings.Contains(field.Tag.Value, `query:"`) ||
					strings.Contains(field.Tag.Value, `path:"`) || strings.Contains(field.Tag.Value, `header:"`)) {
					carriers[here] = true
				}
				if ident, ok := field.Type.(*ast.Ident); ok && len(field.Names) == 0 {
					embeds[here] = append(embeds[here], ident.Name)
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for outer, inner := range embeds {
		for _, name := range inner {
			if carriers[found{outer.pkg, name}] && unicode.IsLower([]rune(name)[0]) {
				t.Errorf("%s: %s embeds %s, whose parameters huma cannot read: export it, or declare its fields on %s",
					outer.pkg, outer.name, name, outer.name)
			}
		}
	}
}
