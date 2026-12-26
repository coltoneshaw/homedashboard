package kit

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// A failed sync that declares RetryAfter is tried again in doubling steps up
// to its usual pace, and goes back to that pace once it answers.
func TestAFailedSyncIsTriedAgainSooner(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(time.Date(2026, 12, 14, 16, 5, 0, 0, time.UTC))
	db := storetest.OpenAt(t, clk)
	runtime, err := outside.NewRuntime("test", "")
	if err != nil {
		t.Fatal(err)
	}
	var (
		runs int
		down error
	)
	integration := home.Integration{Key: "hear", Name: "Hearing", Module: "voice", Sync: &home.Sync{
		Every: 5 * time.Minute, RetryAfter: 10 * time.Second,
		Run: func(context.Context, *outside.Conn) (home.SyncReport, error) {
			runs++
			return home.SyncReport{}, down
		},
	}}
	d := home.Deps{
		DB: db, Clock: clk, Outside: runtime, Bus: events.NewBus(clk, nil), Log: slog.New(slog.DiscardHandler),
		Src: &home.Sources{Integrations: []home.Integration{integration}},
	}
	job := SyncJob(d, &integration)
	if job.Every != 10*time.Second {
		t.Fatalf("the job wakes every %v, want 10s", job.Every)
	}
	refused := errors.New("connection refused")

	for _, step := range []struct {
		name  string
		after time.Duration
		down  error
		runs  bool
	}{
		{"the first run fails", 0, refused, true},
		{"not before 10s", 9 * time.Second, refused, false},
		{"again at 10s", time.Second, refused, true},
		{"not before 20s", 19 * time.Second, refused, false},
		{"again at 20s", time.Second, refused, true},
		{"again at 40s", 40 * time.Second, refused, true},
		{"again at 80s", 80 * time.Second, refused, true},
		{"again at 160s", 160 * time.Second, refused, true},
		{"then no sooner than the usual pace", 299 * time.Second, refused, false},
		{"again at 5 minutes", time.Second, refused, true},
		{"still 5 minutes, and it answers", 5 * time.Minute, nil, true},
		{"healthy: no sooner than 5 minutes", 299 * time.Second, nil, false},
		{"healthy: at 5 minutes", time.Second, refused, true},
		{"a new failure starts at 10s again", 10 * time.Second, nil, true},
		{"and is healthy again", 10 * time.Second, nil, false},
	} {
		clk.Advance(step.after)
		down = step.down
		before := runs
		// The failure is the run's error; what is checked is whether it ran.
		_ = job.Run(t.Context())
		if ran := runs > before; ran != step.runs {
			t.Fatalf("%s: ran %v, want %v", step.name, ran, step.runs)
		}
	}
}
