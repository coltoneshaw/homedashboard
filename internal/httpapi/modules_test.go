package httpapi

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestModules(t *testing.T) {
	ts := newTestServer(t)
	parent := ts.asParent(t)
	wall := ts.asDevice(t)
	events := ts.published(t)

	find := func(list wire.ModuleList, id string) wire.Module {
		t.Helper()
		for _, m := range list.Modules {
			if m.ID == id {
				return m
			}
		}
		t.Fatalf("no module %q in %+v", id, list.Modules)
		return wire.Module{}
	}

	// Everything starts on.
	list := decode[wire.ModuleList](t, do(t, wall, http.MethodGet, "/api/v1/modules", nil))
	if len(list.Modules) < 5 || list.Modules[0].ID != "today" {
		t.Fatalf("the list: %+v", list.Modules)
	}
	for _, m := range list.Modules {
		if !m.IsEnabled {
			t.Errorf("%s starts off", m.ID)
		}
	}
	if !find(list, "today").IsCore || find(list, "movies").IsCore {
		t.Fatalf("which modules are core: %+v", list.Modules)
	}

	off := wire.ModuleInput{IsEnabled: false}
	// Only a parent switches.
	wantStatus(t, do(t, wall, http.MethodPut, "/api/v1/modules/movies", off), http.StatusForbidden)
	// Not a module, and not a key.
	wantStatus(t, do(t, parent, http.MethodPut, "/api/v1/modules/nope", off), http.StatusNotFound)
	wantStatus(t, do(t, parent, http.MethodPut, "/api/v1/modules/Not%20One", off), http.StatusUnprocessableEntity)
	// The wall itself stays.
	if got := wantProblem(t, do(t, parent, http.MethodPut, "/api/v1/modules/today", off), http.StatusConflict); got != "Today cannot be switched off" {
		t.Fatalf("detail %q", got)
	}
	if got := events(); len(got) != 0 {
		t.Fatalf("refused writes published %v", got)
	}

	resp := do(t, parent, http.MethodPut, "/api/v1/modules/movies", off)
	wantStatus(t, resp, http.StatusOK)
	if after := decode[wire.ModuleList](t, resp); find(after, "movies").IsEnabled || !find(after, "meals").IsEnabled {
		t.Fatalf("after switching movies off: %+v", after.Modules)
	}
	if got := events(); !slices.Equal(got, []string{"module.updated: modules"}) {
		t.Fatalf("events: %v", got)
	}
	// Every screen sees it.
	list = decode[wire.ModuleList](t, do(t, wall, http.MethodGet, "/api/v1/modules", nil))
	if find(list, "movies").IsEnabled {
		t.Fatal("the wall still has movies on")
	}

	// And back on. Switching a core module on is allowed and changes nothing.
	wantStatus(t, do(t, parent, http.MethodPut, "/api/v1/modules/movies", wire.ModuleInput{IsEnabled: true}), http.StatusOK)
	wantStatus(t, do(t, parent, http.MethodPut, "/api/v1/modules/today", wire.ModuleInput{IsEnabled: true}), http.StatusOK)
	list = decode[wire.ModuleList](t, do(t, wall, http.MethodGet, "/api/v1/modules", nil))
	if !find(list, "movies").IsEnabled || !find(list, "today").IsEnabled {
		t.Fatalf("after switching back on: %+v", list.Modules)
	}
}

func TestModuleSettings(t *testing.T) {
	ts := newTestServer(t)
	parent := ts.asParent(t)
	wall := ts.asDevice(t)
	events := ts.published(t)

	read := func(id string) string {
		t.Helper()
		resp := do(t, wall, http.MethodGet, "/api/v1/modules/"+id+"/settings", nil)
		wantStatus(t, resp, http.StatusOK)
		return compactJSON(t, decode[wire.ModuleSettings](t, resp).Settings)
	}
	if got := read("meals"); got != "{}" {
		t.Fatalf("before anything is set: %s", got)
	}

	set := func(c *testClient, id, settings string) *http.Response {
		t.Helper()
		return do(t, c, http.MethodPut, "/api/v1/modules/"+id+"/settings",
			map[string]json.RawMessage{"settings": json.RawMessage(settings)})
	}
	// Only a parent sets them.
	wantStatus(t, set(wall, "meals", `{"store":"Costco"}`), http.StatusForbidden)
	resp := set(parent, "meals", `{"store":"Costco","days":[1,4]}`)
	wantStatus(t, resp, http.StatusOK)
	if got := compactJSON(t, decode[wire.ModuleSettings](t, resp).Settings); got != `{"days":[1,4],"store":"Costco"}` {
		t.Fatalf("what came back: %s", got)
	}
	if got := events(); !slices.Equal(got, []string{"module.settings.updated: modules"}) {
		t.Fatalf("events: %v", got)
	}
	// The whole object is replaced, and each module keeps its own.
	wantStatus(t, set(parent, "meals", `{"store":"Trader Joe's"}`), http.StatusOK)
	if got := read("meals"); got != `{"store":"Trader Joe's"}` {
		t.Fatalf("after replacing: %s", got)
	}
	if got := read("chores"); got != "{}" {
		t.Fatalf("another module's settings: %s", got)
	}
	events()

	for name, settings := range map[string]string{
		"a list":   `[1,2]`,
		"a string": `"x"`,
		"null":     `null`,
		"too long": `{"x":"` + strings.Repeat("a", 9000) + `"}`,
	} {
		if resp := set(parent, "meals", settings); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d, want 422", name, resp.StatusCode)
		}
	}
	wantStatus(t, set(parent, "garden", `{}`), http.StatusNotFound)
	wantStatus(t, do(t, wall, http.MethodGet, "/api/v1/modules/garden/settings", nil), http.StatusNotFound)
	if got := events(); len(got) != 0 {
		t.Fatalf("refused settings published %v", got)
	}
}

// compactJSON is JSON with its keys in order and no spaces, so two spellings
// of the same object compare equal.
func compactJSON(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("not JSON: %s", raw)
	}
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}
