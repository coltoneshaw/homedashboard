package kit

import (
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// A run that cannot get its lock connection is skipped, and the parents are
// told after three in a row, never before, and never when another copy simply
// holds the lock.
func TestSkippedSyncsAreSaidAfterThreeInARow(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(time.Date(2026, 12, 14, 16, 5, 0, 0, time.UTC))
	db := storetest.OpenAt(t, clk)
	runtime, err := outside.NewRuntime("test", "")
	if err != nil {
		t.Fatal(err)
	}
	d := home.Deps{DB: db, Clock: clk, Outside: runtime, Bus: events.NewBus(clk, nil), Log: slog.New(slog.DiscardHandler)}
	integration := &home.Integration{Key: "ynab", Name: "YNAB"}
	refused := errors.New("too many connections")
	raised := func() int {
		list, err := db.NoticeList(t.Context(), store.ParentReader)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for i := range list {
			if list[i].Type == integrationNotice && list[i].Subject == "ynab" {
				n++
			}
		}
		return n
	}

	for _, step := range []struct {
		name string
		do   func()
		want int
	}{
		{"one miss", func() { _ = lockMissed(t.Context(), d, integration, refused) }, 0},
		{"two misses", func() { _ = lockMissed(t.Context(), d, integration, refused) }, 0},
		{"a database that answers, with the lock held elsewhere, ends the count", func() { lockAnswered(t.Context(), d, "ynab") }, 0},
		{"one miss again", func() { _ = lockMissed(t.Context(), d, integration, refused) }, 0},
		{"two misses again", func() { _ = lockMissed(t.Context(), d, integration, refused) }, 0},
		{"the third in a row raises it", func() { _ = lockMissed(t.Context(), d, integration, refused) }, 1},
		{"a fourth does not raise another", func() { _ = lockMissed(t.Context(), d, integration, refused) }, 1},
		{"a run that takes the lock takes it down", func() { lockAnswered(t.Context(), d, "ynab") }, 0},
	} {
		step.do()
		if got := raised(); got != step.want {
			t.Fatalf("%s: %d notices up, want %d", step.name, got, step.want)
		}
	}
}
