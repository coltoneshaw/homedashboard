// Package httpapi is the HTTP surface: the typed JSON API under APIPrefix
// (registered through huma, which validates requests and writes the OpenAPI
// document), the plain health probe, and the embedded single-page app.
//
// The platform's own endpoints are here, one file per area: routes_<area>.go
// holds that area's register function, its handlers, their input and output
// structs and the converters from store and domain types to wire types. A
// module's endpoints live with the module and are found through the
// registry; routes.go puts the two together and marks whose each operation
// is. Handlers are thin: they check who is asking, call the area's domain
// package or the store, convert, and publish one event after a write.
package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// APIPrefix is where every JSON endpoint lives. One prefix means the Vite dev
// proxy needs one entry, and the SPA fallback can tell a misspelt API path
// from a client route.
const APIPrefix = "/api/v1"

// contentSecurityPolicy lets the page load only what the binary serves.
// Inline styles are allowed because Mantine and the wall's theme set them;
// data: images are the QR codes. What may frame the page is added to it.
const contentSecurityPolicy = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"font-src 'self'; connect-src 'self'; frame-ancestors "

// previewPrefix is where the theme editor's frames are: the one address the
// wall may frame, and nothing else may.
const previewPrefix = "/preview/"

// Deps is everything the HTTP layer is built from.
type Deps struct {
	// Home carries the store, the clock, the bus, the logger, the shared
	// sources and the build version. It is the same value the modules were
	// built from, with Src filled in.
	Home home.Deps
	// Modules is the registry: every module and its services.
	Modules *modules.Registry
	// Auth resolves requests to principals.
	Auth *auth.Service
	// UI is the built screens, in place of the bundle embedded in the
	// binary. Tests set it; left nil, the embedded one is served.
	UI fs.FS
}

// Server holds the handler's dependencies. Handlers in every routes_<area>.go
// are methods on it.
type Server struct {
	// home is what the aggregators in internal/home take.
	home home.Deps
	// link is the service holding the Home Assistant link, nil when no
	// module brings one.
	link    home.LinkReporter
	db      *store.DB
	clock   clock.Clock
	bus     *events.Bus
	log     *slog.Logger
	version string
	// pingEvery is how often the event stream pings; a test sets it before
	// the first request.
	pingEvery time.Duration
	// mods is every module: what is served, and what is switched on.
	mods *modules.Registry
	auth *auth.Service
	// api is set by Handler; tests walk its OpenAPI document.
	api huma.API
	// mux is what Handler registered everything on, for the tests.
	mux *routeMux
	// tests limits POST /integrations/{key}/test.
	tests testLimit
	// ui overrides the embedded bundle.
	ui fs.FS
	// draining is set when the process has been told to stop: readiness
	// answers 503 so the load balancer stops sending new requests.
	draining atomic.Bool
	// streamsEnd is closed by EndStreams; every open event stream returns
	// when it is. Requests keep their own context, so only streams stop.
	streamsEnd chan struct{}
	endOnce    sync.Once
	// shown keeps what the showWhen reads decided (board_shown.go).
	shown *shownCache
}

// Drain makes the health endpoint answer 503 from now on. The process calls
// it on SIGTERM, then waits before it closes the listener, so the cluster
// takes the pod out of rotation before a request can be refused.
func (s *Server) Drain() { s.draining.Store(true) }

// EndStreams ends every open event stream and any opened later. The process
// calls it after the drain and before it waits for requests, which carry no
// cancellation of their own and finish on their own time.
func (s *Server) EndStreams() { s.endOnce.Do(func() { close(s.streamsEnd) }) }

// New builds a Server.
func New(d Deps) *Server {
	log := d.Home.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	s := &Server{
		home:       d.Home,
		db:         d.Home.DB,
		clock:      d.Home.Clock,
		bus:        d.Home.Bus,
		log:        log,
		version:    d.Home.Version,
		pingEvery:  defaultPingEvery,
		mods:       d.Modules,
		auth:       d.Auth,
		ui:         d.UI,
		streamsEnd: make(chan struct{}),
		shown:      newShownCache(d.Home.Clock),
	}
	s.link = linkReporterOf(d.Modules)
	if s.bus != nil {
		s.bus.AddSink(s.shown)
	}
	if d.Auth != nil {
		d.Auth.OnPinDayFull(s.pinDayFull)
	}
	return s
}

// newAPI builds the typed API on a mux: the document's settings, then who
// may call (socketGate, authenticate), then whether the module is on
// (moduleGate).
func (s *Server) newAPI(mux humago.Mux) huma.API {
	cfg := huma.DefaultConfig("homedashboard", s.version)
	cfg.Servers = []*huma.Server{{URL: APIPrefix}}
	// No $schema field injected into every response body: it would appear in
	// the generated TypeScript as a field nobody set.
	cfg.CreateHooks = nil
	// The interactive docs page loads its script from a CDN, which the
	// content security policy refuses. The OpenAPI document itself is still
	// served, at /api/v1/openapi.json.
	cfg.DocsPath = ""
	cfg.Transformers = append(cfg.Transformers, cutForAway)
	cfg.Components.SecuritySchemes = kit.SecuritySchemes()
	api := humago.NewWithPrefix(mux, APIPrefix, cfg)
	api.UseMiddleware(noStore)
	api.UseMiddleware(s.audit)
	api.UseMiddleware(s.socketGate(api))
	api.UseMiddleware(s.authenticate(api))
	api.UseMiddleware(s.moduleGate(api))
	api.UseMiddleware(s.tell)
	return api
}

// Handler returns the complete HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := &routeMux{ServeMux: http.NewServeMux()}
	s.mux = mux

	api := s.newAPI(mux)
	registerAreas(api, s.areas())
	s.api = api

	// The container healthcheck. Plain text, outside huma, and it does not
	// touch the database: a liveness probe that fails when Postgres blips gets
	// a healthy process restarted for someone else's outage.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})

	// Every method, so a path nothing registered and a method nothing
	// registered are one answer.
	mux.HandleFunc(APIPrefix, nothingHere)
	mux.HandleFunc(APIPrefix+"/", nothingHere)
	mux.HandleFunc("/", s.handleUI)

	// The parent PIN header is off the request before the request logger
	// or anything inside it sees the request.
	return takeParentPIN(s.logRequests(securityHeaders(s.awayGate(openStreams(recordRoute(mux))))))
}

// securityHeaders sets the headers every response should carry.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		frame, ancestors := "DENY", "'none'"
		if strings.HasPrefix(path.Clean(r.URL.Path), previewPrefix) {
			frame, ancestors = "SAMEORIGIN", "'self'"
		}
		h.Set("X-Frame-Options", frame)
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Content-Security-Policy", contentSecurityPolicy+ancestors)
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
			// Tells nginx-style proxies not to buffer the stream.
			w.Header().Set("X-Accel-Buffering", "no")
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
	// bytes is the size of the body written so far.
	bytes int64
	// pattern is the mux's pattern for the request, set by recordRoute.
	pattern string
}

// Write counts what it sends.
func (r *statusRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.bytes += int64(n)
	return n, err
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// requestID is a new id for a request: short enough to read out, long
// enough not to repeat in a household's logs.
func requestID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// logRequests logs one line per request, except the container healthcheck,
// which would otherwise be most of the log.
func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		// One id ties this line to anything a handler logs and to what the
		// client was sent, so a person can report it and it can be found.
		id := requestID()
		w.Header().Set("X-Request-Id", id)
		r = r.WithContext(kit.WithClientIP(kit.WithRequestID(r.Context(), id), s.auth.ClientIP(r.RemoteAddr, r.Header.Values)))
		elapsed := clock.Stopwatch()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		attrs := []any{
			"request_id", id,
			"method", r.Method,
			"path", r.URL.Path,
			"route", rec.route(),
			"status", rec.status,
			"bytes", rec.bytes,
			"duration", elapsed().Round(time.Microsecond),
		}
		if page := pageOf(r.Referer()); page != "" {
			attrs = append(attrs, "page", page)
		}
		s.log.Info("request", attrs...)
	})
}

// authenticate is the one middleware in front of every API operation. It
// refuses a cross-site write, works out who is asking, refuses them when the
// operation needs more than they have, and puts the answer in the context
// for the handler.
func (s *Server) authenticate(api huma.API) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		need, ok := kit.CapOf(ctx.Operation())
		if !ok {
			// kit.Op() is the only way to build an operation, so this is a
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
		pin, carried := parentPINFrom(ctx.Context())
		if carried {
			if refused := parentPINNotTaken(pin, write, need, ctx.Operation()); refused != "" {
				_ = huma.WriteErr(api, ctx, http.StatusBadRequest, refused)
				return
			}
		}

		asked := auth.Request{
			Authorization: ctx.Header("Authorization"),
			RemoteAddr:    ctx.RemoteAddr(),
			Header:        ctx.Header,
			DeviceToken:   cookieValue(ctx, auth.DeviceCookieName),
			PinToken:      cookieValue(ctx, auth.PinCookieName),
			// A request with a PIN touches no session: a wrong guess must
			// not keep a kid's own session alive past its idle time.
			Active: !carried && (write || ctx.Header("X-HD-Active") == "1"),
		}
		if kit.AwayWall(ctx.Context()) && !awayKeepsWho(ctx.Operation()) {
			// The bare screen: no PIN session, no token and nobody the
			// household sign-in names.
			asked = auth.Request{DeviceToken: asked.DeviceToken}
		}
		id, err := s.auth.Resolve(ctx.Context(), asked)
		if errors.Is(err, auth.ErrBadToken) {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "That token is not valid.")
			return
		}
		if err != nil {
			if audit := kit.AuditOf(ctx.Context()); audit != nil {
				audit.Err = err
			}
			if kit.ClientLeft(ctx.Context(), err) {
				s.log.Debug("principal lookup canceled by its client", "error", err)
			} else {
				s.log.Error("could not resolve the principal", "error", err)
			}
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "internal error")
			return
		}

		// Known before it is decided whether they may: a refusal is logged
		// with who was refused.
		if audit := kit.AuditOf(ctx.Context()); audit != nil {
			audit.Who = id.Principal
		}
		// The Home Assistant link token reaches its own routes and nothing
		// else, before anything else about the request is weighed.
		if id.Principal.HomeAssistant() && !homeAssistantAllows(ctx.Operation()) {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, notForHomeAssistant)
			return
		}
		// A parent's PIN sent with this write makes it theirs, before the
		// capability and the lock are asked: a right one passes both.
		if id, ok = s.asParent(api, ctx, id); !ok {
			return
		}
		if audit := kit.AuditOf(ctx.Context()); audit != nil {
			audit.Who = id.Principal
		}
		if p := id.Principal; !p.Allows(need, method) {
			if !p.Authenticated() {
				_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, screenGone)
				return
			}
			if need == auth.CapParent && p.CanStepUp() {
				_ = kit.WriteParentNeeded(api, ctx)
				return
			}
			detail := "This needs a parent."
			switch need {
			case auth.CapWall:
				detail = "This token can only read."
			case auth.CapHomeAssistant:
				detail = "This is for a Home Assistant token."
			case auth.CapPublic, auth.CapParent:
			}
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, detail)
			return
		}
		// A write marked kit.NeedsPIN needs a typed PIN behind it
		// (kit.PINSuffices): a parent signed in here by PIN, a parent's PIN
		// on this request, or the household's sign-in naming a parent.
		// docs/api.md, "A write a typed PIN stands behind".
		p := id.Principal
		fresh := write && carried && id.Device != nil && p.Kind == auth.KindPIN && p.Parent()
		if fresh {
			// asParent opened this request's PIN as a parent's. A handler
			// that needs the PIN for only part of a write asks kit.RequirePIN.
			ctx = huma.WithContext(ctx, kit.WithFreshPIN(ctx.Context()))
		}
		if ask, marked := kit.TakesPIN(ctx.Operation()); write && marked {
			switch {
			case kit.PINSuffices(ask, fresh, p):
			case p.CanStepUp():
				_ = kit.WriteParentNeeded(api, ctx)
				return
			default:
				_ = huma.WriteErr(api, ctx, http.StatusForbidden, "This needs a parent's PIN at a screen, or a parent signed in.")
				return
			}
		}
		// Kid lock: a locked screen shows everything and changes nothing
		// until a parent taps their PIN. 423 is what the app listens for to
		// ask for one.
		if d := id.Device; write && d != nil && d.LockedAt != nil && !id.Principal.Parent() && !kit.WorksLocked(ctx.Operation()) {
			_ = huma.WriteErr(api, ctx, http.StatusLocked, "This screen is locked. It needs a parent's PIN.")
			return
		}
		run := auth.With(ctx.Context(), id)
		if op := ctx.Operation(); op != nil && kit.IsReads(op) {
			// A route marked kit.Reads leaves no audit row for what it does,
			// so what it does is only reading: its store helpers refuse a
			// write (store.ReadOnly). The audit's own row is written with the
			// request's context, not this one.
			run = store.ReadOnly(run)
		}
		next(huma.WithContext(ctx, run))
	}
}

// audit writes every change made through the API into the log: what was
// asked, by whom and from where, how it was answered and why it was not
// done. It is outside authenticate, so a request that was refused before
// anyone was known is in the log too. A read is not logged unless the
// server failed it: reading changes nothing, and the wall reads all day.
// Nothing a request carried is kept: no body, no query, no header.
func (s *Server) audit(ctx huma.Context, next func(huma.Context)) {
	started := s.home.Clock.Now()
	with, note := kit.WithAudit(ctx.Context())
	// A reader who leaves is not a failure, for a read, and a route marked
	// kit.Reads is one: known before the handler runs, for kit.Fail.
	note.Read = ctx.Method() == http.MethodGet || ctx.Method() == http.MethodHead || ctx.Method() == http.MethodOptions
	if op := ctx.Operation(); op != nil && kit.OnlyReads(op) {
		note.Read = true
	}
	// Any call a handler makes to an outside system is kept with its line.
	with, calls := kit.Traced(with)
	// It is written as the status is set, before the answer goes out: by
	// the time someone hears back, what they did is in the log.
	next(&auditedRequest{request: huma.WithContext(ctx, with), record: func(status int) {
		s.recordRequest(with, ctx, note, calls, started, status)
	}})
}

func (s *Server) recordRequest(
	ctx context.Context, req huma.Context, note *kit.Audit, calls *outside.Trace, started time.Time, status int,
) {
	op, method := req.Operation(), req.Method()
	_, changes := kit.ToldBy(op)
	read := kit.OnlyReads(op)
	// A read leaves no row unless it failed. A route marked kit.Reads still
	// leaves the row for a refusal about who asked (401, 403, 423): that is
	// what a parent looks for in the log, and it is rare.
	if read && !changes && status < http.StatusInternalServerError && (!kit.IsReads(op) || !kit.ReadsLogs(status)) {
		return
	}
	// A reader who left (a tab that moved on, a dropped connection) cancels
	// the request, and whatever the server was reading then fails with it.
	// Nothing broke and nobody hears the answer, so it is not an error.
	if read && !changes && kit.ClientLeft(ctx, note.Err) {
		return
	}
	module, _ := kit.ModuleOf(op)
	if module == "" {
		module = platformModule
	}
	entry := kit.Entry{
		Source: kit.SourceAPI, Module: module, Kind: op.OperationID, Started: started, Actor: &note.Who, Calls: calls,
		Title: requestWords(status),
		Code:  kit.CodeOfStatus(status), Refused: status < http.StatusInternalServerError,
		Facts: []kit.Fact{
			{Label: "method", Value: method},
			{Label: "path", Value: req.URL().Path},
			kit.Count("status", status),
			{Label: "operation", Value: op.Summary},
		},
	}
	if note.ParentPIN {
		entry.Facts = append(entry.Facts, kit.Fact{Label: "signed in", Value: "a parent PIN for this request"})
	}
	entry.Facts = append(entry.Facts, note.Facts()...)
	if entry.Code != "" {
		entry.Err = note.Err
		if entry.Err == nil {
			entry.Err = errors.New(http.StatusText(status))
		} else if code := kit.CodeOf(note.Err); status >= http.StatusInternalServerError && code != kit.CodeInternal {
			// A failure to reach an outside system says so.
			entry.Code = code
		}
	}
	// The caller may have gone; the record is still owed.
	if err := kit.Record(context.WithoutCancel(ctx), s.home, entry); err != nil {
		s.log.Error("could not write the audit log", "error", err, "operation", op.OperationID)
	}
}

// auditedRequest is a request that is recorded as its status is set.
type auditedRequest struct {
	request
	record   func(status int)
	recorded bool
}

// Unwrap lets humago.Unwrap reach the request and writer under it, as a
// socket's upgrade needs.
func (a *auditedRequest) Unwrap() huma.Context { return a.request }

// SetStatus records the request the first time.
func (a *auditedRequest) SetStatus(code int) {
	if !a.recorded {
		a.recorded = true
		a.record(code)
	}
	a.request.SetStatus(code)
}

// requestWords is a request's message in the log. What was asked and how it
// was answered are the entry's method, path and status.
func requestWords(status int) string {
	switch {
	case status >= http.StatusInternalServerError:
		return "Request failed"
	case status >= http.StatusBadRequest:
		return "Request refused"
	default:
		return "Request completed"
	}
}

// platformModule is the module the platform's own endpoints are logged
// under.
const platformModule = "platform"

func cookieValue(ctx huma.Context, name string) string {
	c, err := huma.ReadCookie(ctx, name)
	if err != nil {
		return ""
	}
	return c.Value
}

// sameOrigin is the cross-site check for writes: a request that carries an
// Origin must come from the host it was sent to, or from PUBLIC_URL. With
// SameSite cookies this is the CSRF defense. A request with no Origin (curl,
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

// tell publishes what an operation declared with kit.Tells, once its handler
// has answered without an error and before the answer is written: a screen
// never hears of a change the server refused, and whoever made the change
// has been told of it by the time they hear back.
//
// It stamps every request, reads included, with the module that registered
// its operation (kit.WithReader), which only ListsKit.NamesOf reads.
//
// It also writes what a write's handler logged for people (kit.Logs), at the
// same moment and only then, so a refused or failed write logs nothing and a
// read never logs. A write that logged then tells log.added on the log
// topic, after its own event, which it leaves as it is.
func (s *Server) tell(ctx huma.Context, next func(huma.Context)) {
	module, _ := kit.ModuleOf(ctx.Operation())
	if module == "" {
		module = platformModule
	}
	read := kit.WithReader(ctx.Context(), module)
	if m := ctx.Method(); m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions {
		next(huma.WithContext(ctx, read))
		return
	}
	what, tells := kit.ToldBy(ctx.Operation())
	tells = tells && what.Event != ""
	with, lines := kit.WithLogLines(read, module)
	var saying *kit.Saying
	if tells {
		with, saying = kit.WithSaying(with)
	}
	next(&toldRequest{request: huma.WithContext(ctx, with), publish: func() {
		if tells {
			s.bus.Publish(with, events.Event{Type: what.Event, Topics: what.Topics, Data: saying.Data})
		}
		if s.writeLog(with, lines()) {
			s.bus.Publish(with, events.Event{Type: kit.LogAdded, Topics: []string{kit.LogTopic}})
		}
	}})
}

// writeLog stores what a write logged and says whether it stored anything.
// The caller may have gone; what they did is still owed to the log, and a
// log that cannot be written does not undo the write.
func (s *Server) writeLog(ctx context.Context, entries []store.PersonLogEntry) bool {
	if len(entries) == 0 {
		return false
	}
	if err := kit.WriteLog(context.WithoutCancel(ctx), s.home, entries); err != nil {
		kit.Log(ctx, s.log).Error("could not write a person's log", "error", err)
		return false
	}
	return true
}

// request is huma's, under a name that can be embedded beside its own
// Context method.
type request = huma.Context

// toldRequest is a request whose success is published as its status is set,
// which is the first thing a successful answer does.
type toldRequest struct {
	request
	publish func()
	told    bool
}

// Unwrap lets humago.Unwrap reach the request and writer under it, as a
// socket's upgrade needs.
func (t *toldRequest) Unwrap() huma.Context { return t.request }

// SetStatus publishes on the first success.
func (t *toldRequest) SetStatus(code int) {
	if code < http.StatusMultipleChoices && !t.told {
		t.told = true
		t.publish()
	}
	t.request.SetStatus(code)
}

// noStore marks every API answer uncacheable. What a reader is sent depends
// on who they are, and a shared wall browser must not keep it on disk.
func noStore(ctx huma.Context, next func(huma.Context)) {
	ctx.SetHeader("Cache-Control", "no-store")
	next(ctx)
}

// unmatchedRoute is what the log says for a path no route took, so a probe's
// raw path is never logged twice.
const unmatchedRoute = "unmatched"

// route is the matched pattern without its method: "/api/v1/goals/{id}".
func (r *statusRecorder) route() string {
	_, matched, found := strings.Cut(r.pattern, " ")
	if !found {
		matched = r.pattern
	}
	if matched == "" {
		return unmatchedRoute
	}
	return matched
}

// routeMux is the mux with the patterns it was given, which net/http does not
// tell: a test reads them to hold what is served outside the API.
type routeMux struct {
	*http.ServeMux
	patterns []string
}

// HandleFunc registers a handler and keeps its pattern.
func (m *routeMux) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	m.patterns = append(m.patterns, pattern)
	m.ServeMux.HandleFunc(pattern, handler)
}

// recordRoute is what the mux is wrapped in: the mux sets the pattern on the
// request it is handed, which only the handler outside it can read back.
func recordRoute(mux http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mux.ServeHTTP(w, r)
		if rec, ok := w.(*statusRecorder); ok {
			rec.pattern = r.Pattern
		}
	})
}

// pageMax is the most runes of a page's path the log keeps.
const pageMax = 120

// pageOf is the path of a Referer, for the log line, and nothing else of it:
// no host, no query, no fragment. It is text the caller chose, so control and
// invisible characters are dropped and it is cut short. A Referer that is not
// a URL is "".
func pageOf(referer string) string {
	if referer == "" {
		return ""
	}
	u, err := url.Parse(referer)
	if err != nil {
		return ""
	}
	out := make([]rune, 0, pageMax)
	for _, r := range u.Path {
		if !unicode.IsPrint(r) {
			continue
		}
		out = append(out, r)
		if len(out) == pageMax {
			break
		}
	}
	return string(out)
}
