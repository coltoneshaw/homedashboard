package movies_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
)

// A poster that cannot be had is logged with the plain reason and never with
// an address, a host, a path or the key.
func TestAFailedPosterSaysWhyInTheLog(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		set  func(*stand)
		want string
	}{
		{"nothing answers", func(s *stand) { s.posterMode = "drop" }, "could not connect"},
		{"a redirect to another host", func(s *stand) { s.posterMode = "redirect" }, "redirected to another host"},
		{"a PNG", func(s *stand) { s.posterBody = []byte("\x89PNG\r\n\x1a\n") }, "not a JPEG or WebP (png, 8 bytes)"},
		{"a WAV", func(s *stand) { s.posterBody = []byte("RIFF\x00\x00\x00\x00WAVEfmt ") }, "not a JPEG or WebP (other, 16 bytes)"},
		{"a cut-off WebP signature", func(s *stand) { s.posterBody = []byte("RIFF\x00\x00\x00\x00WEB") }, "not a JPEG or WebP (other, 11 bytes)"},
		{"a WebP over 2 MiB", func(s *stand) { s.posterBody = webpOf(2<<20 + 5) }, "larger than 2 MiB (2097157 bytes)"},
		{"a GIF", func(s *stand) { s.posterBody = []byte("GIF89a") }, "not a JPEG or WebP (gif, 6 bytes)"},
		{"a page", func(s *stand) { s.posterBody = []byte("<!DOCTYPE html><p>no</p>") }, "not a JPEG or WebP (html, 24 bytes)"},
		{"json", func(s *stand) { s.posterBody = []byte(`{"message":"no"}`) }, "not a JPEG or WebP (json, 16 bytes)"},
		{"nothing", func(s *stand) { s.posterBody = []byte{} }, "not a JPEG or WebP (other, 0 bytes)"},
		{"over 2 MiB", func(s *stand) { s.posterBody = jpegOf(2<<20 + 5) }, "larger than 2 MiB (2097157 bytes)"},
		{"over what is read at all", func(s *stand) { s.posterBody = jpegOf(5 << 20) }, "larger than 2 MiB (more than 4 MiB)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			var logged apitest.LogBuffer
			log := slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
			env := seerrEnv(t, seer.URL, seerr.APIKey, apitest.WithLog(log))
			seer.set(tt.set)
			syncSeerr(t, env)

			var line string
			for _, l := range strings.Split(logged.String(), "\n") {
				if strings.Contains(l, "could not read a poster from seerr") {
					line = l
					break
				}
			}
			if line == "" {
				t.Fatalf("no poster warning in:\n%s", logged.String())
			}
			if !strings.Contains(line, "error=\""+tt.want+"\"") {
				t.Fatalf("want %q in %q", tt.want, line)
			}
			host := strings.TrimPrefix(seer.URL, "http://")
			for _, leak := range []string{host, "127.0.0.1", "http://", "imageproxy", "elsewhere", "secret", seerr.APIKey} {
				if strings.Contains(line, leak) {
					t.Fatalf("%q is in %q", leak, line)
				}
			}
		})
	}
}

// jpegOf is n bytes that start like a JPEG.
func jpegOf(n int) []byte { return append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, n-4)...) }

// webpOf is n bytes that start like a WebP.
func webpOf(n int) []byte {
	return append([]byte("RIFF\x00\x00\x00\x00WEBPVP8 "), make([]byte, n-16)...)
}

// A kept WebP is sent on as image/webp and a JPEG as image/jpeg, with the
// same cache headers, and other bytes never share an ETag.
func TestAPosterIsServedWithItsOwnType(t *testing.T) {
	t.Parallel()
	webp := []byte("RIFF\x1a\x00\x00\x00WEBPVP8L\x0d\x00\x00\x00\x2f\x00\x00\x00\x10\x07\x10\x11\x11\x88\x88\xfe\x07\x00")
	tests := []struct {
		name string
		body []byte
		want string
	}{
		{"a WebP", webp, "image/webp"},
		{"a JPEG", jpegOf(64), "image/jpeg"},
	}
	etags := map[string]string{}
	var mu sync.Mutex
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			env := seerrEnv(t, seer.URL, seerr.APIKey)
			wall := env.AsDevice(t)
			apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, filmPath(toyStory, ""), nil), http.StatusOK)
			seer.set(func(s *stand) { s.posterBody = tt.body })
			resp := apitest.Do(t, wall, http.MethodGet, filmPath(toyStory, "/poster"), nil)
			body := readBody(t, resp)
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := resp.Header.Get("Content-Type"); got != tt.want {
				t.Fatalf("content type %q, want %q", got, tt.want)
			}
			if resp.Header.Get("X-Content-Type-Options") != "nosniff" || resp.Header.Get("Cache-Control") != "private, max-age=86400" ||
				!bytes.Equal(body, tt.body) {
				t.Fatalf("headers %v, %d bytes", resp.Header, len(body))
			}
			mu.Lock()
			etags[tt.name] = resp.Header.Get("ETag")
			mu.Unlock()
		})
	}
	t.Cleanup(func() {
		if etags["a WebP"] == "" || etags["a WebP"] == etags["a JPEG"] {
			t.Errorf("etags %v", etags)
		}
	})
}
