package kit_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// A line logged under InModule belongs to that module and is handed over with
// the write's own lines, in order; with no write there is nothing to do.
func TestInModuleLogsUnderTheModuleIntoTheWritesOwnLines(t *testing.T) {
	t.Parallel()
	ctx, lines := kit.WithLogLines(t.Context(), "voice")
	kit.Logs(ctx, kit.LogLine{PersonID: 1, Kind: "a", Title: "First"})
	inner := kit.InModule(ctx, "meals")
	kit.Logs(inner, kit.LogLine{PersonID: 1, Kind: "b", Title: "Second"})
	// A second step in is still the write's, under the newest name.
	kit.Logs(kit.InModule(inner, "me"), kit.LogLine{PersonID: 2, Kind: "c", Title: "Third"})
	kit.Logs(ctx, kit.LogLine{PersonID: 1, Kind: "d", Title: "Fourth"})
	got := lines()
	want := []struct{ module, title string }{{"voice", "First"}, {"meals", "Second"}, {"me", "Third"}, {"voice", "Fourth"}}
	if len(got) != len(want) {
		t.Fatalf("%d lines, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].Module != want[i].module || got[i].Title != want[i].title {
			t.Errorf("line %d: %s %q, want %s %q", i, got[i].Module, got[i].Title, want[i].module, want[i].title)
		}
	}
	// Outside a write it is the context it was given.
	bare := t.Context()
	if kit.InModule(bare, "meals") != bare {
		t.Error("InModule changed a context that has no write")
	}
}
