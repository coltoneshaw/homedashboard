package goals_test

import (
	"fmt"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A goal whose module is off is scored as of the day of its source's last
// read, and still reads as open. When the module is on again, the whole days
// it was off are a paused gap, written by the read that finds it live, and
// not misses.
func TestAPausedGoalIsScoredAsOfItsLastReadAndItsDaysOffAreAGap(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		back     dates.Date // the day the module is on again
		wantGap  bool
		gapFrom  dates.Date
		gapTo    dates.Date
		weekLate bool // back in a later week, where a live goal is due more
	}{
		{name: "back the same day", back: march10},
		{name: "back the next day", back: dates.New(2027, 3, 11)},
		{name: "back after two days", back: dates.New(2027, 3, 12), wantGap: true, gapFrom: dates.New(2027, 3, 11), gapTo: dates.New(2027, 3, 11)},
		{name: "back weeks later", back: dates.New(2027, 4, 5), wantGap: true, gapFrom: dates.New(2027, 3, 11), gapTo: dates.New(2027, 4, 4), weekLate: true},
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
			asRead := read[wire.GoalDetail](t, g.parent(t), path).Tracks[0]

			g.switchPlants(t, false)
			g.setToday(tc.back)
			paused := read[wire.GoalDetail](t, g.parent(t), path)
			if paused.Source == nil || paused.Source.State != "paused" {
				t.Fatalf("source while off = %+v", paused.Source)
			}
			got := paused.Tracks[0]
			if deref(got.DueFraction) != deref(asRead.DueFraction) || got.Health != asRead.Health || got.HealthLabel != asRead.HealthLabel {
				t.Errorf("paused on %s: due %v %s %q, want as read: due %v %s %q", tc.back,
					deref(got.DueFraction), got.Health, got.HealthLabel, deref(asRead.DueFraction), asRead.Health, asRead.HealthLabel)
			}

			g.switchPlants(t, true)
			g.run(t)
			back := read[wire.GoalDetail](t, g.parent(t), path)
			var gaps []wire.GoalSkip
			for _, s := range back.Skips {
				if s.Kind == "paused" {
					gaps = append(gaps, s)
				}
			}
			switch {
			case !tc.wantGap && len(gaps) != 0:
				t.Errorf("paused gaps = %+v, want none", gaps)
			case tc.wantGap && (len(gaps) != 1 || gaps[0].FromOn != tc.gapFrom.String() || gaps[0].ToOn != tc.gapTo.String() || gaps[0].PersonID != nil || gaps[0].CreatedByID != nil):
				t.Errorf("paused gaps = %+v, want one from %s to %s", gaps, tc.gapFrom, tc.gapTo)
			}
			if tc.weekLate && deref(back.Tracks[0].DueFraction) == deref(asRead.DueFraction) {
				t.Errorf("live again, due %v as on the last read: the case shows nothing", deref(asRead.DueFraction))
			}

			g.run(t)
			if again := read[wire.GoalDetail](t, g.parent(t), path); len(again.Skips) != len(back.Skips) {
				t.Errorf("a second read wrote skips again: %+v", again.Skips)
			}
		})
	}
}

func deref(f *float64) float64 {
	if f == nil {
		return -1
	}
	return *f
}
