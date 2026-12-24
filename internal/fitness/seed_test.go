package fitness_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The seed gives each parent a plan and three weeks of training up to today,
// none of it in the future, and seeding again adds nothing.
func TestTheSeedLooksLikeRealTraining(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	parent := env.AsParent(t)
	week := getWeek(t, parent)
	if len(week.People) != 2 {
		t.Fatalf("the week has %d people, want the two parents", len(week.People))
	}
	for _, p := range week.People {
		if p.Planned == 0 || len(p.Plan) == 0 || p.LastWeek.Done == 0 {
			t.Errorf("person %d has no plan or no last week: %+v", p.PersonID, p)
		}
	}
	history := apitest.Decode[wire.FitnessWorkouts](t, apitest.Do(t, parent, http.MethodGet, base+"/workouts?from="+day(-14)+"&to="+day(6), nil))
	if len(history.Workouts) < 10 {
		t.Fatalf("only %d workouts seeded", len(history.Workouts))
	}
	now := apitest.Now.Format("2006-01-02")
	notes, timed := 0, 0
	for _, w := range history.Workouts {
		if w.Note != "" {
			notes++
		}
		for _, l := range detailOf(t, parent, w.ID).Lifts {
			for _, st := range l.Sets {
				if st.Seconds > 0 {
					timed++
				}
			}
		}
	}
	if notes == 0 || timed == 0 {
		t.Errorf("the seed has %d notes and %d timed sets, want some of each so screens show them", notes, timed)
	}
	for _, w := range history.Workouts {
		if w.Day > now {
			t.Errorf("workout %d is on %s, after today", w.ID, w.Day)
		}
		if w.Kind != "run" {
			continue
		}
		// A believable run: 7:30 to 11:00 a mile, miles that add up to the total.
		if w.PaceSeconds == nil || *w.PaceSeconds < 450 || *w.PaceSeconds > 660 {
			t.Errorf("run %d has a pace of %v seconds a mile, want 7:30 to 11:00", w.ID, w.PaceSeconds)
		}
		splits := detailOf(t, parent, w.ID).Splits
		sum := 0
		for _, sp := range splits {
			if sp < 450 || sp > 660 {
				t.Errorf("run %d has a mile of %d seconds", w.ID, sp)
			}
			sum += sp
		}
		whole := *w.HundredthMiles / 100
		if len(splits) != whole || *w.Seconds < sum || *w.Seconds-sum > *w.PaceSeconds {
			t.Errorf("run %d: %d miles %v do not add up to %d seconds", w.ID, len(splits), splits, *w.Seconds)
		}
	}
}
