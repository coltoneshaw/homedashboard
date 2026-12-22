package kit_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func wantOn(t *testing.T, d home.Deps, id string, want bool) {
	t.Helper()
	got, err := kit.ModuleOn(context.Background(), d, id)
	if err != nil {
		t.Fatalf("ModuleOn(%s): %v", id, err)
	}
	if got != want {
		t.Errorf("ModuleOn(%s) = %v, want %v", id, got, want)
	}
}

func TestModuleOnFollowsTheSwitch(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	d := env.Modules.Deps()

	wantOn(t, d, "money", true)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/money", wire.ModuleInput{IsEnabled: false}), http.StatusOK)
	wantOn(t, d, "money", false)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/money", wire.ModuleInput{IsEnabled: true}), http.StatusOK)
	wantOn(t, d, "money", true)
}

func TestACoreModuleIsAlwaysOn(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	if err := env.DB.ModuleSwitch(context.Background(), "today", false); err != nil {
		t.Fatal(err)
	}
	wantOn(t, env.Modules.Deps(), "today", true)
}

func TestModuleOnForAModuleNobodyListed(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wantOn(t, env.Modules.Deps(), "no-such-module", false)
	wantOn(t, home.Deps{Src: &home.Sources{}}, "no-such-module", true)
	wantOn(t, home.Deps{}, "no-such-module", true)
}
