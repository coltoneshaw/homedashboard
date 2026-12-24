package store_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// eventually asks again until the answer is yes or ten seconds pass: Postgres
// frees a closed session's locks a moment after the close returns, so "free
// at once" is never asserted.
func eventually(try func() (bool, error)) (bool, error) {
	deadline := time.Now().Add(10 * time.Second)
	for {
		got, err := try()
		if err != nil || got || time.Now().After(deadline) {
			return got, err
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestSessionLocks(t *testing.T) {
	t.Parallel()
	db, _ := storetest.OpenWithURL(t)
	ctx := t.Context()

	a, err := db.Session(ctx, "test-a")
	if err != nil {
		t.Fatal(err)
	}
	// Close is safe twice, so a step that fails early still frees it.
	t.Cleanup(func() { a.Close(context.WithoutCancel(ctx)) })
	b, err := db.Session(ctx, "test-b")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Close(context.WithoutCancel(ctx)) })

	for _, step := range []struct {
		name string
		do   func() (bool, error)
		want bool
	}{
		{"the first takes it", func() (bool, error) { return a.TryLock(ctx, store.LockJobsLeader) }, true},
		{"the second is refused", func() (bool, error) { return b.TryLock(ctx, store.LockJobsLeader) }, false},
		{"another name is another lock", func() (bool, error) { return b.TryLock(ctx, "other") }, true},
		{"once the first ends, the second gets it", func() (bool, error) {
			a.Close(ctx)
			// Postgres frees a session's locks a moment after the close returns.
			return eventually(func() (bool, error) { return b.TryLock(ctx, store.LockJobsLeader) })
		}, true},
	} {
		got, err := step.do()
		if err != nil || got != step.want {
			t.Fatalf("%s: got %v, %v; want %v", step.name, got, err, step.want)
		}
	}
}

func TestSessionShowsItsNameAndKeepsTheAddressOutOfErrors(t *testing.T) {
	t.Parallel()
	db, address := storetest.OpenWithURL(t)
	s, err := db.Session(t.Context(), "homedashboard-test-session")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close(context.WithoutCancel(t.Context())) })
	if err := s.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
	seen, err := store.QueryOne(t.Context(), db, "count sessions", store.Value[int],
		`SELECT count(*) FROM pg_stat_activity WHERE application_name = $1 AND datname = current_database()`,
		"homedashboard-test-session")
	if err != nil || seen != 1 {
		t.Fatalf("sessions named for the test: %d, %v; want 1", seen, err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = db.Session(ctx, "x")
	if err == nil {
		t.Fatal("a canceled context opened a session")
	}
	// The error names the user and database, never the address as given
	// (which carries the password) or a password field.
	for _, leak := range []string{address, "postgres://", "password="} {
		if strings.Contains(err.Error(), leak) {
			t.Fatalf("the error holds %q: %v", leak, err)
		}
	}
}

func TestHoldIsGivenBackByRelease(t *testing.T) {
	t.Parallel()
	db, _ := storetest.OpenWithURL(t)
	ctx := t.Context()

	release, held, err := db.Hold(ctx, store.LockSync("almanac"))
	if err != nil || !held {
		t.Fatalf("first hold: %v, %v", held, err)
	}
	if _, again, err := db.Hold(ctx, store.LockSync("almanac")); err != nil || again {
		t.Fatalf("a second hold of the same name: %v, %v; want refused", again, err)
	}
	if other, held, err := db.Hold(ctx, store.LockSync("strava")); err != nil || !held {
		t.Fatalf("another integration is another lock: %v, %v", held, err)
	} else {
		other(ctx)
	}
	release(ctx)
	var release2 func(context.Context)
	held, err = eventually(func() (bool, error) {
		var got bool
		release2, got, err = db.Hold(ctx, store.LockSync("almanac"))
		return got, err
	})
	if err != nil || !held {
		t.Fatalf("after release: %v, %v", held, err)
	}
	release2(ctx)
}

func TestWorkerStateAdvanceSaysWhoChangedIt(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := time.Date(2026, 12, 14, 16, 5, 0, 0, time.UTC)

	for _, step := range []struct {
		value          string
		changed, first bool
	}{
		{"2026-12-14", true, true},   // the first run makes it
		{"2026-12-14", false, false}, // the same day again: not changed
		{"2026-12-15", true, false},  // a new day: this run moved it
		{"2026-12-15", false, false},
	} {
		changed, first, err := db.WorkerStateAdvance(ctx, "day.test", at, "date", step.value)
		if err != nil || changed != step.changed || first != step.first {
			t.Fatalf("%s: changed %v first %v err %v; want %v %v", step.value, changed, first, err, step.changed, step.first)
		}
	}
}

func TestHoldGivesUpInsteadOfWaiting(t *testing.T) {
	t.Parallel()
	db, _ := storetest.OpenWithURL(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	release, held, err := db.Hold(ctx, store.LockSync("almanac"))
	if err == nil || held || release != nil {
		t.Fatalf("with no time to ask: held %v, error %v", held, err)
	}
}
