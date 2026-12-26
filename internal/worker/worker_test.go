package worker

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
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

func TestGateRunsAJobOnlyWhenReady(t *testing.T) {
	t.Parallel()
	notReady := errors.New("cannot tell")
	cases := []struct {
		name    string
		ready   bool
		askErr  error
		wantRan bool
		wantErr bool
	}{
		{"ready", true, nil, true, false},
		{"not ready", false, nil, false, false},
		{"cannot tell", false, notReady, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			ran := false
			jobs := Gate([]Job{
				{Name: "job", Every: time.Minute, Run: func(context.Context) error { ran = true; return nil }},
				{Name: "no run", Every: time.Minute},
			}, func(context.Context) (bool, error) { return c.ready, c.askErr }, nil)
			err := jobs[0].Run(t.Context())
			if ran != c.wantRan || (err != nil) != c.wantErr {
				t.Errorf("ran %v err %v, want ran %v err %v", ran, err, c.wantRan, c.wantErr)
			}
			if c.wantErr && !errors.Is(err, notReady) {
				t.Errorf("err %v does not wrap the ask's", err)
			}
			if jobs[1].Run != nil || jobs[0].Name != "job" || jobs[0].Every != time.Minute {
				t.Errorf("gate changed more than Run: %+v", jobs)
			}
		})
	}
}

func TestGateLogsAWaitOnceAndTheReturnOnce(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	answers := []bool{false, false, false, true, true, false}
	n := 0
	jobs := Gate([]Job{{Name: "job", Every: time.Minute, Run: func(context.Context) error { return nil }}},
		func(context.Context) (bool, error) { n++; return answers[n-1], nil }, log)
	for range answers {
		if err := jobs[0].Run(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	waits := strings.Count(buf.String(), "job waits for the schema")
	runs := strings.Count(buf.String(), "job runs again")
	if waits != 2 || runs != 1 {
		t.Errorf("logged %d waits and %d returns, want 2 and 1:\n%s", waits, runs, buf.String())
	}
}
