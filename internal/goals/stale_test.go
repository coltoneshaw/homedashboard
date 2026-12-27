package goals_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The plants module answers, but its outside system has not given it new
// numbers since a day. For up to three whole days the goal is scored as
// usual and a parent reads how many days ago it was last read; after that
// it is paused like a goal whose module is off, and a parent reads why.
// When the numbers are current again the days it was paused are a gap.
func TestAGoalWhoseNumbersLagIsPausedAfterThreeWholeDays(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		asOf   time.Time
		from   string
		paused bool
		detail string
	}{
		{
			name: "a day behind", asOf: time.Date(2027, 3, 9, 12, 0, 0, 0, time.UTC), from: "Rain gauge",
			detail: "Last read 1 day ago",
		},
		{
			name: "two whole days behind", asOf: time.Date(2027, 3, 7, 12, 0, 0, 0, time.UTC), from: "Rain gauge",
			detail: "Last read 3 days ago",
		},
		{
			name: "three whole days behind", asOf: time.Date(2027, 3, 6, 12, 0, 0, 0, time.UTC), from: "Rain gauge", paused: true,
			detail: "No new numbers from Rain gauge since Mar 6, so this goal is paused. It picks up when they come back.",
		},
		{
			name: "no name of its own", asOf: time.Date(2027, 3, 6, 12, 0, 0, 0, time.UTC), paused: true,
			detail: "No new numbers from Plants since Mar 6, so this goal is paused. It picks up when they come back.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march1, 2))
			body := aFedGoal(box.ID, liters)
			body.Rhythm = "week"
			made := g.makeFed(t, body)
			path := fmt.Sprintf("/api/v1/goals/%d", made.ID)

			g.plants.lag(tc.asOf, tc.from)
			g.run(t)
			got := read[wire.GoalDetail](t, g.parent(t), path)
			wantState := "ok"
			if tc.paused {
				wantState = "paused"
			}
			src := got.Source
			if src == nil || src.State != wantState || src.Detail != tc.detail || src.AsOf == nil || *src.AsOf != tc.asOf.Format(time.DateOnly) {
				t.Fatalf("source = %+v, want %s, %q, as of %s", src, wantState, tc.detail, tc.asOf.Format(time.DateOnly))
			}
			if paused := got.Tracks[0].HealthLabel == "Paused"; paused != tc.paused {
				t.Errorf("track reads %q, want paused %v", got.Tracks[0].HealthLabel, tc.paused)
			}

			g.plants.lag(time.Time{}, "")
			g.env.Clock.Set(g.env.Clock.Now().Add(time.Hour)) // the next full pass
			g.run(t)
			back := read[wire.GoalDetail](t, g.parent(t), path)
			if back.Source == nil || back.Source.State != "ok" || back.Source.Detail != "" || back.Source.AsOf != nil {
				t.Fatalf("source when current again = %+v", back.Source)
			}
			var gaps []wire.GoalSkip
			for _, s := range back.Skips {
				if s.Kind == "paused" {
					gaps = append(gaps, s)
				}
			}
			switch {
			case !tc.paused && len(gaps) != 0:
				t.Errorf("paused gaps = %+v, want none", gaps)
			case tc.paused && (len(gaps) != 1 || gaps[0].FromOn != "2027-03-07" || gaps[0].ToOn != "2027-03-09"):
				t.Errorf("paused gaps = %+v, want one from 2027-03-07 to 2027-03-09", gaps)
			}
		})
	}
}
