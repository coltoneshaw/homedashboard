// Package moduletest starts the whole dashboard for a module's test: the
// real server, every module wired as it is in production, a scratch database
// and a stopped clock. docs/building-a-module.md shows a test written with
// it.
//
//	func TestWatering(t *testing.T) {
//		t.Parallel()
//		env := moduletest.New(t)
//		wall := env.AsDevice(t)
//		resp := apitest.Do(t, wall, http.MethodGet, "/api/v1/plants", nil)
//		apitest.WantStatus(t, resp, http.StatusOK)
//	}
package moduletest

import (
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/httpapi"
)

// New starts a server for one test and returns its world. Each has its own
// database, clock and bus, so tests that use it run in parallel.
func New(t *testing.T, opts ...apitest.Option) *apitest.Env {
	t.Helper()
	return apitest.Start(t, func(p apitest.Parts) http.Handler {
		return httpapi.New(httpapi.Deps{
			Home: p.Home, Modules: p.Modules, Auth: p.Auth,
			// The screens are not built in a Go test; the API is what is tested.
			UI: fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
		}).Handler()
	}, opts...)
}
