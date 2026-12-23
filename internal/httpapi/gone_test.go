package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A reader who goes away cancels its request, and the server's read fails
// with it. That is not a fault of the server: the log has no error for it.
func TestAReaderWhoLeavesLeavesNoErrorInTheLog(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/people", http.NoBody)
	parent.Sign(req)
	ts.Handler.ServeHTTP(httptest.NewRecorder(), req)

	resp := apitest.Do(t, parent, http.MethodGet, "/api/v1/logs?level=error", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.LogList](t, resp)
	if len(got.Entries) != 0 {
		t.Fatalf("a request its reader dropped left %d error entries, first %q", len(got.Entries), got.Entries[0].Message)
	}
}

// A write whose client leaves is still shown in the log: it may have been
// done, and nobody heard.
func TestAWriteWhoseClientLeavesIsStillInTheLog(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/people", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	parent.Sign(req)
	ts.Handler.ServeHTTP(httptest.NewRecorder(), req)

	resp := apitest.Do(t, parent, http.MethodGet, "/api/v1/logs?level=error,warn,info&limit=50", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.LogList](t, resp)
	for _, e := range got.Entries {
		if e.Method == http.MethodPost && e.Path == "/api/v1/people" {
			return
		}
	}
	t.Fatalf("a canceled write left no entry: %+v", got.Entries)
}
