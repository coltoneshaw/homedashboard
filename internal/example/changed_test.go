package example_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/apitest/listen"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A module that declares an integration is told when a parent changes it: a
// setting, a typed key, a key cleared. Once each, with the key and nothing
// else. A module that does not
// declare it hears nothing.
func TestTheModuleThatDeclaresAnIntegrationIsToldWhenItChanges(t *testing.T) {
	t.Parallel()
	listed := func(deps home.Deps) []modules.Module {
		return []modules.Module{{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(deps)}}}
	}
	env := moduletest.New(t, apitest.WithModules(listed))
	mine, other := &listen.Listener{}, &listen.Listener{}
	env.Watch(example.ID, mine)
	env.Watch("chores", other)
	parent := env.AsParentWithPIN(t)
	path := "/api/v1/integrations/" + example.Almanac

	steps := []struct {
		name   string
		do     func() *http.Response
		status int
	}{
		{"a setting saved", func() *http.Response {
			return apitest.Do(t, parent, http.MethodPut, path, wire.IntegrationInput{Settings: map[string]string{"url": "http://127.0.0.1:1"}})
		}, http.StatusOK},
		{"a key typed", func() *http.Response {
			return apitest.Do(t, parent, http.MethodPut, path+"/secrets/TOKEN", wire.IntegrationSecretInput{Value: "sesame"})
		}, http.StatusOK},
		{"a key cleared", func() *http.Response { return apitest.Do(t, parent, http.MethodDelete, path+"/secrets/TOKEN", nil) }, http.StatusOK},
		// A request that is refused changes nothing, so nobody is told.
		{"a setting nobody declared", func() *http.Response {
			return apitest.Do(t, parent, http.MethodPut, path, wire.IntegrationInput{Settings: map[string]string{"nope": "x"}})
		}, http.StatusUnprocessableEntity},
		{"the wall tries", func() *http.Response {
			return apitest.Do(t, env.AsDevice(t), http.MethodPut, path, wire.IntegrationInput{Settings: map[string]string{"url": "http://127.0.0.1:3"}})
		}, http.StatusForbidden},
	}
	want := []string{}
	for _, step := range steps {
		apitest.WantStatus(t, step.do(), step.status)
		if step.status == http.StatusOK {
			want = append(want, example.Almanac)
		}
		if got := mine.Heard(); !slices.Equal(got, want) {
			t.Fatalf("%s: the module was told %v, want %v", step.name, got, want)
		}
	}
	if got := other.Heard(); len(got) != 0 {
		t.Errorf("a module that does not declare it was told %v", got)
	}
}
