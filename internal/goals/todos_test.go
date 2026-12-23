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

// goalTodos is what the to-do list holds for the source "goal" on a day.
func goalTodos(t *testing.T, c *apitest.Client, day string) []wire.Todo {
	t.Helper()
	return read[wire.TodoList](t, c, "/api/v1/todos?source=goal&date="+day).Items
}

func todoPath(id string) string { return "/api/v1/todos/goal/" + id + "/done" }

func TestGoalTodosListWhatPeopleTick(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.finn, w.wren))
	goals.AHabit(t, w.db)                          // a household number: nobody's to tick
	goals.AMeasure(t, w.db, goals.ForEach(w.finn)) // not a tick
	steps := goals.AChecklist(t, w.db, goals.ForEach(w.finn))
	goals.AHabit(t, w.db, goals.ForEach(w.finn), goals.ClosedOn(march10, "reached")) // closed: none
	goals.Logged(t, w.db, habit.Tracks[1], march10, *goals.Whole(1))

	got := goalTodos(t, w.parent(t), "2027-03-10")
	type row struct {
		id     string
		person int64
		done   bool
	}
	rows := make([]row, 0, len(got))
	for _, td := range got {
		rows = append(rows, row{td.ID, td.PersonID, td.Done})
	}
	want := []row{
		{fmt.Sprint(habit.Tracks[0].ID), w.finn.ID, false},
		{fmt.Sprintf("%d-%d", steps.Tracks[0].ID, steps.Steps[0].ID), w.finn.ID, false},
		{fmt.Sprint(habit.Tracks[1].ID), w.wren.ID, true},
	}
	order := func(r row) int { return slices.IndexFunc(want, func(w row) bool { return w.id == r.id }) }
	slices.SortFunc(rows, func(a, b row) int { return order(a) - order(b) })
	if !slices.Equal(rows, want) {
		t.Errorf("the list holds %+v, want %+v", rows, want)
	}

	detail := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID))
	if a := detail.Tracks[0].Ask; a == nil || a.TodoID != fmt.Sprint(habit.Tracks[0].ID) {
		t.Errorf("the ask says %+v, want to-do %d", a, habit.Tracks[0].ID)
	}
}

func TestTickingAGoalTodoLogsAndUnTickingVoids(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.finn, w.wren))
	steps := goals.AChecklist(t, w.db, goals.ForEach(w.finn))
	published := w.env.Published(t)
	finn := w.env.AsPerson(t, w.finn.ID)
	id := fmt.Sprint(habit.Tracks[0].ID)

	apitest.WantStatus(t, send(t, finn, http.MethodPut, todoPath(id), nil), http.StatusOK)
	apitest.WantStatus(t, send(t, finn, http.MethodPut, todoPath(id), nil), http.StatusOK) // nothing more
	entries := read[wire.GoalEntryList](t, finn, fmt.Sprintf("/api/v1/goals/%d/entries", habit.Goal.ID)).Entries
	if len(entries) != 1 || entries[0].Origin != "todo" || entries[0].On != "2027-03-10" || entries[0].IsVoided {
		t.Fatalf("after ticking twice the goal holds %+v, want one entry from the list", entries)
	}
	if got := goalTodos(t, finn, "2027-03-10"); !slices.ContainsFunc(got, func(td wire.Todo) bool { return td.ID == id && td.Done }) {
		t.Errorf("after ticking, the list holds %+v", got)
	}

	apitest.WantStatus(t, send(t, finn, http.MethodDelete, todoPath(id), nil), http.StatusOK)
	apitest.WantStatus(t, send(t, finn, http.MethodDelete, todoPath(id), nil), http.StatusOK) // nothing more
	entries = read[wire.GoalEntryList](t, finn, fmt.Sprintf("/api/v1/goals/%d/entries", habit.Goal.ID)).Entries
	if len(entries) != 1 || !entries[0].IsVoided {
		t.Errorf("after un-ticking the goal holds %+v, want the entry voided", entries)
	}
	if want := []string{"goals.entry.logged: goals,todos,people", "goals.entry.voided: goals,todos,people"}; !slices.Equal(published(), want) {
		t.Errorf("published %q, want %q", published(), want)
	}

	// A list's next step is ticked as a step.
	stepID := fmt.Sprintf("%d-%d", steps.Tracks[0].ID, steps.Steps[0].ID)
	apitest.WantStatus(t, send(t, w.parent(t), http.MethodPut, todoPath(stepID), nil), http.StatusOK)
	list := read[wire.GoalEntryList](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d/entries", steps.Goal.ID)).Entries
	if len(list) != 1 || list[0].StepID == nil || *list[0].StepID != steps.Steps[0].ID || list[0].Origin != "todo" {
		t.Errorf("after ticking the step the goal holds %+v", list)
	}
}

func TestGoalTodoRefusals(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.finn, w.wren))
	steps := goals.AChecklist(t, w.db, goals.ForEach(w.finn))
	gate := fmt.Sprintf("%d-%d", steps.Tracks[0].ID, steps.Steps[1].ID)
	first := fmt.Sprintf("%d-%d", steps.Tracks[0].ID, steps.Steps[0].ID)
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		id     string
		status int
	}{
		{"a kid ticks another's", func() *apitest.Client { return w.env.AsPerson(t, w.finn.ID) }, fmt.Sprint(habit.Tracks[1].ID), http.StatusForbidden},
		{"the wall with nobody signed in", func() *apitest.Client { return w.wall(t) }, fmt.Sprint(habit.Tracks[0].ID), http.StatusForbidden},
		{"a parent ticks a kid's", func() *apitest.Client { return w.parent(t) }, fmt.Sprint(habit.Tracks[0].ID), http.StatusOK},
		{"a kid ticks their step", func() *apitest.Client { return w.env.AsPerson(t, w.finn.ID) }, first, http.StatusOK},
		{"a gate is never on the list", func() *apitest.Client { return w.parent(t) }, gate, http.StatusNotFound},
		{"a number that is not there", func() *apitest.Client { return w.parent(t) }, "99999", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apitest.WantStatus(t, send(t, tc.client(), http.MethodPut, todoPath(tc.id), nil), tc.status)
		})
	}
}

func TestGoalTodoListLeavesOutWhatIsNotAskedOrSeen(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	finn := w.env.AsPerson(t, w.finn.ID)
	asked := goals.AHabit(t, w.db, goals.ForEach(w.finn))
	skipped := goals.AHabit(t, w.db, goals.ForEach(w.finn), goals.With(func(g *goals.GoalRow) { g.Weekdays, g.Rhythm = 1, "each" })) // Mondays; the 10th is a Wednesday
	later := goals.AHabit(t, w.db, goals.ForEach(w.finn), goals.StartingOn(dates.New(2027, 3, 11)))
	private := goals.AHabit(t, w.db, goals.ForEach(w.finn))
	w.forParents(t, goals.GoalThing(private.Goal.ID))

	listed := func(c *apitest.Client, g goals.MadeGoal) bool {
		return slices.ContainsFunc(goalTodos(t, c, "2027-03-10"), func(td wire.Todo) bool { return td.ID == fmt.Sprint(g.Tracks[0].ID) })
	}
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		goal   goals.MadeGoal
		want   bool
	}{
		{"a goal asked today", func() *apitest.Client { return finn }, asked, true},
		{"a weekday the goal skips", func() *apitest.Client { return finn }, skipped, false},
		{"a day before the goal began", func() *apitest.Client { return finn }, later, false},
		{"a private goal, for a reader who may not see it", func() *apitest.Client { return finn }, private, false},
		{"a private goal, for a parent", func() *apitest.Client { return w.parent(t) }, private, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := listed(tc.client(), tc.goal); got != tc.want {
				t.Errorf("listed is %v, want %v", got, tc.want)
			}
			if !tc.want {
				resp := send(t, tc.client(), http.MethodPut, todoPath(fmt.Sprint(tc.goal.Tracks[0].ID)), nil)
				apitest.WantStatus(t, resp, http.StatusNotFound)
			}
		})
	}
}

func TestTickingAGoalTodoForSomeone(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.finn, w.wren))
	steps := goals.AChecklist(t, w.db, goals.ForEach(w.finn))
	finnDay := fmt.Sprint(habit.Tracks[0].ID)
	finnStep := fmt.Sprintf("%d-%d", steps.Tracks[0].ID, steps.Steps[0].ID)
	named := func(id int64) *wire.TodoTickInput { return &wire.TodoTickInput{PersonID: &id} }
	tests := []struct {
		name   string
		client func(*testing.T) *apitest.Client
		id     string
		body   *wire.TodoTickInput
		status int
		// who the entry counts for and who tapped, when one is written.
		credit, tapped int64
		track          int64
	}{
		{"a parent ticks a day for the person", w.parent, finnDay, named(w.finn.ID), http.StatusOK, w.finn.ID, w.alex.ID, habit.Tracks[0].ID},
		{"a parent ticks a step for the person", w.parent, finnStep, named(w.finn.ID), http.StatusOK, w.finn.ID, w.alex.ID, steps.Tracks[0].ID},
		{"a parent names nobody", w.parent, finnDay, nil, http.StatusOK, w.finn.ID, w.alex.ID, habit.Tracks[0].ID},
		{"a parent names someone not on the number", w.parent, finnDay, named(w.wren.ID), http.StatusUnprocessableEntity, 0, 0, 0},
		{"a parent names someone who is not there", w.parent, finnDay, named(9999), http.StatusUnprocessableEntity, 0, 0, 0},
		{"a kid names themselves", func(t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.finn.ID) }, finnDay, named(w.finn.ID), http.StatusOK, w.finn.ID, w.finn.ID, habit.Tracks[0].ID},
		{"a kid names a sibling", func(t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.finn.ID) }, finnDay, named(w.wren.ID), http.StatusForbidden, 0, 0, 0},
		{"the wall names someone", w.wall, finnDay, named(w.finn.ID), http.StatusForbidden, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body any
			if tt.body != nil {
				body = *tt.body
			}
			apitest.WantStatus(t, send(t, tt.client(t), http.MethodPut, todoPath(tt.id), body), tt.status)
			ids := []int64{habit.Tracks[0].ID, habit.Tracks[1].ID, steps.Tracks[0].ID}
			entries, err := goals.LiveEntries(t.Context(), w.db, ids)
			if err != nil {
				t.Fatal(err)
			}
			if tt.status != http.StatusOK {
				if len(entries) != 0 {
					t.Fatalf("a refused tick wrote %+v", entries)
				}
				return
			}
			if len(entries) != 1 || entries[0].TrackID != tt.track || entries[0].PersonID == nil || *entries[0].PersonID != tt.credit ||
				entries[0].RecordedByID == nil || *entries[0].RecordedByID != tt.tapped {
				t.Fatalf("entries = %+v, want one on track %d for %d tapped by %d", entries, tt.track, tt.credit, tt.tapped)
			}
			apitest.WantStatus(t, send(t, w.parent(t), http.MethodDelete, todoPath(tt.id), nil), http.StatusOK)
			if entries, _ = goals.LiveEntries(t.Context(), w.db, ids); len(entries) != 0 {
				t.Fatalf("un-ticking left %+v", entries)
			}
		})
	}
}

// TestHouseholdGoalTodosAreOnNoList holds that a household goal is on no
// personal list and its tick is refused, whoever taps.
func TestHouseholdGoalTodosAreOnNoList(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	household := goals.AHabit(t, w.db)
	track := household.Tracks[0].ID
	if got := goalTodos(t, w.parent(t), "2027-03-10"); len(got) != 0 {
		t.Fatalf("the list holds %+v, want nothing", got)
	}
	for _, c := range []*apitest.Client{w.parent(t), w.env.AsPerson(t, w.finn.ID)} {
		apitest.WantStatus(t, send(t, c, http.MethodPut, todoPath(fmt.Sprint(track)), nil), http.StatusNotFound)
	}
	if entries, _ := goals.LiveEntries(t.Context(), w.db, []int64{track}); len(entries) != 0 {
		t.Fatalf("a refused tick wrote %+v", entries)
	}
}

// TestSharedGoalTodos holds the rule that a shared number is on each owner's
// list, one tick closes it for all, and the entry counts for who ticked.
func TestSharedGoalTodos(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	one := goals.AChecklist(t, w.db, goals.SharedBy(w.finn))
	two := goals.AChecklist(t, w.db, goals.SharedBy(w.finn, w.wren))
	days := goals.AHabit(t, w.db, goals.SharedBy(w.finn, w.wren))
	oneStep := fmt.Sprintf("%d-%d", one.Tracks[0].ID, one.Steps[0].ID)
	twoStep := fmt.Sprintf("%d-%d", two.Tracks[0].ID, two.Steps[0].ID)
	finn, wren := w.env.AsPerson(t, w.finn.ID), w.env.AsPerson(t, w.wren.ID)
	named := func(id int64) any { return wire.TodoTickInput{PersonID: &id} }
	lists := func(c *apitest.Client, person int64, id string) (listed, done bool) {
		for _, td := range read[wire.TodoList](t, c, fmt.Sprintf("/api/v1/todos?source=goal&date=2027-03-10&personId=%d", person)).Items {
			if td.ID == id {
				listed, done = true, td.Done
			}
		}
		return listed, done
	}
	live := func(track int64) []goals.EntryRow {
		e, err := goals.LiveEntries(t.Context(), w.db, []int64{track})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	wantEntry := func(e []goals.EntryRow, credit, tapped int64) {
		t.Helper()
		if len(e) != 1 || e[0].PersonID == nil || *e[0].PersonID != credit || e[0].RecordedByID == nil || *e[0].RecordedByID != tapped {
			t.Fatalf("entries = %+v, want one for %d tapped by %d", e, credit, tapped)
		}
	}

	t.Run("one owner: the owner ticks", func(t *testing.T) {
		apitest.WantStatus(t, send(t, finn, http.MethodPut, todoPath(oneStep), nil), http.StatusOK)
		wantEntry(live(one.Tracks[0].ID), w.finn.ID, w.finn.ID)
		if l, d := lists(finn, w.finn.ID, oneStep); !l || !d {
			t.Errorf("owner's list: listed %v done %v", l, d)
		}
		apitest.WantStatus(t, send(t, finn, http.MethodDelete, todoPath(oneStep), nil), http.StatusOK)
		if len(live(one.Tracks[0].ID)) != 0 {
			t.Error("untick left an entry")
		}
	})
	t.Run("one owner: a parent names the owner", func(t *testing.T) {
		apitest.WantStatus(t, send(t, w.parent(t), http.MethodPut, todoPath(oneStep), named(w.finn.ID)), http.StatusOK)
		wantEntry(live(one.Tracks[0].ID), w.finn.ID, w.alex.ID)
		apitest.WantStatus(t, send(t, w.parent(t), http.MethodDelete, todoPath(oneStep), nil), http.StatusOK)
	})
	t.Run("one owner: a parent names nobody", func(t *testing.T) {
		apitest.WantStatus(t, send(t, w.parent(t), http.MethodPut, todoPath(oneStep), nil), http.StatusOK)
		wantEntry(live(one.Tracks[0].ID), w.finn.ID, w.alex.ID)
		apitest.WantStatus(t, send(t, w.parent(t), http.MethodDelete, todoPath(oneStep), nil), http.StatusOK)
	})
	t.Run("a kid who is not an owner", func(t *testing.T) {
		if l, _ := lists(wren, w.wren.ID, oneStep); l {
			t.Error("listed on a non-owner's list")
		}
		apitest.WantStatus(t, send(t, wren, http.MethodPut, todoPath(oneStep), nil), http.StatusForbidden)
		apitest.WantStatus(t, send(t, w.parent(t), http.MethodPut, todoPath(oneStep), named(w.wren.ID)), http.StatusUnprocessableEntity)
		if len(live(one.Tracks[0].ID)) != 0 {
			t.Error("a refused tick wrote an entry")
		}
	})
	t.Run("two owners: one ticks, both lists close, the other unticks", func(t *testing.T) {
		for _, p := range []int64{w.finn.ID, w.wren.ID} {
			if l, d := lists(w.parent(t), p, twoStep); !l || d {
				t.Fatalf("before: person %d listed %v done %v", p, l, d)
			}
		}
		apitest.WantStatus(t, send(t, finn, http.MethodPut, todoPath(twoStep), nil), http.StatusOK)
		apitest.WantStatus(t, send(t, wren, http.MethodPut, todoPath(twoStep), nil), http.StatusOK) // already done
		wantEntry(live(two.Tracks[0].ID), w.finn.ID, w.finn.ID)
		for _, p := range []int64{w.finn.ID, w.wren.ID} {
			if l, d := lists(w.parent(t), p, twoStep); !l || !d {
				t.Errorf("after: person %d listed %v done %v", p, l, d)
			}
		}
		apitest.WantStatus(t, send(t, wren, http.MethodDelete, todoPath(twoStep), nil), http.StatusOK)
		if len(live(two.Tracks[0].ID)) != 0 {
			t.Error("the untick left an entry")
		}
		for _, p := range []int64{w.finn.ID, w.wren.ID} {
			if l, d := lists(w.parent(t), p, twoStep); !l || d {
				t.Errorf("reopened: person %d listed %v done %v", p, l, d)
			}
		}
	})
	t.Run("two owners: an untick records who took it back", func(t *testing.T) {
		list := goals.AChecklist(t, w.db, goals.SharedBy(w.finn, w.wren))
		id := fmt.Sprintf("%d-%d", list.Tracks[0].ID, list.Steps[0].ID)
		apitest.WantStatus(t, send(t, finn, http.MethodPut, todoPath(id), nil), http.StatusOK)
		ticked := live(list.Tracks[0].ID)
		apitest.WantStatus(t, send(t, wren, http.MethodDelete, todoPath(id), nil), http.StatusOK)
		kept, err := goals.GetEntry(t.Context(), w.db, ticked[0].ID)
		if err != nil || kept.VoidedByID == nil || *kept.VoidedByID != w.wren.ID {
			t.Errorf("voided by %v (%v), want the kid who unticked, %d", kept.VoidedByID, err, w.wren.ID)
		}
	})
	t.Run("two owners: a kid cannot tick as the other", func(t *testing.T) {
		apitest.WantStatus(t, send(t, finn, http.MethodPut, todoPath(twoStep), named(w.wren.ID)), http.StatusForbidden)
	})
	t.Run("two owners: days are one entry", func(t *testing.T) {
		id := fmt.Sprint(days.Tracks[0].ID)
		apitest.WantStatus(t, send(t, wren, http.MethodPut, todoPath(id), nil), http.StatusOK)
		apitest.WantStatus(t, send(t, finn, http.MethodPut, todoPath(id), nil), http.StatusOK)
		wantEntry(live(days.Tracks[0].ID), w.wren.ID, w.wren.ID)
		if l, d := lists(finn, w.finn.ID, id); !l || !d {
			t.Errorf("listed %v done %v", l, d)
		}
	})
	t.Run("tracking each is independent", func(t *testing.T) {
		each := goals.AHabit(t, w.db, goals.ForEach(w.finn, w.wren))
		apitest.WantStatus(t, send(t, finn, http.MethodPut, todoPath(fmt.Sprint(each.Tracks[0].ID)), nil), http.StatusOK)
		if _, d := lists(wren, w.wren.ID, fmt.Sprint(each.Tracks[1].ID)); d {
			t.Error("closed the other's number")
		}
	})
	t.Run("a kid reads a sibling's list", func(t *testing.T) {
		hidden := goals.AChecklist(t, w.db, goals.SharedBy(w.finn))
		w.forParents(t, goals.GoalThing(hidden.Goal.ID))
		hiddenStep := fmt.Sprintf("%d-%d", hidden.Tracks[0].ID, hidden.Steps[0].ID)
		for _, tc := range []struct {
			name   string
			reader *apitest.Client
			id     string
			listed bool
		}{
			{"a goal they may see", wren, oneStep, true},
			{"a goal they may not see", wren, hiddenStep, false},
			{"a hidden goal, to its owner", finn, hiddenStep, false},
			{"a hidden goal, to a parent it is not hidden from", w.parent(t), hiddenStep, true},
		} {
			if l, _ := lists(tc.reader, w.finn.ID, tc.id); l != tc.listed {
				t.Errorf("%s: listed %v, want %v", tc.name, l, tc.listed)
			}
		}
		for _, td := range read[wire.TodoList](t, wren, "/api/v1/todos?source=goal&date=2027-03-10&personId="+fmt.Sprint(w.finn.ID)).Items {
			if td.ID == hiddenStep {
				t.Error("a hidden number is counted")
			}
		}
	})
	t.Run("two owners tick one step at once", func(t *testing.T) {
		race := goals.AChecklist(t, w.db, goals.SharedBy(w.finn, w.wren))
		id := fmt.Sprintf("%d-%d", race.Tracks[0].ID, race.Steps[0].ID)
		got := make(chan int, 2)
		for _, c := range []*apitest.Client{finn, wren} {
			go func() { got <- send(t, c, http.MethodPut, todoPath(id), nil).StatusCode }()
		}
		for range 2 {
			if code := <-got; code != http.StatusOK && code != http.StatusConflict {
				t.Errorf("a racing tick answered %d, want 200 or 409", code)
			}
		}
		if n := len(live(race.Tracks[0].ID)); n != 1 {
			t.Errorf("%d live entries, want one", n)
		}
	})
	t.Run("an untick leaves what was logged by hand", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			goal  goals.MadeGoal
			owner *apitest.Client
			by    int64
		}{
			{"a personal number", goals.AHabit(t, w.db, goals.ForEach(w.finn)), finn, w.finn.ID},
			{"a shared number", goals.AHabit(t, w.db, goals.SharedBy(w.finn, w.wren)), wren, w.wren.ID},
		} {
			track := tc.goal.Tracks[0]
			by := tc.by
			goals.Logged(t, w.db, track, march10, 1000, goals.EntryOpt(func(e *goals.EntryRow) { e.PersonID, e.RecordedByID = &by, &by }))
			id := fmt.Sprint(track.ID)
			apitest.WantStatus(t, send(t, tc.owner, http.MethodDelete, todoPath(id), nil), http.StatusConflict)
			if n := len(live(track.ID)); n != 1 {
				t.Errorf("%s: an untick left %d live entries, want the one logged by hand", tc.name, n)
			}
			if _, d := lists(tc.owner, tc.by, id); !d {
				t.Errorf("%s: no longer done", tc.name)
			}
		}
	})
	t.Run("closed and put away goals are not listed", func(t *testing.T) {
		closed := goals.AChecklist(t, w.db, goals.SharedBy(w.finn), goals.ClosedOn(march10, "reached"))
		if l, _ := lists(w.parent(t), w.finn.ID, fmt.Sprintf("%d-%d", closed.Tracks[0].ID, closed.Steps[0].ID)); l {
			t.Error("a closed goal is listed")
		}
	})
}
