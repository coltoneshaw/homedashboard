package example_test

import (
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
)

// twins is two copies of the server over one database, each with its example
// service, which have not started yet.
func twins(t *testing.T) (a, b *apitest.Env, sa, sb *example.Service) {
	t.Helper()
	var svcs []*example.Service
	a = moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		svc := example.New(deps)
		svcs = append(svcs, svc)
		return []modules.Module{{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{svc}}}
	}))
	b = a.Twin(t)
	if len(svcs) != 2 {
		t.Fatalf("%d services built for two copies", len(svcs))
	}
	return a, b, svcs[0], svcs[1]
}

func plantNames(t *testing.T, env *apitest.Env) map[string]bool {
	t.Helper()
	resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/plants", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := map[string]bool{}
	for _, p := range apitest.Decode[example.PlantList](t, resp).Plants {
		got[p.Name] = true
	}
	return got
}

// The plants are rows, not memory: a plant added on one copy of the server is
// on the other, a watering and an owner too, and a name is added once however
// many copies are asked at the same time.
func TestAPlantAddedOnOneCopyIsThereOnTheOther(t *testing.T) {
	t.Parallel()
	a, b, _, _ := twins(t)
	for _, env := range []*apitest.Env{a, b} {
		if err := env.Modules.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	apitest.WantStatus(t, apitest.Do(t, a.AsDevice(t), http.MethodPost, "/api/v1/plants",
		map[string]any{"name": "Cactus", "isParentsOnly": false}), http.StatusCreated)
	if got := plantNames(t, b); !got["Cactus"] || len(got) != 4 {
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

// A copy starting changes none of the rows that are there: not the time a
// plant was watered, not who looks after it, not the days it was watered on.
// A watering made on one copy is read on the other, and two copies starting
// at the same moment add each starting plant once.
func TestAStartOnOneCopyUndoesNothingDoneOnTheOther(t *testing.T) {
	t.Parallel()
	a, b, sa, sb := twins(t)
	ctx := t.Context()
	if err := sa.Start(ctx); err != nil {
		t.Fatal(err)
	}
	// Water Fern a day on, on copy A, and give it an owner.
	a.Clock.Advance(24 * time.Hour)
	wren := a.Person(t, "Wren").ID
	apitest.WantStatus(t, apitest.Do(t, a.AsParentWithPIN(t), http.MethodPut, "/api/v1/plants/Fern/owner",
		map[string]int64{"ownerId": wren}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, a.AsPerson(t, wren), http.MethodPut, "/api/v1/plants/Fern/watered", nil), http.StatusOK)
	today := a.Clock.Now()

	// Copy B starts after that, and A starts again.
	if err := sb.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if err := sa.Start(ctx); err != nil {
		t.Fatal(err)
	}

	for name, env := range map[string]*apitest.Env{"A": a, "B": b} {
		resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/plants", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		var fern *example.Plant
		list := apitest.Decode[example.PlantList](t, resp).Plants
		for i := range list {
			if list[i].Name == "Fern" {
				fern = &list[i]
			}
		}
		if len(list) != 3 || fern == nil || !fern.WateredAt.Equal(today) || fern.OwnerID != wren {
			t.Errorf("copy %s after both started again: %+v, want three plants and Fern watered at %v for Wren", name, list, today)
		}
	}

	// The watering is a day B can read as well (the offer reads the rows).
	local, err := home.LocalNow(ctx, b.Modules.Deps())
	if err != nil {
		t.Fatal(err)
	}
	for name, svc := range map[string]*example.Service{"A": sa, "B": sb} {
		offers := svc.GoalOffers()
		got, err := offers[0].Read(ctx, home.GoalAsk{
			Picked: home.GoalPicked{"plant": {"Fern"}}, People: []int64{0}, From: local.Today.AddDays(-3), To: local.Today,
		})
		if err != nil {
			t.Fatal(err)
		}
		days := make([]dates.Date, 0, len(got.Readings))
		for _, r := range got.Readings {
			days = append(days, r.On)
		}
		if !slices.Equal(days, []dates.Date{local.Today}) {
			t.Errorf("copy %s reads the waterings %v, want %v", name, days, local.Today)
		}
	}
}

// Two copies starting at the same moment, on an empty database, add each of
// the starting plants once and neither fails.
func TestTwoCopiesStartingAtOnceAddThePlantsOnce(t *testing.T) {
	t.Parallel()
	a, _, sa, sb := twins(t)
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, svc := range []*example.Service{sa, sb} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = svc.Start(t.Context())
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("copy %d: %v", i, err)
		}
	}
	if got := plantNames(t, a); len(got) != 3 || !got["Fern"] || !got["Basil"] || !got["Fig"] {
		t.Errorf("after two starts at once: %v, want Fern, Basil and Fig once each", got)
	}
}
