package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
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

// A series split before a move carried it whole (a goal moved by hand) is
// still placed by its newest goal: Admin lists it there and the log judges
// its lines by that container. Goals cannot choose the safer of two
// containers for it, because Things has no reader, so this is the old rule
// kept, and a move of either goal brings the series together again.
func TestASeriesSplitBeforeIsPlacedByItsNewestGoalUntilMoved(t *testing.T) {
	t.Parallel()
	jan := dates.New(2027, 1, 1)
	w := newWorld(t, march10)
	open := goals.AContainer(t, w.db, goals.Named("Open"), goals.SortedAt(1))
	parents := goals.AContainer(t, w.db, goals.Named("Parents"), goals.SortedAt(2))
	w.forParents(t, goals.ContainerThing(parents.ID))
	first := goals.AHabit(t, w.db, goals.PlacedIn(parents), goals.ForEach(w.fi, w.wren), titled("Walk, autumn"))
	repeat := goals.AHabit(t, w.db, append(again(first, "repeat", jan),
		goals.PlacedIn(open), goals.ForEach(w.fi, w.wren), titled("Walk, winter"))...)

	var parent string
	for _, th := range read[wire.Visibility](t, w.parent(t), "/api/v1/visibility").Things {
		if th.ID == goals.GoalThing(first.Goal.ID) {
			parent = th.Parent
		}
	}
	if want := goals.ContainerThing(open.ID); parent != want {
		t.Errorf("Admin places the series under %q, want its newest goal's %q", parent, want)
	}

	// Moving the repeat brings the first goal with it.
	path := fmt.Sprintf("/api/v1/goals/%d", repeat.Goal.ID)
	apitest.WantStatus(t, send(t, w.parent(t), http.MethodPatch, path, wire.GoalChange{ContainerID: &parents.ID}), http.StatusOK)
	got := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", first.Goal.ID))
	if got.ContainerID != parents.ID {
		t.Errorf("the first goal is in container %d, want %d", got.ContainerID, parents.ID)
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
