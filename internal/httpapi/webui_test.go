package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestStampVersion(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, shell, version, want string
	}{
		{
			"into the head", `<html><head><title>x</title></head></html>`, "v1.2.3",
			`<html><head><meta name="app-version" content="v1.2.3" /><title>x</title></head></html>`,
		},
		{"escaped", `<head></head>`, `a"<b`, `<head><meta name="app-version" content="a&#34;&lt;b" /></head>`},
		{"no head", `<html></html>`, "v1", `<html></html>`},
		{"no version", `<head></head>`, "", `<head></head>`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := string(stampVersion([]byte(c.shell), c.version)); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestUICaching(t *testing.T) {
	t.Parallel()
	s := &Server{ui: fstest.MapFS{
		"index.html":           {Data: []byte(`<html><head></head></html>`)},
		"assets/app.js":        {Data: []byte("console.log(1)")},
		"sw.js":                {Data: []byte("'use strict';")},
		"manifest.webmanifest": {Data: []byte("{}")},
		"ground.js":            {Data: []byte("'use strict';")},
	}}
	cases := []struct {
		path, want string
	}{
		{"/sw.js", "no-cache"},
		{"/manifest.webmanifest", "no-cache"},
		{"/ground.js", ""},
		{"/assets/app.js", "public, max-age=31536000, immutable"},
	}
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			t.Parallel()
			w := httptest.NewRecorder()
			s.handleUI(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, c.path, nil))
			if w.Code != http.StatusOK {
				t.Fatalf("status %d", w.Code)
			}
			if got := w.Header().Get("Cache-Control"); got != c.want {
				t.Errorf("Cache-Control = %q, want %q", got, c.want)
			}
			// The worker's scope is where it is served from, never wider.
			if got := w.Header().Get("Service-Worker-Allowed"); got != "" {
				t.Errorf("Service-Worker-Allowed = %q", got)
			}
		})
	}
}
