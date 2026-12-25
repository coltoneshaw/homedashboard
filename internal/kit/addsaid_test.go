package kit_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// What a saying logs is its module's and is the write's only when the Add
// succeeds; an Add that logged and then failed leaves no entry.
func TestAddSaidKeepsTheLinesOfAnAddThatSucceededUnderItsModule(t *testing.T) {
	t.Parallel()
	ctx, lines := kit.WithLogLines(t.Context(), "voice")
	kit.Logs(ctx, kit.LogLine{PersonID: 1, Kind: "a", Title: "First"})
	logged := func(title string, fail bool) home.Saying {
		return home.Saying{Kind: "k", Module: "meals", Add: func(ctx context.Context, _ map[string]string) (string, error) {
			kit.Logs(ctx, kit.LogLine{PersonID: 1, Kind: "b", Title: title})
			if fail {
				return "", errors.New("a later check failed")
			}
			return title, nil
		}}
	}
	if _, err := kit.AddSaid(ctx, logged("Refused", true), nil); err == nil {
		t.Fatal("the failing Add did not fail")
	}
	if got, err := kit.AddSaid(ctx, logged("Second", false), nil); err != nil || got != "Second" {
		t.Fatalf("add: %q, %v", got, err)
	}
	kit.Logs(ctx, kit.LogLine{PersonID: 1, Kind: "d", Title: "Fourth"})
	got := lines()
	want := []struct{ module, title string }{{"voice", "First"}, {"meals", "Second"}, {"voice", "Fourth"}}
	if len(got) != len(want) {
		t.Fatalf("%d lines, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].Module != want[i].module || got[i].Title != want[i].title {
			t.Errorf("line %d: %s %q, want %s %q", i, got[i].Module, got[i].Title, want[i].module, want[i].title)
		}
	}
	// With no write there is nothing to hold lines: Add is just called.
	if got, err := kit.AddSaid(t.Context(), logged("Bare", false), nil); err != nil || got != "Bare" {
		t.Errorf("outside a write: %q, %v", got, err)
	}
}

// Only Talk may run a saying: the lines it logs are another module's, and the
// guard of Show and Forget reads the module from the same place. A call from
// any other package fails here.
func TestOnlyTalkCallsAddSaid(t *testing.T) {
	t.Parallel()
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(path)
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") ||
			strings.HasPrefix(slash, "../voice/") || strings.HasPrefix(slash, "../kit/") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(src), "kit.AddSaid(") {
			t.Errorf("%s calls kit.AddSaid: only internal/voice may", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
