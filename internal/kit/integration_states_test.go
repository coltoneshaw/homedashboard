package kit_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// Every integration of a module that is on is in the map by its state name
// and nothing else; a module that is off is not in it.
func TestIntegrationStatesAreNamesAloneAndLeaveOutAModuleThatIsOff(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	declared := []home.Integration{
		{Key: "needs_key", Module: "on", Name: "Needs a key", Secrets: []home.Secret{{Name: "API_KEY", Label: "API key"}}},
		{Key: "per_person", Module: "on", Name: "Per person", OAuth: &outside.OAuth{}},
		{Key: "fresh", Module: "on", Name: "Fresh"},
		{Key: "answered", Module: "on", Name: "Answered"},
		{Key: "failed", Module: "on", Name: "Failed"},
		{Key: "chooses", Module: "on", Name: "Chooses"},
		{Key: "switched_off", Module: "off", Name: "Switched off"},
	}
	if _, err := db.IntegrationChecked(ctx, "answered", "", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := db.IntegrationChecked(ctx, "failed", "the secret sentence", "unreachable", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := db.IntegrationNeeds(ctx, "chooses", "album", "Pick the album at 10.0.0.5"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.IntegrationChecked(ctx, "chooses", "", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := db.IntegrationNeeds(ctx, "chooses", "album", "Pick the album at 10.0.0.5"); err != nil {
		t.Fatal(err)
	}
	d := home.Deps{DB: db, Src: &home.Sources{
		Integrations: declared,
		ModuleOn:     func(_ context.Context, id string) (bool, error) { return id == "on", nil },
	}}
	got, err := kit.IntegrationStates(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"needs_key":  kit.IntegrationNeedsSetup,
		"per_person": kit.IntegrationNeedsSetup, // a permission cannot be kept without the seal key
		"fresh":      kit.IntegrationReady,
		"answered":   kit.IntegrationConnected,
		"failed":     kit.IntegrationFailing,
		"chooses":    kit.IntegrationNeedsChoice,
	}
	if len(got) != len(want) {
		t.Fatalf("states = %v, want %v", got, want)
	}
	for key, state := range want {
		if got[key] != state {
			t.Errorf("%s: %q, want %q", key, got[key], state)
		}
	}
	if _, ok := got["switched_off"]; ok {
		t.Error("a module that is off is in the map")
	}
}

// With nobody to ask which modules are on, none is: the map is empty.
func TestIntegrationStatesFailClosedWithoutAModuleSwitch(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	d := home.Deps{DB: db, Src: &home.Sources{Integrations: []home.Integration{{Key: "answered", Module: "on", Name: "Answered"}}}}
	if _, err := db.IntegrationChecked(t.Context(), "answered", "", "", ""); err != nil {
		t.Fatal(err)
	}
	got, err := kit.IntegrationStates(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("states with no module switch = %v, want none", got)
	}
}
