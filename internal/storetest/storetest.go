// Package storetest gives each test a migrated scratch database of its own,
// so tests share nothing and may all run in parallel.
//
// The migrations run once: into a template database named for their
// content, which every test then clones. A clone is a file copy, so a test's
// database costs the same however many migrations there come to be. The
// template is shared by every package's tests and every run, and is rebuilt
// by whoever first notices the migrations changed.
//
// TEST_DATABASE_URL must point at a test Postgres: the compose service
// test-db, which `make test` starts, here and in CI. Without WORKER that is
// one server every checkout shares; a worker has one of its own. Each test's
// database is its own, named for when it was made, and a run sweeps away what
// a killed run left behind (sweep). A test refuses any server whose
// cluster_name is not exactly the one TEST_DB_CLUSTER names (DefaultCluster
// when unset), so it can never make its databases on the dev server and the
// family's data, nor on another worker's test server.
// When it is unset the test FAILS rather than skips: a silent skip reports
// green for a suite that never ran.
package storetest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Open returns a store on a fresh database, migrated to the latest version
// and dropped when the test ends. It runs on the system clock; a test about
// time uses OpenAt.
func Open(t *testing.T) *store.DB {
	t.Helper()
	return OpenAt(t, clock.System())
}

// OpenAt is Open with the store stamping its writes from clk. Hand the same
// clock to whatever is under test, so the rows and the code reading them
// agree on what "now" is.
func OpenAt(t *testing.T, clk clock.Clock) *store.DB {
	t.Helper()
	db, _ := openScratch(t, clk, template(t))
	return db
}

// OpenAtWithURL is OpenAt that also gives the address of the database, for
// a test that opens a second pool on it (apitest's Twin).
func OpenAtWithURL(t *testing.T, clk clock.Clock) (db *store.DB, address string) {
	t.Helper()
	return openScratch(t, clk, template(t))
}

// OpenWithURL is Open that also gives the address of the database, for a test
// that starts the whole app against it (app.New takes an address).
func OpenWithURL(t *testing.T) (db *store.DB, address string) {
	t.Helper()
	return openScratch(t, clock.System(), template(t))
}

// OpenUnmigrated is Open without the migration, for tests about migrating.
func OpenUnmigrated(t *testing.T) *store.DB {
	t.Helper()
	db, _ := openScratch(t, clock.System(), "")
	return db
}

// DefaultCluster is the cluster_name of the shared test server (compose.yaml,
// test-db). A worker's own server is named DefaultCluster + "-w<N>", and the
// Makefile hands that name to the tests in TEST_DB_CLUSTER. A server whose
// name is not the expected one is not one the tests may use.
const DefaultCluster = "homedashboard-test"

// wantCluster is the cluster_name the tests expect, from the value of
// TEST_DB_CLUSTER: DefaultCluster when it is empty.
func wantCluster(env string) string {
	if env == "" {
		return DefaultCluster
	}
	return env
}

// isTestServer refuses unless got, the server's cluster_name, is exactly
// want. want itself must name a test server, DefaultCluster or a name that
// starts with DefaultCluster + "-", so a stray TEST_DB_CLUSTER cannot declare
// some other server one.
func isTestServer(got, want string) error {
	if want != DefaultCluster && !strings.HasPrefix(want, DefaultCluster+"-") {
		return fmt.Errorf("TEST_DB_CLUSTER is %q, which does not name a test server (want %q or %q followed by a suffix): "+
			"use `make test`, or export TEST_DB_CLUSTER as the Makefile does", want, DefaultCluster, DefaultCluster+"-")
	}
	if got != want {
		return fmt.Errorf("TEST_DATABASE_URL is not the test server it should be (cluster_name %q, want %q): "+
			"the tests make and drop databases, and will not do it on a server that may hold real data or another worker's tests. "+
			"Use `make test`, or export TEST_DATABASE_URL and TEST_DB_CLUSTER as the Makefile does (make ports)", got, want)
	}
	return nil
}

var (
	checkOnce sync.Once
	errCheck  error
)

// scratchPrefix starts the name of every test's database; the Unix time it
// was made follows, then a random part.
const scratchPrefix = "test_"

// staleAfter is how old a test database must be before a run takes it for
// one a killed run left behind. No test runs this long, and every checkout
// shares the server, so anything younger may be another run's.
const staleAfter = 2 * time.Hour

// adminURL is the Postgres the tests may create databases on, once it has
// said it is a test server.
func adminURL(t *testing.T) string {
	t.Helper()
	admin := os.Getenv("TEST_DATABASE_URL")
	if admin == "" {
		t.Fatal("TEST_DATABASE_URL is not set: use `make test`, " +
			"or start the test server with `make test-db-up` and export TEST_DATABASE_URL and TEST_DB_CLUSTER as the Makefile does")
	}
	checkOnce.Do(func() {
		if errCheck = checkTestServer(admin); errCheck == nil {
			errCheck = sweep(admin, time.Now())
		}
	})
	if errCheck != nil {
		t.Fatal(errCheck)
	}
	return admin
}

// sweep drops the test databases a killed run left behind: those made more
// than staleAfter ago that nobody is connected to. Templates are kept: one
// built from other migrations may be another checkout's.
func sweep(admin string, now time.Time) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		return fmt.Errorf("connect to TEST_DATABASE_URL: %w", err)
	}
	defer func() { _ = conn.Close(context.Background()) }()
	rows, err := conn.Query(ctx, `
		SELECT datname FROM pg_database d
		WHERE datname LIKE 'test\_%'
		  AND NOT EXISTS (SELECT 1 FROM pg_stat_activity a WHERE a.datname = d.datname)`)
	if err != nil {
		return fmt.Errorf("list test databases: %w", err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("list test databases: %w", err)
	}
	for _, name := range names {
		made, ok := madeAt(name)
		if !ok || now.Sub(made) < staleAfter {
			continue
		}
		// Without FORCE: a run that has connected since keeps its database,
		// and the refusal is not an error; the next sweep tries again.
		_, _ = conn.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize())
	}
	return nil
}

// madeAt reads the time a test database was made from its name; false for
// a name that does not hold one.
func madeAt(name string) (time.Time, bool) {
	rest, ok := strings.CutPrefix(name, scratchPrefix)
	if !ok {
		return time.Time{}, false
	}
	stamp, _, ok := strings.Cut(rest, "_")
	if !ok {
		return time.Time{}, false
	}
	secs, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	return time.Unix(secs, 0), true
}

// checkTestServer refuses a server that is not a test server: the dev
// database, or anything else a stray TEST_DATABASE_URL points at.
func checkTestServer(admin string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		return fmt.Errorf("connect to TEST_DATABASE_URL: %w (is `make test-db-up` running?)", err)
	}
	defer func() { _ = conn.Close(context.Background()) }()
	var cluster string
	if err := conn.QueryRow(ctx, `SELECT current_setting('cluster_name')`).Scan(&cluster); err != nil {
		return fmt.Errorf("ask TEST_DATABASE_URL what it is: %w", err)
	}
	return isTestServer(cluster, wantCluster(os.Getenv("TEST_DB_CLUSTER")))
}

// urlFor is the admin URL pointed at another database on the same server.
func urlFor(t *testing.T, admin, database string) string {
	t.Helper()
	dsn, err := url.Parse(admin)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	dsn.Path = "/" + database
	return dsn.String()
}

// TemplatePrefix starts the name of every template database. `make
// test-db-clean` drops them by it.
const TemplatePrefix = "hdtest_tmpl_"

var (
	templateOnce sync.Once
	templateName string
	errTemplate  error
)

// template returns the name of the migrated database tests clone, building
// it when this is the first test anywhere to want these migrations.
func template(t *testing.T) string {
	t.Helper()
	admin := adminURL(t)
	templateOnce.Do(func() {
		templateName = TemplatePrefix + store.MigrationsHash()[:16]
		errTemplate = buildTemplate(admin, templateName, func(database string) string { return urlFor(t, admin, database) })
	})
	if errTemplate != nil {
		t.Fatalf("build the template database: %v (is `make test-db-up` running?)", errTemplate)
	}
	return templateName
}

// buildTemplate makes the template unless it is there. Other packages' test
// binaries ask at the same moment, so one advisory lock makes them take
// turns, and the template only appears under its name once it is whole: it
// is migrated under another name and renamed.
func buildTemplate(admin, name string, urlOf func(string) string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		return fmt.Errorf("connect to TEST_DATABASE_URL: %w", err)
	}
	defer func() { _ = conn.Close(context.Background()) }()

	// The lock is the session's: it goes when conn closes.
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(hashtext($1))`, name); err != nil {
		return fmt.Errorf("take the template lock: %w", err)
	}
	var exists bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&exists); err != nil {
		return fmt.Errorf("look for the template: %w", err)
	}
	if exists {
		return nil
	}

	building := name + "_building"
	// One left by a run that was killed half way.
	if _, err := conn.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{building}.Sanitize()+" WITH (FORCE)"); err != nil {
		return fmt.Errorf("drop a half-built template: %w", err)
	}
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{building}.Sanitize()); err != nil {
		return fmt.Errorf("create the template: %w", err)
	}
	db, err := store.Open(ctx, urlOf(building), nil, clock.System())
	if err != nil {
		return fmt.Errorf("open the template: %w", err)
	}
	_, err = db.Migrate(ctx, nil)
	// Nothing may be connected to a database while it is renamed or cloned.
	db.Close()
	if err != nil {
		return fmt.Errorf("migrate the template: %w", err)
	}
	_, err = conn.Exec(ctx, "ALTER DATABASE "+pgx.Identifier{building}.Sanitize()+" RENAME TO "+pgx.Identifier{name}.Sanitize())
	if err != nil {
		return fmt.Errorf("name the template: %w", err)
	}
	return nil
}

// openScratch makes a database for one test and drops it when the test
// ends: a clone of from, or an empty one when from is "".
func openScratch(t *testing.T, clk clock.Clock, from string) (db *store.DB, address string) {
	t.Helper()
	admin := adminURL(t)

	name := scratchPrefix + strconv.FormatInt(time.Now().Unix(), 10) + "_" + randomSuffix(t)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		t.Fatalf("connect to TEST_DATABASE_URL: %v (is `make test-db-up` running?)", err)
	}
	defer func() { _ = conn.Close(context.Background()) }()
	create := "CREATE DATABASE " + pgx.Identifier{name}.Sanitize()
	if from != "" {
		create += " TEMPLATE " + pgx.Identifier{from}.Sanitize()
	}
	if _, err := conn.Exec(ctx, create); err != nil {
		t.Fatalf("create scratch database: %v", err)
	}

	t.Cleanup(func() {
		// t.Context() is already canceled by the time cleanups run.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c, err := pgx.Connect(ctx, admin)
		if err != nil {
			t.Errorf("drop scratch database: %v", err)
			return
		}
		defer func() { _ = c.Close(ctx) }()
		if _, err := c.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)"); err != nil {
			t.Errorf("drop scratch database: %v", err)
		}
	})

	address = urlFor(t, admin, name)
	db, err = store.Open(t.Context(), address, nil, clk)
	if err != nil {
		t.Fatalf("open scratch database: %v", err)
	}
	// Registered after the drop, so it runs before it: cleanups are LIFO.
	t.Cleanup(db.Close)
	return db, address
}

func randomSuffix(t *testing.T) string {
	t.Helper()
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

// PretendNewerSchema records one more applied migration, at version, in the
// database at address: the state a rolled-back image finds.
func PretendNewerSchema(t *testing.T, address string, version int64) {
	t.Helper()
	ctx := t.Context()
	conn, err := pgx.Connect(ctx, address)
	if err != nil {
		t.Fatalf("storetest: connect: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()
	if _, err := conn.Exec(ctx, "INSERT INTO goose_db_version (version_id, is_applied) VALUES ($1, true)", version); err != nil {
		t.Fatalf("storetest: newer schema: %v", err)
	}
}
