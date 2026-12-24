package movies

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTheDetailsProbesShareOneBoundedContext(t *testing.T) {
	t.Parallel()
	kept := []Film{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}}
	t.Run("the probes carry a deadline inside the Sync's period", func(t *testing.T) {
		t.Parallel()
		var left []time.Duration
		ok := detailsWork(t.Context(), kept, nil, func(ctx context.Context, _ int64) error {
			at, has := ctx.Deadline()
			if !has {
				t.Error("a probe has no deadline")
			}
			left = append(left, time.Until(at))
			return errors.New("down")
		})
		if ok || len(left) != detailsProbes {
			t.Fatalf("ok %v after %d probes, want false after %d", ok, len(left), detailsProbes)
		}
		for _, d := range left {
			if d > detailsDeadline || detailsDeadline*2 > mirrorEvery {
				t.Errorf("probe left %v, deadline %v, period %v", d, detailsDeadline, mirrorEvery)
			}
		}
	})
	t.Run("a probe that hangs ends with the caller's context and counts as not read", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		calls := 0
		ok := detailsWork(ctx, kept, nil, func(ctx context.Context, _ int64) error {
			calls++
			<-ctx.Done()
			return ctx.Err()
		})
		if ok || calls > 1 {
			t.Fatalf("ok %v after %d probes, want false after at most one", ok, calls)
		}
	})
	t.Run("one that reads ends the step", func(t *testing.T) {
		t.Parallel()
		calls := 0
		ok := detailsWork(t.Context(), kept, map[int64]bool{1: true}, func(context.Context, int64) error {
			calls++
			if calls == 1 {
				return errors.New("down")
			}
			return nil
		})
		if !ok || calls != 2 {
			t.Fatalf("ok %v after %d probes, want true after 2", ok, calls)
		}
	})
}
