// Package httpapi is the HTTP surface: the typed JSON API under APIPrefix
// (registered through huma, which validates requests and writes the OpenAPI
// document), the plain health probe, and the embedded single-page app.
package httpapi

import (
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// APIPrefix is where every JSON endpoint lives. One prefix means the Vite dev
// proxy needs one entry, and the SPA fallback can tell a misspelt API path
// from a client route.
const APIPrefix = "/api/v1"

// Server holds the handler's dependencies.
type Server struct {
	db      *store.DB
	log     *slog.Logger
	version string
	// ui overrides the embedded bundle; tests set it.
	ui fs.FS
}

// New builds a Server.
func New(db *store.DB, log *slog.Logger, version string) *Server {
	return &Server{db: db, log: log, version: version}
}

// Handler returns the complete HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	cfg := huma.DefaultConfig("homedashboard", s.version)
	cfg.Servers = []*huma.Server{{URL: APIPrefix}}
	// No $schema field injected into every response body: it would appear in
	// the generated TypeScript as a field nobody set.
	cfg.CreateHooks = nil
	api := humago.NewWithPrefix(mux, APIPrefix, cfg)
	s.registerAPI(api)

	// The container healthcheck. Plain text, outside huma, and it does not
	// touch the database: a liveness probe that fails when Postgres blips gets
	// a healthy process restarted for someone else's outage.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("GET /", s.handleUI)

	return s.logRequests(securityHeaders(mux))
}

// securityHeaders sets the headers every response should carry.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// logRequests logs one line per request, except the container healthcheck,
// which would otherwise be most of the log.
func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		s.log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start).Round(time.Microsecond),
		)
	})
}
