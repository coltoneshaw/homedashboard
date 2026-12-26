package goals_test

import (
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What next week will ask, read on a Sunday evening and on the Monday
// morning after it, in the household's zone.
func TestNextWeeksAsk(t *testing.T) {
	t.Parallel()
	zone, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	sunday := time.Date(2027, 3, 14, 19, 0, 0, 0, zone)
	monday := time.Date(2027, 3, 15, 8, 0, 0, 0, zone)
	monthEnd := time.Date(2027, 3, 28, 19, 0, 0, 0, zone)
	march := func(day int) string { return dates.New(2027, 3, day).String() }

	habit := func(t *testing.T, db *store.DB) { goals.AHabit(t, db) }
	books := func(t *testing.T, db *store.DB) { goals.ACount(t, db) }
	closed := func(t *testing.T, db *store.DB) {
		goals.AHabit(t, db, goals.ClosedOn(dates.New(2027, 3, 12), "dropped"))
	}
	for _, tc := range []struct {
		name string
		goal func(t *testing.T, db *store.DB)
		now  time.Time
		// state is the list the goal is read from, the active one when empty.
		state string
		// by is the day next week's ask falls due, empty when nothing does.
		by string
	}{
		{name: "a weekly habit on Sunday", goal: habit, now: sunday, by: march(21)},
		{name: "a weekly habit on Monday", goal: habit, now: monday, by: march(28)},
		{name: "a month's books not yet due", goal: books, now: sunday},
		{name: "a month's books not yet due, on Monday", goal: books, now: monday},
		{name: "a month's books due next week", goal: books, now: monthEnd, by: march(31)},
		{name: "a closed goal", goal: closed, now: sunday, state: "?state=closed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, dates.New(2027, 3, 10))
			tc.goal(t, w.db)
			w.env.Clock.Set(tc.now)

			list := read[wire.GoalList](t, w.parent(t), "/api/v1/goals"+tc.state)

			if len(list.Goals) != 1 || len(list.Goals[0].Tracks) != 1 {
				t.Fatalf("goals = %+v, want one with one track", list.Goals)
			}
			next := list.Goals[0].Tracks[0].NextAsk
			got := ""
			if next != nil {
				got = next.By
				if next.Short == "" || next.Text == "" || next.TodoID != "" {
					t.Errorf("nextAsk = %+v, want its words and no to-do", *next)
				}
			}
			if got != tc.by {
				t.Errorf("nextAsk due %q, want %q", got, tc.by)
			}
		})
	}
}
