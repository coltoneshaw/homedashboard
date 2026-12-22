package storetest

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// TestASweepTakesOnlyWhatAKilledRunLeft holds the one thing a run may drop
// that is not its own: a test database older than staleAfter that nobody is
// connected to. A young one, one in use, and a template are kept.
func TestASweepTakesOnlyWhatAKilledRunLeft(t *testing.T) {
	t.Parallel()
	admin := adminURL(t)
	ctx := t.Context()
	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })

	now := time.Now()
	stamp := func(at time.Time) string {
		return scratchPrefix + strconv.FormatInt(at.Unix(), 10) + "_" + randomSuffix(t)
	}
	left, young, inUse := stamp(now.Add(-3*time.Hour)), stamp(now), stamp(now.Add(-3*time.Hour))
	template := TemplatePrefix + "sweep_" + randomSuffix(t)
	for _, name := range []string{left, young, template} {
		if _, err := conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, _ = conn.Exec(context.Background(), "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
		})
	}
	// Every other package's test binary sweeps this server at start, and one
	// landing between creating inUse and connecting to it drops it (old, nobody
	// connected). So create and connect together, and make it again if it
	// vanished. Once held, no sweep takes it.
	t.Cleanup(func() {
		_, _ = conn.Exec(context.Background(), "DROP DATABASE IF EXISTS "+pgx.Identifier{inUse}.Sanitize()+" WITH (FORCE)")
	})
	var holder *pgx.Conn
	for attempt := 0; ; attempt++ {
		if _, err := conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{inUse}.Sanitize()); err != nil {
			t.Fatal(err)
		}
		h, err := pgx.Connect(ctx, urlFor(t, admin, inUse))
		if err == nil {
			holder = h
			break
		}
		if attempt >= 20 {
			t.Fatal(err)
		}
		_, _ = conn.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{inUse}.Sanitize()+" WITH (FORCE)")
	}
	if err := sweep(admin, now); err != nil {
		t.Fatal(err)
	}
	_ = holder.Close(context.Background())

	for name, want := range map[string]bool{left: false, young: true, inUse: true, template: true} {
		var exists bool
		if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if exists != want {
			t.Errorf("%s: kept is %v, want %v", name, exists, want)
		}
	}
}

// TestOnlyTheNamedTestServerIsUsed holds the refusal that keeps tests off
// real data and off another worker's server: the server's cluster_name must
// be exactly the expected one, and the expected one must name a test server.
// It needs no server.
func TestOnlyTheNamedTestServerIsUsed(t *testing.T) {
	t.Parallel()
	if got := wantCluster(""); got != DefaultCluster {
		t.Errorf("wantCluster(\"\") = %q, want %q", got, DefaultCluster)
	}
	if got := wantCluster("homedashboard-test-w2"); got != "homedashboard-test-w2" {
		t.Errorf("wantCluster(w2) = %q, want it unchanged", got)
	}

	for _, c := range []struct {
		name, got, want string
		ok              bool
	}{
		{"the shared server", "homedashboard-test", "homedashboard-test", true},
		{"a worker's own server", "homedashboard-test-w1", "homedashboard-test-w1", true},
		{"the dev server, which has no cluster_name", "", "homedashboard-test", false},
		{"another worker's server", "homedashboard-test-w2", "homedashboard-test-w1", false},
		{"the shared server for a worker", "homedashboard-test", "homedashboard-test-w1", false},
		{"a worker's server for the shared one", "homedashboard-test-w1", "homedashboard-test", false},
		{"a name that only starts the same", "homedashboard-testing", "homedashboard-test", false},
		{"a server named by a stray TEST_DB_CLUSTER", "homedashboard", "homedashboard", false},
		{"a look-alike TEST_DB_CLUSTER", "homedashboard-testx", "homedashboard-testx", false},
	} {
		err := isTestServer(c.got, c.want)
		if (err == nil) != c.ok {
			t.Errorf("%s: isTestServer(%q, %q) = %v, want ok %v", c.name, c.got, c.want, err, c.ok)
		}
	}
}
