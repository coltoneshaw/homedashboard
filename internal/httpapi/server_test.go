package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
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

// Only the wall's own preview address may be framed, and only by the wall.
func TestFramingHeaders(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	tests := []struct {
		name   string
		target string
		framed bool
	}{
		{"a preview page", "/preview/today", true},
		{"a page under it", "/preview/me/3", true},
		{"the theme on trial", "/preview/today?trial=easter&scheme=dark", true},
		{"a trailing slash", "/preview/today/", true},
		{"a double slash inside", "/preview//today", true},
		{"a dot segment inside", "/preview/me/../today", true},
		{"an encoded letter", "/%70review/today", true},
		{"the home page", "/", false},
		{"another page", "/today", false},
		{"the API", "/api/v1/health", false},
		{"a file", "/assets/app.js", false},
		{"the prefix alone", "/preview", false},
		{"the prefix and a slash", "/preview/", false},
		{"a longer name", "/previews/today", false},
		{"not at the start", "/admin/preview/today", false},
		{"in the query", "/admin?next=/preview/today", false},
		{"capitals", "/Preview/today", false},
		{"a dot segment out", "/preview/../admin", false},
		{"an encoded dot segment out", "/preview/%2e%2e/admin", false},
		{"encoded slashes out", "/preview%2F..%2Fadmin", false},
		{"two dot segments to the API", "/preview/today/../../api/v1/health", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			ts.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.target, nil))
			frame, ancestors := "DENY", "frame-ancestors 'none'"
			if tt.framed {
				frame, ancestors = "SAMEORIGIN", "frame-ancestors 'self'"
			}
			if got := rec.Header().Get("X-Frame-Options"); got != frame {
				t.Errorf("X-Frame-Options = %q, want %q", got, frame)
			}
			want := "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
				"font-src 'self'; connect-src 'self'; " + ancestors
			if got := rec.Header().Get("Content-Security-Policy"); got != want {
				t.Errorf("Content-Security-Policy = %q, want %q", got, want)
			}
		})
	}
}

func TestSecurityHeaders(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	for _, path := range []string{"/", "/api/v1/health", "/assets/app.js", "/sw.js"} {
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
