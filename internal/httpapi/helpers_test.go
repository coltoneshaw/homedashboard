package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"testing"
	"testing/fstest"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
)

// The server's own tests use the same harness a module's do (apitest), and
// keep hold of the Server so they can reach inside it.

var testNow = apitest.Now

const (
	testToday     = apitest.Today
	testPublicURL = apitest.PublicURL
)

// testServer is one test's world, and the server in it.
type testServer struct {
	*apitest.Env
	// Server is the handler's owner, for tests that reach inside.
	Server *Server
	// Handler is the complete handler, for a test that serves it itself.
	Handler http.Handler
}

// newTestServer starts a server for one test. Options adjust the auth
// configuration before the server is built.
func newTestServer(t *testing.T, opts ...func(*auth.Config)) *testServer {
	t.Helper()
	options := make([]apitest.Option, 0, len(opts))
	for _, opt := range opts {
		options = append(options, apitest.WithAuth(opt))
	}
	return startTestServer(t, options)
}

// newTestServerLogging is newTestServer with the server's log sent to log.
func newTestServerLogging(t *testing.T, log *slog.Logger) *testServer {
	t.Helper()
	return startTestServer(t, []apitest.Option{apitest.WithLog(log)})
}

func startTestServer(t *testing.T, options []apitest.Option) *testServer {
	t.Helper()
	ts := &testServer{}
	ts.Env = apitest.Start(t, func(p apitest.Parts) http.Handler {
		ts.Server = New(Deps{
			Home: p.Home, Modules: p.Modules, Auth: p.Auth,
			UI: fstest.MapFS{
				"index.html":    {Data: []byte(`<html><head></head><script src="/assets/app.js"></script></html>`)},
				"assets/app.js": {Data: []byte("console.log(1)")},
				"sw.js":         {Data: []byte("'use strict';")},
			},
		})
		ts.Handler = ts.Server.Handler()
		return ts.Handler
	}, options...)
	return ts
}

// itoa writes an id for a path.
func itoa(id int64) string { return strconv.FormatInt(id, 10) }

// mustJSON writes a value as JSON, for a test that searches the text.
func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
