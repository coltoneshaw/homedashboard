// Package storetest gives each test a migrated scratch database of its own.
//
// TEST_DATABASE_URL must point at a Postgres the tests may create databases
// on. The Makefile sets it to the compose database (`make db-up`) and CI to its
// service container. When it is unset the test FAILS rather than skips: a
// silent skip reports green for a suite that never ran.
package storetest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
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
	db := openScratch(t, clk)
	if _, err := db.Migrate(t.Context(), nil); err != nil {
		t.Fatalf("migrate scratch database: %v", err)
	}
	return db
}

// OpenUnmigrated is Open without the migration, for tests about migrating.
func OpenUnmigrated(t *testing.T) *store.DB {
	t.Helper()
	return openScratch(t, clock.System())
}

func openScratch(t *testing.T, clk clock.Clock) *store.DB {
	t.Helper()
	admin := os.Getenv("TEST_DATABASE_URL")
	if admin == "" {
		t.Fatal("TEST_DATABASE_URL is not set: run `make db-up` and use `make test`, " +
			"or export it to a Postgres the tests may create databases on")
	}

	name := "test_" + randomSuffix(t)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		t.Fatalf("connect to TEST_DATABASE_URL: %v (is `make db-up` running?)", err)
	}
	defer func() { _ = conn.Close(context.Background()) }()
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		t.Fatalf("create scratch database: %v", err)
	}

	t.Cleanup(func() {
		// t.Context() is already cancelled by the time cleanups run.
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

	dsn, err := url.Parse(admin)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	dsn.Path = "/" + name
	db, err := store.Open(t.Context(), dsn.String(), nil, clk)
	if err != nil {
		t.Fatalf("open scratch database: %v", err)
	}
	// Registered after the drop, so it runs before it: cleanups are LIFO.
	t.Cleanup(db.Close)
	return db
}

func randomSuffix(t *testing.T) string {
	t.Helper()
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}
