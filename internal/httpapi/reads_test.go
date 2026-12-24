package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// TestARoutedMarkedReadsCannotWrite is the runtime half of the guard on
// kit.Reads (the tree walk is the other): a handler that tries a store write
// under the mark is refused by the store, whatever it calls, and answers a
// plain 500. The same write on a route that is not marked is let through.
func TestARouteMarkedReadsCannotWrite(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	wall := ts.AsDevice(t)

	var tried []error
	try := func(ctx context.Context, _ *struct{}) (*probeOutput, error) {
		err := store.Exec(ctx, ts.DB, "a write", `UPDATE people SET name = name WHERE false`)
		if err == nil {
			err = ts.DB.InTx(ctx, func(store.Tx) error { return nil })
		}
		tried = append(tried, err)
		if err != nil {
			return nil, kit.Fail(ctx, ts.Server.log, err)
		}
		return &probeOutput{}, nil
	}
	mux := http.NewServeMux()
	api := ts.Server.newAPI(mux)
	registerAreas(api, []area{{"", func(api huma.API) {
		huma.Register(api, kit.Op("probe-reads", http.MethodPost, "/probe/reads", "A probe", "Probe", auth.CapWall,
			kit.Reads("a probe that tries to write")), try)
		huma.Register(api, kit.Op("probe-writes", http.MethodPost, "/probe/writes", "A probe", "Probe", auth.CapWall,
			kit.Quiet("a probe that writes nothing that matters")), try)
	}}})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	at := wall.At(srv.URL)

	apitest.WantStatus(t, apitest.Do(t, at, http.MethodPost, "/api/v1/probe/reads", nil), http.StatusInternalServerError)
	if len(tried) != 1 || !errors.Is(tried[0], store.ErrReadOnly) {
		t.Fatalf("under kit.Reads the write was %v, want store.ErrReadOnly", tried)
	}
	apitest.WantStatus(t, apitest.Do(t, at, http.MethodPost, "/api/v1/probe/writes", nil), http.StatusOK)
	if len(tried) != 2 || tried[1] != nil {
		t.Fatalf("with no mark the write was %v, want it let through", tried)
	}
}
