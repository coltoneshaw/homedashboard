package example_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/apitest/listen"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A module that declares an integration is told when a parent changes it: an
// address saved, a key typed or cleared. Its own watcher drops what it kept of
// the old connection (the tip). It is not told of what the platform's own sync
// does (reading the tip, a check that flips a status), nor of a request that is
// refused. A module that does not declare it hears nothing.
func TestTheModuleThatDeclaresAnIntegrationIsToldWhenItChanges(t *testing.T) {
	t.Parallel()
	almanac := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"tip":"Water in the morning."}`))
	}))
	t.Cleanup(almanac.Close)
	listed := func(deps home.Deps) []modules.Module {
		return []modules.Module{{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(deps)}}}
	}
	env := moduletest.New(t, apitest.WithModules(listed))
	if err := env.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	// A decoy on another module stands for one that does not declare it.
	decoy, mine := &listen.Listener{}, &listen.Listener{}
	env.Watch("chores", decoy)
	env.Watch(example.ID, mine)
	path := "/api/v1/integrations/" + example.Almanac
	do := func(as *apitest.Client, method, sub string, body any, status int) {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, as, method, path+sub, body), status)
	}
	tip := func() string {
		resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/plants", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[example.PlantList](t, resp).Tip
	}
	// learn gives the module a tip from the almanac, as a working house has.
	learn := func() {
		t.Helper()
		parent := env.AsParentWithPIN(t)
		do(parent, http.MethodPut, "", wire.IntegrationInput{Settings: map[string]string{"url": almanac.URL}}, http.StatusOK)
		do(parent, http.MethodPut, "/secrets/TOKEN", wire.IntegrationSecretInput{Value: "sesame"}, http.StatusOK)
		do(env.AsParent(t), http.MethodPost, "/sync", nil, http.StatusOK)
		if got := tip(); got != "Water in the morning." {
			t.Fatalf("the module learned %q", got)
		}
	}

	for _, tc := range []struct {
		name   string
		change func()
		told   bool
	}{
		{"an address saved", func() {
			do(env.AsParentWithPIN(t), http.MethodPut, "", wire.IntegrationInput{Settings: map[string]string{"url": almanac.URL}}, http.StatusOK)
		}, true},
		{"a key typed", func() {
			do(env.AsParentWithPIN(t), http.MethodPut, "/secrets/TOKEN", wire.IntegrationSecretInput{Value: "other"}, http.StatusOK)
		}, true},
		{"a key cleared", func() { do(env.AsParentWithPIN(t), http.MethodDelete, "/secrets/TOKEN", nil, http.StatusOK) }, true},
		{"the sync reads the tip again", func() { do(env.AsParent(t), http.MethodPost, "/sync", nil, http.StatusOK) }, false},
		{"a check flips a status", func() { do(env.AsParent(t), http.MethodPost, "/check", nil, http.StatusOK) }, false},
		{"a setting nobody declared", func() {
			do(env.AsParentWithPIN(t), http.MethodPut, "", wire.IntegrationInput{Settings: map[string]string{"nope": "x"}}, http.StatusUnprocessableEntity)
		}, false},
		{"the wall tries", func() {
			do(env.AsDevice(t), http.MethodPut, "", wire.IntegrationInput{Settings: map[string]string{"url": almanac.URL}}, http.StatusForbidden)
		}, false},
	} {
		learn()
		heard := len(mine.Heard())
		tc.change()
		if got := tip(); (got == "") != tc.told {
			t.Errorf("%s: the module holds %q; told should be %v", tc.name, got, tc.told)
		}
		// Told once for a change, and not at all for the rest, counted by a
		// watcher that does nothing but count, so a hook fired before the
		// read could not hide behind the read.
		want := 0
		if tc.told {
			want = 1
		}
		if got := len(mine.Heard()) - heard; got != want {
			t.Errorf("%s: the module was told %d times, want %d", tc.name, got, want)
		}
	}
	if got := decoy.Heard(); len(got) != 0 {
		t.Errorf("a module that does not declare it was told %v", got)
	}
}
