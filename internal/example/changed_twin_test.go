package example_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/apitest/listen"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A change a parent saves on one copy of the server is told to the module's
// watcher on every copy, once each, so each drops what it kept of the old
// connection.
func TestAnIntegrationChangeIsToldOnEveryCopy(t *testing.T) {
	t.Parallel()
	listed := func(deps home.Deps) []modules.Module {
		return []modules.Module{{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(deps)}}}
	}
	a := moduletest.New(t, apitest.WithModules(listed))
	b := a.Twin(t)
	onA, onB := &listen.Listener{}, &listen.Listener{}
	a.Watch(example.ID, onA)
	b.Watch(example.ID, onB)

	parent := a.AsParentWithPIN(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"url": "http://almanac.invalid"}}), http.StatusOK)

	deadline := time.Now().Add(5 * time.Second)
	for len(onB.Heard()) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the other copy's watcher was not told")
		}
		time.Sleep(10 * time.Millisecond)
	}
	// Time for a second, wrong, call to land.
	time.Sleep(200 * time.Millisecond)
	want := []string{example.Almanac}
	if got := onB.Heard(); !slices.Equal(got, want) {
		t.Errorf("the other copy heard %v, want %v", got, want)
	}
	if got := onA.Heard(); !slices.Equal(got, want) {
		t.Errorf("the copy that saved heard %v, want %v once", got, want)
	}
}
