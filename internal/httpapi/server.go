// Package httpapi is the HTTP surface: the typed JSON API under APIPrefix
// (registered through huma, which validates requests and writes the OpenAPI
// document), the plain health probe, and the embedded single-page app.
//
// One file per area: routes_<area>.go holds that area's register function,
// its handlers, their input and output structs and the converters from store
// and domain types to wire types. routes.go is the fixed list that calls
// them. Handlers are thin: they check who is asking, call the area's domain
// package or the store, convert, and publish one event after a write.
package httpapi

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/services"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// APIPrefix is where every JSON endpoint lives. One prefix means the Vite dev
// proxy needs one entry, and the SPA fallback can tell a misspelt API path
// from a client route.
const APIPrefix = "/api/v1"

// contentSecurityPolicy lets the page load only what the binary serves.
// Inline styles are allowed because Mantine and the wall's theme set them;
// data: images are the QR codes.
const contentSecurityPolicy = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"font-src 'self'; connect-src 'self'; frame-ancestors 'none'"

// Deps is everything the HTTP layer is built from.
type Deps struct {
	// Home carries the store, the clock, the bus, the logger, the shared
	// sources and the build version. It is the same value the services were
	// built from, with Src filled in.
	Home home.Deps
	// Services is every feature service.
	Services *services.Set
	// Auth resolves requests to principals.
	Auth *auth.Service
}

// Server holds the handler's dependencies. Handlers in every routes_<area>.go
// are methods on it.
type Server struct {
	// home is what the aggregators in internal/home take.
	home    home.Deps
	db      *store.DB
	clock   clock.Clock
	bus     *events.Bus
	log     *slog.Logger
	version string
	// svc is every feature service; an area's handlers call their own.
	svc  *services.Set
	auth *auth.Service
	// api is set by Handler; tests walk its OpenAPI document.
	api huma.API
	// ui overrides the embedded bundle; tests set it.
	ui fs.FS
}

// New builds a Server.
func New(d Deps) *Server {
	log := d.Home.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Server{
		home:    d.Home,
		db:      d.Home.DB,
		clock:   d.Home.Clock,
		bus:     d.Home.Bus,
		log:     log,
		version: d.Home.Version,
		svc:     d.Services,
		auth:    d.Auth,
	}
}

// newAPI builds the typed API on a mux: the document's settings, then who
// may call (authenticate), then whether the module is on (moduleGate).
func (s *Server) newAPI(mux *http.ServeMux) huma.API {
	cfg := huma.DefaultConfig("homedashboard", s.version)
	cfg.Servers = []*huma.Server{{URL: APIPrefix}}
	// No $schema field injected into every response body: it would appear in
	// the generated TypeScript as a field nobody set.
	cfg.CreateHooks = nil
	// The interactive docs page loads its script from a CDN, which the
	// content security policy refuses. The OpenAPI document itself is still
	// served, at /api/v1/openapi.json.
	cfg.DocsPath = ""
	cfg.Components.SecuritySchemes = securitySchemes()
	api := humago.NewWithPrefix(mux, APIPrefix, cfg)
	api.UseMiddleware(s.authenticate(api))
	api.UseMiddleware(s.moduleGate(api))
	return api
}

// Handler returns the complete HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	api := s.newAPI(mux)
	s.registerAPI(api)
	s.api = api

	// The container healthcheck. Plain text, outside huma, and it does not
	// touch the database: a liveness probe that fails when Postgres blips gets
	// a healthy process restarted for someone else's outage.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("GET /", s.handleUI)

	return s.logRequests(securityHeaders(openStreams(mux)))
}

// securityHeaders sets the headers every response should carry.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		next.ServeHTTP(w, r)
	})
}

// eventsPath is the one long-lived response.
const eventsPath = APIPrefix + "/events"

// openStreams lifts the server's read and write deadlines from the event
// stream's connection. They are set per connection for ordinary requests,
// and a stream is meant to outlive both: huma then sets a short write
// deadline of its own around each message, so a stuck client still cannot
// hold the connection for ever.
func openStreams(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == eventsPath {
			rc := http.NewResponseController(w)
			// Not every writer has deadlines (a test recorder has none);
			// there is then nothing to lift.
			_ = rc.SetReadDeadline(noDeadline)
			_ = rc.SetWriteDeadline(noDeadline)
		}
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
		elapsed := clock.Stopwatch()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		s.log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", elapsed().Round(time.Microsecond),
		)
	})
}

// authenticate is the one middleware in front of every API operation. It
// refuses a cross-site write, works out who is asking, refuses them when the
// operation needs more than they have, and puts the answer in the context
// for the handler.
func (s *Server) authenticate(api huma.API) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		need, ok := ctx.Operation().Metadata[capKey].(auth.Cap)
		if !ok {
			// op() is the only way to build an operation, so this is a
			// programming error; refuse rather than serve something nobody
			// decided was open.
			s.log.Error("operation registered without a capability", "operation", ctx.Operation().OperationID)
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "This is not allowed.")
			return
		}

		method := ctx.Method()
		write := method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
		if write && !s.sameOrigin(ctx.Header("Origin"), ctx.Host()) {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "This request came from another site.")
			return
		}

		id, err := s.auth.Resolve(ctx.Context(), auth.Request{
			Authorization: ctx.Header("Authorization"),
			RemoteAddr:    ctx.RemoteAddr(),
			Header:        ctx.Header,
			DeviceToken:   cookieValue(ctx, auth.DeviceCookieName),
			PinToken:      cookieValue(ctx, auth.PinCookieName),
			Active:        write || ctx.Header("X-HD-Active") == "1",
		})
		if errors.Is(err, auth.ErrBadToken) {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "That token is not valid.")
			return
		}
		if err != nil {
			s.log.Error("could not resolve the principal", "error", err)
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "internal error")
			return
		}

		if p := id.Principal; !p.Allows(need, method) {
			if !p.Authenticated() {
				_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "This screen is not set up.")
				return
			}
			detail := "This needs a parent."
			if need == auth.CapWall {
				detail = "This token can only read."
			}
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, detail)
			return
		}
		next(huma.WithContext(ctx, auth.With(ctx.Context(), id)))
	}
}

func cookieValue(ctx huma.Context, name string) string {
	c, err := huma.ReadCookie(ctx, name)
	if err != nil {
		return ""
	}
	return c.Value
}

// sameOrigin is the cross-site check for writes: a request that carries an
// Origin must come from the host it was sent to, or from PUBLIC_URL. With
// SameSite cookies this is the CSRF defence. A request with no Origin (curl,
// a service token, an old browser on a same-origin GET turned POST) passes:
// it carries no ambient cookie a third-party page could ride.
func (s *Server) sameOrigin(origin, host string) bool {
	if origin == "" {
		return true
	}
	o, err := url.Parse(origin)
	if err != nil || o.Host == "" {
		return false
	}
	if strings.EqualFold(o.Host, host) {
		return true
	}
	public, err := url.Parse(s.auth.PublicURL())
	return err == nil && public.Host != "" && strings.EqualFold(o.Host, public.Host)
}

// publish sends an event to every open screen and to the webhook queue. Call
// it after the store call has committed.
func (s *Server) publish(ctx context.Context, e events.Event) {
	s.bus.Publish(ctx, e)
}

// fail is the one mapping from an error to an HTTP answer. A handler that
// wants a different sentence checks the error first and returns its own huma
// error; everything else goes through here, so a 500 never carries its cause.
func (s *Server) fail(ctx context.Context, err error) error {
	var refused home.Refused
	var status huma.StatusError
	switch {
	case errors.As(err, &refused):
		return huma.Error409Conflict(refused.Msg)
	case errors.As(err, &status):
		// Already an HTTP answer, from a helper such as parseDate.
		return err
	case errors.Is(err, home.ErrForbidden):
		return huma.Error403Forbidden("You cannot see or change this.")
	case errors.Is(err, store.ErrNotFound):
		return huma.Error404NotFound("Not found")
	case errors.Is(err, store.ErrConflict):
		return huma.Error409Conflict("That name is already taken")
	case errors.Is(err, store.ErrReferenced):
		return huma.Error409Conflict("Still in use")
	case errors.Is(err, store.ErrInsufficientStars):
		return huma.Error409Conflict("Not enough stars yet")
	}
	p := auth.From(ctx)
	s.log.Error("request failed", "error", err, "principal", string(p.Kind))
	return huma.Error500InternalServerError("internal error")
}
