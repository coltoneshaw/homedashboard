package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// serverCancelsSwitches stands a view in for the switches table whose read
// is cancelled by the server, as a statement_timeout would.
const serverCancelsSwitches = `
CREATE FUNCTION switches_cancelled() RETURNS TABLE (module_id text, enabled boolean) AS $$
BEGIN
	RAISE EXCEPTION 'canceling statement due to statement timeout' USING ERRCODE = '57014';
END $$ LANGUAGE plpgsql;
CREATE VIEW module_switches AS SELECT * FROM switches_cancelled()`

// A browser that navigates away cuts its reads off. Whatever the server was
// doing when it did (the module switch the gate reads, the person it looks
// up, the handler's own query) the log is quiet: no ERROR, no WARN, and no
// failure entry for the request. A real fault on a live request is still an
// error, and its answer carries no cause.
func TestACutOffRequestIsNotAServerFault(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		path string
		// cut is whether the reader has left.
		cut bool
		// break_ drops a table the request reads, a real fault.
		broken string
		// then is SQL run after the drop, to put something else in its place.
		then      string
		wantError bool
	}{
		{"quotes, reader left", "/api/v1/stocks/quotes", true, "", "", false},
		{"headlines, reader left", "/api/v1/news/headlines", true, "", "", false},
		{"people, reader left", "/api/v1/people", true, "", "", false},
		{"quotes, live, switches table gone", "/api/v1/stocks/quotes", false, "module_switches", "", true},
		// The server itself cancels the statement (SQLSTATE 57014, as a
		// statement_timeout does) while the reader is still there: a fault.
		{"quotes, live, server cancels the switches read", "/api/v1/stocks/quotes", false, "module_switches", serverCancelsSwitches, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var logged apitest.LogBuffer
			ts := newTestServerLogging(t, slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug})))
			parent := ts.AsParent(t)
			if tc.broken != "" {
				if err := store.Exec(t.Context(), ts.DB, "break", `DROP TABLE `+tc.broken+` CASCADE`); err != nil {
					t.Fatal(err)
				}
				if tc.then != "" {
					if err := store.Exec(t.Context(), ts.DB, "replace", tc.then); err != nil {
						t.Fatal(err)
					}
				}
			}
			logged.Reset()

			ctx, cancel := context.WithCancel(t.Context())
			if tc.cut {
				cancel()
			}
			defer cancel()
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, tc.path, http.NoBody)
			parent.Sign(req)
			rec := httptest.NewRecorder()
			ts.Handler.ServeHTTP(rec, req)

			text := logged.String()
			hasError := strings.Contains(text, "level=ERROR") || strings.Contains(text, "level=WARN")
			if hasError != tc.wantError {
				t.Fatalf("error or warning logged = %v, want %v:\n%s", hasError, tc.wantError, text)
			}
			if tc.wantError {
				if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "internal error") ||
					strings.Contains(rec.Body.String(), "module_switches") || strings.Contains(rec.Body.String(), "57014") {
					t.Fatalf("answer %d %q", rec.Code, rec.Body.String())
				}
				return
			}
			// Nothing about the request is in the log either.
			check := apitest.Do(t, ts.AsParent(t), http.MethodGet, "/api/v1/logs?level=error,warn&limit=50", nil)
			apitest.WantStatus(t, check, http.StatusOK)
			if got := apitest.Decode[wire.LogList](t, check); len(got.Entries) != 0 {
				t.Fatalf("a request its reader dropped left %d entries, first %q", len(got.Entries), got.Entries[0].Message)
			}
		})
	}
}

// A reader can leave at any step of the chain, not only before it starts.
// This one leaves after the principal is known and before the module gate
// reads the switches: the gate's read fails with the cancel, and the log
// holds no ERROR, no WARN and no failed request.
func TestAReaderWhoLeavesAtTheModuleGateLeavesNoError(t *testing.T) {
	t.Parallel()
	var logged apitest.LogBuffer
	ts := newTestServerLogging(t, slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug})))
	parent := ts.AsParent(t)

	reqCtx, leave := context.WithCancel(t.Context())
	mux := http.NewServeMux()
	cfg := huma.DefaultConfig("homedashboard", "test")
	api := humago.NewWithPrefix(mux, APIPrefix, cfg)
	api.UseMiddleware(ts.Server.audit)
	api.UseMiddleware(ts.Server.authenticate(api))
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		leave()
		next(ctx)
	})
	api.UseMiddleware(ts.Server.moduleGate(api))
	op := kit.Op("get-stock-quotes", http.MethodGet, "/stocks/quotes", "Prices", "Stocks", auth.CapWall)
	kit.SetModule(&op, "basics")
	huma.Register(api, op, func(context.Context, *struct{}) (*struct{}, error) { return &struct{}{}, nil })

	logged.Reset()
	req := httptest.NewRequestWithContext(reqCtx, http.MethodGet, APIPrefix+"/stocks/quotes", http.NoBody)
	parent.Sign(req)
	mux.ServeHTTP(httptest.NewRecorder(), req)

	if text := logged.String(); strings.Contains(text, "level=ERROR") || strings.Contains(text, "level=WARN") {
		t.Fatalf("a reader who left logged a fault:\n%s", text)
	}
	check := apitest.Do(t, ts.AsParent(t), http.MethodGet, "/api/v1/logs?level=error,warn&limit=50", nil)
	apitest.WantStatus(t, check, http.StatusOK)
	if got := apitest.Decode[wire.LogList](t, check); len(got.Entries) != 0 {
		t.Fatalf("a reader who left left %d entries, first %q", len(got.Entries), got.Entries[0].Message)
	}
}
