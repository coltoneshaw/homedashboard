package httpapi

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// fakeTodos is a to-do source that answers from a list and remembers what it
// was asked.
type fakeTodos struct {
	key     string
	todos   []home.Todo
	refuse  string
	queries []home.TodoQuery
	ticks   []fakeTick
}

type fakeTick struct {
	id   string
	on   string
	done bool
	by   auth.Kind
}

func (f *fakeTodos) Key() string { return f.key }

func (f *fakeTodos) Todos(_ context.Context, q home.TodoQuery) ([]home.Todo, error) {
	f.queries = append(f.queries, q)
	return f.todos, nil
}

func (f *fakeTodos) SetDone(_ context.Context, id string, on dates.Date, done bool, by auth.Principal) (home.TodoChange, error) {
	f.ticks = append(f.ticks, fakeTick{id, on.String(), done, by.Kind})
	if f.refuse != "" && !done {
		return home.TodoChange{}, home.Refused{Msg: f.refuse}
	}
	for i := range f.todos {
		if f.todos[i].ID == id {
			f.todos[i].Done = done
			added := f.todos[i].Stars
			if !done {
				added = -added
			}
			return home.TodoChange{Todo: f.todos[i], StarsAdded: added}, nil
		}
	}
	return home.TodoChange{}, store.ErrNotFound
}

func todoTitles(list wire.TodoList) []string {
	out := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		out = append(out, item.Title)
	}
	return out
}

func TestTodosAggregateEverySourceInOrder(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	colton, philip := ts.Person(t, "Colton"), ts.Person(t, "Philip")
	chores := &fakeTodos{key: "chore", todos: []home.Todo{
		{
			Source: "chore", ID: "7-2", Title: "Philip: bins", PersonID: philip.ID, HelperIDs: []int64{colton.ID},
			Due: home.DueToday, Cadence: "weekly", Stars: 1, Note: "Before 7", DayPart: home.DayPartAnytime, Order: 2,
		},
		{Source: "chore", ID: "7-1", Title: "Philip: room", PersonID: philip.ID, Due: home.DueMonth, Cadence: "monthly", Stars: 3, DayPart: home.DayPartAnytime, Order: 1, Done: true},
		{Source: "chore", ID: "8", Title: "Colton: mow", PersonID: colton.ID, Due: home.DueLater, DayPart: home.DayPartAnytime},
	}}
	tasks := &fakeTodos{key: "task", todos: []home.Todo{
		{Source: "task", ID: "3", Title: "Colton: call the school", PersonID: colton.ID, Due: home.DueToday, DayPart: home.DayPartAnytime},
	}}
	meals := &fakeTodos{key: "mealPrep", todos: []home.Todo{
		{Source: "mealPrep", ID: "5", Title: "Colton: thaw the chicken", PersonID: colton.ID, Due: home.DueToday, DayPart: home.DayPartMorning},
	}}
	goals := &fakeTodos{key: "goal", todos: []home.Todo{
		{Source: "goal", ID: "12-2026-12-14", Title: "Philip: read", PersonID: philip.ID, Due: home.DueToday, DayPart: home.DayPartAnytime},
	}}
	ts.Src.Todos = []home.TodoSource{chores, tasks, meals, goals}
	wall := ts.AsDevice(t)

	resp := apitest.Do(t, wall, http.MethodGet, "/api/v1/todos", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	list := apitest.Decode[wire.TodoList](t, resp)
	if list.Date != testToday {
		t.Fatalf("date %q, want today, %s", list.Date, testToday)
	}
	want := []string{
		// Colton sorts first; morning before anytime; task before chore.
		"Colton: thaw the chicken", "Colton: call the school", "Colton: mow",
		// Philip: goal before chore, chores in their own order, done or not.
		"Philip: read", "Philip: room", "Philip: bins",
	}
	if got := todoTitles(list); !slices.Equal(got, want) {
		t.Fatalf("order:\n got %q\nwant %q", got, want)
	}

	// Every field crosses the wire.
	bins := list.Items[5]
	if bins.Source != "chore" || bins.ID != "7-2" || bins.PersonID != philip.ID || !slices.Equal(bins.HelperIDs, []int64{colton.ID}) ||
		bins.Done || bins.Due != "today" || bins.Cadence == nil || *bins.Cadence != "weekly" || bins.Stars != 1 || bins.Note != "Before 7" {
		t.Fatalf("a chore on the wire: %+v", bins)
	}
	// A todo with no helpers and no cadence: an empty list, and no cadence
	// at all.
	if school := list.Items[1]; school.HelperIDs == nil || len(school.HelperIDs) != 0 || school.Cadence != nil {
		t.Fatalf("a task on the wire: %+v", school)
	}

	// Each source was asked for today, as the device.
	for _, src := range []*fakeTodos{chores, tasks, meals, goals} {
		if len(src.queries) != 1 || src.queries[0].Date.String() != testToday || src.queries[0].Viewer.Kind != auth.KindDevice {
			t.Errorf("%s was asked %+v", src.key, src.queries)
		}
	}

	// Narrowed.
	list = apitest.Decode[wire.TodoList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/todos?personId="+itoa(philip.ID), nil))
	if got := todoTitles(list); !slices.Equal(got, []string{"Philip: read", "Philip: room", "Philip: bins"}) {
		t.Fatalf("for Philip: %q", got)
	}
	list = apitest.Decode[wire.TodoList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/todos?source=chore&personId="+itoa(colton.ID), nil))
	if got := todoTitles(list); !slices.Equal(got, []string{"Colton: mow"}) {
		t.Fatalf("Colton's chores: %q", got)
	}
	// Any date can be read.
	list = apitest.Decode[wire.TodoList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/todos?date=2026-12-25", nil))
	if list.Date != "2026-12-25" || chores.queries[len(chores.queries)-1].Date.String() != "2026-12-25" {
		t.Fatalf("for another date: %q, source asked for %s", list.Date, chores.queries[len(chores.queries)-1].Date)
	}

	for _, query := range []string{"date=tomorrow", "date=2026-02-30", "personId=0", "personId=x", "source=pets"} {
		if resp := apitest.Do(t, wall, http.MethodGet, "/api/v1/todos?"+query, nil); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("?%s: status %d, want 422", query, resp.StatusCode)
		}
	}
}

func TestTodosWithNoSourcesYet(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	// The real services, all stubs: an empty list, not an error and not null.
	resp := apitest.Do(t, ts.AsDevice(t), http.MethodGet, "/api/v1/todos", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	raw := apitest.Decode[map[string]any](t, resp)
	if items, ok := raw["items"].([]any); !ok || len(items) != 0 || raw["date"] != testToday {
		t.Fatalf("with only stubs: %v", raw)
	}
	// A todo no stub knows.
	apitest.WantStatus(t, apitest.Do(t, ts.AsDevice(t), http.MethodPut, "/api/v1/todos/chore/1/done", nil), http.StatusNotFound)
}

func TestTickingATodo(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	philip := ts.Person(t, "Philip")
	chores := &fakeTodos{key: "chore", todos: []home.Todo{
		{Source: "chore", ID: "7-2", Title: "Bins", PersonID: philip.ID, Due: home.DueToday, Stars: 2},
	}}
	ts.Src.Todos = []home.TodoSource{chores}
	// The bank the answer reports.
	err := ts.DB.InTx(t.Context(), func(tx store.Tx) error {
		_, err := ts.DB.StarsApplyTx(t.Context(), tx, store.StarEntry{Kind: "adjust", Amount: 11})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	wall := ts.AsDevice(t)

	resp := apitest.Do(t, wall, http.MethodPut, "/api/v1/todos/chore/7-2/done", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	result := apitest.Decode[wire.TodoResult](t, resp)
	if !result.Todo.Done || result.Todo.ID != "7-2" || result.StarsAdded != 2 || result.StarBalance != 11 {
		t.Fatalf("ticked: %+v", result)
	}
	resp = apitest.Do(t, wall, http.MethodDelete, "/api/v1/todos/chore/7-2/done", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if result := apitest.Decode[wire.TodoResult](t, resp); result.Todo.Done || result.StarsAdded != -2 {
		t.Fatalf("un-ticked: %+v", result)
	}
	want := []fakeTick{{"7-2", testToday, true, auth.KindDevice}, {"7-2", testToday, false, auth.KindDevice}}
	if !slices.Equal(chores.ticks, want) {
		t.Fatalf("the source was told %+v", chores.ticks)
	}

	// Unknown todo, unknown source, and ids that are not ids.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/todos/chore/999/done", nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/todos/task/1/done", nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/todos/pets/1/done", nil), http.StatusUnprocessableEntity)
	for _, id := range []string{"abc", "7-", "-7", "7--2", "7_2", "1;drop"} {
		if resp := apitest.Do(t, wall, http.MethodPut, "/api/v1/todos/chore/"+id+"/done", nil); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("id %q: status %d, want 422", id, resp.StatusCode)
		}
	}

	// The source says no: a 409 with its sentence.
	chores.refuse = "Those stars are already spent."
	resp = apitest.Do(t, wall, http.MethodDelete, "/api/v1/todos/chore/7-2/done", nil)
	if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "Those stars are already spent." {
		t.Fatalf("detail %q", got)
	}

	// A read token cannot tick; a write token can.
	apitest.WantStatus(t, apitest.Do(t, ts.AsService(t, auth.ScopeRead), http.MethodPut, "/api/v1/todos/chore/7-2/done", nil), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, ts.AsService(t, auth.ScopeWrite), http.MethodPut, "/api/v1/todos/chore/7-2/done", nil), http.StatusOK)
}

// Completions are unique per period, so a browser that could tick for any
// date could tick one chore for every week of the year and earn a star each
// time. Anyone ticks for today; only a parent for an earlier day; nobody for
// a later one.
func TestTickingForAnotherDate(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	philip := ts.Person(t, "Philip")
	chores := &fakeTodos{key: "chore", todos: []home.Todo{{Source: "chore", ID: "7", PersonID: philip.ID, Stars: 1}}}
	ts.Src.Todos = []home.TodoSource{chores}

	const yesterday, lastYear, tomorrow = "2026-12-13", "2025-12-14", "2026-12-15"
	callers := []struct {
		name   string
		client *apitest.Client
		parent bool
	}{
		{"the wall", ts.AsDevice(t), false},
		{"a kid by PIN", ts.AsPerson(t, philip.ID), false},
		{"a write token", ts.AsService(t, auth.ScopeWrite), false},
		{"a parent by PIN", ts.AsParent(t), true},
		{"an admin token", ts.AsService(t, auth.ScopeAdmin), true},
	}
	for _, caller := range callers {
		for _, method := range []string{http.MethodPut, http.MethodDelete} {
			tick := func(query string) int {
				return apitest.Do(t, caller.client, method, "/api/v1/todos/chore/7/done"+query, nil).StatusCode
			}
			label := caller.name + " " + method

			// Today, said or unsaid, is fine for everyone.
			if got := tick(""); got != http.StatusOK {
				t.Errorf("%s with no date: status %d", label, got)
			}
			if got := tick("?date=" + testToday); got != http.StatusOK {
				t.Errorf("%s for today: status %d", label, got)
			}
			// An earlier day is a parent's to fix.
			wantPast := http.StatusUnprocessableEntity
			if caller.parent {
				wantPast = http.StatusOK
			}
			for _, date := range []string{yesterday, lastYear} {
				if got := tick("?date=" + date); got != wantPast {
					t.Errorf("%s for %s: status %d, want %d", label, date, got, wantPast)
				}
			}
			// A day that has not come is nobody's.
			if got := tick("?date=" + tomorrow); got != http.StatusUnprocessableEntity {
				t.Errorf("%s for tomorrow: status %d, want 422", label, got)
			}
			if got := tick("?date=soon"); got != http.StatusUnprocessableEntity {
				t.Errorf("%s for a date that is not one: status %d, want 422", label, got)
			}
		}
	}

	// The source only ever heard about the allowed ones.
	for _, tick := range chores.ticks {
		if tick.on > testToday {
			t.Errorf("the source was asked to tick for %s", tick.on)
		}
		if tick.on != testToday && tick.by != auth.KindPIN && tick.by != auth.KindService {
			t.Errorf("the source was asked to tick for %s by a %s", tick.on, tick.by)
		}
	}

	// "Today" is the household's, not UTC's: at 23:30 on Monday in Chicago
	// it is already Tuesday in UTC, and Tuesday is still tomorrow.
	ts.Clock.Set(time.Date(2026, time.December, 15, 5, 30, 0, 0, time.UTC))
	wall := ts.AsDevice(t)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/todos/chore/7/done?date=2026-12-14", nil), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/todos/chore/7/done?date=2026-12-15", nil), http.StatusUnprocessableEntity)
}

func TestStarBank(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	ctx := t.Context()
	colton, philip := ts.Person(t, "Colton"), ts.Person(t, "Philip")
	apply := func(e store.StarEntry) {
		t.Helper()
		err := ts.DB.InTx(ctx, func(tx store.Tx) error {
			_, err := ts.DB.StarsApplyTx(ctx, tx, e)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	wall := ts.AsDevice(t)

	// Empty: a list, not null.
	resp := apitest.Do(t, wall, http.MethodGet, "/api/v1/stars", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	raw := apitest.Decode[map[string]any](t, resp)
	if lights, ok := raw["lights"].([]any); !ok || len(lights) != 0 || raw["balance"] != float64(0) || raw["starsToSpin"] != float64(20) {
		t.Fatalf("an empty bank: %v", raw)
	}

	apply(store.StarEntry{Kind: "adjust", Amount: 8, Note: "Carried over", CreatedAt: testNow.AddDate(0, 0, -14)})
	apply(store.StarEntry{Kind: "earn", Amount: 1, PersonID: &colton.ID, CreatedAt: testNow.Add(-2 * time.Hour)})
	apply(store.StarEntry{Kind: "earn", Amount: 3, PersonID: &philip.ID, CreatedAt: testNow.Add(-time.Hour)})

	bank := apitest.Decode[wire.StarBank](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/stars", nil))
	if bank.Balance != 12 || bank.SpinCost != 20 || bank.StarsToSpin != 8 || bank.AddedThisWeek != 4 || len(bank.Lights) != 12 {
		t.Fatalf("bank: %+v", bank)
	}
	// Oldest first: eight nobody earned, then Colton's one, then Philip's
	// three.
	for i, light := range bank.Lights {
		var want int64
		switch {
		case i == 8:
			want = colton.ID
		case i > 8:
			want = philip.ID
		}
		switch {
		case want == 0 && light.PersonID != nil:
			t.Errorf("light %d belongs to %d, want nobody", i, *light.PersonID)
		case want != 0 && (light.PersonID == nil || *light.PersonID != want):
			t.Errorf("light %d: %v, want %d", i, light.PersonID, want)
		}
	}
}

func TestQuickLogAnswers409UntilGoalsLand(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	wall := ts.AsDevice(t)
	resp := apitest.Do(t, wall, http.MethodPost, "/api/v1/goals/4/quick-log", nil)
	if got := apitest.WantProblem(t, resp, http.StatusConflict); got == "" {
		t.Fatal("the stub's refusal has no sentence")
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/goals/0/quick-log", nil), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, apitest.Do(t, ts.Anonymous(), http.MethodPost, "/api/v1/goals/4/quick-log", nil), http.StatusUnauthorized)

	// With a goal source that answers, the slice crosses the wire whole.
	ts.Src.Goals = quickGoals{}
	resp = apitest.Do(t, wall, http.MethodPost, "/api/v1/goals/4/quick-log", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	slice := apitest.Decode[wire.GoalSlice](t, resp)
	if slice.GoalID != 4 || slice.Kind != "count_up" || slice.Title != "Read 20 books" || slice.Filled != 13 || slice.Segments != 20 ||
		slice.ActionLabel != "I finished a book" || slice.Viz.Type != "boxes" || len(slice.Viz.Cells) != 1 || slice.Viz.Cells[0].State != "done" {
		t.Fatalf("slice: %+v", slice)
	}
	// And one that says the viewer may not see the goal.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/goals/5/quick-log", nil), http.StatusForbidden)
}

// quickGoals is a goal source whose goal 4 has a quick action and whose goal
// 5 the viewer may not see.
type quickGoals struct{ home.GoalSource }

func (quickGoals) QuickLog(_ context.Context, goalID int64, _ auth.Principal) (home.GoalSlice, error) {
	if goalID != 4 {
		return home.GoalSlice{}, home.ErrForbidden
	}
	return home.GoalSlice{
		GoalID: 4, PersonID: 1, Kind: "count_up", KindLabel: "Count up", Title: "Read 20 books", ShortTitle: "Books",
		Caption: "13 of 20", Segments: 20, Filled: 13, Footer: "On pace", ActionLabel: "I finished a book",
		Viz: home.GoalViz{Type: "boxes", Total: 20, Filled: 13, Cells: []home.VizCell{{Label: "1", State: "done"}}},
	}, nil
}
