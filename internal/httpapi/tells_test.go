package httpapi

import (
	"net/http"
	"slices"
	"testing"

	"github.com/danielgtaylor/huma/v2"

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
		{"a visibility rule is set", http.MethodPut, "/visibility/{thing}", append([]string{"visibility", "modules", "todos", "people", "dashboard"}, visible...)},
		{"a visibility rule is cleared", http.MethodDelete, "/visibility/{thing}", append([]string{"visibility", "modules", "todos", "people", "dashboard"}, visible...)},
		{"a person changes, and with them who may arrange", http.MethodPut, "/people/{id}", []string{"people", "dashboard"}},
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

// TestWritesThatChangeALeftCountTellPeople holds every write that can change
// a person's left count (the dock faces and each card's N left) to the
// people topic. Reordering jobs, rewards and the meals stub does not
// change a count and are left out on purpose.
func TestWritesThatChangeALeftCountTellPeople(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	paths := ts.Server.api.OpenAPI().Paths
	for _, tc := range []struct {
		method, path string
	}{
		{http.MethodPut, "/todos/{source}/{id}/done"},
		{http.MethodDelete, "/todos/{source}/{id}/done"},
		{http.MethodPut, "/chores/jobs/{id}/done"},
		{http.MethodDelete, "/chores/jobs/{id}/done"},
		{http.MethodDelete, "/chores/ticks/{id}"},
		{http.MethodPost, "/chores/jobs"},
		{http.MethodPut, "/chores/jobs/{id}"},
		{http.MethodDelete, "/chores/jobs/{id}"},
		{http.MethodPost, "/chores/trips"},
		{http.MethodPut, "/chores/trips/{id}"},
		{http.MethodDelete, "/chores/trips/{id}"},
		{http.MethodPost, "/goals/{id}/entries"},
		{http.MethodDelete, "/goal-entries/{id}"},
		{http.MethodPut, "/goals/{id}/steps/{stepId}"},
		{http.MethodPost, "/goals"},
		{http.MethodPatch, "/goals/{id}"},
		{http.MethodDelete, "/goals/{id}"},
		{http.MethodPost, "/goal-containers"},
		{http.MethodPut, "/goal-containers/{id}"},
		{http.MethodPut, "/goal-containers/{id}/put-away"},
		{http.MethodDelete, "/goal-containers/{id}/put-away"},
		{http.MethodPut, "/modules/{id}"},
		{http.MethodPost, "/tasks"},
		{http.MethodPatch, "/tasks/{id}"},
		{http.MethodDelete, "/tasks/{id}"},
		{http.MethodPut, "/visibility/{thing}"},
		{http.MethodDelete, "/visibility/{thing}"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			item := paths[tc.path]
			if item == nil {
				t.Fatalf("no path %s", tc.path)
			}
			op := map[string]*huma.Operation{
				http.MethodGet: item.Get, http.MethodPut: item.Put, http.MethodPost: item.Post,
				http.MethodDelete: item.Delete, http.MethodPatch: item.Patch,
			}[tc.method]
			if op == nil {
				t.Fatalf("no %s %s", tc.method, tc.path)
			}
			tell, ok := kit.ToldBy(op)
			if !ok || !slices.Contains(tell.Topics, "people") {
				t.Fatalf("tells %v, want it to include people", tell.Topics)
			}
		})
	}
}

// TestTickingATodoTouchesTheModuleThatOwnsTheSource holds the tick and the
// un-tick to the topics of every to-do source's own module, so the screen
// that ticks reads it again, and to everything they touched before.
func TestTickingATodoTouchesTheModuleThatOwnsTheSource(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	src := ts.Server.mods.Deps().Src
	if len(src.TodoModule) == 0 {
		t.Fatal("no to-do source has a module to hold the tick to")
	}
	want := []string{"todos", "stars", "chores", "goals", "people", "meals"}
	for _, module := range src.TodoModule {
		want = append(want, module)
	}
	item := ts.Server.api.OpenAPI().Paths["/todos/{source}/{id}/done"]
	for name, op := range map[string]*huma.Operation{"a tick": item.Put, "an un-tick": item.Delete} {
		t.Run(name, func(t *testing.T) {
			tell, ok := kit.ToldBy(op)
			if !ok {
				t.Fatal("tells nothing")
			}
			for _, topic := range want {
				if !slices.Contains(tell.Topics, topic) {
					t.Errorf("touches %v, want it to include %q", tell.Topics, topic)
				}
			}
		})
	}
}
