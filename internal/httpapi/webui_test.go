package httpapi

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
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
		{"/ground.js", "no-cache"},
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

// bundleBody is the fake main script: big enough that both variants are smaller.
var bundleBody = bytes.Repeat([]byte("console.log('hello');\n"), 200)

func gz(t *testing.T, b []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(b); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// fakeBr is not brotli, only bytes the test can tell from the others; the
// server never decodes a variant, it sends it.
var fakeBr = []byte("BR-VARIANT")

func TestUIEncodings(t *testing.T) {
	t.Parallel()
	zipped := gz(t, bundleBody)
	s := &Server{ui: fstest.MapFS{
		"index.html":              {Data: []byte(`<html><head></head></html>`)},
		"assets/app-1.js":         {Data: bundleBody},
		"assets/app-1.js.gz":      {Data: zipped},
		"assets/app-1.js.br":      {Data: fakeBr},
		"assets/plain.css":        {Data: []byte("a{}")},
		"manifest.webmanifest":    {Data: bundleBody},
		"manifest.webmanifest.gz": {Data: zipped},
		"manifest.webmanifest.br": {Data: fakeBr},
		"odd.zzq":                 {Data: []byte("<!DOCTYPE html><p>hi")},
		"odd.zzq.gz":              {Data: zipped},
	}}
	cases := []struct {
		name, path, accept, rng string
		wantEnc                 string
		wantBody                []byte
	}{
		{"both", "/assets/app-1.js", "gzip, br", "", "br", fakeBr},
		{"br", "/assets/app-1.js", "br", "", "br", fakeBr},
		{"gzip", "/assets/app-1.js", "gzip", "", "gzip", zipped},
		{"none", "/assets/app-1.js", "", "", "", bundleBody},
		{"gzip q0", "/assets/app-1.js", "gzip;q=0", "", "", bundleBody},
		{"br q0, gzip", "/assets/app-1.js", "br;q=0, gzip", "", "gzip", zipped},
		{"star", "/assets/app-1.js", "*", "", "br", fakeBr},
		{"identity only", "/assets/app-1.js", "identity", "", "", bundleBody},
		{"range is identity", "/assets/app-1.js", "br, gzip", "bytes=0-9", "", bundleBody[:10]},
		{"manifest gzip", "/manifest.webmanifest", "gzip", "", "gzip", zipped},
		{"manifest br", "/manifest.webmanifest", "br", "", "br", fakeBr},
		{"unknown ext typed from original", "/odd.zzq", "gzip", "", "gzip", zipped},
		{"no variant", "/assets/plain.css", "br, gzip", "", "", []byte("a{}")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, c.path, nil)
			if c.accept != "" {
				req.Header.Set("Accept-Encoding", c.accept)
			}
			if c.rng != "" {
				req.Header.Set("Range", c.rng)
			}
			w := httptest.NewRecorder()
			securityHeaders(http.HandlerFunc(s.handleUI)).ServeHTTP(w, req)
			wantCode := http.StatusOK
			if c.rng != "" {
				wantCode = http.StatusPartialContent
			}
			if w.Code != wantCode {
				t.Fatalf("status %d", w.Code)
			}
			h := w.Header()
			if got := h.Get("Content-Encoding"); got != c.wantEnc {
				t.Errorf("Content-Encoding = %q, want %q", got, c.wantEnc)
			}
			if got := h.Get("Vary"); got != "Accept-Encoding" {
				t.Errorf("Vary = %q", got)
			}
			wantCache := "public, max-age=31536000, immutable"
			wantType := "text/javascript; charset=utf-8"
			switch {
			case strings.HasSuffix(c.path, ".css"):
				wantType = "text/css; charset=utf-8"
			case strings.HasSuffix(c.path, ".webmanifest"):
				wantType, wantCache = "application/manifest+json", "no-cache"
			case strings.HasSuffix(c.path, ".zzq"):
				wantType, wantCache = "text/html; charset=utf-8", "no-cache"
			}
			if got := h.Get("Cache-Control"); got != wantCache {
				t.Errorf("Cache-Control = %q, want %q", got, wantCache)
			}
			if got := h.Get("Content-Type"); got != wantType {
				t.Errorf("Content-Type = %q, want %q", got, wantType)
			}
			if got := h.Get("Content-Length"); got != strconv.Itoa(len(c.wantBody)) {
				t.Errorf("Content-Length = %q, want %d", got, len(c.wantBody))
			}
			if h.Get("ETag") == "" {
				t.Error("no ETag")
			}
			if h.Get("X-Content-Type-Options") != "nosniff" || h.Get("X-Frame-Options") != "DENY" ||
				h.Get("Referrer-Policy") != "same-origin" || h.Get("Content-Security-Policy") == "" {
				t.Errorf("security headers changed: %v", h)
			}
			if !bytes.Equal(w.Body.Bytes(), c.wantBody) {
				t.Errorf("body is not the variant's bytes")
			}
			if c.wantEnc == "gzip" {
				zr, err := gzip.NewReader(w.Body)
				if err != nil {
					t.Fatal(err)
				}
				got, _ := io.ReadAll(zr)
				if !bytes.Equal(got, bundleBody) {
					t.Error("gzip body does not decompress to the identity bytes")
				}
			}
		})
	}
}

func TestUIEtagAndHead(t *testing.T) {
	t.Parallel()
	s := &Server{ui: fstest.MapFS{
		"index.html":         {Data: []byte(`<html><head></head></html>`)},
		"assets/app-1.js":    {Data: bundleBody},
		"assets/app-1.js.br": {Data: fakeBr},
	}}
	get := func(method, accept, inm string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), method, "/assets/app-1.js", nil)
		req.Header.Set("Accept-Encoding", accept)
		if inm != "" {
			req.Header.Set("If-None-Match", inm)
		}
		w := httptest.NewRecorder()
		s.handleUI(w, req)
		return w
	}
	idTag, brTag := get(http.MethodGet, "", "").Header().Get("ETag"), get(http.MethodGet, "br", "").Header().Get("ETag")
	if idTag == brTag {
		t.Fatalf("variants share a tag %q", idTag)
	}
	if w := get(http.MethodGet, "br", brTag); w.Code != http.StatusNotModified || w.Body.Len() != 0 {
		t.Errorf("revalidate: status %d", w.Code)
	}
	head := get(http.MethodHead, "br", "")
	if head.Code != http.StatusOK || head.Body.Len() != 0 || head.Header().Get("Content-Encoding") != "br" ||
		head.Header().Get("Content-Length") != strconv.Itoa(len(fakeBr)) {
		t.Errorf("HEAD: %d %v", head.Code, head.Header())
	}
}

func TestUIShellAndFallback(t *testing.T) {
	t.Parallel()
	s := &Server{ui: fstest.MapFS{"index.html": {Data: []byte(`<html><head></head></html>`)}}}
	for _, p := range []string{"/", "/index.html", "/goals/3"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, p, nil)
		req.Header.Set("Accept-Encoding", "br, gzip")
		w := httptest.NewRecorder()
		s.handleUI(w, req)
		if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-cache" ||
			w.Header().Get("Vary") != "Accept-Encoding" || w.Header().Get("Content-Encoding") != "" {
			t.Errorf("%s: %d %v", p, w.Code, w.Header())
		}
	}
}

// TestUIRealBundle checks the build's variants decompress to their originals.
// A checkout without a build holds only the placeholder and has nothing to
// check; the gate builds the bundle in its own job.
func TestUIRealBundle(t *testing.T) {
	t.Parallel()
	ui, err := fs.Sub(webuiFS, "webui")
	if err != nil {
		t.Fatal(err)
	}
	matches, _ := fs.Glob(ui, "assets/index-*.js.gz")
	for _, m := range matches {
		packed, _ := fs.ReadFile(ui, m)
		orig, _ := fs.ReadFile(ui, strings.TrimSuffix(m, ".gz"))
		zr, err := gzip.NewReader(bytes.NewReader(packed))
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(zr)
		if !bytes.Equal(got, orig) {
			t.Errorf("%s does not decompress to its file", m)
		}
		if br, err := fs.Stat(ui, m[:len(m)-3]+".br"); err != nil || br.Size() == 0 {
			t.Errorf("no br variant beside %s", m)
		}
	}
}
