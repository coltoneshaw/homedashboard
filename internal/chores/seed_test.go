package chores_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// After a seed the Travel week has Jo away, her counters handed to Alex and
// her sheets excused, and the year already has a trip behind it. Dates are
// from the seed's today, so it holds whatever day the seed runs.
func TestSeedGivesTheFamilyATripThisWeekAndOneBehind(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	w := &world{env: env, parent: env.AsParent(t)}
	today := dates.Of(apitest.Now.In(time.UTC))
	jo, alex := env.Person(t, "Jo").ID, env.Person(t, "Alex").ID
	wk := w.tripWeek(t, w.parent, "?from="+today.String())

	var awayDays, handed, excused int
	for _, d := range wk.Days {
		for _, id := range d.Away {
			if id == jo {
				awayDays++
			}
		}
		for _, j := range d.Jobs {
			switch {
			case j.IsHandedOver && is64(j.DoerID, alex) && is64(j.OwnerID, jo):
				handed++
			case j.IsExcused && is64(j.OwnerID, jo):
				excused++
			}
		}
	}
	if awayDays != 3 || handed != 3 || excused != 1 {
		t.Fatalf("Jo away %d days, %d handed to Alex, %d excused; want 3, 3, 1", awayDays, handed, excused)
	}

	resp := apitest.Do(t, w.parent, http.MethodGet, tripsPath+"?from="+today.AddDays(-60).String(), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if trips := apitest.Decode[wire.ChoreTrips](t, resp).Trips; len(trips) != 2 {
		t.Fatalf("%d trips, want this week's and one behind: %+v", len(trips), trips)
	}
}

// After a seed the done list reaches back five weeks, with every daily job
// ticked on most of those days, so stars, streaks and the history have
// something to show.
func TestSeedGivesWeeksOfDoneJobs(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	w := &world{env: env, parent: env.AsParent(t)}
	today := dates.Of(apitest.Now.In(time.UTC))
	from := today.AddDays(-50)
	ticks := w.done(t, w.parent, "?from="+from.String()+"&to="+today.String(), http.StatusOK)

	oldest := today.String()
	days := map[string]bool{}
	for _, tk := range ticks {
		days[tk.TickedOn] = true
		if tk.TickedOn < oldest {
			oldest = tk.TickedOn
		}
	}
	if oldest > today.AddDays(-28).String() || len(days) < 28 {
		t.Fatalf("%d ticks on %d days, oldest %s; want five weeks of them", len(ticks), len(days), oldest)
	}
}
