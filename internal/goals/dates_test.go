package goals_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// calendarGoals is the goal-kind events of March and July 2027.
func calendarGoals(t *testing.T, c *apitest.Client) []wire.CalendarEvent {
	t.Helper()
	list := read[wire.CalendarEventList](t, c, "/api/v1/calendar/events?from=2027-03-01&to=2027-07-31")
	var out []wire.CalendarEvent
	for _, e := range list.Events {
		if e.Kind == "goal" {
			out = append(out, e)
		}
	}
	return out
}

func TestAGoalDateIsOnTheCalendar(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	trip := goals.ACountdown(t, w.db, goals.SharedBy(w.finn))
	books := goals.ACount(t, w.db, goals.With(func(g *goals.GoalRow) { g.Frame, g.DueOn = "by_date", dates.New(2027, 3, 25) }))
	got := calendarGoals(t, w.parent(t))
	if len(got) != 2 {
		t.Fatalf("goal dates: %+v", got)
	}
	_ = trip
	_ = books
	for _, e := range got {
		if e.IsEditable || e.IsRepeating || e.IsMasked || !e.IsAllDay || e.EntryID != 0 {
			t.Fatalf("a goal's date: %+v", e)
		}
	}
	if got[0].Title != "Read twelve books" || !got[0].IsFamily || got[1].Title != "Lake trip" || got[1].IsFamily ||
		len(got[1].PersonIDs) != 1 || got[1].PersonIDs[0] != w.finn.ID {
		t.Fatalf("titles and owners: %+v", got)
	}
}
