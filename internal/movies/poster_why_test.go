package movies_test

import (
	"log/slog"
	"strings"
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
		{"a PNG", func(s *stand) { s.posterBody = []byte("\x89PNG\r\n\x1a\n") }, "not a JPEG (png, 8 bytes)"},
		{"a WEBP", func(s *stand) { s.posterBody = []byte("RIFF\x00\x00\x00\x00WEBPVP8 ") }, "not a JPEG (webp, 16 bytes)"},
		{"a GIF", func(s *stand) { s.posterBody = []byte("GIF89a") }, "not a JPEG (gif, 6 bytes)"},
		{"a page", func(s *stand) { s.posterBody = []byte("<!DOCTYPE html><p>no</p>") }, "not a JPEG (html, 24 bytes)"},
		{"json", func(s *stand) { s.posterBody = []byte(`{"message":"no"}`) }, "not a JPEG (json, 16 bytes)"},
		{"nothing", func(s *stand) { s.posterBody = []byte{} }, "not a JPEG (other, 0 bytes)"},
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
