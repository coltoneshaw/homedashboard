package example_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestAModuleThatStartsOffAnswersNothingUntilAParentSwitchesItOn drives
// Module.StartsOff through a real server: the list says off, the routes are
// not there, and a parent's switch makes both true.
func TestAModuleThatStartsOffAnswersNothingUntilAParentSwitchesItOn(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		m := example.Entry(deps)
		m.StartsOff = true
		return []modules.Module{m}
	}))
	wall, parent := env.AsDevice(t), env.AsParent(t)
	enabled := func() bool {
		t.Helper()
		resp := apitest.Do(t, wall, http.MethodGet, "/api/v1/modules", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		for _, m := range apitest.Decode[wire.ModuleList](t, resp).Modules {
			if m.ID == example.ID {
				return m.IsEnabled
			}
		}
		t.Fatal("the module is not listed")
		return false
	}

	if enabled() {
		t.Fatal("a new household has it on")
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, "/api/v1/plants", nil), http.StatusNotFound)

	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/"+example.ID, map[string]bool{"isEnabled": true}),
		http.StatusOK)
	if !enabled() {
		t.Fatal("a parent switched it on and it is still off")
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, "/api/v1/plants", nil), http.StatusOK)

	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/"+example.ID, map[string]bool{"isEnabled": false}),
		http.StatusOK)
	if enabled() {
		t.Fatal("a parent switched it off and it is still on")
	}
}
