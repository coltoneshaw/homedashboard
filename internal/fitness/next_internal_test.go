package fitness

import (
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

func fivesAt(weight int, reps ...int) []set {
	out := make([]set, 0, len(reps))
	for _, r := range reps {
		out = append(out, set{Reps: r, Tenths: weight})
	}
	return out
}

func warmupsAt(weight int, reps ...int) []set {
	out := fivesAt(weight, reps...)
	for i := range out {
		out[i].Warmup = true
	}
	return out
}

// Done as planned is every planned set at its planned reps or seconds or
// more. It is the one rule the next weight and the strength answer share.
func TestDoneAsPlanned(t *testing.T) {
	t.Parallel()
	squat := regularLift{Exercise: "Squat", Sets: 5, Reps: 5, Tenths: 2250, StepTenths: 50}
	plank := regularLift{Exercise: "Plank", Sets: 3, Seconds: 60}
	for _, tc := range []struct {
		name    string
		planned regularLift
		sets    []set
		want    bool
	}{
		{"all sets at the planned reps", squat, fivesAt(2250, 5, 5, 5, 5, 5), true},
		{"more reps than planned", squat, fivesAt(2250, 6, 5, 7, 5, 5), true},
		{"an extra set", squat, fivesAt(2250, 5, 5, 5, 5, 5, 3), true},
		{"the last set missed a rep", squat, fivesAt(2250, 5, 5, 5, 5, 4), false},
		{"a set short", squat, fivesAt(2250, 5, 5, 5, 5), false},
		{"no sets", squat, nil, false},
		{"a lighter day done in full", squat, fivesAt(2000, 5, 5, 5, 5, 5), true},
		{"timed sets held long enough", plank, []set{{Seconds: 60}, {Seconds: 75}, {Seconds: 60}}, true},
		{"a timed set cut short", plank, []set{{Seconds: 60}, {Seconds: 45}, {Seconds: 60}}, false},
		{"reps where seconds were planned", plank, fivesAt(0, 5, 5, 5), false},
		{"seconds where reps were planned", squat, []set{{Seconds: 60}, {Seconds: 60}, {Seconds: 60}, {Seconds: 60}, {Seconds: 60}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := doneAsPlanned(tc.planned, tc.sets); got != tc.want {
				t.Errorf("doneAsPlanned = %v, want %v", got, tc.want)
			}
		})
	}
}

// The next weight: the weight used plus the step when done as planned, else
// the weight used again; the plan's old weight plays no part and nothing is
// ever taken off.
func TestNextWeight(t *testing.T) {
	t.Parallel()
	squat := &regularLift{Exercise: "Squat", Sets: 5, Reps: 5, Tenths: 2250, StepTenths: 50}
	deadlift := &regularLift{Exercise: "Deadlift", Sets: 1, Reps: 5, Tenths: 3050, StepTenths: 100}
	body := &regularLift{Exercise: "Pull-up", Sets: 3, Reps: 8, Tenths: 0, StepTenths: 0}
	heavy := &regularLift{Exercise: "Squat", Sets: 1, Reps: 1, Tenths: 29900, StepTenths: 500}
	last := func(sets []set) *liftSession { return &liftSession{Day: dates.MustParse("2026-12-10"), Sets: sets} }
	for _, tc := range []struct {
		name   string
		plan   *regularLift
		last   *liftSession
		next   int
		onPlan bool
	}{
		{"never done starts at the regular's weight", squat, nil, 2250, false},
		{"never done and not planned has no weight", nil, nil, 0, false},
		{"as planned adds the step", squat, last(fivesAt(2250, 5, 5, 5, 5, 5)), 2300, true},
		{"a lighter day done in full moves up from the lighter weight", squat, last(fivesAt(2000, 5, 5, 5, 5, 5)), 2050, true},
		{"a heavier day done in full moves up from it", squat, last(fivesAt(2400, 5, 5, 5, 5, 5)), 2450, true},
		{"a missed rep repeats the weight used", squat, last(fivesAt(2250, 5, 5, 5, 5, 3)), 2250, false},
		{"a missed set repeats a lighter weight, no deload", squat, last(fivesAt(2000, 5, 5, 5, 5)), 2000, false},
		{"the deadlift steps by its own step", deadlift, last(fivesAt(3050, 5)), 3150, true},
		{"a 315 lb deadlift steps to 325", deadlift, last(fivesAt(3150, 5)), 3250, true},
		{"body weight with no step stays", body, last(fivesAt(0, 8, 8, 8)), 0, true},
		{"not planned repeats the weight used", nil, last(fivesAt(1550, 5, 5)), 1550, false},
		{"the heaviest set is the weight used", squat, last([]set{{Reps: 5, Tenths: 2200}, {Reps: 5, Tenths: 2250}, {Reps: 5, Tenths: 2250}, {Reps: 5, Tenths: 2250}, {Reps: 5, Tenths: 2250}}), 2300, true},
		{"never past the heaviest a set holds", heavy, last(fivesAt(29900, 1)), 30000, true},
		{"warmups are not the weight used", squat, last(append(warmupsAt(2500, 5), fivesAt(2250, 5, 5, 5, 5, 5)...)), 2300, true},
		{"warmups do not make the sets as planned", squat, last(append(warmupsAt(1350, 5, 5), fivesAt(2250, 5, 5, 5)...)), 2250, false},
		{"warmups do not miss the plan", squat, last(append(warmupsAt(450, 1), fivesAt(2250, 5, 5, 5, 5, 5)...)), 2300, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			next, onPlan := nextWeight(tc.plan, tc.last)
			if next != tc.next || onPlan != tc.onPlan {
				t.Errorf("nextWeight = %d, %v; want %d, %v", next, onPlan, tc.next, tc.onPlan)
			}
		})
	}
}

func TestTheLastSessionAndTheRecentEight(t *testing.T) {
	t.Parallel()
	sessions := make([]liftSession, 0, 7)
	for i := range 10 {
		sessions = append(sessions, liftSession{Day: dates.MustParse("2026-12-01").AddDays(i * 2), Sets: fivesAt(2000+i*50, 5)})
	}
	if last := lastSession(sessions); last == nil || last.Day.String() != "2026-12-19" {
		t.Errorf("last %+v", last)
	}
	if last := lastSession(nil); last != nil {
		t.Errorf("none has a last session %+v", last)
	}
	recent := recentOf(sessions)
	days := make([]string, 0, len(recent))
	for _, r := range recent {
		days = append(days, r.Day)
	}
	if !slices.Equal(days, []string{
		"2026-12-05", "2026-12-07", "2026-12-09", "2026-12-11", "2026-12-13", "2026-12-15", "2026-12-17", "2026-12-19",
	}) || recent[7].Tenths != 2450 {
		t.Errorf("recent %+v", recent)
	}
	if got := recentOf(sessions[:2]); len(got) != 2 {
		t.Errorf("two sessions gave %d", len(got))
	}
	if got := recentOf(nil); len(got) != 0 || got == nil {
		t.Errorf("none gave %v", got)
	}
}

func TestPlannedLiftAndStep(t *testing.T) {
	t.Parallel()
	regulars := []regular{
		{PersonID: 1, Lifts: []regularLift{{Exercise: "Squat", StepTenths: 25}}},
		{PersonID: 2, Lifts: []regularLift{{Exercise: "SQUAT", StepTenths: 75}}},
		{PersonID: 1, Lifts: []regularLift{{Exercise: "Squat", StepTenths: 99}, {Exercise: "Deadlift", StepTenths: 100}}},
	}
	if got := plannedLift(regulars, 1, "squat"); got == nil || got.StepTenths != 25 {
		t.Errorf("person 1's squat %+v, want the first regular's", got)
	}
	if got := plannedLift(regulars, 2, "Squat"); got == nil || got.StepTenths != 75 {
		t.Errorf("person 2's squat %+v", got)
	}
	if got := plannedLift(regulars, 2, "Deadlift"); got != nil {
		t.Errorf("person 2 has a deadlift %+v", got)
	}
	for name, want := range map[string]int{"Deadlift": 100, "deadlift": 100, "Squat": 50, "Curl": 50} {
		if got := stepFor(name); got != want {
			t.Errorf("stepFor(%s) = %d, want %d", name, got, want)
		}
	}
}
