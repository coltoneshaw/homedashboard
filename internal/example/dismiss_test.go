package example_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A parent who dismissed a failing outside system's notice has seen it: the
// next failed sync puts nothing up, while Admin still says it is failing from
// the integration's own state. Once a sync works, the next failure is news
// and is raised again.
func TestADismissedSyncFailureStaysDownUntilItWorks(t *testing.T) {
	t.Parallel()
	var isDown atomic.Bool
	almanac := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if isDown.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(`{"tip":"Water in the morning."}`))
	}))
	t.Cleanup(almanac.Close)

	env := moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		return []modules.Module{
			{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(deps)}},
		}
	}), apitest.WithSecrets(map[string]map[string]string{example.Almanac: {"TOKEN": "sesame"}}))
	if err := env.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"url": almanac.URL}}), http.StatusOK)

	sync := func() {
		t.Helper()
		env.Clock.Advance(7 * time.Hour)
		for _, job := range env.Modules.Jobs() {
			if job.Name == example.Almanac+".sync" {
				_ = job.Run(t.Context()) // a failed sync is an error; the state below is what counts
				return
			}
		}
		t.Fatal("the almanac's job is not among the registry's")
	}
	up := func() []wire.Notice {
		t.Helper()
		var out []wire.Notice
		resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/notices", nil)
		for _, n := range apitest.Decode[wire.NoticeList](t, resp).Notices {
			if n.Type == "admin.integration" {
				out = append(out, n)
			}
		}
		return out
	}
	state := func() string {
		t.Helper()
		resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
		for _, i := range apitest.Decode[wire.IntegrationList](t, resp).Integrations {
			if i.Key == example.Almanac {
				return i.State
			}
		}
		t.Fatal("the almanac is not among the integrations")
		return ""
	}

	// It fails: one notice, and Admin says failing.
	isDown.Store(true)
	sync()
	first := up()
	if len(first) != 1 || state() != "failing" {
		t.Fatalf("the first failure: %+v, state %s", first, state())
	}

	// A parent dismisses it, and the next failure stays down. Admin is still red.
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodDelete,
		"/api/v1/notices/"+strconv.FormatInt(first[0].ID, 10), nil), http.StatusNoContent)
	sync()
	if got := up(); len(got) != 0 || state() != "failing" {
		t.Fatalf("a failure after the dismissal: %+v, state %s", got, state())
	}

	// It works again, then fails: that failure is raised.
	isDown.Store(false)
	sync()
	if state() != "connected" {
		t.Fatalf("after it came back: state %s", state())
	}
	isDown.Store(true)
	sync()
	if got := up(); len(got) != 1 || got[0].ID == first[0].ID || state() != "failing" {
		t.Fatalf("a failure after a good sync: %+v, state %s", got, state())
	}
}
