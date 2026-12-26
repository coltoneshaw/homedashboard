// Package worker runs the background jobs: small functions called on an
// interval for as long as the server is up.
//
// A job is cheap and safe to call again. It runs once at start and then every
// Every; whatever it must do exactly once (publish "the day changed", send a
// webhook) it guards in the database, so correctness never depends on the
// interval being kept or on the process having stayed up.
package worker

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// Job is one background task.
type Job struct {
	// Name identifies the job in logs, such as "webhooks.deliver".
	Name string
	// Every is the interval between runs.
	Every time.Duration
	// Run does the work. An error is logged and the job runs again next time.
	Run func(ctx context.Context) error
}

// Run starts one goroutine per job and blocks until ctx is done and every job
// has returned.
func Run(ctx context.Context, jobs []Job, log *slog.Logger) {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	var wg sync.WaitGroup
	for _, job := range jobs {
		if job.Run == nil || job.Every <= 0 {
			log.Error("worker: job skipped, it needs a Run and a positive Every", "job", job.Name)
			continue
		}
		wg.Go(func() { loop(ctx, job, log) })
	}
	wg.Wait()
}

func loop(ctx context.Context, job Job, log *slog.Logger) {
	ticker := time.NewTicker(job.Every)
	defer ticker.Stop()
	for {
		runOnce(ctx, job, log)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// runOnce calls the job, turning a panic into a logged error: one broken job
// must not take the server, or the other jobs, down with it.
func runOnce(ctx context.Context, job Job, log *slog.Logger) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("worker: job panicked", "job", job.Name, "panic", fmt.Sprint(r))
		}
	}()
	if ctx.Err() != nil {
		return
	}
	if err := job.Run(ctx); err != nil && ctx.Err() == nil {
		log.Error("worker: job failed", "job", job.Name, "error", err)
	}
}

// Gate returns the jobs changed so that each run first asks ready, and
// skips that run when it says no. The server gates every job on the schema
// being at its build's version, so a job never runs against a schema that is
// moving under it. A job logs once when it starts waiting and once when it
// runs again, not on every skipped tick. A ready that fails fails the run.
func Gate(jobs []Job, ready func(ctx context.Context) (bool, error), log *slog.Logger) []Job {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	out := make([]Job, len(jobs))
	for i, job := range jobs {
		run := job.Run
		if run != nil {
			name := job.Name
			var waiting atomic.Bool
			job.Run = func(ctx context.Context) error {
				ok, err := ready(ctx)
				if err != nil {
					return fmt.Errorf("worker: ask whether to run: %w", err)
				}
				if !ok {
					if !waiting.Swap(true) {
						log.InfoContext(ctx, "job waits for the schema", "job", name)
					}
					return nil
				}
				if waiting.Swap(false) {
					log.InfoContext(ctx, "job runs again", "job", name)
				}
				return run(ctx)
			}
		}
		out[i] = job
	}
	return out
}
