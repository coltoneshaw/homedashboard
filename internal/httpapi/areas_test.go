package httpapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/modules"
)

// Every area names the platform or a module that exists, so no group of
// endpoints is outside what a parent can see and switch.
func TestEveryAreaNamesAModule(t *testing.T) {
	for i, a := range areas() {
		if a.register == nil {
			t.Errorf("area %d has nothing to register", i)
		}
		if a.module == "" {
			continue
		}
		if _, ok := modules.Find(a.module); !ok {
			t.Errorf("area %d names %q, which is not a module", i, a.module)
		}
	}
}

// Every operation is the platform's or a module's, and the document says
// which with x-module.
func TestEveryOperationSaysWhoseItIs(t *testing.T) {
	ts := newTestServer(t)
	for _, o := range operations(t, ts) {
		owner, marked := o.op.Metadata[moduleKey].(string)
		if !marked {
			t.Errorf("%s %s: not marked as the platform's or a module's", o.method, o.path)
			continue
		}
		ext, _ := o.op.Extensions[moduleExtension].(string)
		if ext != owner {
			t.Errorf("%s %s: metadata says %q, the document says %q", o.method, o.path, owner, ext)
		}
		if owner != "" {
			if _, ok := modules.Find(owner); !ok {
				t.Errorf("%s %s: owned by %q, which is not a module", o.method, o.path, owner)
			}
		}
	}
}

type probeOutput struct {
	Body struct {
		From string `json:"from"`
	}
}

// probeArea is an area with one operation, which says where it answered from.
func probeArea(module, name string) area {
	return area{module, func(_ *Server, api huma.API) {
		huma.Register(api, op("probe-"+name, http.MethodGet, "/probe/"+name, "A probe", "Probe", auth.CapWall),
			func(context.Context, *struct{}) (*probeOutput, error) {
				out := &probeOutput{}
				out.Body.From = name
				return out, nil
			})
	}}
}

// A module that is switched off does not answer: its areas, and an operation
// another area registered on its behalf. The platform and a core module
// always answer.
func TestASwitchedOffModuleDoesNotAnswer(t *testing.T) {
	ts := newTestServer(t)
	parent := ts.asParent(t)
	wall := ts.asDevice(t)

	mux := http.NewServeMux()
	api := ts.Server.newAPI(mux)
	ts.Server.registerAreas(api, []area{
		probeArea("", "platform"),
		probeArea("movies", "movies"),
		probeArea("today", "core"),
		{"", func(_ *Server, api huma.API) {
			huma.Register(api, op("probe-lent", http.MethodGet, "/probe/lent", "A probe", "Probe", auth.CapWall,
				ownedBy("movies")),
				func(context.Context, *struct{}) (*probeOutput, error) { return &probeOutput{}, nil })
		}},
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	elsewhere := *ts
	elsewhere.URL = srv.URL
	probe := *wall
	probe.ts = &elsewhere
	get := func(name string) *http.Response {
		t.Helper()
		return do(t, &probe, http.MethodGet, "/api/v1/probe/"+name, nil)
	}
	readBody := func(resp *http.Response) string {
		t.Helper()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}

	for _, name := range []string{"platform", "movies", "core", "lent"} {
		wantStatus(t, get(name), http.StatusOK)
	}

	wantStatus(t, do(t, parent, http.MethodPut, "/api/v1/modules/movies", map[string]bool{"isEnabled": false}),
		http.StatusOK)
	for name, want := range map[string]int{
		"platform": http.StatusOK,
		"core":     http.StatusOK,
		"movies":   http.StatusNotFound,
		"lent":     http.StatusNotFound,
	} {
		resp := get(name)
		if resp.StatusCode != want {
			t.Errorf("%s with movies off: %d, want %d", name, resp.StatusCode, want)
		}
		if want == http.StatusNotFound && !strings.Contains(readBody(resp), "switched off") {
			t.Errorf("%s: the answer does not say the module is off", name)
		}
	}
	// Whoever is not let in is told that, not which modules are on.
	wantStatus(t, do(t, elsewhere.anonymous(), http.MethodGet, "/api/v1/probe/movies", nil), http.StatusUnauthorized)

	wantStatus(t, do(t, parent, http.MethodPut, "/api/v1/modules/movies", map[string]bool{"isEnabled": true}),
		http.StatusOK)
	wantStatus(t, get("movies"), http.StatusOK)

	// The goal quick-log is registered with the to-dos and is the goals module's.
	wantStatus(t, do(t, parent, http.MethodPut, "/api/v1/modules/goals", map[string]bool{"isEnabled": false}),
		http.StatusOK)
	resp := do(t, wall, http.MethodPost, "/api/v1/goals/1/quick-log", nil)
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(readBody(resp), "switched off") {
		t.Errorf("quick-log with goals off: %d", resp.StatusCode)
	}
}
