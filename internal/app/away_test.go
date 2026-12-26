package app

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/config"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// TestAwayOffFromTheHost: the command turns away off with no server's help,
// tells a running copy, says so in the log and prints one line. Running it
// when away is already off is the same.
func TestAwayOffFromTheHost(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		away bool
	}{
		{"away is on", true},
		{"away is already off", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			db, address := storetest.OpenWithURL(t)
			other, err := store.Open(ctx, address, nil, clock.System())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(other.Close)
			a := newApp(t, db, clock.Fixed(testNow))
			if _, err := db.AwaySet(ctx, store.AwayParams{Away: tc.away}); err != nil {
				t.Fatal(err)
			}

			// A copy of the server that is running, with a screen open.
			running := events.NewBus(clock.System(), nil)
			select {
			case <-running.Bridge(ctx, other, nil):
			case <-time.After(10 * time.Second):
				t.Fatal("the running copy never listened")
			}
			screen, closeScreen := running.Subscribe()
			defer closeScreen()

			out, err := cli(t, a, "", "away", "off")
			if err != nil || out != "Away is off.\n" {
				t.Fatalf("away off: %q, %v", out, err)
			}
			got, err := db.AwayGet(ctx)
			if err != nil || got.On() || got.Since != nil || got.ByID != nil {
				t.Fatalf("away after the command: %+v, %v", got, err)
			}
			select {
			case e := <-screen:
				if e.Type != "away.changed" || strings.Join(e.Topics, " ") != "session" {
					t.Fatalf("the running copy heard %+v", e)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("the running copy never heard")
			}
			entries, err := db.LogEntries(ctx, store.LogFilter{Limit: 10})
			if err != nil || len(entries) != 1 {
				t.Fatalf("log: %+v, %v", entries, err)
			}
			if e := entries[0]; e.Module != "platform" || e.Kind != "away-off" || e.Title != "Ran homedashboard away off" || e.Level != store.LogInfo {
				t.Fatalf("log entry: %+v", e)
			}
		})
	}
}

// TestAwayOffRefusals: a flag is a typo, and nothing changes.
func TestAwayOffRefusals(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	a := newApp(t, db, clock.Fixed(testNow))
	if _, err := db.AwaySet(t.Context(), store.AwayParams{Away: true}); err != nil {
		t.Fatal(err)
	}
	if out, err := cli(t, a, "", "away", "off", "--reset"); !errors.Is(err, errUsage) || out != "" {
		t.Fatalf("away off --reset: %q, %v", out, err)
	}
	if got, err := db.AwayGet(t.Context()); err != nil || !got.On() {
		t.Fatalf("away after a refused command: %+v, %v", got, err)
	}
}

// TestAwayOffNeedsADatabaseNamed sets the environment, so it is not parallel:
// there is no default database the command could change by mistake.
func TestAwayOffNeedsADatabaseNamed(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	var out strings.Builder
	c := CLI{Out: &out, In: strings.NewReader("")}
	if err := c.Run(t.Context(), []string{"away", "off"}); !errors.Is(err, config.ErrNoDatabaseURL) || out.Len() != 0 {
		t.Fatalf("Run without DATABASE_URL: %q, %v", out.String(), err)
	}
}
