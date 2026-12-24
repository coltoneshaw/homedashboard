package leader

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// These wait on real time, in milliseconds, as the leader's other tests do.

func TestACopyThatCannotOpenItsConnectionSaysSoThenLeads(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	var mu sync.Mutex
	var seen []State
	failures := 4 // the first four tries are refused
	flaky := func(ctx context.Context, name string) (*store.Session, error) {
		mu.Lock()
		defer mu.Unlock()
		if failures > 0 {
			failures--
			return nil, errors.New("too many connections")
		}
		return db.Session(ctx, name)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		run(ctx, flaky, nil, Options{
			TryEvery: 10 * time.Millisecond, PingEvery: 10 * time.Millisecond, FailAfter: 3,
			OnChange: func(_ context.Context, s State, err error) {
				if s == Trouble && err == nil {
					t.Error("trouble without its error")
				}
				mu.Lock()
				seen = append(seen, s)
				mu.Unlock()
			},
		})
	}()
	t.Cleanup(func() { cancel(); <-done })

	deadline := time.Now().Add(10 * time.Second)
	for {
		mu.Lock()
		got := slices.Clone(seen)
		mu.Unlock()
		if slices.Equal(got, []State{Trouble, Leading}) {
			return
		}
		if len(got) > 2 || time.Now().After(deadline) {
			t.Fatalf("states %v, want [Trouble Leading]: told once after three failures, then leading", got)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestAJobThatIgnoresItsContextDoesNotHoldTheCopy(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	release := make(chan struct{})
	started := make(chan struct{}, 1)
	job := worker.Job{Name: "stuck", Every: time.Hour, Run: func(context.Context) error {
		started <- struct{}{}
		<-release // ignores the context
		return nil
	}}
	t.Cleanup(func() { close(release) })

	ctx, cancel := context.WithCancel(t.Context())
	returned := make(chan struct{})
	go func() {
		defer close(returned)
		run(ctx, db.Session, []worker.Job{job}, Options{
			TryEvery: 10 * time.Millisecond, PingEvery: 10 * time.Millisecond, StopTimeout: 50 * time.Millisecond,
		})
	}()
	<-started
	cancel()
	select {
	case <-returned:
	case <-time.After(10 * time.Second):
		t.Fatal("the leader waited on a job that ignores its context")
	}
}
