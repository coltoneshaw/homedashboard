package example_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
)

// The example says one kind, "plant", and tells what its own watering
// endpoint tells, so Talk publishes the same event. An empty or over-long
// name is refused before anything is touched.
func TestTheExampleSaysAWatering(t *testing.T) {
	t.Parallel()
	src := modules.Of(home.Deps{}, []modules.Module{
		{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(home.Deps{})}},
	}).Deps().Src
	if len(src.Sayings) != 1 || src.Sayings[0].Kind != "plant" || src.Sayings[0].Module != example.ID {
		t.Fatalf("sayings: %+v", src.Sayings)
	}
	say := src.Sayings[0]
	if say.Event == "" || len(say.Topics) == 0 {
		t.Errorf("it tells nothing: %+v", say)
	}
	for _, name := range []string{"", "   ", string(make([]byte, 41))} {
		if _, err := say.Add(t.Context(), map[string]string{"name": name}); err == nil {
			t.Errorf("a plant named %q was watered", name)
		}
	}
}

// Add waters the plant as the endpoint does, for whoever ctx says, and the
// saying tells what the endpoint's own operation tells.
func TestTheExamplesSayingWatersAndTellsWhatItsEndpointTells(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		return []modules.Module{{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(deps)}}}
	}))
	if err := env.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	var say home.Saying
	for _, s := range env.Src.Sayings {
		if s.Kind == "plant" {
			say = s
		}
	}
	if say.Add == nil {
		t.Fatal("no plant saying")
	}
	parent := env.Person(t, "Alex")
	ctx := auth.With(t.Context(), auth.Identity{Principal: auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: parent.ID, Role: auth.RoleParent}})
	// Two days on, every plant is dry; one watering by saying makes it not.
	env.Clock.Advance(72 * time.Hour)
	wall := env.AsDevice(t)
	dry := func() bool {
		for _, p := range apitest.Decode[example.PlantList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/plants", nil)).Plants {
			if p.Name == "Fern" {
				return p.IsDry
			}
		}
		t.Fatal("no Fern")
		return false
	}
	if !dry() {
		t.Fatal("the Fern is not dry before it is watered")
	}
	summary, err := say.Add(ctx, map[string]string{"name": "Fern"})
	if err != nil || summary != "Watered Fern" {
		t.Fatalf("add: %q, %v", summary, err)
	}
	if dry() {
		t.Error("the Fern is dry after Add watered it")
	}
	// What it tells is what the endpoint's operation tells.
	doc := apitest.Decode[struct {
		Paths map[string]map[string]struct {
			ID     string   `json:"operationId"`
			Event  string   `json:"x-event"`
			Topics []string `json:"x-topics"`
		} `json:"paths"`
	}](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/openapi.json", nil))
	op := doc.Paths["/plants/{name}/watered"]["put"]
	if op.ID != "water-plant" || op.Event != say.Event || !slices.Equal(op.Topics, say.Topics) {
		t.Errorf("endpoint tells %q %v, saying %q %v", op.Event, op.Topics, say.Event, say.Topics)
	}
}
