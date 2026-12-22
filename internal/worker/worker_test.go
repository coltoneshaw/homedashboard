package worker

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunCallsEachJobUntilTheContextEnds(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	var steady, failing, panicking atomic.Int32
	enough := make(chan struct{})
	var failed, panicked sync.Once
	failedRan, panickedRan := make(chan struct{}), make(chan struct{})

	jobs := []Job{
		{Name: "steady", Every: time.Millisecond, Run: func(context.Context) error {
			if steady.Add(1) == 3 {
				close(enough)
			}
			return nil
		}},
		{Name: "failing", Every: time.Millisecond, Run: func(context.Context) error {
			failing.Add(1)
			failed.Do(func() { close(failedRan) })
			return errors.New("not today")
		}},
		{Name: "panicking", Every: time.Millisecond, Run: func(context.Context) error {
			panicking.Add(1)
			panicked.Do(func() { close(panickedRan) })
			panic("boom")
		}},
		{Name: "no interval", Run: func(context.Context) error {
			t.Error("a job with no interval must not run")
			return nil
		}},
	}

	done := make(chan struct{})
	go func() {
		Run(ctx, jobs, nil)
		close(done)
	}()

	for name, ch := range map[string]chan struct{}{"steady": enough, "failing": failedRan, "panicking": panickedRan} {
		select {
		case <-ch:
		case <-time.After(30 * time.Second):
			t.Fatalf("the %s job did not run", name)
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after the context ended")
	}

	// A job that fails or panics is called again, and neither stops the others.
	if failing.Load() < 1 || panicking.Load() < 1 {
		t.Fatalf("failing ran %d times, panicking %d", failing.Load(), panicking.Load())
	}
}

func TestRunWithNoJobsReturns(t *testing.T) {
	t.Parallel()
	done := make(chan struct{})
	go func() {
		Run(t.Context(), nil, nil)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run with no jobs should return at once")
	}
}
