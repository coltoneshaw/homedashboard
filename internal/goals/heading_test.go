package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestChangingAMeasuresTargetKeepsItsWay holds that a measure's direction is
// its start against its target, so a change of target may move along that
// side of the start but never across it: that would turn the goal around.
func TestChangingAMeasuresTargetKeepsItsWay(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	cases := []struct {
		name          string
		start, target int64 // in whole units
		to            int64
		refusal       string // empty when the change is taken
	}{
		{"heading up, raised", 3, 5, 8, ""},
		{"heading up, lowered on the same side", 3, 5, 4, ""},
		{"heading up, lowered past the start", 3, 5, 1, "That would turn the goal around. Close it and add a new one."},
		{"heading up, onto the start", 3, 5, 3, "The start and the target are the same."},
		{"heading down, lowered", 20, 10, 8, ""},
		{"heading down, raised on the same side", 20, 10, 15, ""},
		{"heading down, raised past the start", 20, 10, 25, "That would turn the goal around. Close it and add a new one."},
		{"heading down, onto the start", 20, 10, 20, "The start and the target are the same."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := goals.AMeasure(t, w.db, goals.ForEach(w.finn),
				goals.StartsAt(*goals.Whole(tc.start)), goals.Target(*goals.Whole(tc.target)))
			path := fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID)
			to := tc.to * 1000
			resp := send(t, w.parent(t), http.MethodPatch, path, wire.GoalChange{TargetMilli: &to})
			if tc.refusal != "" {
				if got := apitest.WantProblem(t, resp, http.StatusUnprocessableEntity); got != tc.refusal {
					t.Errorf("refused with %q, want %q", got, tc.refusal)
				}
				return
			}
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := apitest.Decode[wire.GoalDetail](t, resp).Tracks[0].Amounts.TargetMilli; got == nil || *got != to {
				t.Errorf("the target is %v, want %d", got, to)
			}
		})
	}
}

// TestChangingACountsTargetIsNotTurnedAround holds that the crossing refusal
// is for a measure alone: a count's target moves either way.
func TestChangingACountsTargetIsNotTurnedAround(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	for _, tc := range []struct {
		name string
		to   int64
	}{
		{"raised", 20},
		{"lowered", 4},
		{"lowered to one", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := goals.ACount(t, w.db, goals.ForEach(w.finn))
			to := tc.to * 1000
			resp := send(t, w.parent(t), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID), wire.GoalChange{TargetMilli: &to})
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := apitest.Decode[wire.GoalDetail](t, resp).Tracks[0].Amounts.TargetMilli; got == nil || *got != to {
				t.Errorf("the target is %v, want %d", got, to)
			}
		})
	}
}

// TestAMeasureReadsOneWay holds that every line the server sends of a
// measure states its reading and where it is heading, the same on the tile
// and the sheet: "4 of 5 pull-ups" heading up, "20 miles, heading to 10"
// heading down. No line shows progress made of progress asked as bare
// numbers. The fraction is the share of the way from start to target.
func TestAMeasureReadsOneWay(t *testing.T) {
	t.Parallel()
	pullUps := func(g *goals.GoalRow) {
		g.Title, g.UnitLabel, g.Decimals, g.StepMilli = "Do 5 pull-ups", "pull-ups", 0, 1000
	}
	miles := func(g *goals.GoalRow) {
		g.Title, g.UnitLabel, g.Decimals, g.StepMilli = "Get the run down", "miles", 0, 1000
	}
	open := func(g *goals.GoalRow) { g.Frame, g.DueOn, g.Rhythm = "open", dates.Date{}, "whole" }
	cases := []struct {
		name          string
		row           func(*goals.GoalRow)
		start, target int64
		readings      []int64
		want          string
	}{
		{"heading up, started", pullUps, 3, 5, []int64{4}, "On track | 4 of 5 pull-ups | Moving along | big 4 of 5 pull-ups | 0.50 | pace 1 pull-up closer each month | 1 pull-up closer this month"},
		{"heading up, nothing read yet", pullUps, 3, 5, nil, "Needs a push | 3 of 5 pull-ups | Moving along | big 3 of 5 pull-ups | 0.00 | pace 1 pull-up closer each month | No closer yet this month | Get 1 pull-up closer by Wed, Mar 31 (1 closer)"},
		{"heading up, reached", pullUps, 3, 5, []int64{5}, "Reached | 5 of 5 pull-ups | Moving along | big 5 of 5 pull-ups | 1.00 | pace 1 pull-up closer each month | 2 pull-ups closer this month"},
		{"heading down, nothing read yet", miles, 20, 10, nil, "Needs a push | 20 miles, heading to 10 | Moving along | big 20 heading to 10 miles | 0.00 | pace 2 miles closer each month | No closer yet this month | Get 3 miles closer by Wed, Mar 31 (3 closer)"},
		{"heading up, the wrong way", pullUps, 3, 5, []int64{1}, "Behind | 1 of 5 pull-ups | Moving along | big 1 of 5 pull-ups | 0.00 | pace 1 pull-up closer each month | No closer yet this month | Get 1 pull-up closer by Wed, Mar 31 (1 closer)"},
		{"heading down, the wrong way", miles, 20, 10, []int64{25}, "Behind | 25 miles, heading to 10 | Moving along | big 25 heading to 10 miles | 0.00 | pace 2 miles closer each month | No closer yet this month | Get 3 miles closer by Wed, Mar 31 (3 closer)"},
		{"heading down, part way", miles, 20, 10, []int64{14}, "On track | 14 miles, heading to 10 | Moving along | big 14 heading to 10 miles | 0.60 | pace 2 miles closer each month | 6 miles closer this month"},
		{"heading down, reached", miles, 20, 10, []int64{10}, "Reached | 10 miles, heading to 10 | Moving along | big 10 heading to 10 miles | 1.00 | pace 2 miles closer each month | 10 miles closer this month"},
		{"heading down, open", func(g *goals.GoalRow) { miles(g); open(g) }, 20, 10, []int64{14}, " | 14 miles, heading to 10 | Moving along | big 14 heading to 10 miles | 0.60"},
		{"heading up, open", func(g *goals.GoalRow) { pullUps(g); open(g) }, 3, 5, []int64{4}, " | 4 of 5 pull-ups | Moving along | big 4 of 5 pull-ups | 0.50"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			g := goals.AMeasure(t, w.db, goals.ForEach(w.finn), goals.With(tc.row),
				goals.StartsAt(*goals.Whole(tc.start)), goals.Target(*goals.Whole(tc.target)))
			for i, r := range tc.readings {
				goals.Logged(t, w.db, g.Tracks[0], dates.New(2027, 3, 1+i), *goals.Whole(r))
			}
			detail := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID))
			if got := measureLine(detail.Tracks[0]); got != tc.want {
				t.Errorf("\n got %s\nwant %s", got, tc.want)
			}
		})
	}
}

// measureLine is every line a measure's track sends, on one line.
func measureLine(tr wire.GoalTrack) string {
	s := fmt.Sprintf("%s | %s | %s", tr.HealthLabel, tr.Standing, tr.StandingInWords)
	if tr.Amounts != nil {
		s += fmt.Sprintf(" | big %d %s", tr.Amounts.CurrentMilli/1000, tr.Amounts.Beside)
	}
	if tr.Fraction != nil {
		s += fmt.Sprintf(" | %.2f", *tr.Fraction)
	}
	if tr.Pace != nil {
		s += " | pace " + tr.Pace.Text
	}
	if tr.Running != nil {
		s += " | " + tr.Running.Label
	}
	if tr.Ask != nil {
		s += " | " + tr.Ask.Text + " (" + tr.Ask.Short + ")"
	}
	return s
}

// TestAMeasureWithNoStartReadsFromItsTarget holds that a level with a target
// and no start set still reads as a sentence, not as a gap.
func TestAMeasureWithNoStartReadsFromItsTarget(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	g := goals.AMeasure(t, w.db, goals.ForEach(w.finn), goals.With(func(g *goals.GoalRow) {
		g.Title, g.UnitLabel, g.Decimals, g.StepMilli = "Do 5 pull-ups", "pull-ups", 0, 1000
	}), goals.WithoutStart(), goals.Target(*goals.Whole(5)))
	goals.Logged(t, w.db, g.Tracks[0], dates.New(2027, 3, 1), *goals.Whole(4))
	detail := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID))
	if got, want := measureLine(detail.Tracks[0]), "On track | 4 of 5 pull-ups | Moving along | big 4 of 5 pull-ups | 0.80 | pace 1 pull-up closer each month | 4 pull-ups closer this month"; got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
}
