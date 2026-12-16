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
	for _, name := range []string{left, young, inUse, template} {
		if _, err := conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, _ = conn.Exec(context.Background(), "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
		})
	}
	holder, err := pgx.Connect(ctx, urlFor(t, admin, inUse))
	if err != nil {
		t.Fatal(err)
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
