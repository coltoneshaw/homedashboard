package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A goal moved to another container takes its whole series along, so the
// person log and Admin, which judge a series by one container, agree with
// the reads, which judge each goal by its own. The first goal's check-in is
// read in Fi's log after the move by the container it now stands in.
func TestAMoveCarriesTheWholeSeries(t *testing.T) {
	t.Parallel()
	jan := dates.New(2027, 1, 1)
	cases := []struct {
		name string
		// toHidden moves the series from the open container to the parents'
		// one; false is the other way round. byRepeat moves the newest goal
		// instead of the first.
		toHidden, byRepeat bool
	}{
		{"into the parents' container, moving the first goal", true, false},
		{"into the parents' container, moving the repeat", true, true},
		{"out of the parents' container, moving the first goal", false, false},
		{"out of the parents' container, moving the repeat", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			open := goals.AContainer(t, w.db, goals.Named("Open"), goals.SortedAt(1))
			parents := goals.AContainer(t, w.db, goals.Named("Parents"), goals.SortedAt(2))
			w.forParents(t, goals.ContainerThing(parents.ID))
			from, to := open, parents
			if !tc.toHidden {
				from, to = parents, open
			}
			first := goals.AHabit(t, w.db, goals.PlacedIn(from), goals.ForEach(w.fi, w.wren),
				titled("Walk, autumn"), goals.StartingOn(dates.New(2026, 9, 7)))
			repeat := goals.AHabit(t, w.db, append(again(first, "repeat", jan),
				goals.PlacedIn(from), goals.ForEach(w.fi, w.wren), titled("Walk, winter"))...)
			w.checkIn(t, first, w.fi.ID)

			moved := first
			if tc.byRepeat {
				moved = repeat
			}
			path := fmt.Sprintf("/api/v1/goals/%d", moved.Goal.ID)
			apitest.WantStatus(t, send(t, w.parent(t), http.MethodPatch, path, wire.GoalChange{ContainerID: &to.ID}), http.StatusOK)

			// Every goal of the series is in the one container.
			for _, g := range []goals.MadeGoal{first, repeat} {
				got := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID))
				if got.ContainerID != to.ID {
					t.Errorf("goal %d is in container %d, want %d", g.Goal.ID, got.ContainerID, to.ID)
				}
			}

			want := []string{}
			if !tc.toHidden {
				want = []string{"Checked in: " + first.Goal.Title}
			}
			readers := map[string]*apitest.Client{
				"the goal's kid": w.env.AsPerson(t, w.fi.ID),
				"a sibling":      w.env.AsPerson(t, w.wren.ID),
				"the bare wall":  w.wall(t),
				"a read token":   w.env.AsService(t, "read"),
			}
			for name, c := range readers {
				if got := logTitles(t, c, w.fi.ID); !slices.Equal(got, want) {
					t.Errorf("%s reads %q in Fi's log, want %q", name, got, want)
				}
			}
			if got := logTitles(t, w.parent(t), w.fi.ID); len(got) != 1 {
				t.Errorf("a parent reads %q, want the one line", got)
			}
		})
	}
}

// The schema holds a series in one container: a goal cannot be set in a
// container its series does not stand in, and moving the series row carries
// its goals along.
func TestTheSchemaRefusesASplitSeries(t *testing.T) {
	t.Parallel()
	jan := dates.New(2027, 1, 1)
	w := newWorld(t, march10)
	open := goals.AContainer(t, w.db, goals.Named("Open"), goals.SortedAt(1))
	parents := goals.AContainer(t, w.db, goals.Named("Parents"), goals.SortedAt(2))
	first := goals.AHabit(t, w.db, goals.PlacedIn(open), goals.ForEach(w.fi, w.wren), titled("Walk, autumn"))
	// A repeat asked into another container is made in the series' own.
	repeat := goals.AHabit(t, w.db, append(again(first, "repeat", jan),
		goals.PlacedIn(parents), goals.ForEach(w.fi, w.wren), titled("Walk, winter"))...)
	if repeat.Goal.ContainerID != open.ID || repeat.Goal.SeriesID != first.Goal.SeriesID {
		t.Errorf("the repeat is in container %d of series %d, want %d of %d",
			repeat.Goal.ContainerID, repeat.Goal.SeriesID, open.ID, first.Goal.SeriesID)
	}
	err := store.Exec(t.Context(), w.db, "test", fmt.Sprintf(`UPDATE goals SET container_id = %d WHERE id = %d`, parents.ID, repeat.Goal.ID))
	if err == nil || !strings.Contains(err.Error(), "goals_series_fkey") {
		t.Errorf("the schema took a goal into another container than its series': %v", err)
	}
	if err := store.Exec(t.Context(), w.db, "test", fmt.Sprintf(`UPDATE goal_series SET container_id = %d WHERE id = %d`, parents.ID, first.Goal.SeriesID)); err != nil {
		t.Fatal(err)
	}
	for _, g := range []goals.MadeGoal{first, repeat} {
		got := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID))
		if got.ContainerID != parents.ID {
			t.Errorf("goal %d is in container %d after its series moved, want %d", g.Goal.ID, got.ContainerID, parents.ID)
		}
	}
}

// A series made after the table has an id of its own, which is never read as
// a goal's: a series whose id is another goal's id is its own series.
func TestASeriesIdIsNotAGoalsId(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	jan := dates.New(2027, 1, 1)
	c := goals.AContainer(t, w.db)
	a := goals.AHabit(t, w.db, goals.PlacedIn(c), titled("A"), goals.ClosedOn(jan, "reached"))
	// Goals 2 and 3 are a repeat and a new series: ids no longer line up.
	repeat := goals.AHabit(t, w.db, append(again(a, "repeat", jan), goals.PlacedIn(c), titled("A again"))...)
	b := goals.AHabit(t, w.db, goals.PlacedIn(c), titled("B"))
	if repeat.Goal.SeriesID != a.Goal.SeriesID {
		t.Fatalf("a repeat is in series %d, want %d", repeat.Goal.SeriesID, a.Goal.SeriesID)
	}
	if b.Goal.SeriesID == b.Goal.ID {
		t.Fatalf("the new series' id %d is the goal's own id: the test cannot tell them apart", b.Goal.SeriesID)
	}
	got := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goal-series/%d", b.Goal.SeriesID))
	if got.ID != b.Goal.ID || got.SeriesID != b.Goal.SeriesID {
		t.Errorf("the series %d answers goal %d of series %d, want goal %d", b.Goal.SeriesID, got.ID, got.SeriesID, b.Goal.ID)
	}
	// The id of b's goal is a goal id, and no series answers to it unless one
	// has that number.
	if b.Goal.ID != a.Goal.SeriesID && b.Goal.ID != b.Goal.SeriesID {
		apitest.WantStatus(t, apitest.Do(t, w.parent(t), http.MethodGet, fmt.Sprintf("/api/v1/goal-series/%d", b.Goal.ID), nil), http.StatusNotFound)
	}
}

// checkIn logs one entry on a goal's first track for a person, as a parent.
func (w *world) checkIn(t *testing.T, g goals.MadeGoal, personID int64) {
	t.Helper()
	var track int64
	for _, tr := range g.Tracks {
		if tr.PersonID != nil && *tr.PersonID == personID {
			track = tr.ID
		}
	}
	path := fmt.Sprintf("/api/v1/goals/%d/entries", g.Goal.ID)
	apitest.WantStatus(t, send(t, w.parent(t), http.MethodPost, path, logBody(track)), http.StatusOK)
}

var _ = wire.PersonLog{}
