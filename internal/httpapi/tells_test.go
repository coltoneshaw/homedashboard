package httpapi

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// TestWritesTellEveryModuleThatReadsWhatTheyChange fails when a module that
// lists things (home.Visibles) is left out of what a visibility write tells,
// or a topic that depends on the day is left out of what a settings write
// tells, whatever modules there are.
func TestWritesTellEveryModuleThatReadsWhatTheyChange(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	src := ts.Server.mods.Deps().Src
	if len(src.Visibles) == 0 || len(src.DayTopics) == 0 {
		t.Fatalf("nothing to hold the writes to: %d visibles, %v day topics", len(src.Visibles), src.DayTopics)
	}
	// The day-bound reads there are today; a module added later is gathered
	// by its own DayTopics and held by the settings case below.
	for _, topic := range []string{"todos", "calendar", "meals", "goals", "themes", "chores", "stars", "today"} {
		if !slices.Contains(src.DayTopics, topic) {
			t.Errorf("the midnight refresh leaves out %q: %v", topic, src.DayTopics)
		}
	}

	visible := make([]string, 0, len(src.Visibles))
	for _, v := range src.Visibles {
		visible = append(visible, v.Module)
	}
	paths := ts.Server.api.OpenAPI().Paths
	told := func(method, path string) []string {
		t.Helper()
		item := paths[path]
		if item == nil {
			t.Fatalf("no path %s", path)
		}
		switch method {
		case http.MethodPut:
			if tell, ok := kit.ToldBy(item.Put); ok {
				return tell.Topics
			}
		case http.MethodDelete:
			if tell, ok := kit.ToldBy(item.Delete); ok {
				return tell.Topics
			}
		}
		t.Fatalf("%s %s tells nothing", method, path)
		return nil
	}

	for _, tc := range []struct {
		name         string
		method, path string
		want         []string
	}{
		{"a visibility rule is set", http.MethodPut, "/visibility/{thing}", append([]string{"visibility", "modules"}, visible...)},
		{"a visibility rule is cleared", http.MethodDelete, "/visibility/{thing}", append([]string{"visibility", "modules"}, visible...)},
		{"the settings change", http.MethodPut, "/settings", append([]string{"settings", "session", "basics"}, src.DayTopics...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := told(tc.method, tc.path)
			for _, topic := range tc.want {
				if !slices.Contains(got, topic) {
					t.Errorf("tells %v, missing %q", got, topic)
				}
			}
		})
	}
}
