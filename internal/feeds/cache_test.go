package feeds

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestManyDistinctKeysDoNotGrowTheCachePastTheCap(t *testing.T) {
	t.Parallel()
	c := &cache[int]{max: 10}
	now := time.Unix(1000, 0)
	for i := range 500 {
		now = now.Add(time.Second)
		if _, _, _, err := c.get(context.Background(), now, time.Minute, fmt.Sprint("k", i), func(context.Context) (int, error) { return i, nil }); err != nil {
			t.Fatal(err)
		}
	}
	if got := c.size(); got > 10 {
		t.Fatalf("%d entries, cap 10", got)
	}
}

func TestEntriesUnusedForTheCeilingAreDropped(t *testing.T) {
	t.Parallel()
	c := &cache[int]{}
	now := time.Unix(1000, 0)
	ok := func(context.Context) (int, error) { return 1, nil }
	c.get(context.Background(), now, time.Minute, "a", ok)
	c.get(context.Background(), now.Add(keepCeiling+time.Hour), time.Minute, "b", ok)
	if got := c.size(); got != 1 {
		t.Fatalf("%d entries, want 1", got)
	}
}

func TestASlowKeyDoesNotHoldUpAnother(t *testing.T) {
	t.Parallel()
	c := &cache[int]{}
	now := time.Unix(1000, 0)
	release := make(chan struct{})
	started := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		c.get(context.Background(), now, time.Minute, "slow", func(context.Context) (int, error) {
			close(started)
			<-release
			return 1, nil
		})
	}()
	<-started
	done := make(chan struct{})
	go func() {
		c.get(context.Background(), now, time.Minute, "fast", func(context.Context) (int, error) { return 2, nil })
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("a read of another key waited on the slow one")
	}
	close(release)
	wg.Wait()
}

func TestReadsOfOneKeyMadeAtOnceMakeOneCall(t *testing.T) {
	t.Parallel()
	c := &cache[int]{}
	now := time.Unix(1000, 0)
	var calls atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.get(context.Background(), now, time.Minute, "k", func(context.Context) (int, error) {
				calls.Add(1)
				time.Sleep(10 * time.Millisecond)
				return 1, nil
			})
		}()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("%d calls, want 1", calls.Load())
	}
}

func TestAKeyFailingForMoreThanTheCeilingErrorsWithoutPanic(t *testing.T) {
	t.Parallel()
	var c cache[int]
	ctx := context.Background()
	t0 := time.Now()
	if _, _, _, err := c.get(ctx, t0, time.Minute, "k", func(context.Context) (int, error) { return 1, nil }); err != nil {
		t.Fatal(err)
	}
	fail := func(context.Context) (int, error) { return 0, fmt.Errorf("down") }
	// Within the ceiling the old answer is served as stale.
	if _, _, stale, err := c.get(ctx, t0.Add(time.Hour), time.Minute, "k", fail); err != nil || !stale {
		t.Fatalf("want stale answer, got stale=%v err=%v", stale, err)
	}
	// Past the ceiling the answer is dropped, so the error comes through.
	if _, _, _, err := c.get(ctx, t0.Add(keepCeiling+time.Hour), time.Minute, "k", fail); err == nil {
		t.Fatal("want an error")
	}
	// The slot still works afterwards.
	if v, _, _, err := c.get(ctx, t0.Add(keepCeiling+2*time.Hour), time.Minute, "k", func(context.Context) (int, error) { return 2, nil }); err != nil || v != 2 {
		t.Fatalf("got %v %v", v, err)
	}
}
