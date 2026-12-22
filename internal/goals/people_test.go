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

// onGoal lists who is on the goal now, as "role:id", in person order.
func onGoal(g wire.GoalDetail) []string {
	var out []string
	for _, p := range g.People {
		if p.LeftOn == nil {
			out = append(out, fmt.Sprintf("%s:%d", p.Role, p.PersonID))
		}
	}
	slices.Sort(out)
	return out
}

// trackOwners lists whose numbers are live on the goal.
func trackOwners(g wire.GoalDetail) []int64 {
	var out []int64
	for _, tr := range g.Tracks {
		if tr.PersonID != nil {
			out = append(out, *tr.PersonID)
		}
	}
	slices.Sort(out)
	return out
}

func TestChangeGoalPeople(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	ids := func(p ...store.Person) []int64 {
		out := make([]int64, 0, len(p))
		for _, x := range p {
			out = append(out, x.ID)
		}
		return out
	}
	each := func(p ...store.Person) []goals.GoalOpt { return []goals.GoalOpt{goals.ForEach(p...)} }
	shared := func(p ...store.Person) []goals.GoalOpt { return []goals.GoalOpt{goals.SharedBy(p...)} }
	household := []goals.GoalOpt{goals.With(func(g *goals.GoalRow) { g.Audience, g.Tracking = "household", "shared" })}
	closed := []goals.GoalOpt{goals.ForEach(w.finn), goals.ClosedOn(march10, "missed")}

	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		goal   []goals.GoalOpt
		change any // a map where the body must carry an empty list
		status int
		people []string // who is on it after, when it worked
		tracks []int64  // whose numbers are live after, when it worked
	}{
		{
			"hand a goal to another owner", func() *apitest.Client { return w.parent(t) }, each(w.finn),
			wire.GoalChange{OwnerIDs: ids(w.wren)},
			http.StatusOK,
			[]string{fmt.Sprintf("owner:%d", w.wren.ID)},
			ids(w.wren),
		},
		{
			"add an owner to an each goal", func() *apitest.Client { return w.parent(t) }, each(w.finn),
			wire.GoalChange{OwnerIDs: ids(w.finn, w.wren)},
			http.StatusOK,
			[]string{fmt.Sprintf("owner:%d", w.finn.ID), fmt.Sprintf("owner:%d", w.wren.ID)},
			ids(w.finn, w.wren),
		},
		{
			"take one of two owners off", func() *apitest.Client { return w.parent(t) }, each(w.finn, w.wren),
			wire.GoalChange{OwnerIDs: ids(w.finn)},
			http.StatusOK,
			[]string{fmt.Sprintf("owner:%d", w.finn.ID)},
			ids(w.finn),
		},
		{
			"add an owner to a shared goal", func() *apitest.Client { return w.parent(t) }, shared(w.finn),
			wire.GoalChange{OwnerIDs: ids(w.finn, w.wren)},
			http.StatusOK,
			[]string{fmt.Sprintf("owner:%d", w.finn.ID), fmt.Sprintf("owner:%d", w.wren.ID)},
			[]int64{},
		},
		{
			"supporters only leave owners alone", func() *apitest.Client { return w.parent(t) }, each(w.finn),
			wire.GoalChange{SupportIDs: ids(w.alex)},
			http.StatusOK,
			[]string{fmt.Sprintf("support:%d", w.alex.ID), fmt.Sprintf("owner:%d", w.finn.ID)},
			ids(w.finn),
		},
		{
			"an owner becomes a supporter", func() *apitest.Client { return w.parent(t) }, each(w.finn, w.wren),
			wire.GoalChange{OwnerIDs: ids(w.finn), SupportIDs: ids(w.wren)},
			http.StatusOK,
			[]string{fmt.Sprintf("owner:%d", w.finn.ID), fmt.Sprintf("support:%d", w.wren.ID)},
			ids(w.finn),
		},
		{
			"a kid hands their goal to a sibling", func() *apitest.Client { return w.env.AsPerson(t, w.finn.ID) }, each(w.finn),
			wire.GoalChange{OwnerIDs: ids(w.wren)},
			http.StatusForbidden, nil, nil,
		},
		{
			"a kid takes a sibling's goal", func() *apitest.Client { return w.env.AsPerson(t, w.finn.ID) }, each(w.wren),
			wire.GoalChange{OwnerIDs: ids(w.wren, w.finn)},
			http.StatusForbidden, nil, nil,
		},
		{
			"the wall", func() *apitest.Client { return w.wall(t) }, each(w.finn),
			wire.GoalChange{OwnerIDs: ids(w.wren)},
			http.StatusForbidden, nil, nil,
		},
		{
			"no owner left", func() *apitest.Client { return w.parent(t) }, each(w.finn),
			map[string]any{"ownerIds": []int64{}},
			http.StatusUnprocessableEntity, nil, nil,
		},
		{
			"the only owner made a supporter", func() *apitest.Client { return w.parent(t) }, each(w.finn),
			map[string]any{"ownerIds": []int64{}, "supportIds": ids(w.finn)},
			http.StatusUnprocessableEntity, nil, nil,
		},
		{
			"a person who is not there", func() *apitest.Client { return w.parent(t) }, each(w.finn),
			wire.GoalChange{OwnerIDs: []int64{9999}},
			http.StatusUnprocessableEntity, nil, nil,
		},
		{
			"a person on twice", func() *apitest.Client { return w.parent(t) }, each(w.finn),
			wire.GoalChange{OwnerIDs: ids(w.finn), SupportIDs: ids(w.finn)},
			http.StatusUnprocessableEntity, nil, nil,
		},
		{
			"an owner on a household goal", func() *apitest.Client { return w.parent(t) }, household,
			wire.GoalChange{OwnerIDs: ids(w.finn)},
			http.StatusUnprocessableEntity, nil, nil,
		},
		{
			"a supporter on a household goal", func() *apitest.Client { return w.parent(t) }, household,
			wire.GoalChange{SupportIDs: ids(w.alex)},
			http.StatusOK,
			[]string{fmt.Sprintf("support:%d", w.alex.ID)},
			[]int64{},
		},
		{
			"a closed goal", func() *apitest.Client { return w.parent(t) }, closed,
			wire.GoalChange{OwnerIDs: ids(w.wren)},
			http.StatusConflict, nil, nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			habit := goals.AHabit(t, w.db, tc.goal...)
			path := fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID)
			before := read[wire.GoalDetail](t, w.parent(t), path)
			resp := send(t, tc.client(), http.MethodPatch, path, tc.change)
			apitest.WantStatus(t, resp, tc.status)
			after := read[wire.GoalDetail](t, w.parent(t), path)
			if tc.status != http.StatusOK {
				if !slices.Equal(onGoal(before), onGoal(after)) || !slices.Equal(trackOwners(before), trackOwners(after)) {
					t.Errorf("after the refusal people %v tracks %v; was %v, %v", onGoal(after), trackOwners(after), onGoal(before), trackOwners(before))
				}
				return
			}
			slices.Sort(tc.people)
			if got := onGoal(apitest.Decode[wire.GoalDetail](t, resp)); !slices.Equal(got, tc.people) {
				t.Errorf("people %v, want %v", got, tc.people)
			}
			if got := trackOwners(after); !slices.Equal(got, tc.tracks) {
				t.Errorf("numbers of %v, want %v", got, tc.tracks)
			}
		})
	}

	t.Run("one who leaves keeps their place in the history and gets their number back", func(t *testing.T) {
		habit := goals.AHabit(t, w.db, goals.ForEach(w.finn))
		path := fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID)
		first := read[wire.GoalDetail](t, w.parent(t), path)
		finnTrack := first.Tracks[0].TrackID
		goals.Logged(t, w.db, habit.Tracks[0], march10, 1000)

		apitest.WantStatus(t, send(t, w.parent(t), http.MethodPatch, path, wire.GoalChange{OwnerIDs: ids(w.wren)}), http.StatusOK)
		gone := read[wire.GoalDetail](t, w.parent(t), path)
		var left *string
		for _, p := range gone.People {
			if p.PersonID == w.finn.ID {
				left = p.LeftOn
			}
		}
		if left == nil || *left != "2027-03-10" {
			t.Errorf("finn left on %v, want 2027-03-10", left)
		}

		apitest.WantStatus(t, send(t, w.parent(t), http.MethodPatch, path, wire.GoalChange{OwnerIDs: ids(w.finn)}), http.StatusOK)
		back := read[wire.GoalDetail](t, w.parent(t), path)
		var again int64
		for _, tr := range back.Tracks {
			if tr.PersonID != nil && *tr.PersonID == w.finn.ID {
				again = tr.TrackID
			}
		}
		if again != finnTrack {
			t.Errorf("finn's number is %d after coming back, want %d: the number he had", again, finnTrack)
		}
	})
}
