// Package app assembles the process: configuration, the store, every
// service, the HTTP handler, the server and the background jobs.
//
// It is the only package that knows about all of them. cmd/homedashboard is
// a thin shell over it: Serve runs the server, and CLI runs the commands a
// person types on the host (seed, device add, parent add, pin reset).
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/config"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/httpapi"
	"github.com/coltoneshaw/homedashboard/internal/httpserver"
	"github.com/coltoneshaw/homedashboard/internal/idle"
	mockgoogle "github.com/coltoneshaw/homedashboard/internal/mock/google"
	mockimmich "github.com/coltoneshaw/homedashboard/internal/mock/immich"
	"github.com/coltoneshaw/homedashboard/internal/mock/ynab"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// App is the assembled process, before anything is listening.
type App struct {
	Config  config.Config
	Log     *slog.Logger
	Clock   clock.Clock
	DB      *store.DB
	Bus     *events.Bus
	Auth    *auth.Service
	Modules *modules.Registry
	// DrainDelay is how long Run answers readiness with 503 before it closes
	// the listener. It starts as Config.DrainDelay.
	DrainDelay time.Duration
	// SetupOut is where the setup code is printed: the process's stderr, so
	// that in a container it is the boot log and on a host the terminal. It is
	// never the logger, so no log handler can carry the code.
	SetupOut io.Writer

	// drainWait returns what ends the drain. Nil means a timer of DrainDelay;
	// a test sets it to end the drain on its own signal.
	drainWait func(time.Duration) <-chan time.Time
	// wrap, when set, wraps the handler Run serves. Tests put a slow route in
	// front of the real ones.
	wrap func(http.Handler) http.Handler

	api *httpapi.Server
}

// New connects to the database and builds every service. It does not migrate
// and does not listen. Call Close when done.
func New(ctx context.Context, cfg config.Config, version string, log *slog.Logger) (*App, error) {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	clk := clock.System()
	if !cfg.ClockFixed.IsZero() {
		clk = clock.Fixed(cfg.ClockFixed)
		log.Warn("the clock is fixed: for development and screenshots only", "at", cfg.ClockFixed)
	}

	db, err := store.Open(ctx, cfg.DatabaseURL, log, clk)
	if err != nil {
		return nil, err
	}
	if err := refuseRealConnections(ctx, cfg, db); err != nil {
		db.Close()
		return nil, err
	}
	return assemble(cfg, db, clk, version, log), nil
}

// The integrations a stand-in takes the place of.
const (
	ynabKey   = "ynab"
	googleKey = "google_calendar"
)

// refuseRealConnections stops a start with a stand-in's variable set over a
// database that holds a connection to that system which was not made against
// a stand-in: its token would be sent to whatever the variable names. A
// connection made against the stand-in is fine, so a second start works.
// Without the variable nothing is refused here: kit reads a stand-in's
// connection as needing to be made again and never sends its token to the
// real system.
//
// A database with migrations still to apply holds no connection to read (the
// table may not exist yet, as on a first start with MIGRATE_ON_START), so
// nothing is refused here and Serve asks again once the schema is current.
func refuseRealConnections(ctx context.Context, cfg config.Config, db *store.DB) error {
	if cfg.MockYNABURL == "" && cfg.MockGoogleURL == "" {
		return nil
	}
	if pending, err := db.HasPending(ctx); err != nil {
		return fmt.Errorf("app: check for a stand-in's connections: %w", err)
	} else if pending {
		return nil
	}
	for _, in := range []struct{ key, name, variable, mock string }{
		{ynabKey, "YNAB", "MOCK_YNAB_URL", cfg.MockYNABURL},
		{googleKey, "Google Calendar", "MOCK_GOOGLE_URL", cfg.MockGoogleURL},
	} {
		if in.mock == "" {
			continue
		}
		accounts, err := db.IntegrationAccounts(ctx, in.key)
		if err != nil {
			return fmt.Errorf("app: check for a %s connection: %w", in.key, err)
		}
		for i := range accounts {
			if !accounts[i].StandIn {
				return fmt.Errorf("app: %s is set but this database holds a real %s connection. Unset %s, or use a database of your own", in.variable, in.name, in.variable)
			}
		}
	}
	return nil
}

// assemble builds everything over an open database. The order is fixed: the
// bus, then the modules (which fill in the shared sources and hang their
// sinks on the bus), then auth.
func assemble(cfg config.Config, db *store.DB, clk clock.Clock, version string, log *slog.Logger) *App {
	bus := events.NewBus(clk, log)
	// FromEnv has already refused a seal key that is not one.
	runtime, err := outside.NewRuntime(version, cfg.SealKey)
	if err != nil {
		runtime, _ = outside.NewRuntime(version, "")
	}
	if cfg.MockPublicURL != "" && cfg.MockYNABURL == "" && cfg.MockGoogleURL == "" {
		log.Warn("MOCK_PUBLIC_URL is set but neither MOCK_YNAB_URL nor MOCK_GOOGLE_URL is: it does nothing", "to", cfg.MockPublicURL)
	}
	if cfg.MockYNABURL != "" {
		for _, address := range []string{"https://api.ynab.com", "https://app.ynab.com"} {
			runtime.Reroute(address, cfg.MockYNABURL)
		}
		if cfg.MockPublicURL != "" {
			runtime.RerouteBrowser("https://app.ynab.com", cfg.MockPublicURL)
		}
		cfg.Secrets = cfg.Secrets.With(ynabKey, map[string]string{"CLIENT_ID": ynab.ClientID, "CLIENT_SECRET": ynab.ClientSecret})
		log.Warn("YNAB is rerouted to a stand-in with made-up data: for development only", "to", cfg.MockYNABURL)
	}
	if cfg.MockGoogleURL != "" {
		// Calendar is the one part of googleapis.com the stand-in has, so the
		// rest of it is left alone, and its path is kept.
		runtime.Reroute("https://accounts.google.com", cfg.MockGoogleURL)
		runtime.Reroute("https://oauth2.googleapis.com", cfg.MockGoogleURL)
		runtime.Reroute("https://www.googleapis.com/calendar", cfg.MockGoogleURL+"/calendar")
		if cfg.MockPublicURL != "" {
			runtime.RerouteBrowser("https://accounts.google.com", cfg.MockPublicURL)
		}
		cfg.Secrets = cfg.Secrets.With(googleKey, map[string]string{"CLIENT_ID": mockgoogle.ClientID, "CLIENT_SECRET": mockgoogle.ClientSecret})
		log.Warn("Google Calendar is rerouted to a stand-in with made-up data: for development only", "to", cfg.MockGoogleURL)
	}
	if cfg.MockImmichURL != "" {
		// Immich has no fixed address: a parent types their own. The stand-in
		// is the address the field defaults to, and the key is made up, so
		// the real one is never sent to it.
		runtime.Reroute(idle.StandInAddress, cfg.MockImmichURL)
		cfg.Secrets = cfg.Secrets.With(idle.ImmichKey, map[string]string{"API_KEY": mockimmich.APIKey})
		log.Warn("Immich is rerouted to a stand-in with made-up photos: for development only", "to", cfg.MockImmichURL)
	}
	registry := modules.New(home.Deps{
		DB:        db,
		Clock:     clk,
		Bus:       bus,
		Log:       log,
		Src:       &home.Sources{},
		PublicURL: cfg.PublicURL,
		Version:   version,
		Secrets:   cfg.Secrets,
		Outside:   runtime,
	})
	authSvc := auth.New(db, clk, log, auth.Config{
		CookieSecure:    cfg.CookieSecure,
		PublicURL:       cfg.PublicURL,
		SSOEnabled:      cfg.SSOEnabled,
		TrustedProxies:  cfg.TrustedProxies,
		SSOProxySecret:  cfg.SSOProxySecret,
		SSOSecretHeader: cfg.SSOSecretHeader,
		SSOUserHeader:   cfg.SSOUserHeader,
		SSOGroupsHeader: cfg.SSOGroupsHeader,
		SSOParentGroup:  cfg.SSOParentGroup,
		PinIdleTimeout:  cfg.PinIdleTimeout,
		PinMaxAge:       cfg.PinMaxAge,
	})
	return &App{Config: cfg, Log: log, Clock: clk, DB: db, Bus: bus, Auth: authSvc, Modules: registry, DrainDelay: cfg.DrainDelay, SetupOut: os.Stderr}
}

// Close releases the database connections.
func (a *App) Close() { a.DB.Close() }

// Handler returns the complete HTTP handler: the API and the embedded UI.
func (a *App) Handler() http.Handler {
	a.api = httpapi.New(httpapi.Deps{Home: a.Modules.Deps(), Modules: a.Modules, Auth: a.Auth})
	return a.api.Handler()
}

// EnsureSchema applies pending migrations when the configuration says to, and
// otherwise refuses to go on with a stale schema: by name, rather than in
// whatever query first touches a missing column. It also refuses a schema
// newer than this build knows, and, once the schema is current, a stand-in's
// variable set over a database that holds a real connection (New could not
// ask while migrations were pending). Serve and the commands that go on to
// use the database all pass through here.
func (a *App) EnsureSchema(ctx context.Context) error {
	if err := a.ensureSchema(ctx); err != nil {
		return err
	}
	return refuseRealConnections(ctx, a.Config, a.DB)
}

func (a *App) ensureSchema(ctx context.Context) error {
	// A schema newer than this build refuses in both modes: a rolled-back
	// image must not run on tables it does not understand.
	if err := a.DB.CheckSchemaNotAhead(ctx); err != nil {
		return err
	}
	if a.Config.MigrateOnStart {
		_, err := a.DB.Migrate(ctx, a.Log)
		return err
	}
	for told := false; ; {
		pending, err := a.DB.HasPending(ctx)
		if err != nil {
			return err
		}
		if !pending {
			return nil
		}
		if !a.Config.WaitForMigrations {
			return errors.New("the database has unapplied migrations: run `make migrate` " +
				"(or homedashboard-migrate up), or set MIGRATE_ON_START=true")
		}
		if !told {
			a.Log.Warn("the database has unapplied migrations: waiting for `make migrate`")
			told = true
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("app: waiting for migrations: %w", ctx.Err())
		case <-time.After(migrationPoll):
		}
	}
}

// migrationPoll is how often a waiting server looks again.
const migrationPoll = 2 * time.Second

// Run starts the modules that are switched on, serves on ln and runs the
// background jobs until ctx ends, then shuts all three down, giving in-flight requests the configured time to finish.
func (a *App) Run(ctx context.Context, ln net.Listener, version string) error {
	// Building the handler calls nothing that waits; each request brings its
	// own context, which nothing cancels but the client leaving.
	handler := a.Handler() //nolint:contextcheck // see above: nothing here takes a context
	if a.wrap != nil {
		handler = a.wrap(handler)
	}
	srv := httpserver.New(ln.Addr().String(), handler, httpserver.Defaults)
	defer a.api.EndStreams()

	if err := a.Modules.Start(ctx); err != nil {
		return err
	}

	jobsDone := make(chan struct{})
	go func() {
		defer close(jobsDone)
		worker.Run(ctx, append(a.Modules.Jobs(), auth.SetupJob(a.Auth, a.SetupOut)), a.Log)
	}()

	errc := make(chan error, 1)
	go func() {
		a.Log.Info("listening", "addr", ln.Addr().String(), "version", version, "public_url", a.Config.PublicURL)
		errc <- srv.Serve(ln)
	}()

	select {
	case err := <-errc:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	a.Log.Info("shutting down", "drain", a.DrainDelay)
	a.api.Drain()
	// Readiness now says 503; the listener stays open until the cluster has
	// stopped sending requests here.
	wait := time.After
	if a.drainWait != nil {
		wait = a.drainWait
	}
	select {
	case <-wait(a.DrainDelay):
	case err := <-errc:
		return fmt.Errorf("serve: %w", err)
	}
	// Only the event streams end here. A request in flight keeps an
	// uncanceled context and has the shutdown timeout to finish.
	a.api.EndStreams()
	// The process context is already done; shutdown needs one of its own.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), a.Config.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	<-jobsDone
	if err := a.Modules.Stop(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}

// Serve is the whole server: assemble, check the schema, listen, run.
func Serve(ctx context.Context, cfg config.Config, version string, log *slog.Logger) error {
	a, err := New(ctx, cfg, version, log)
	if err != nil {
		return err
	}
	defer a.Close()
	if err := a.EnsureSchema(ctx); err != nil {
		return err
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", cfg.ListenAddr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	return a.Run(ctx, ln, version)
}
