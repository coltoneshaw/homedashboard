package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// setInactive sets a person inactive, as Admin does.
func setInactive(t *testing.T, db *store.DB, id int64) {
	t.Helper()
	if err := store.Exec(t.Context(), db, "set a person inactive", `UPDATE people SET active = false WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
}

// Wren has been set inactive: no read names them on a goal, and their number
// makes no to-do.
func TestAnInactivePersonIsNotNamedOnAGoal(t *testing.T) {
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
			box := goals.AContainer(t, w.db)
			shared := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.SharedBy(w.fi, w.wren))
			backed := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi), goals.SupportedBy(w.jo, w.wren))
			each := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi, w.wren))
			setInactive(t, w.db, w.wren.ID)
			c := r.client(w, t)
			gone := w.wren.ID

			for _, id := range []int64{shared.Goal.ID, backed.Goal.ID, each.Goal.ID} {
				g := read[wire.GoalDetail](t, c, fmt.Sprintf("/api/v1/goals/%d", id))
				if slices.Contains(g.OwnerIDs, gone) || slices.Contains(g.SupportIDs, gone) {
					t.Errorf("goal %d: owners %v, support %v name Wren", id, g.OwnerIDs, g.SupportIDs)
				}
				if slices.ContainsFunc(g.People, func(p wire.GoalPerson) bool { return p.PersonID == gone }) {
					t.Errorf("goal %d: people %+v name Wren", id, g.People)
				}
				for _, tr := range g.Tracks {
					if tr.PersonID != nil && *tr.PersonID == gone {
						t.Errorf("goal %d: track %d is Wren's", id, tr.TrackID)
					}
					if slices.Contains(tr.Can.LogPersonIDs, gone) {
						t.Errorf("goal %d: track %d may be logged by Wren: %v", id, tr.TrackID, tr.Can.LogPersonIDs)
					}
				}
			}
			for _, td := range goalTodos(t, c, march10.String()) {
				if td.PersonID == gone {
					t.Errorf("a to-do is Wren's: %+v", td)
				}
			}
		})
	}
}

func TestNobodyLogsForAnInactivePerson(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	box := goals.AContainer(t, w.db)
	shared := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.SharedBy(w.fi, w.wren))
	each := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi, w.wren))
	setInactive(t, w.db, w.wren.ID)
	wrens := slices.IndexFunc(each.Tracks, func(tr goals.TrackRow) bool { return tr.PersonID != nil && *tr.PersonID == w.wren.ID })
	for _, tc := range []struct {
		name   string
		goalID int64
		body   wire.GoalEntryLog
	}{
		{"on Wren's own number", each.Goal.ID, wire.GoalEntryLog{TrackID: each.Tracks[wrens].ID, ValueMilli: 1000}},
		{"on a shared number, naming Wren", shared.Goal.ID, wire.GoalEntryLog{TrackID: shared.Tracks[0].ID, ValueMilli: 1000, PersonID: &w.wren.ID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := apitest.WantProblem(t, send(t, w.parent(t), http.MethodPost, fmt.Sprintf("/api/v1/goals/%d/entries", tc.goalID), tc.body), http.StatusConflict)
			if got != "That person is not here any more." {
				t.Errorf("refused with %q", got)
			}
		})
	}
}
