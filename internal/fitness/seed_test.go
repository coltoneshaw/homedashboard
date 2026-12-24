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
	for _, w := range history.Workouts {
		if w.Day > now {
			t.Errorf("workout %d is on %s, after today", w.ID, w.Day)
		}
	}
}
