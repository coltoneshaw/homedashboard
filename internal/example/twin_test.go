package example_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
)

// The plants are rows, not memory: a plant added on one copy of the server is
// on the other, a watering and an owner too, and a name is added once however
// many copies are asked at the same time.
func TestAPlantAddedOnOneCopyIsThereOnTheOther(t *testing.T) {
	t.Parallel()
	a := moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		return []modules.Module{example.Entry(deps)}
	}))
	b := a.Twin(t)
	for _, env := range []*apitest.Env{a, b} {
		if err := env.Modules.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	names := func(env *apitest.Env) map[string]bool {
		t.Helper()
		resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/plants", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		got := map[string]bool{}
		for _, p := range apitest.Decode[example.PlantList](t, resp).Plants {
			got[p.Name] = true
		}
		return got
	}

	apitest.WantStatus(t, apitest.Do(t, a.AsDevice(t), http.MethodPost, "/api/v1/plants",
		map[string]any{"name": "Cactus", "isParentsOnly": false}), http.StatusCreated)
	if got := names(b); !got["Cactus"] || len(got) != 4 {
		t.Fatalf("the other copy lists %v after a plant was added here", got)
	}
	// The same name asked of the other copy is refused, not added twice.
	apitest.WantStatus(t, apitest.Do(t, b.AsDevice(t), http.MethodPost, "/api/v1/plants",
		map[string]any{"name": "Cactus", "isParentsOnly": false}), http.StatusConflict)

	// An owner set on one copy is read on the other (a kid's own plant is not
	// the family's to water).
	wren := a.Person(t, "Wren").ID
	apitest.WantStatus(t, apitest.Do(t, a.AsParentWithPIN(t), http.MethodPut, "/api/v1/plants/Cactus/owner",
		map[string]int64{"ownerId": wren}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, b.AsPerson(t, a.Person(t, "Fi").ID), http.MethodPut, "/api/v1/plants/Cactus/watered", nil),
		http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, b.AsPerson(t, wren), http.MethodPut, "/api/v1/plants/Cactus/watered", nil), http.StatusOK)
}
