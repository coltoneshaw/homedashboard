package example_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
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

// A read of an outside system that is cut off, by a reader who left or by
// the server stopping, never heard the system: it is neither failing nor
// recovered. The integration keeps its state and no notice is raised.
func TestAnOutsideReadCutOffDoesNotFailTheIntegration(t *testing.T) {
	t.Parallel()
	var hold atomic.Bool
	asked := make(chan struct{}, 4)
	almanac := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hold.Load() {
			asked <- struct{}{}
			<-r.Context().Done()
			return
		}
		_, _ = w.Write([]byte(`{"tip":"Water in the morning."}`))
	}))
	t.Cleanup(almanac.Close)

	env := moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		return []modules.Module{{ID: example.ID, Name: "Plants", About: "Plants.", Services: []any{example.New(deps)}}}
	}), apitest.WithSecrets(map[string]map[string]string{example.Almanac: {"TOKEN": "sesame"}}))
	if err := env.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	set := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"url": almanac.URL}})
	apitest.WantStatus(t, set, http.StatusOK)

	tests := []struct {
		name string
		job  string
	}{
		{"the sync, as the server stops", example.Almanac + ".sync"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env.Clock.Advance(7 * time.Hour)
			hold.Store(true)
			defer hold.Store(false)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			go func() {
				<-asked
				cancel()
			}()
			var err error
			for _, job := range env.Modules.Jobs() {
				if job.Name == tc.job {
					err = job.Run(ctx)
				}
			}
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("got %v, want the cancel", err)
			}
			resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
			for _, i := range apitest.Decode[wire.IntegrationList](t, resp).Integrations {
				if i.Key == example.Almanac && (i.State != "connected" || i.Failure != "") {
					t.Fatalf("a cut-off read marked it %q, %q", i.State, i.Failure)
				}
			}
			notices := apitest.Decode[wire.NoticeList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/notices", nil))
			for _, n := range notices.Notices {
				if n.Type == "admin.integration" {
					t.Fatalf("a cut-off read raised %+v", n)
				}
			}
		})
	}
}
