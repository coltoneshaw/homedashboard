package store_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	// 00104_setup_codes.sql: the one live code and an address's wrong tries.
	registerRoundTrip("104_setup_codes", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		now := db.Now()
		if ok, err := db.SetupCodeIssue(ctx, make([]byte, 32), now, now.Add(time.Hour), false); err != nil || !ok {
			t.Fatalf("issue: %v %v", ok, err)
		}
		if _, _, err := db.SetupAddressMiss(ctx, "203.0.113.1", now, now.Add(-15*time.Minute)); err != nil {
			t.Fatal(err)
		}
	})
}

// Wrong guesses made at once, from as many connections as there are copies
// and more, are each counted: the code dies at its cap and no guess is lost.
func TestSetupGuessesAtOnceAreAllCounted(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	now := db.Now()
	right := make([]byte, 32)
	right[0] = 1
	if _, err := db.SetupCodeIssue(ctx, right, now, now.Add(time.Hour), false); err != nil {
		t.Fatal(err)
	}
	const tries = 20
	var wg sync.WaitGroup
	for range tries + 10 {
		wg.Go(func() {
			if _, err := db.SetupCodeGuess(ctx, make([]byte, 32), now, tries); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	// The code is dead after the twentieth wrong guess, so the right one fails.
	if ok, err := db.SetupCodeGuess(ctx, right, now, tries); err != nil || ok {
		t.Fatalf("a dead code answered right: %v %v", ok, err)
	}
	// An address's tries at once are counted one by one too.
	var mu sync.Mutex
	seen := map[int]bool{}
	for range 12 {
		wg.Go(func() {
			n, _, err := db.SetupAddressMiss(ctx, "203.0.113.9", now, now.Add(-15*time.Minute))
			if err != nil {
				t.Error(err)
			}
			mu.Lock()
			seen[n] = true
			mu.Unlock()
		})
	}
	wg.Wait()
	if len(seen) != 12 {
		t.Fatalf("twelve tries at once were counted as %v", seen)
	}
}

// A code that is waiting, live or dead, is not replaced unless the caller says
// so; one that has lapsed is. A skew of seconds between two copies' clocks
// only moves the end of a code's life or a window by those seconds.
func TestSetupCodeIssueLeavesAWaitingCodeAlone(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	now := db.Now()
	one, two := make([]byte, 32), make([]byte, 32)
	one[0], two[0] = 1, 2
	for _, tc := range []struct {
		name  string
		at    time.Time
		force bool
		want  bool
	}{
		{"first", now, false, true},
		{"waiting", now.Add(time.Minute), false, false},
		{"forced", now.Add(time.Minute), true, true},
		{"lapsed", now.Add(2 * time.Hour), false, true},
	} {
		got, err := db.SetupCodeIssue(ctx, one, tc.at, tc.at.Add(time.Hour), tc.force)
		if err != nil || got != tc.want {
			t.Fatalf("%s: issued %v %v, want %v", tc.name, got, err, tc.want)
		}
	}
	if ok, _ := db.SetupCodeGuess(ctx, one, now.Add(2*time.Hour), 20); !ok {
		t.Fatal("the code issued last does not work")
	}
}

// The sweep drops windows that ran out and keeps the newest of the rest.
func TestSetupSweepKeepsTheNewestWindows(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	now := db.Now()
	since := now.Add(-15 * time.Minute)
	for i, addr := range []string{"a", "b", "c", "d"} {
		if _, _, err := db.SetupAddressMiss(ctx, addr, now.Add(time.Duration(i-1)*time.Minute), since.Add(time.Duration(i-1)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	// "a" began a minute ago, so it is still in its window.
	if err := db.SetupSweep(ctx, since, 2); err != nil {
		t.Fatal(err)
	}
	rows, err := db.RowsForTest(ctx, `SELECT address FROM setup_misses ORDER BY address`)
	if err != nil || len(rows) != 2 || rows[0][0] != "c" || rows[1][0] != "d" {
		t.Fatalf("kept %v %v, want the two newest", rows, err)
	}
	if err := db.SetupSweep(ctx, now.Add(time.Hour), 10); err != nil {
		t.Fatal(err)
	}
	if rows, _ := db.RowsForTest(ctx, `SELECT address FROM setup_misses`); len(rows) != 0 {
		t.Fatalf("windows that ran out stayed: %v", rows)
	}
}
