package leader_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/leader"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// These tests wait on real time, in milliseconds (the options below), as the
// worker's own do: leadership is a matter of connections and intervals.

const step = 20 * time.Millisecond

// copyOf is one running copy: a runner over its own pool, counting its jobs.
type copyOf struct {
	runs    atomic.Int64
	leading atomic.Bool
	stopped atomic.Bool // its job's context was canceled
	cancel  context.CancelFunc
	done    chan struct{}
}

// start runs a copy. A copy that loses its place asks again after tryEvery:
// a test that kills the leader gives it a long one so the standby, which
// asks every step, is sure to be the one that takes over.
func start(t *testing.T, db *store.DB, name string, tryEvery time.Duration) *copyOf {
	t.Helper()
	c := &copyOf{done: make(chan struct{})}
	ctx, cancel := context.WithCancel(t.Context())
	c.cancel = cancel
	job := worker.Job{Name: "count", Every: step, Run: func(ctx context.Context) error {
		c.runs.Add(1)
		go func() { <-ctx.Done(); c.stopped.Store(true) }()
		return nil
	}}
	go func() {
		defer close(c.done)
		leader.Run(ctx, db, []worker.Job{job}, leader.Options{
			Name: name, TryEvery: tryEvery, PingEvery: step, PingTimeout: time.Second,
			OnChange: func(_ context.Context, state leader.State, _ error) { c.leading.Store(state == leader.Leading) },
		})
	}()
	t.Cleanup(func() { cancel(); <-c.done })
	return c
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for: %s", what)
		}
		time.Sleep(step / 2)
	}
}

func twoCopies(t *testing.T) (a, b *store.DB) {
	t.Helper()
	env := moduletest.New(t)
	return env.DB, env.Twin(t).DB
}

func TestOneCopyRunsTheJobsAndTheOtherTakesOver(t *testing.T) {
	t.Parallel()
	dbA, dbB := twoCopies(t)
	a := start(t, dbA, "leader-a", step)
	eventually(t, "A leads and runs", func() bool { return a.leading.Load() && a.runs.Load() > 1 })
	b := start(t, dbB, "leader-b", step)

	// B stands by: it runs nothing while A runs.
	time.Sleep(10 * step)
	if b.runs.Load() != 0 || b.leading.Load() {
		t.Fatalf("the standby ran %d jobs, leading %v", b.runs.Load(), b.leading.Load())
	}

	a.cancel()
	<-a.done
	eventually(t, "B takes over", func() bool { return b.leading.Load() && b.runs.Load() > 1 })
}

func TestALostSessionStopsTheJobsAndTheOtherTakesOver(t *testing.T) {
	t.Parallel()
	dbA, dbB := twoCopies(t)
	a := start(t, dbA, "leader-a", 2*time.Second)
	eventually(t, "A leads and runs", func() bool { return a.leading.Load() && a.runs.Load() > 1 })
	b := start(t, dbB, "leader-b", step)

	// End A's session, and only it: by its own name, in this test's database.
	err := store.Exec(t.Context(), dbB, "end a session",
		`SELECT pg_terminate_backend(pid) FROM pg_stat_activity
		 WHERE application_name = $1 AND datname = current_database() AND pid <> pg_backend_pid()`, "leader-a")
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, "A's jobs are told to stop", a.stopped.Load)
	eventually(t, "B takes over", func() bool { return b.leading.Load() && b.runs.Load() > 1 })
	// A is not the leader any more, and does not take the place back while
	// B holds it (it asks, and is refused).
	eventually(t, "A is on standby", func() bool { return !a.leading.Load() })
	before := a.runs.Load()
	time.Sleep(10 * step)
	if a.runs.Load() != before {
		t.Fatal("A ran jobs again while B leads")
	}
}
