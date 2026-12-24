package example_test

import (
	"context"
	"errors"
	"fmt"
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
	"github.com/coltoneshaw/homedashboard/internal/outside"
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

// timesOut is the example module whose sync gives up on its own: it waits
// under a timeout of its own making, as the kit's outside client does when a
// system never answers, while the context it was handed stays live.
type timesOut struct{ *example.Service }

func (t timesOut) Integrations() []home.Integration {
	list := t.Service.Integrations()
	list[0].Sync = &home.Sync{Every: 6 * time.Hour, Run: func(ctx context.Context, _ *outside.Conn) (home.SyncReport, error) {
		// A real timer, with a tiny limit: the wait ends at once, whatever
		// the box is doing.
		own, stop := context.WithTimeout(ctx, time.Millisecond)
		defer stop()
		<-own.Done()
		return home.SyncReport{}, fmt.Errorf("example: read almanac: %w", own.Err())
	}}
	return list
}

// A call that the kit's own timeout cut off, with the caller still there,
// did hear nothing from the system: that is a failure, recorded, and the
// parents get the notice.
func TestAnOutsideReadThatTimesOutStillFailsTheIntegration(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		return []modules.Module{{ID: example.ID, Name: "Plants", About: "Plants.", Services: []any{timesOut{example.New(deps)}}}}
	}), apitest.WithSecrets(map[string]map[string]string{example.Almanac: {"TOKEN": "sesame"}}))
	if err := env.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	set := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"url": "http://almanac.invalid"}})
	apitest.WantStatus(t, set, http.StatusOK)

	env.Clock.Advance(7 * time.Hour)
	var err error
	for _, job := range env.Modules.Jobs() {
		if job.Name == example.Almanac+".sync" {
			err = job.Run(t.Context())
		}
	}
	if err == nil {
		t.Fatal("a sync that timed out reported no failure")
	}
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
	var found bool
	for _, i := range apitest.Decode[wire.IntegrationList](t, resp).Integrations {
		if i.Key == example.Almanac {
			found = true
			if i.State == "connected" || i.Failure == "" {
				t.Fatalf("a timeout left it %q, %q", i.State, i.Failure)
			}
		}
	}
	if !found {
		t.Fatal("the integration is not listed")
	}
	notices := apitest.Decode[wire.NoticeList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/notices", nil))
	var raised bool
	for _, n := range notices.Notices {
		raised = raised || n.Type == "admin.integration"
	}
	if !raised {
		t.Fatalf("a timeout raised no notice: %+v", notices.Notices)
	}
}
