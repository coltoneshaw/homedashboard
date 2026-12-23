package goals_test

import (
	"fmt"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestAShortFirstWeekReadsItsOwnTarget is the retest's habit of 3 a week
// made on a Tuesday: every line says 3, the number the family typed, in the
// short first week as in a full one, and the chip does not scold a week that
// began late.
func TestAShortFirstWeekReadsItsOwnTarget(t *testing.T) {
	t.Parallel()
	tue, thu := dates.New(2027, 3, 9), dates.New(2027, 3, 11)
	cases := []struct {
		name  string
		today dates.Date
		ticks []dates.Date
		want  string
	}{
		{"the day it is made", tue, nil, "Not started | 0 of 3 times | 0 of 3 times this week | 3 more by Sun, Mar 14 | target 3000"},
		{"two days in, one done", thu, []dates.Date{tue}, "On track | 1 of 3 times | 1 of 3 times this week | 2 more by Sun, Mar 14 | target 3000"},
		{"the last day of the first week", dates.New(2027, 3, 14), []dates.Date{tue}, "On track | 1 of 3 times | 1 of 3 times this week | 2 more by Sun, Mar 14 | target 3000"},
		{"a full week", dates.New(2027, 3, 17), []dates.Date{tue, dates.New(2027, 3, 16)}, "On track | 1 of 3 times | 1 of 3 times this week | 2 more by Sun, Mar 21 | target 3000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, tc.today)
			g := goals.AHabit(t, w.db, goals.PlacedIn(goals.AContainer(t, w.db)), goals.ForEach(w.finn),
				goals.With(func(g *goals.GoalRow) { g.StartOn = tue }))
			for _, d := range tc.ticks {
				goals.Logged(t, w.db, g.Tracks[0], d, 1000)
			}
			detail := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID))
			if got := trackLine(detail.Goal.Tracks[0]); got != tc.want {
				t.Errorf("\n got %s\nwant %s", got, tc.want)
			}
		})
	}
}

// trackLine is what a track says, on one line.
func trackLine(tr wire.GoalTrack) string {
	s := fmt.Sprintf("%s | %s", tr.HealthLabel, tr.Standing)
	if tr.Running != nil {
		s += " | " + tr.Running.Label
	}
	if tr.Ask != nil {
		s += " | " + tr.Ask.Text
	}
	if tr.Amounts != nil && tr.Amounts.TargetMilli != nil {
		s += fmt.Sprintf(" | target %d", *tr.Amounts.TargetMilli)
	}
	return s
}
