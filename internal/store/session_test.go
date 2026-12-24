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
