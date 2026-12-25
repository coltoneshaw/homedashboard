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
	// Regular workouts: each parent keeps runs with a planned distance and lifts
	// with steps; a plan day names one and so does a seeded workout.
	regulars := listRegulars(t, parent, "").Regulars
	byPerson := map[int64]map[string]int{}
	for _, r := range regulars {
		if byPerson[r.PersonID] == nil {
			byPerson[r.PersonID] = map[string]int{}
		}
		byPerson[r.PersonID][r.Kind]++
		if r.Kind == "run" && (r.HundredthMiles == nil || *r.HundredthMiles < 100) {
			t.Errorf("a regular run with no planned distance: %+v", r)
		}
		for _, l := range r.Lifts {
			if l.StepTenthPound == nil || l.Sets < 1 || (l.Reps == 0) == (l.Seconds == 0) {
				t.Errorf("a regular exercise that is not whole: %+v", l)
			}
		}
	}
	if len(byPerson) != 2 {
		t.Fatalf("regular workouts for %d people, want both parents", len(byPerson))
	}
	for person, kinds := range byPerson {
		if kinds["run"] == 0 || kinds["lift"] == 0 {
			t.Errorf("person %d has %v, want runs and lifts", person, kinds)
		}
	}
	named := 0
	for _, p := range week.People {
		for _, d := range p.Plan {
			if d.RegularID != nil {
				named++
			}
		}
	}
	if named == 0 {
		t.Error("no plan day names a regular workout")
	}
	now := apitest.Now.Format("2006-01-02")
	withRegular := 0
	others, counting := 0, 0
	notes, timed := 0, 0
	for _, w := range history.Workouts {
		if w.Note != "" {
			notes++
		}
		if w.RegularID != nil {
			withRegular++
		}
		if w.Kind == "other" {
			others++
			if w.CountsTowardPlan {
				counting++
			}
			if w.Title == "" || w.Minutes == nil || *w.Minutes < 1 || w.HundredthMiles != nil {
				t.Errorf("a seeded other session that is not whole: %+v", w)
			}
		}
		for _, l := range detailOf(t, parent, w.ID).Lifts {
			for _, st := range l.Sets {
				if st.Seconds > 0 {
					timed++
				}
			}
		}
	}
	if others < 2 || counting != 1 {
		t.Errorf("the seed has %d other sessions, %d counting toward the plan, want two, one of them counting", others, counting)
	}
	if withRegular == 0 {
		t.Error("no seeded workout says which regular it came from")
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
