package httpapi

import (
	"net/http"
	"slices"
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
