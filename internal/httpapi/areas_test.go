package httpapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

	"github.com/coltoneshaw/homedashboard/internal/kit"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/modules"
)

// Every area names the platform or a module that exists, so no group of
// endpoints is outside what a parent can see and switch.
func TestEveryAreaNamesAModule(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	for i, a := range ts.Server.areas() {
		if a.register == nil {
			t.Errorf("area %d has nothing to register", i)
		}
		if a.module == "" {
			continue
		}
		if _, ok := ts.Modules.Find(a.module); !ok {
			t.Errorf("area %d names %q, which is not a module", i, a.module)
		}
	}
}

// A module's service with endpoints is served without being listed anywhere
// else, under its module.
func TestAModulesRouterIsAnArea(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	registry := modules.Of(ts.Modules.Deps(), []modules.Module{
		{ID: "movies", Name: "Movies", About: "Family night.", Services: []any{probe{"films"}, "not a router"}},
	})
	s := New(Deps{Home: registry.Deps(), Modules: registry, Auth: ts.Auth})
	list := s.areas()
	last := list[len(list)-1]
	if last.module != "movies" {
		t.Fatalf("the last area is %q's, want movies", last.module)
	}
	owned := 0
	for _, a := range list {
		if a.module != "" {
			owned++
		}
	}
	if owned != 1 {
		t.Fatalf("%d areas belong to a module, want only the router's", owned)
	}
}

// Every operation is the platform's or a module's, and the document says
// which with x-module.
func TestEveryOperationSaysWhoseItIs(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	for _, o := range operations(t, ts) {
		owner, marked := kit.ModuleOf(o.op)
		if !marked {
			t.Errorf("%s %s: not marked as the platform's or a module's", o.method, o.path)
			continue
		}
		ext, _ := o.op.Extensions["x-module"].(string)
		if ext != owner {
			t.Errorf("%s %s: metadata says %q, the document says %q", o.method, o.path, owner, ext)
		}
		if owner != "" {
			if _, ok := ts.Modules.Find(owner); !ok {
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

// probe is a module service with one endpoint, which says where it answered
// from. It is found the way a real one is: by being a modules.Router.
type probe struct{ name string }

func (p probe) Routes(api huma.API) {
	huma.Register(api, kit.Op("probe-"+p.name, http.MethodGet, "/probe/"+p.name, "A probe", "Probe", auth.CapWall),
		func(context.Context, *struct{}) (*probeOutput, error) {
			out := &probeOutput{}
			out.Body.From = p.name
			return out, nil
		})
}

var _ modules.Router = probe{}

// A module that is switched off does not answer: its areas, and an operation
// another area registered on its behalf. The platform and a core module
// always answer.
func TestASwitchedOffModuleDoesNotAnswer(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	wall := ts.AsDevice(t)

	mux := http.NewServeMux()
	api := ts.Server.newAPI(mux)
	registerAreas(api, []area{
		{"", probe{"platform"}.Routes},
		{"movies", probe{"movies"}.Routes},
		{"today", probe{"core"}.Routes},
		{"", func(api huma.API) {
			huma.Register(api, kit.Op("probe-lent", http.MethodGet, "/probe/lent", "A probe", "Probe", auth.CapWall,
				kit.OwnedBy("movies")),
				func(context.Context, *struct{}) (*probeOutput, error) { return &probeOutput{}, nil })
		}},
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	probe := wall.At(srv.URL)
	get := func(name string) *http.Response {
		t.Helper()
		return apitest.Do(t, probe, http.MethodGet, "/api/v1/probe/"+name, nil)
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
		apitest.WantStatus(t, get(name), http.StatusOK)
	}

	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/movies", map[string]bool{"isEnabled": false}),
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
	apitest.WantStatus(t, apitest.Do(t, ts.Anonymous().At(srv.URL), http.MethodGet, "/api/v1/probe/movies", nil), http.StatusUnauthorized)

	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/movies", map[string]bool{"isEnabled": true}),
		http.StatusOK)
	apitest.WantStatus(t, get("movies"), http.StatusOK)

	// The goal quick-log is registered with the to-dos and is the goals module's.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/goals", map[string]bool{"isEnabled": false}),
		http.StatusOK)
	resp := apitest.Do(t, wall, http.MethodPost, "/api/v1/goals/1/quick-log", nil)
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(readBody(resp), "switched off") {
		t.Errorf("quick-log with goals off: %d", resp.StatusCode)
	}
}
