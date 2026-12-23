package httpapi

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestHealth(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/health", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	h := apitest.Decode[wire.Health](t, resp)
	if h.Status != "ok" || h.Database != "ok" || h.Version != "test" {
		t.Fatalf("unexpected health: %+v", h)
	}
}

func TestUnknownAPIPathIsJSONNotTheShell(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/nope", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "json") {
		t.Fatalf("want a JSON error, got %q", ct)
	}
}

func TestClientRoutesServeTheShell(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	for _, p := range []string{"/", "/chores", "/deep/client/route", "/enroll"} {
		resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, p, nil)
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "/assets/app.js") {
			t.Errorf("%s: status %d, body %q", p, resp.StatusCode, body)
		}
		if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
			t.Errorf("%s: shell Cache-Control = %q", p, cc)
		}
		if !strings.Contains(string(body), `<head><meta name="app-version" content="test" />`) {
			t.Errorf("%s: shell carries no version: %q", p, body)
		}
	}

	resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, "/assets/app.js", nil)
	if cc := resp.Header.Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Errorf("hashed asset Cache-Control = %q", cc)
	}
}

func TestHealthz(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, "/healthz", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
}

func TestSecurityHeaders(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	for _, path := range []string{"/", "/api/v1/health", "/assets/app.js"} {
		resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, path, nil)
		csp := resp.Header.Get("Content-Security-Policy")
		for _, want := range []string{
			"default-src 'self'", "style-src 'self' 'unsafe-inline'", "img-src 'self' data:",
			"font-src 'self'", "connect-src 'self'", "frame-ancestors 'none'",
		} {
			if !strings.Contains(csp, want) {
				t.Errorf("%s: Content-Security-Policy %q lacks %q", path, csp, want)
			}
		}
		if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options = %q", path, got)
		}
		if got := resp.Header.Get("X-Frame-Options"); got != "DENY" {
			t.Errorf("%s: X-Frame-Options = %q", path, got)
		}
	}
}
