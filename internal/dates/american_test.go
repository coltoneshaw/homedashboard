package dates

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSentenceFormats(t *testing.T) {
	t.Parallel()
	today := New(2026, time.December, 23)
	loc := time.UTC
	for _, tc := range []struct{ name, got, want string }{
		{"weekday this year", New(2026, time.December, 23).WithWeekday(), "Wed, Dec 23"},
		{"sentence this year", New(2026, time.December, 25).Sentence(today), "Fri, Dec 25"},
		{"sentence next year", New(2027, time.December, 23).Sentence(today), "Dec 23, 2027"},
		{"full", New(2026, time.January, 5).Full(), "Jan 5, 2026"},
		{"short", New(2026, time.December, 23).Short(), "Dec 23"},
		{"long", New(2026, time.December, 14).Long(), "Monday, December 14"},
		{"afternoon", ClockTime(time.Date(2026, 12, 23, 15, 30, 0, 0, loc)), "3:30 PM"},
		{"morning", ClockTime(time.Date(2026, 12, 23, 9, 5, 0, 0, loc)), "9:05 AM"},
		{"midnight", ClockTime(time.Date(2026, 12, 23, 0, 0, 0, 0, loc)), "12:00 AM"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.got != tc.want {
				t.Errorf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
}

// machineLayouts are the only layouts allowed outside internal/dates: wire
// and file-name data that no person reads. A layout for text people read goes
// through the helpers in this package.
var machineLayouts = map[string]bool{
	"time.RFC3339":  true,
	"time.DateOnly": true,
	`"2006-01-02"`:  true,
	`"15:04"`:       true,
	// Mock Google's updated stamp, and ids and file names.
	`"2006-01-02T15:04:05.000Z"`: true,
	`"20060102"`:                 true,
	`"20060102T150405Z"`:         true,
	`"20060102-150405"`:          true,
}

// layoutArg returns the layout argument of a time Format or AppendFormat call,
// and whether the call looks like one. A layout is a string literal, a
// time.Name constant or a concatenation holding a literal. A call with any
// other argument (a count, a variable) is not a layout.
func layoutArg(call *ast.CallExpr) (ast.Expr, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}
	var arg ast.Expr
	switch {
	case sel.Sel.Name == "Format" && len(call.Args) == 1:
		arg = call.Args[0]
	case sel.Sel.Name == "AppendFormat" && len(call.Args) == 2:
		arg = call.Args[1]
	default:
		return nil, false
	}
	switch a := arg.(type) {
	case *ast.BasicLit:
		return a, a.Kind == token.STRING
	case *ast.BinaryExpr:
		return a, true
	case *ast.SelectorExpr:
		pkg, isIdent := a.X.(*ast.Ident)
		return a, isIdent && pkg.Name == "time"
	}
	return nil, false
}

// badLayouts parses Go source and lists each time layout it formats with that
// is not a machine layout.
func badLayouts(src string) ([]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "src.go", src, 0)
	if err != nil {
		return nil, err
	}
	var out []string
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		arg, isLayout := layoutArg(call)
		if !isLayout {
			return true
		}
		var text strings.Builder
		if err := format.Node(&text, fset, arg); err != nil {
			return true
		}
		if !machineLayouts[text.String()] {
			out = append(out, fmt.Sprintf("%s: layout %s", fset.Position(arg.Pos()), text.String()))
		}
		return true
	})
	return out, nil
}

func TestBadLayouts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, src string
		bad       int
	}{
		{"rfc3339", `x.Format(time.RFC3339)`, 0},
		{"date only", `x.Format(time.DateOnly)`, 0},
		{"iso literal", `x.Format("2006-01-02")`, 0},
		{"clock wire", `x.Format("15:04")`, 0},
		{"append machine", `x.AppendFormat(nil, time.RFC3339)`, 0},
		{"not a layout", `q.Format(w.decimals)`, 0},
		{"day first literal", `x.Format("2 Jan")`, 1},
		{"american literal", `x.Format("Mon, Jan 2")`, 1},
		{"weekday name", `x.Format("Monday")`, 1},
		{"stdlib kitchen", `x.Format(time.Kitchen)`, 1},
		{"append human", `x.AppendFormat(nil, "Jan 2")`, 1},
		{"old concatenated shape", `x.Format("Mon" + " 2 Jan")`, 1},
		{"old concatenated pieces", `x.Format(weekday + " " + "2 Jan")`, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := badLayouts("package p\nvar _ = " + tc.src + "\n")
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != tc.bad {
				t.Errorf("badLayouts(%s) = %v, want %d", tc.src, got, tc.bad)
			}
		})
	}
}

// TestNoHumanLayouts keeps the server's sentences American and in one place:
// outside internal/dates no Go file formats a time with a layout people read.
func TestNoHumanLayouts(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".tools", "node_modules", "web", ".claude", "dates":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		bad, perr := badLayouts(string(src))
		if perr != nil {
			return perr
		}
		for _, b := range bad {
			t.Errorf("%s: %s: use the helpers in internal/dates, or add a machine layout", path, b)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
