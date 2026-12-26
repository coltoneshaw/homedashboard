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
	"slices"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/config"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/httpapi"
	"github.com/coltoneshaw/homedashboard/internal/httpserver"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/leader"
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
	var on []home.StandIn
	for _, in := range modules.StandIns() {
		if cfg.MockURL(in.Variable) != "" {
			on = append(on, in)
		}
	}
	if len(on) == 0 {
		return nil
	}
	if pending, err := db.HasPending(ctx); err != nil {
		return fmt.Errorf("app: check for a stand-in's connections: %w", err)
	} else if pending {
		return nil
	}
	for _, in := range on {
		accounts, err := db.IntegrationAccounts(ctx, in.Key)
		if err != nil {
			return fmt.Errorf("app: check for a %s connection: %w", in.Key, err)
		}
		for i := range accounts {
			if !accounts[i].StandIn {
				return fmt.Errorf("app: %s is set but this database holds a real %s connection. Unset %s, or use a database of your own", in.Variable, in.Name, in.Variable)
			}
		}
	}
	return nil
}

// rerouteStandIns sends each integration whose stand-in variable is set to
// its stand-in, and gives it the stand-in's made-up secrets in place of the
// environment's, so a real secret is never sent there. What to reroute is
// each module's declaration (modules.StandIns), not a name here.
func rerouteStandIns(cfg *config.Config, runtime *outside.Runtime, log *slog.Logger) {
	var browser []string
	for _, in := range modules.StandIns() {
		if len(in.Browser) > 0 {
			browser = append(browser, in.Variable)
		}
	}
	if cfg.MockPublicURL != "" && !slices.ContainsFunc(browser, func(v string) bool { return cfg.MockURL(v) != "" }) {
		log.Warn("MOCK_PUBLIC_URL is set but neither "+strings.Join(browser, " nor ")+" is: it does nothing", "to", cfg.MockPublicURL)
	}
	for _, in := range modules.StandIns() {
		to := cfg.MockURL(in.Variable)
		if to == "" {
			continue
		}
		for _, route := range in.Routes {
			runtime.Reroute(route.From, to+route.Path)
		}
		if cfg.MockPublicURL != "" {
			for _, address := range in.Browser {
				runtime.RerouteBrowser(address, cfg.MockPublicURL)
			}
		}
		cfg.Secrets = cfg.Secrets.With(in.Key, in.Secrets)
		log.Warn(in.Name+" is rerouted to a stand-in with made-up "+in.Made+": for development only", "to", to)
	}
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
	rerouteStandIns(&cfg, runtime, log)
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

// jobsNotice is the parents' notice that this copy's jobs are not running.
const jobsNotice = "admin.jobs"

// leaderChanged writes into Admin's log which way this copy went, and keeps a
// notice up for the parents while it cannot run the jobs at all.
func (a *App) leaderChanged(ctx context.Context, state leader.State, why error) {
	d := a.Modules.Deps()
	entry := kit.Entry{Module: "platform", Kind: "leader"}
	switch state {
	case leader.Leading:
		entry.Title, entry.Detail = "Running the jobs", "This copy of the server runs the timer jobs."
	case leader.Standby:
		entry.Title, entry.Detail = "Standing by", "Another copy of the server holds the lock and runs the timer jobs."
	case leader.Lost:
		entry.Title, entry.Detail = "Stopped the jobs", "Lost the database connection the jobs depend on. Trying again."
	case leader.Trouble:
		entry.Title = "Jobs are not running"
		entry.Detail = "The database refused the connection the timer jobs need, several times in a row. Syncs, the day change and the clean-ups wait until it is let through."
		entry.Err = why
	}
	if err := kit.Record(ctx, d, entry); err != nil && ctx.Err() == nil {
		a.Log.Warn("leader: could not write the log", "error", err)
	}
	var err error
	switch state {
	case leader.Trouble:
		_, err = kit.Raise(ctx, d, store.NoticeParams{
			Type: jobsNotice, Subject: "leader", Title: "Jobs are not running",
			Detail: "The database refused a connection the timer jobs need. Syncs wait until it is let through.",
		}, kit.ForParents())
	case leader.Leading, leader.Standby:
		err = kit.Clear(ctx, d, jobsNotice, "leader")
	case leader.Lost:
		// Still trying: what is up stays up.
	}
	if err != nil && ctx.Err() == nil {
		a.Log.Warn("leader: could not update the notice", "error", err)
	}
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

	// Other copies of the app hear what this one changes, and this one what
	// they change. The listener is a connection of its own, outside the pool.
	a.Bus.Bridge(ctx, a.DB, a.busChanged)

	if err := a.Modules.Start(ctx); err != nil {
		return err
	}

	jobsDone := make(chan struct{})
	go func() {
		defer close(jobsDone)
		// A job runs only while the schema is this build's: seed --reset can
		// unwind and rebuild it under a running server.
		jobs := worker.Gate(append(a.Modules.Jobs(), auth.SetupJob(a.Auth, a.SetupOut)), a.DB.SchemaAtBuild, a.Log)
		leader.Run(ctx, a.DB, jobs, leader.Options{Log: a.Log, OnChange: a.leaderChanged})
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

// busNotice is the parents' notice that this copy does not hear the others.
const busNotice = "admin.bus"

// busChanged writes into Admin's log, and raises or clears a notice for the
// parents, when the bridge cannot listen and when it can again.
func (a *App) busChanged(ctx context.Context, state events.State, why error) {
	d := a.Modules.Deps()
	entry := kit.Entry{Module: "platform", Kind: "bus"}
	switch state {
	case events.Trouble:
		entry.Title = "Not hearing other copies"
		entry.Detail = "The database would not give this copy the connection it listens on, several times in a row. Changes made on another copy reach this one's screens late, until it is let through."
		entry.Err = why
	case events.Listening:
		entry.Title, entry.Detail = "Hearing other copies", "This copy hears changes made on the other copies again."
	}
	if err := kit.Record(ctx, d, entry); err != nil && ctx.Err() == nil {
		a.Log.Warn("bus: could not write the log", "error", err)
	}
	var err error
	switch state {
	case events.Trouble:
		_, err = kit.Raise(ctx, d, store.NoticeParams{
			Type: busNotice, Subject: "bridge", Title: "Not hearing other copies",
			Detail: "This copy could not open the connection it listens on. Screens on it may be late until it is let through.",
		}, kit.ForParents())
	case events.Listening:
		err = kit.Clear(ctx, d, busNotice, "bridge")
	}
	if err != nil && ctx.Err() == nil {
		a.Log.Warn("bus: could not update the notice", "error", err)
	}
}
