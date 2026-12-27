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
			if deref(got.DueFraction) != deref(asRead.DueFraction) || got.Health != "none" || got.HealthLabel != "Paused" || got.Tone != "quiet" {
				t.Errorf("paused on %s: due %v %s %q, want as read: due %v, and none, Paused, quiet", tc.back,
					deref(got.DueFraction), got.Health, got.HealthLabel, deref(asRead.DueFraction))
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

// A paused goal says so on every track, on the list and on its own answer,
// and the roll-up counts it as paused and in no other group. A live goal
// reads as it did.
func TestAPausedGoalSaysSoAndTheRollupCountsItApart(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		isPaused   bool
		wantHealth string
		wantLabel  string
		wantPaused int
		wantOther  int // tracks in the other counts
	}{
		{name: "paused", isPaused: true, wantHealth: "none", wantLabel: "Paused", wantPaused: 1, wantOther: 0},
		{name: "live", wantPaused: 0, wantOther: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march1, 2))
			made := g.makeFed(t, aFedGoal(box.ID, liters))
			if tc.isPaused {
				g.switchPlants(t, false)
			}
			detail := read[wire.GoalDetail](t, g.parent(t), fmt.Sprintf("/api/v1/goals/%d", made.ID))
			list := read[wire.GoalList](t, g.parent(t), "/api/v1/goals")
			if len(list.Goals) != 1 {
				t.Fatalf("list has %d goals, want 1", len(list.Goals))
			}
			for where, tracks := range map[string][]wire.GoalTrack{"detail": detail.Tracks, "list": list.Goals[0].Tracks} {
				if len(tracks) == 0 {
					t.Fatalf("%s has no tracks", where)
				}
				for _, tr := range tracks {
					if tc.isPaused && (tr.Health != tc.wantHealth || tr.HealthLabel != tc.wantLabel || tr.Tone != "quiet") {
						t.Errorf("%s track = %s %q %s, want none Paused quiet", where, tr.Health, tr.HealthLabel, tr.Tone)
					}
					if !tc.isPaused && tr.HealthLabel == "Paused" {
						t.Errorf("%s: a live track says Paused", where)
					}
				}
			}
			r := list.Rollup
			if r.Paused != tc.wantPaused {
				t.Errorf("rollup paused = %d, want %d", r.Paused, tc.wantPaused)
			}
			if other := r.Counts.OnTrack + r.Counts.Push + r.Counts.Behind + r.Counts.Over + r.Counts.None; other != tc.wantOther {
				t.Errorf("rollup counts %+v hold %d tracks, want %d", r.Counts, other, tc.wantOther)
			}
		})
	}
}
