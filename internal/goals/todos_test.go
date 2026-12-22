package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The asks of goals as to-dos, through GET /todos?source=goal and the
// platform's to-do routes. Today is Wednesday 10 March 2027.

func goalTodos(t *testing.T, c *apitest.Client, day dates.Date, query string) []wire.Todo {
	t.Helper()
	return read[wire.TodoList](t, c, fmt.Sprintf("/api/v1/todos?source=goal&date=%s%s", day, query)).Items
}

func todoPath(id string, day dates.Date, person int64) string {
	p := fmt.Sprintf("/api/v1/todos/goal/%s/done?date=%s", id, day)
	if person != 0 {
		p += fmt.Sprintf("&personId=%d", person)
	}
	return p
}

func tick(t *testing.T, c *apitest.Client, id string, day dates.Date, person int64) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPut, todoPath(id, day, person), nil)
}

func untick(t *testing.T, c *apitest.Client, id string, day dates.Date, person int64) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodDelete, todoPath(id, day, person), nil)
}

func TestAPersonsAskIsTheirTodo(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.finn))
	finnsTrack := habit.Tracks[0]

	items := goalTodos(t, w.parent(t), entriesDay, "")
	if len(items) != 1 {
		t.Fatalf("todos: %+v", items)
	}
	td := items[0]
	if td.PersonID != w.finn.ID || !td.IsPersonNeeded || td.Source != "goal" || td.Due != home.DueLater || td.Stars != 0 || td.Done {
		t.Fatalf("Finn's ask: %+v", td)
	}
	if want := fmt.Sprintf("%d-2027-03-08", finnsTrack.ID); td.ID != want {
		t.Fatalf("id %q, want %q", td.ID, want)
	}
	if len(td.OwnerIDs) != 0 {
		t.Fatalf("an ask for one person has owners %v", td.OwnerIDs)
	}

	// Three days outside meet the week's ask: it is gone from the list.
	for _, d := range []int{8, 9, 10} {
		goals.Logged(t, w.db, finnsTrack, dates.New(2027, 3, d), quantity.Scale)
	}
	if items := goalTodos(t, w.parent(t), entriesDay, ""); len(items) != 0 {
		t.Fatalf("a met ask is still listed: %+v", items)
	}
	// The next week has its own.
	if items := goalTodos(t, w.parent(t), entriesDay.AddDays(7), ""); len(items) != 1 {
		t.Fatalf("next week: %+v", items)
	}
}

func TestASharedAskIsOneTodoForEveryOwner(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	books := goals.ACount(t, w.db, goals.SharedBy(w.alex, w.jo))
	alex, jo := w.parent(t), w.env.AsPerson(t, w.jo.ID)

	items := goalTodos(t, alex, entriesDay, "")
	if len(items) != 1 {
		t.Fatalf("todos: %+v", items)
	}
	td := items[0]
	if !slices.Equal(td.OwnerIDs, []int64{w.alex.ID, w.jo.ID}) || td.PersonID != w.alex.ID || len(td.HelperIDs) != 0 {
		t.Fatalf("owners: %+v", td)
	}
	for _, p := range []int64{w.alex.ID, w.jo.ID} {
		if got := goalTodos(t, alex, entriesDay, fmt.Sprintf("&personId=%d", p)); len(got) != 1 {
			t.Fatalf("person %d sees %+v", p, got)
		}
	}
	if got := goalTodos(t, alex, entriesDay, fmt.Sprintf("&personId=%d", w.finn.ID)); len(got) != 0 {
		t.Fatalf("Finn sees %+v", got)
	}

	apitest.WantStatus(t, tick(t, jo, td.ID, entriesDay, 0), http.StatusOK)
	if n := countOf(t, w, `SELECT count(*) FROM goal_entries WHERE track_id = $1 AND person_id = $2 AND origin = 'todo'`,
		books.Tracks[0].ID, w.jo.ID); n != 1 {
		t.Fatalf("Jo's entries: %d", n)
	}
	if got := goalTodos(t, alex, entriesDay, ""); len(got) != 1 || !got[0].Done {
		t.Fatalf("after Jo's tick: %+v", got)
	}
}

func TestAHouseholdGoalSendsNoTodo(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	goals.ACount(t, w.db)
	goals.AHabit(t, w.db, goals.With(func(g *goals.GoalRow) { g.Title = "Family walk" }))
	for _, day := range []dates.Date{entriesDay, entriesDay.AddDays(1), dates.New(2027, 3, 31)} {
		if items := goalTodos(t, w.parent(t), day, ""); len(items) != 0 {
			t.Fatalf("%s: %+v", day, items)
		}
	}
}

func TestAMonthlyAskStaysAllMonth(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	books := goals.ACount(t, w.db, goals.ForEach(w.finn))
	track := books.Tracks[0].ID
	alex := w.parent(t)

	for _, d := range []int{1, 2, 15, 31} {
		day := dates.New(2027, 3, d)
		items := goalTodos(t, alex, day, "")
		if len(items) != 1 {
			t.Fatalf("%s: %+v", day, items)
		}
		if want := fmt.Sprintf("%d-2027-03-01", track); items[0].ID != want || items[0].Due != home.DueMonth {
			t.Fatalf("%s: %+v, want id %s", day, items[0], want)
		}
	}
	items := goalTodos(t, alex, dates.New(2027, 4, 1), "")
	if len(items) != 1 || items[0].ID != fmt.Sprintf("%d-2027-04-01", track) {
		t.Fatalf("1 April: %+v", items)
	}
}

func TestATodoTickIsTheEntryATileTapWrites(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.finn))
	id := goalTodos(t, w.parent(t), entriesDay, "")[0].ID
	finn := w.asKid(t, w.finn)
	events := w.env.Published(t)

	apitest.WantStatus(t, tick(t, finn, id, entriesDay, 0), http.StatusOK)
	query := `SELECT count(*) FROM goal_entries WHERE track_id = $1 AND origin = 'todo' AND person_id = $2 AND recorded_by_id = $2 AND voided_at IS NULL`
	if n := countOf(t, w, query, habit.Tracks[0].ID, w.finn.ID); n != 1 {
		t.Fatalf("entries: %d", n)
	}
	if got := events(); !slices.Equal(got, []string{"goal.logged: goals,todos"}) {
		t.Fatalf("published %v", got)
	}
	// The same tick again adds none.
	apitest.WantStatus(t, tick(t, finn, id, entriesDay, 0), http.StatusOK)
	if n := countOf(t, w, query, habit.Tracks[0].ID, w.finn.ID); n != 1 {
		t.Fatalf("entries after a second tick: %d", n)
	}
	if got := events(); len(got) != 0 {
		t.Fatalf("a tick already there told the house: %v", got)
	}
	// It keeps its place, done, for that day.
	if got := goalTodos(t, finn, entriesDay, ""); len(got) != 1 || !got[0].Done {
		t.Fatalf("after the tick: %+v", got)
	}
}

func TestAGoalTodoNeedsSomebody(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	goals.AHabit(t, w.db, goals.ForEach(w.finn))
	id := goalTodos(t, w.parent(t), entriesDay, "")[0].ID

	wall := w.wall(t)
	for _, person := range []int64{0, w.finn.ID} {
		resp := tick(t, wall, id, entriesDay, person)
		if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "Tap your face first." {
			t.Fatalf("a bare screen, person %d: %q", person, got)
		}
	}
	// A parent names Finn: Finn's entry, entered by Alex.
	apitest.WantStatus(t, tick(t, w.parent(t), id, entriesDay, w.finn.ID), http.StatusOK)
	if n := countOf(t, w, `SELECT count(*) FROM goal_entries WHERE person_id = $1 AND recorded_by_id = $2 AND origin = 'todo'`,
		w.finn.ID, w.alex.ID); n != 1 {
		t.Fatalf("Finn's entry entered by Alex: %d", n)
	}
	// Wren cannot tick Finn's ask.
	apitest.WantStatus(t, tick(t, w.asKid(t, w.wren), id, entriesDay, 0), http.StatusForbidden)

	// On a kid-locked screen a kid's tick is locked out.
	locked := w.wall(t)
	alex := w.signedIn(t, locked, w.alex.ID)
	apitest.WantStatus(t, apitest.Do(t, alex, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	apitest.WantStatus(t, tick(t, w.signedIn(t, locked, w.finn.ID), id, entriesDay, 0), http.StatusLocked)
}

func TestUntickingAGoalTodoVoidsItsEntry(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	goals.AHabit(t, w.db, goals.ForEach(w.finn))
	id := goalTodos(t, w.parent(t), entriesDay, "")[0].ID
	finn := w.asKid(t, w.finn)
	apitest.WantStatus(t, tick(t, finn, id, entriesDay, 0), http.StatusOK)

	apitest.WantStatus(t, untick(t, finn, id, entriesDay, 0), http.StatusOK)
	if n := countOf(t, w, `SELECT count(*) FROM goal_entries WHERE origin = 'todo' AND voided_at IS NOT NULL`); n != 1 {
		t.Fatalf("voided: %d", n)
	}
	if n := countOf(t, w, `SELECT count(*) FROM goal_entry_edits WHERE action = 'remove'`); n != 1 {
		t.Fatalf("edit rows: %d", n)
	}
	if got := goalTodos(t, finn, entriesDay, ""); len(got) != 1 || got[0].Done {
		t.Fatalf("after the un-tick: %+v", got)
	}
}

func TestACheckListStepIsATodo(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	goals.AChecklist(t, w.db, goals.ForEach(w.finn))
	finn := w.asKid(t, w.finn)
	items := goalTodos(t, finn, entriesDay, "")
	if len(items) != 1 || items[0].Title != "Pack the tent" {
		t.Fatalf("steps: %+v", items)
	}
	apitest.WantStatus(t, tick(t, finn, items[0].ID, entriesDay, 0), http.StatusOK)
	if n := countOf(t, w, `SELECT count(*) FROM goal_entries WHERE origin = 'todo' AND step_id IS NOT NULL`); n != 1 {
		t.Fatalf("step ticks: %d", n)
	}
}

func TestAnUnknownGoalTodoIsNotFound(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	for _, id := range []string{"999-2027-03-08", "5-0-9"} {
		apitest.WantStatus(t, tick(t, w.parent(t), id, entriesDay, 0), http.StatusNotFound)
	}
}

func TestAsksAndDatesFollowWhoSeesTheGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	habit := goals.ACount(t, w.db, goals.ForEach(w.finn),
		goals.With(func(g *goals.GoalRow) { g.Frame, g.DueOn = "by_date", dates.New(2027, 3, 20) }))
	w.forParents(t, goals.GoalThing(habit.Goal.ID))
	_ = habit
	for name, c := range map[string]*apitest.Client{"wall": w.wall(t), "Wren": w.asKid(t, w.wren)} {
		if got := goalTodos(t, c, entriesDay, ""); len(got) != 0 {
			t.Fatalf("%s sees %+v", name, got)
		}
		if got := calendarGoals(t, c); len(got) != 0 {
			t.Fatalf("%s sees dates %+v", name, got)
		}
	}
	if got := goalTodos(t, w.parent(t), entriesDay, ""); len(got) != 1 {
		t.Fatalf("a parent: %+v", got)
	}
	if got := calendarGoals(t, w.parent(t)); len(got) != 1 {
		t.Fatalf("a parent's dates: %+v", got)
	}
}

func TestWithGoalsOffTheAsksAreGone(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	goals.AHabit(t, w.db, goals.ForEach(w.finn))
	id := goalTodos(t, w.parent(t), entriesDay, "")[0].ID
	if err := w.db.ModuleSwitch(t.Context(), "goals", false); err != nil {
		t.Fatal(err)
	}
	if got := goalTodos(t, w.parent(t), entriesDay, ""); len(got) != 0 {
		t.Fatalf("goals off: %+v", got)
	}
	apitest.WantStatus(t, tick(t, w.asKid(t, w.finn), id, entriesDay, 0), http.StatusNotFound)
}

func TestAnAmountAskTicksItsFirstQuickAdd(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	books := goals.ACount(t, w.db, goals.ForEach(w.finn))
	finn := w.asKid(t, w.finn)
	id := goalTodos(t, finn, entriesDay, "")[0].ID
	apitest.WantStatus(t, tick(t, finn, id, entriesDay, 0), http.StatusOK)
	if n := countOf(t, w, `SELECT count(*) FROM goal_entries WHERE track_id = $1 AND origin = 'todo' AND value_milli = 1000`, books.Tracks[0].ID); n != 1 {
		t.Fatalf("entries: %d", n)
	}
}
