package example_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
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

// A system that never answers is cut off by the outside client's own timeout.
// That is a failure like any other, not a caller that went away: the sync
// records it and the parents get a notice.
func TestASyncThatTimesOutCountsAsAFailure(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(slow.Close)
	t.Cleanup(func() { close(release) })

	env := moduletest.New(t,
		apitest.WithOutsideTimeout(100*time.Millisecond),
		apitest.WithSecrets(map[string]map[string]string{example.Almanac: {"TOKEN": "sesame"}}),
		apitest.WithModules(func(deps home.Deps) []modules.Module {
			return []modules.Module{{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(deps)}}}
		}))
	if err := env.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	set := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"url": slow.URL}})
	apitest.WantStatus(t, set, http.StatusOK)

	env.Clock.Advance(7 * time.Hour)
	var err error
	for _, job := range env.Modules.Jobs() {
		if job.Name == example.Almanac+".sync" {
			err = job.Run(t.Context())
		}
	}
	if !errors.Is(err, outside.ErrUnreachable) {
		t.Fatalf("a sync that timed out: %v, want ErrUnreachable", err)
	}
	listed := apitest.Decode[wire.IntegrationList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil))
	var state string
	for _, i := range listed.Integrations {
		if i.Key == example.Almanac {
			state = i.State
		}
	}
	if state != "failing" {
		t.Fatalf("state after a timeout: %q, want failing", state)
	}
	notices := apitest.Decode[wire.NoticeList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/notices", nil)).Notices
	if len(notices) != 1 || notices[0].Type != "admin.integration" {
		t.Fatalf("notices after a timeout: %+v", notices)
	}
}
