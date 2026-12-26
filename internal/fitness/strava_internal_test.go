package fitness

import (
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func TestActivitiesBecomeWorkouts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		a     activity
		ok    bool
		kind  string
		miles int
	}{
		{"a run", activity{ID: 1, Name: "Run", SportType: "Run", Distance: 4989, MovingTime: 2790, StartDateLocal: "2026-12-13T07:00:00Z"}, true, kindRun, 310},
		{"a trail run by its old type", activity{ID: 2, Type: "Run", Distance: 1609.344, MovingTime: 600, StartDateLocal: "2026-12-13T07:00:00Z"}, true, kindRun, 100},
		{"a weight session", activity{ID: 3, SportType: "WeightTraining", MovingTime: 3000, StartDateLocal: "2026-12-13T18:00:00Z"}, true, kindLift, 0},
		{"a walk", activity{ID: 4, SportType: "Walk", Distance: 3000, MovingTime: 2400, StartDateLocal: "2026-12-13T12:00:00Z"}, false, "", 0},
		{"a run of no distance", activity{ID: 5, SportType: "Run", Distance: 3, MovingTime: 600, StartDateLocal: "2026-12-13T07:00:00Z"}, false, "", 0},
		{"a run of no time", activity{ID: 6, SportType: "Run", Distance: 5000, StartDateLocal: "2026-12-13T07:00:00Z"}, false, "", 0},
		{"a run of a hundred miles and more", activity{ID: 7, SportType: "Run", Distance: 170000, MovingTime: 90000, StartDateLocal: "2026-12-13T07:00:00Z"}, false, "", 0},
		{"a day that is not one", activity{ID: 8, SportType: "Run", Distance: 5000, MovingTime: 600, StartDateLocal: "soon"}, false, "", 0},
		{"a day before 2000", activity{ID: 9, SportType: "Run", Distance: 5000, MovingTime: 600, StartDateLocal: "1999-12-31T07:00:00Z"}, false, "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			n, ok := tc.a.workout(7)
			if ok != tc.ok {
				t.Fatalf("kept = %v, want %v", ok, tc.ok)
			}
			if !ok {
				return
			}
			if n.Kind != tc.kind || n.PersonID != 7 || n.Source != sourceStrava || *n.SourceID != strconv.FormatInt(tc.a.ID, 10) || n.Day != dates.MustParse("2026-12-13") {
				t.Errorf("workout %+v", n)
			}
			if tc.kind == kindRun && *n.HundredthMiles != tc.miles {
				t.Errorf("miles %d, want %d", *n.HundredthMiles, tc.miles)
			}
			if tc.kind == kindLift && (n.HundredthMiles != nil || n.Seconds != nil) {
				t.Errorf("a lift with miles: %+v", n)
			}
		})
	}
}

func TestSplitsAreWholeMilesOnly(t *testing.T) {
	t.Parallel()
	var d activityDetail
	for _, sp := range []struct {
		dist float64
		secs int
	}{{1609.344, 900}, {1609.344, 890}, {1609.344, 0}, {400, 100}} {
		d.SplitsStandard = append(d.SplitsStandard, struct {
			Distance   float64 `json:"distance"`
			MovingTime int     `json:"moving_time"`
		}{sp.dist, sp.secs})
	}
	if got := d.splitsOf(); !slices.Equal(got, []int{900, 890}) {
		t.Errorf("splits %v, want the two whole miles before the bad one", got)
	}
}

func TestNearestHandWorkout(t *testing.T) {
	t.Parallel()
	miles := func(n int) *int { return &n }
	hand := []known{{ID: 1, HundredthMiles: miles(315)}, {ID: 2, HundredthMiles: miles(309)}, {ID: 3, HundredthMiles: miles(400)}, {ID: 4}}
	for _, tc := range []struct {
		name string
		n    newWorkout
		want int64
	}{
		{"the nearest of two", newWorkout{Kind: kindRun, HundredthMiles: miles(310)}, 2},
		{"exactly a tenth off", newWorkout{Kind: kindRun, HundredthMiles: miles(410)}, 3},
		{"just over a tenth off", newWorkout{Kind: kindRun, HundredthMiles: miles(411)}, 0},
		{"far off", newWorkout{Kind: kindRun, HundredthMiles: miles(900)}, 0},
		{"a lift takes the first on the day", newWorkout{Kind: kindLift}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := nearest(hand, tc.n)
			switch {
			case tc.want == 0 && got != nil:
				t.Errorf("matched %d, want none", got.ID)
			case tc.want != 0 && (got == nil || got.ID != tc.want):
				t.Errorf("matched %+v, want %d", got, tc.want)
			}
		})
	}
	if nearest(nil, newWorkout{Kind: kindRun, HundredthMiles: miles(310)}) != nil {
		t.Error("matched among nothing")
	}
}

// A Strava activity is found and changed only through its person: another
// person's row with the same id is never found, and an update that names
// another person changes nothing.
func TestAStravaIdIsOnlyFoundThroughItsPerson(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db := storetest.Open(t)
	mk := func(name, color string, order int) int64 {
		p, err := db.PersonCreate(ctx, store.PersonParams{Name: name, Initial: name[:1], Color: color, Role: auth.RoleParent, SortOrder: order, Active: true})
		if err != nil {
			t.Fatal(err)
		}
		return p.ID
	}
	alex, jo := mk("Alex", "#9ec9ff", 1), mk("Jo", "#ffb3d4", 2)
	id := "4242"
	miles, secs := 300, 2700
	mine, err := createWorkout(ctx, db, newWorkout{
		PersonID: alex, Day: dates.MustParse("2026-12-13"), Kind: kindRun, Title: "Run", HundredthMiles: &miles, Seconds: &secs,
		Source: sourceStrava, SourceID: &id,
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := getByStrava(ctx, db, jo, id); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Jo found Alex's activity: %v", err)
	}
	if k, err := getByStrava(ctx, db, alex, id); err != nil || k.ID != mine.ID {
		t.Errorf("Alex's own activity: %+v %v", k, err)
	}
	other := 999
	if err := updateStrava(ctx, db, jo, mine.ID, newWorkout{Day: dates.MustParse("2026-12-01"), Title: "Taken", HundredthMiles: &other, Seconds: &secs}); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Jo changed Alex's run: %v", err)
	}
	after, err := getWorkout(ctx, db, mine.ID)
	if err != nil || after.Title != "Run" || *after.HundredthMiles != 300 || after.Day != dates.MustParse("2026-12-13") {
		t.Errorf("Alex's run after: %+v %v", after, err)
	}
	// The same id for a second person is refused as taken, writing nothing.
	if _, err := insertWorkout(ctx, db, newWorkout{
		PersonID: jo, Day: dates.MustParse("2026-12-13"), Kind: kindRun, HundredthMiles: &miles, Seconds: &secs, Source: sourceStrava, SourceID: &id,
	}, time.Now()); !errors.Is(err, errTaken) {
		t.Errorf("a second person took the id: %v", err)
	}
}
