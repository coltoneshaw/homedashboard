package goals_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// trip adds a Chores trip as a parent: one person's, or the family's.
func trip(t *testing.T, w *world, person *int64, first, last dates.Date) {
	t.Helper()
	body := wire.ChoreTripInput{PersonID: person, FirstDay: first.String(), LastDay: last.String(), Jobs: []wire.ChoreTripJob{}}
	apitest.WantStatus(t, send(t, w.parent(t), http.MethodPost, "/api/v1/chores/trips", body), http.StatusCreated)
}

// Time away is Chores' trips: one kid away for a week pauses their own
// number and no one else's, a shared number only when every owner is away,
// and the household's only when everyone is.
func TestTimeAway(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	each := goals.AHabit(t, w.db, goals.ForEach(w.fi, w.wren))
	shared := goals.AHabit(t, w.db, goals.SharedBy(w.fi, w.wren))
	household := goals.AHabit(t, w.db, goals.With(func(g *goals.GoalRow) { g.Audience, g.Tracking = "household", "shared" }))
	fis := slicesIndex(each.Tracks, w.fi.ID)
	wrens := slicesIndex(each.Tracks, w.wren.ID)
	feb1 := dates.New(2027, 2, 1)
	trip(t, w, &w.fi.ID, feb15.AddDays(1), feb15.AddDays(3))     // Fi, midweek: the week is skipped whole
	trip(t, w, &w.fi.ID, feb1, feb1.AddDays(6))                  // Fi and Wren the same week
	trip(t, w, &w.wren.ID, feb1, feb1.AddDays(6))                //
	trip(t, w, nil, feb22, feb22.AddDays(6))                     // the family
	trip(t, w, &w.fi.ID, march10.AddDays(5), march10.AddDays(9)) // still to come
	parent := w.parent(t)

	for _, tc := range []struct {
		name  string
		goal  int64
		track int
		week  dates.Date
		want  string
	}{
		{"Fi's own number, Fi away", each.Goal.ID, fis, feb15, "away"},
		{"Wren's own number, Fi away", each.Goal.ID, wrens, feb15, "missed"},
		{"a shared number, one owner away", shared.Goal.ID, 0, feb15, "missed"},
		{"the household's, one away", household.Goal.ID, 0, feb15, "missed"},
		{"a shared number, every owner away", shared.Goal.ID, 0, feb1, "away"},
		{"the household's, two of four away", household.Goal.ID, 0, feb1, "missed"},
		{"the household's, the family away", household.Goal.ID, 0, feb22, "away"},
		{"Fi's own number, away this week", each.Goal.ID, fis, march10.Monday(), "not_yet"},
	} {
		if got := yearMark(t, parent, tc.goal, tc.track, tc.week); got != tc.want {
			t.Errorf("%s: the week of %s reads %s, want %s", tc.name, tc.week, got, tc.want)
		}
	}
	y := read[wire.GoalDetail](t, parent, fmt.Sprintf("/api/v1/goal-series/%d?span=year", household.Goal.SeriesID)).Tracks[0].Year
	if y.AwayCount != 1 || y.SkippedCount != 0 {
		t.Errorf("the household's year counts away %d, skipped %d; want 1 and 0", y.AwayCount, y.SkippedCount)
	}
}

// A trip still to come changes nothing any reader is sent of a goal: not a
// mark, not a pace, not a to-do.
func TestATripToComeIsNotTold(t *testing.T) {
	t.Parallel()
	for _, r := range []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
	}{
		{"a parent", func(w *world, t *testing.T) *apitest.Client { return w.parent(t) }},
		{"Fi, a kid", func(w *world, t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }},
		{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.wall(t) }},
		{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }},
	} {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			household := goals.AHabit(t, w.db, goals.With(func(g *goals.GoalRow) { g.Audience, g.Tracking = "household", "shared" }))
			path := fmt.Sprintf("/api/v1/goal-series/%d?span=year", household.Goal.SeriesID)
			c := r.client(w, t)
			before := read[wire.GoalDetail](t, c, path)
			todos := goalTodos(t, c, march10.String())
			trip(t, w, nil, march10, march10.AddDays(20))
			after := read[wire.GoalDetail](t, c, path)
			if b, a := asJSON(t, before.Tracks), asJSON(t, after.Tracks); b != a {
				t.Errorf("a family trip from today changed what is sent:\nbefore %s\nafter  %s", b, a)
			}
			if b, a := asJSON(t, todos), asJSON(t, goalTodos(t, c, march10.String())); b != a {
				t.Errorf("a family trip from today changed the to-dos: %s, then %s", b, a)
			}
		})
	}
}

// While Chores is switched off, trips before today still count: a switch
// does not take back what a goal forgave.
func TestPastTimeAwayWhileChoresIsOff(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	each := goals.AHabit(t, w.db, goals.ForEach(w.fi))
	trip(t, w, &w.fi.ID, feb15, feb15.AddDays(6))
	parent := w.parent(t)
	if got := yearMark(t, parent, each.Goal.ID, 0, feb15); got != "away" {
		t.Fatalf("with Chores on the week reads %s", got)
	}
	if err := w.db.ModuleSwitch(t.Context(), "chores", false); err != nil {
		t.Fatal(err)
	}
	if got := yearMark(t, parent, each.Goal.ID, 0, feb15); got != "away" {
		t.Errorf("with Chores off the week reads %s, want away", got)
	}
}

// slicesIndex is which of a goal's tracks is a person's.
func slicesIndex(tracks []goals.TrackRow, personID int64) int {
	for i, tr := range tracks {
		if tr.PersonID != nil && *tr.PersonID == personID {
			return i
		}
	}
	return -1
}

// asJSON is a value as the wire sends it.
func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
