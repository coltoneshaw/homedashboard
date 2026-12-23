package dates

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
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

var (
	monthName = regexp.MustCompile(`Jan`)
	dayDigit  = regexp.MustCompile(`(^|[^0-9A-Za-z])(_2|02|2)([^0-9A-Za-z]|$)`)
)

// isDayFirst says whether a time layout writes a day before a month name.
func isDayFirst(layout string) bool {
	layout = strings.ReplaceAll(layout, "2006", "YYYY")
	m := monthName.FindStringIndex(layout)
	if m == nil {
		return false
	}
	loc := dayDigit.FindStringSubmatchIndex(layout)
	return loc != nil && loc[4] <= m[0] && loc[0] < m[0]
}

func TestIsDayFirst(t *testing.T) {
	t.Parallel()
	for layout, want := range map[string]bool{
		"2 Jan": true, "02 Jan 2006": true, "Mon 2 Jan": true, "Mon _2 Jan": true,
		"Mon, Jan 2": false, "Jan 2, 2006": false, "2006-01-02": false, "Monday": false, "3:04 PM": false,
	} {
		if got := isDayFirst(layout); got != want {
			t.Errorf("isDayFirst(%q) = %v, want %v", layout, got, want)
		}
	}
}

// TestNoDayFirstLayouts keeps the server's sentences American: no Go file
// formats a time with the day before the month name.
func TestNoDayFirstLayouts(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".tools", "node_modules", "web", ".claude":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return perr
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			lit, isLit := call.Args[0].(*ast.BasicLit)
			if !ok || sel.Sel.Name != "Format" || !isLit || lit.Kind != token.STRING {
				return true
			}
			if layout, uerr := strconv.Unquote(lit.Value); uerr == nil && isDayFirst(layout) {
				t.Errorf("%s: layout %q writes the day first; use the helpers in internal/dates", fset.Position(lit.Pos()), layout)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
