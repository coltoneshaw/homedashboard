package tasks_test

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// world is the sample family: Alex (a parent), Fi and Wren (kids).
type world struct {
	env                 *apitest.Env
	published           func() []string
	alex, jo, fi, wren  int64
	parent, kidFi, kidW *apitest.Client
}

func newWorld(t *testing.T) *world {
	t.Helper()
	env := moduletest.New(t)
	w := &world{env: env, published: env.Published(t)}
	w.alex, w.jo, w.fi, w.wren = env.Person(t, "Alex").ID, env.Person(t, "Jo").ID, env.Person(t, "Fi").ID, env.Person(t, "Wren").ID
	w.parent, w.kidFi, w.kidW = env.AsParent(t), env.AsPerson(t, w.fi), env.AsPerson(t, w.wren)
	return w
}

// add makes a task as c for person and answers the status and the task.
func (w *world) add(t *testing.T, c *apitest.Client, person int64, title string, due *string) (int, wire.Task) {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodPost, "/api/v1/tasks", wire.TaskInput{Title: title, PersonID: person, Due: due})
	if resp.StatusCode != http.StatusCreated {
		return resp.StatusCode, wire.Task{}
	}
	return resp.StatusCode, apitest.Decode[wire.Task](t, resp)
}

func (w *world) mustAdd(t *testing.T, c *apitest.Client, person int64, title string) int64 {
	t.Helper()
	status, task := w.add(t, c, person, title, nil)
	if status != http.StatusCreated {
		t.Fatalf("add %q: status %d", title, status)
	}
	return task.ID
}

func path(id int64) string { return "/api/v1/tasks/" + strconv.FormatInt(id, 10) }

func donePath(id int64) string { return "/api/v1/todos/task/" + strconv.FormatInt(id, 10) + "/done" }

func (w *world) todos(t *testing.T, c *apitest.Client, date string) []wire.Todo {
	t.Helper()
	p := "/api/v1/todos?source=task"
	if date != "" {
		p += "&date=" + date
	}
	resp := apitest.Do(t, c, http.MethodGet, p, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.TodoList](t, resp).Items
}

// todosDate is today as the server reads it.
func (w *world) todosDate(t *testing.T) dates.Date {
	t.Helper()
	resp := apitest.Do(t, w.parent, http.MethodGet, "/api/v1/todos?source=task", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return dates.MustParse(apitest.Decode[wire.TodoList](t, resp).Date)
}

func (w *world) listed(t *testing.T, c *apitest.Client) []wire.Task {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/tasks", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.TaskList](t, resp).Items
}

func (w *world) left(t *testing.T, c *apitest.Client, person int64) int {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/people", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, p := range apitest.Decode[wire.PersonList](t, resp).People {
		if p.ID == person {
			return p.LeftCount
		}
	}
	t.Fatalf("person %d is not in the people list", person)
	return 0
}

// TestWhoMayAdd is the who-may table for adding: a kid only for themselves, a
// parent for anyone, the bare wall for no one.
func TestWhoMayAdd(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ghost := int64(9999)
	tests := []struct {
		name   string
		client *apitest.Client
		person int64
		title  string
		status int
	}{
		{"a parent adds for a kid", w.parent, w.fi, "Pack the bag", http.StatusCreated},
		{"a parent adds for themselves", w.parent, w.alex, "Call the plumber", http.StatusCreated},
		{"a kid adds for themselves", w.kidFi, w.fi, "Find my shoes", http.StatusCreated},
		{"a kid adds for a sibling", w.kidFi, w.wren, "Find my shoes", http.StatusForbidden},
		{"the bare wall adds", w.env.AsDevice(t), w.fi, "Find my shoes", http.StatusConflict},
		{"a parent adds for nobody", w.parent, ghost, "Anything", http.StatusUnprocessableEntity},
		{"a blank title", w.parent, w.fi, "   ", http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, task := w.add(t, tt.client, tt.person, tt.title, nil)
			if status != tt.status {
				t.Fatalf("status %d, want %d", status, tt.status)
			}
			if status == http.StatusCreated && (task.PersonID != tt.person || task.CreatedBy == nil) {
				t.Fatalf("task %+v: want it for %d with who made it", task, tt.person)
			}
		})
	}
}

// TestRefusalSentences holds each refusal to its status and words.
func TestRefusalSentences(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	bad := "not-a-date"
	long := make([]byte, 121)
	for i := range long {
		long[i] = 'a'
	}
	tests := []struct {
		name   string
		body   wire.TaskInput
		status int
		want   string
	}{
		{"a blank title", wire.TaskInput{Title: " ", PersonID: w.fi}, http.StatusUnprocessableEntity, "Give it a title."},
		{"a long title", wire.TaskInput{Title: string(long), PersonID: w.fi}, http.StatusUnprocessableEntity, ""},
		{"nobody", wire.TaskInput{Title: "x", PersonID: 9999}, http.StatusUnprocessableEntity, "Pick who it is for."},
		{"a bad day", wire.TaskInput{Title: "x", PersonID: w.fi, Due: &bad}, http.StatusUnprocessableEntity, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := apitest.WantProblem(t, apitest.Do(t, w.parent, http.MethodPost, "/api/v1/tasks", tt.body), tt.status)
			if tt.want != "" && got != tt.want {
				t.Fatalf("sentence %q, want %q", got, tt.want)
			}
		})
	}
	t.Run("fifty open", func(t *testing.T) {
		for i := range 50 {
			w.mustAdd(t, w.parent, w.wren, "Job "+strconv.Itoa(i))
		}
		got := apitest.WantProblem(t, apitest.Do(t, w.parent, http.MethodPost, "/api/v1/tasks",
			wire.TaskInput{Title: "One more", PersonID: w.wren}), http.StatusConflict)
		if got != "That person has 50 to-dos open. Finish some first." {
			t.Fatalf("sentence %q", got)
		}
	})
}

// TestWhoMayChange is the who-may table for changing and removing.
func TestWhoMayChange(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	fiOwn := w.mustAdd(t, w.kidFi, w.fi, "Fi made this")
	given := w.mustAdd(t, w.parent, w.fi, "A parent gave Fi this")
	wrens := w.mustAdd(t, w.parent, w.wren, "Wren's")
	newTitle := "Changed"
	wren := w.wren
	tests := []struct {
		name   string
		client *apitest.Client
		id     int64
		change wire.TaskChange
		status int
	}{
		{"a kid edits one they made", w.kidFi, fiOwn, wire.TaskChange{Title: &newTitle}, http.StatusOK},
		{"a kid edits one a parent gave them", w.kidFi, given, wire.TaskChange{Title: &newTitle}, http.StatusForbidden},
		{"a kid edits a sibling's", w.kidFi, wrens, wire.TaskChange{Title: &newTitle}, http.StatusForbidden},
		{"a kid gives theirs to a sibling", w.kidFi, fiOwn, wire.TaskChange{PersonID: &wren}, http.StatusForbidden},
		{"a parent edits any", w.parent, given, wire.TaskChange{Title: &newTitle}, http.StatusOK},
		{"a parent moves one", w.parent, given, wire.TaskChange{PersonID: &wren}, http.StatusOK},
		{"the bare wall edits", w.env.AsDevice(t), wrens, wire.TaskChange{Title: &newTitle}, http.StatusConflict},
		{"nothing there", w.parent, 99999, wire.TaskChange{Title: &newTitle}, http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, tt.client, http.MethodPatch, path(tt.id), tt.change)
			apitest.WantStatus(t, resp, tt.status)
		})
	}
	// The kid's refusal for a parent-given one says a parent can step in.
	given2 := w.mustAdd(t, w.parent, w.fi, "Another")
	if got := apitest.WantProblem(t, apitest.Do(t, w.kidFi, http.MethodDelete, path(given2), nil), http.StatusForbidden); got != "This needs a parent." {
		t.Fatalf("sentence %q", got)
	}
	for _, tt := range []struct {
		name   string
		client *apitest.Client
		id     int64
		status int
	}{
		{"a kid removes a sibling's", w.kidFi, wrens, http.StatusForbidden},
		{"the bare wall removes", w.env.AsDevice(t), wrens, http.StatusConflict},
		{"a kid removes one they made", w.kidFi, fiOwn, http.StatusNoContent},
		{"a parent removes any", w.parent, given2, http.StatusNoContent},
		{"removed is gone", w.parent, given2, http.StatusNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, tt.client, http.MethodDelete, path(tt.id), nil), tt.status)
		})
	}
}

// TestEditingOneThatIsDone says to un-tick it first.
func TestEditingOneThatIsDone(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.mustAdd(t, w.parent, w.fi, "Done soon")
	apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodPut, donePath(id), nil), http.StatusOK)
	title := "New"
	got := apitest.WantProblem(t, apitest.Do(t, w.parent, http.MethodPatch, path(id), wire.TaskChange{Title: &title}), http.StatusConflict)
	if got != "Un-tick it first." {
		t.Fatalf("sentence %q", got)
	}
}

// TestTicking is the who-may table for done and undone, as the other sources
// answer it, and that it is recorded who tapped.
func TestTicking(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tests := []struct {
		name   string
		client *apitest.Client
		named  *int64
		status int
		by     int64
	}{
		{"a kid ticks their own", w.kidFi, nil, http.StatusOK, w.fi},
		{"a kid names themselves", w.kidFi, &w.fi, http.StatusOK, w.fi},
		{"a kid names a sibling", w.kidFi, &w.wren, http.StatusForbidden, 0},
		{"a parent ticks for Fi, naming Fi", w.parent, &w.fi, http.StatusOK, w.alex},
		{"a parent ticks for Fi, naming nobody", w.parent, nil, http.StatusOK, w.alex},
		{"a parent names someone it is not for", w.parent, &w.wren, http.StatusUnprocessableEntity, 0},
		{"the bare wall names a person", w.env.AsDevice(t), &w.fi, http.StatusForbidden, 0},
		{"the bare wall names nobody", w.env.AsDevice(t), nil, http.StatusConflict, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := w.mustAdd(t, w.parent, w.fi, "Tick me")
			var body any
			if tt.named != nil {
				body = wire.TodoTickInput{PersonID: tt.named}
			}
			apitest.WantStatus(t, apitest.Do(t, tt.client, http.MethodPut, donePath(id), body), tt.status)
			for _, task := range w.listed(t, w.parent) {
				if task.ID != id {
					continue
				}
				if tt.status == http.StatusOK && (task.DoneBy == nil || *task.DoneBy != tt.by || task.DoneOn == nil) {
					t.Fatalf("task %+v: want it done by %d", task, tt.by)
				}
				if tt.status != http.StatusOK && task.DoneOn != nil {
					t.Fatalf("task %+v: a refused tick left it done", task)
				}
			}
		})
	}
	t.Run("a kid cannot tick a sibling's and can un-tick their own", func(t *testing.T) {
		id := w.mustAdd(t, w.parent, w.wren, "Wren's")
		apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodPut, donePath(id), nil), http.StatusForbidden)
		own := w.mustAdd(t, w.parent, w.fi, "Fi's")
		apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodPut, donePath(own), nil), http.StatusOK)
		apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodDelete, donePath(own), nil), http.StatusOK)
		apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodDelete, donePath(own), nil), http.StatusOK)
	})
}

// TestADoneTodoSaysWhenAndByWhom holds doneAt and doneBy on the to-do list:
// set by a tick, whoever tapped, and gone again with the tick.
func TestADoneTodoSaysWhenAndByWhom(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tests := []struct {
		name   string
		client *apitest.Client
		by     int64
	}{
		{"a kid ticks their own", w.kidFi, w.fi},
		{"a parent ticks for the kid", w.parent, w.alex},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := w.mustAdd(t, w.parent, w.fi, "Say when")
			find := func() wire.Todo {
				for _, todo := range w.todos(t, w.parent, "") {
					if todo.ID == strconv.FormatInt(id, 10) {
						return todo
					}
				}
				t.Fatalf("task %d is not on the list", id)
				return wire.Todo{}
			}
			if open := find(); open.DoneAt != nil || open.DoneBy != nil {
				t.Fatalf("an open to-do says it was done: %+v", open)
			}
			var body any
			if tt.client == w.parent {
				body = wire.TodoTickInput{PersonID: &w.fi}
			}
			apitest.WantStatus(t, apitest.Do(t, tt.client, http.MethodPut, donePath(id), body), http.StatusOK)
			done := find()
			if done.DoneAt == nil || done.DoneAt.IsZero() || done.DoneBy == nil || *done.DoneBy != tt.by {
				t.Fatalf("done to-do %+v: want doneAt set and doneBy %d", done, tt.by)
			}
			apitest.WantStatus(t, apitest.Do(t, tt.client, http.MethodDelete, donePath(id), nil), http.StatusOK)
			if back := find(); back.DoneAt != nil || back.DoneBy != nil {
				t.Fatalf("an un-ticked to-do still says it was done: %+v", back)
			}
		})
	}
}

// TestDoneByNeverNamesAnInactivePerson holds that a to-do ticked by someone who
// has since left the household still says when, and no longer says who.
func TestDoneByNeverNamesAnInactivePerson(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.mustAdd(t, w.parent, w.fi, "Ticked by Jo")
	jo := w.env.AsPerson(t, w.jo)
	apitest.WantStatus(t, apitest.Do(t, jo, http.MethodPut, donePath(id), wire.TodoTickInput{PersonID: &w.fi}), http.StatusOK)
	person, err := w.env.DB.PersonGet(t.Context(), w.jo)
	if err != nil {
		t.Fatal(err)
	}
	err = w.env.DB.InTx(t.Context(), func(tx store.Tx) error {
		_, err := w.env.DB.PersonUpdateTx(t.Context(), tx, w.jo, store.PersonParams{
			Name: person.Name, Initial: person.Initial, Color: person.Color, Role: person.Role,
			SortOrder: person.SortOrder, Active: false,
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, todo := range w.todos(t, w.parent, "") {
		if todo.ID != strconv.FormatInt(id, 10) {
			continue
		}
		if todo.DoneAt == nil || todo.DoneBy != nil {
			t.Fatalf("todo %+v: want doneAt kept and doneBy left out", todo)
		}
		return
	}
	t.Fatal("the task is not on the list")
}

// deactivate sets a person inactive, the way Admin does.
func (w *world) deactivate(t *testing.T, id int64) {
	t.Helper()
	person, err := w.env.DB.PersonGet(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	err = w.env.DB.InTx(t.Context(), func(tx store.Tx) error {
		_, err := w.env.DB.PersonUpdateTx(t.Context(), tx, id, store.PersonParams{
			Name: person.Name, Initial: person.Initial, Color: person.Color, Role: person.Role,
			SortOrder: person.SortOrder, Active: false,
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestTheListNeverNamesAnInactivePerson holds GET /tasks to the people GET
// /people names: a task of someone who left is not sent, and a task they made
// or ticked loses the name and keeps the rest. Every reader sees the same.
func TestTheListNeverNamesAnInactivePerson(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	jo := w.env.AsPerson(t, w.jo)
	_, madeByJo := w.add(t, jo, w.fi, "Made by Jo", nil)
	tickedByJo := w.mustAdd(t, w.parent, w.fi, "Ticked by Jo")
	apitest.WantStatus(t, apitest.Do(t, jo, http.MethodPut, donePath(tickedByJo), wire.TodoTickInput{PersonID: &w.fi}), http.StatusOK)
	wrens := w.mustAdd(t, w.parent, w.wren, "Wren's")
	w.deactivate(t, w.jo)
	w.deactivate(t, w.wren)
	readers := []struct {
		name   string
		client *apitest.Client
	}{
		{"a parent", w.parent},
		{"a kid", w.kidFi},
		{"the wall with nobody signed in", w.env.AsDevice(t)},
		{"a read token", w.env.AsService(t, "read")},
	}
	for _, r := range readers {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			found := 0
			for _, task := range w.listed(t, r.client) {
				if task.PersonID == w.wren || task.ID == wrens {
					t.Errorf("task %+v is an inactive person's", task)
				}
				if task.CreatedBy != nil && *task.CreatedBy == w.jo || task.DoneBy != nil && *task.DoneBy == w.jo {
					t.Errorf("task %+v names an inactive person", task)
				}
				if task.ID == madeByJo.ID || task.ID == tickedByJo {
					found++
				}
			}
			if found != 2 {
				t.Errorf("found %d of the two tasks that stay, want 2", found)
			}
		})
	}
}

// TestHowATaskAppears holds the due rules, the ordering and when a done task
// leaves the list.
func TestHowATaskAppears(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	today := w.todosDate(t)
	day := func(n int) *string { s := today.AddDays(n).String(); return &s }
	mk := func(title string, due *string) int64 {
		status, task := w.add(t, w.parent, w.fi, title, due)
		if status != http.StatusCreated {
			t.Fatalf("add %q: %d", title, status)
		}
		return task.ID
	}
	later := mk("later", day(3))
	none := mk("none", nil)
	late := mk("late", day(-2))
	todayID := mk("today", day(0))
	got := w.todos(t, w.parent, "")
	want := []struct {
		id  int64
		due string
	}{{late, "late"}, {todayID, "today"}, {none, "today"}, {later, "later"}}
	if len(got) != len(want) {
		t.Fatalf("got %d to-dos, want %d: %+v", len(got), len(want), got)
	}
	for i, x := range want {
		if got[i].ID != strconv.FormatInt(x.id, 10) || got[i].Due != x.due || got[i].Source != "task" || got[i].Done {
			t.Errorf("row %d = %+v, want task %d due %s", i, got[i], x.id, x.due)
		}
	}
	// A task with no day stays on tomorrow's list, and a late one stays late.
	if next := w.todos(t, w.parent, today.AddDays(1).String()); len(next) != 4 || next[0].Due != "late" {
		t.Fatalf("tomorrow: %+v", next)
	}
	// Done: shown on the day it was ticked, gone from the next.
	apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodPut, donePath(late), nil), http.StatusOK)
	if got := w.todos(t, w.parent, ""); len(got) != 4 || !got[0].Done && !got[1].Done && !got[2].Done && !got[3].Done {
		t.Fatalf("today after the tick: %+v", got)
	}
	if next := w.todos(t, w.parent, today.AddDays(1).String()); len(next) != 3 {
		t.Fatalf("tomorrow after the tick: %+v", next)
	}
}

// TestTickLowersTheLeftCount holds the whole path: the tick tells todos and
// people, and GET /people then shows one less left.
func TestTickLowersTheLeftCount(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.mustAdd(t, w.parent, w.fi, "Left")
	before := w.left(t, w.parent, w.fi)
	w.published()
	apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodPut, donePath(id), nil), http.StatusOK)
	if got := w.left(t, w.parent, w.fi); got != before-1 {
		t.Fatalf("left after the tick: %d, want %d", got, before-1)
	}
	found := false
	for _, e := range w.published() {
		found = found || e == "tasks.ticked: me,todos,people"
	}
	if !found {
		t.Fatal("the tick did not tell me, todos and people")
	}
}

// TestWritesTell holds each write to what it tells.
func TestWritesTell(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.published()
	id := w.mustAdd(t, w.parent, w.fi, "Tell")
	title := "Told"
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, path(id), wire.TaskChange{Title: &title}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, path(id), nil), http.StatusNoContent)
	got := w.published()
	for _, want := range []string{"tasks.added: me,todos,people", "tasks.changed: me,todos,people", "tasks.removed: me,todos,people"} {
		seen := false
		for _, e := range got {
			seen = seen || e == want
		}
		if !seen {
			t.Errorf("published %v, missing %q", got, want)
		}
	}
}

// TestNarrowingAPersonsTasks holds the visibility rows: Wren's to-dos shown
// to Wren and the parents only.
func TestNarrowingAPersonsTasks(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	wren := w.mustAdd(t, w.parent, w.wren, "Wren's secret")
	w.mustAdd(t, w.parent, w.fi, "Fi's")
	wall := w.env.AsDevice(t)

	// Open by default: everyone, the bare wall included, sees both.
	for name, c := range map[string]*apitest.Client{"parent": w.parent, "Fi": w.kidFi, "Wren": w.kidW, "the wall": wall} {
		if got := len(w.todos(t, c, "")); got != 2 {
			t.Errorf("%s sees %d to-dos by default, want 2", name, got)
		}
	}
	wrenLeftByFi := w.left(t, w.kidFi, w.wren)
	if wrenLeftByFi == 0 {
		t.Fatal("Fi should see Wren's left count by default")
	}
	w.published()
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/visibility/me.tasks."+strconv.FormatInt(w.wren, 10),
		wire.VisibilityInput{Audience: "people", PersonIDs: []int64{w.wren}}), http.StatusOK)
	told := map[string]bool{}
	for _, e := range w.published() {
		told[e] = true
	}
	topicsTold := false
	for e := range told {
		topicsTold = topicsTold || strings.HasPrefix(e, "visibility.updated") && strings.Contains(e, "todos") && strings.Contains(e, "people")
	}
	if !topicsTold {
		t.Fatalf("the rule change told %v, want todos and people", told)
	}

	tests := []struct {
		name   string
		client *apitest.Client
		sees   int
	}{
		{"a parent sees all", w.parent, 2},
		{"Wren sees her own", w.kidW, 2},
		{"Fi sees Fi's only", w.kidFi, 1},
		{"the bare wall sees Fi's only", wall, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := len(w.todos(t, tt.client, "")); got != tt.sees {
				t.Errorf("GET /todos: %d, want %d", got, tt.sees)
			}
			if got := len(w.listed(t, tt.client)); got != tt.sees {
				t.Errorf("GET /tasks: %d, want %d", got, tt.sees)
			}
		})
	}
	t.Run("Wren's left count as Fi sees it leaves them out", func(t *testing.T) {
		if got := w.left(t, w.kidFi, w.wren); got != wrenLeftByFi-1 {
			t.Errorf("Wren's left as Fi sees it: %d, want %d", got, wrenLeftByFi-1)
		}
		if got := w.left(t, w.parent, w.wren); got != wrenLeftByFi {
			t.Errorf("Wren's left as a parent sees it: %d, want %d", got, wrenLeftByFi)
		}
	})
	t.Run("a hidden id is a 404 to Fi", func(t *testing.T) {
		title := "x"
		apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodPatch, path(wren), wire.TaskChange{Title: &title}), http.StatusNotFound)
		apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodDelete, path(wren), nil), http.StatusNotFound)
		apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodPut, donePath(wren), nil), http.StatusNotFound)
		apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodDelete, donePath(wren), nil), http.StatusNotFound)
	})
	t.Run("clearing the rule shows them again", func(t *testing.T) {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, "/api/v1/visibility/me.tasks."+strconv.FormatInt(w.wren, 10), nil), http.StatusNoContent)
		if got := len(w.todos(t, w.kidFi, "")); got != 2 {
			t.Errorf("Fi sees %d, want 2", got)
		}
	})
}

// fire runs n requests at once, released together, and answers their statuses
// with the sentence of each refusal.
func fire(t *testing.T, n int, do func(i int) *http.Response) (created int, refused []string) {
	t.Helper()
	start := make(chan struct{})
	resps := make([]*http.Response, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			resps[i] = do(i)
		}()
	}
	close(start)
	wg.Wait()
	for _, r := range resps {
		if r.StatusCode < 300 {
			created++
			_ = r.Body.Close()
			continue
		}
		refused = append(refused, apitest.WantProblem(t, r, http.StatusConflict))
	}
	return created, refused
}

func (w *world) open(t *testing.T, person int64) int {
	t.Helper()
	n := 0
	for _, task := range w.listed(t, w.parent) {
		if task.PersonID == person && task.DoneOn == nil {
			n++
		}
	}
	return n
}

// TestTheCapHoldsUnderParallelRequests: at 49 open, ten requests at once end
// at exactly 50 open and the other nine are refused with the cap sentence.
func TestTheCapHoldsUnderParallelRequests(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// run fires 10 requests for Wren and answers how many were let through.
		run func(w *world, extra []int64) (int, []string)
	}{
		{"adds", func(w *world, _ []int64) (int, []string) {
			return fire(t, 10, func(i int) *http.Response {
				return apitest.Do(t, w.parent, http.MethodPost, "/api/v1/tasks",
					wire.TaskInput{Title: "Race " + strconv.Itoa(i), PersonID: w.wren})
			})
		}},
		{"moves onto one person", func(w *world, extra []int64) (int, []string) {
			return fire(t, 10, func(i int) *http.Response {
				return apitest.Do(t, w.parent, http.MethodPatch, path(extra[i]), wire.TaskChange{PersonID: &w.wren})
			})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			for i := range 49 {
				w.mustAdd(t, w.parent, w.wren, "Job "+strconv.Itoa(i))
			}
			extra := make([]int64, 10)
			for i := range extra {
				extra[i] = w.mustAdd(t, w.parent, w.fi, "Fi's "+strconv.Itoa(i))
			}
			made, refused := tt.run(w, extra)
			if made != 1 || len(refused) != 9 {
				t.Fatalf("%d let through and %d refused, want 1 and 9", made, len(refused))
			}
			for _, s := range refused {
				if s != "That person has 50 to-dos open. Finish some first." {
					t.Fatalf("sentence %q", s)
				}
			}
			if got := w.open(t, w.wren); got != 50 {
				t.Fatalf("Wren has %d open, want 50", got)
			}
		})
	}
}

// TestTwoTicksAreOne: two taps at once are one tick, done by the first tapper,
// and the other tap gets the already-done answer.
func TestTwoTicksAreOne(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.mustAdd(t, w.parent, w.fi, "Both tap")
	clients := []*apitest.Client{w.parent, w.kidFi}
	fire(t, 2, func(i int) *http.Response {
		return apitest.Do(t, clients[i], http.MethodPut, donePath(id), nil)
	})
	var by []int64
	for _, task := range w.listed(t, w.parent) {
		if task.ID == id && task.DoneBy != nil {
			by = append(by, *task.DoneBy)
		}
	}
	if len(by) != 1 || (by[0] != w.alex && by[0] != w.fi) {
		t.Fatalf("done by %v, want one of the two tappers", by)
	}
	// The tick that came second changes nothing and is answered as done.
	was := by[0]
	other := w.kidFi
	if was == w.fi {
		other = w.parent
	}
	apitest.WantStatus(t, apitest.Do(t, other, http.MethodPut, donePath(id), nil), http.StatusOK)
	for _, task := range w.listed(t, w.parent) {
		if task.ID == id && (task.DoneBy == nil || *task.DoneBy != was) {
			t.Fatalf("done_by changed to %v, want %d", task.DoneBy, was)
		}
	}
}

// TestUntickingPastTheCap: an un-tick that takes a person past 50 open is
// allowed, because it is their own task coming back; adding is still refused.
func TestUntickingPastTheCap(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	first := w.mustAdd(t, w.parent, w.wren, "Done early")
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, donePath(first), nil), http.StatusOK)
	for i := range 50 {
		w.mustAdd(t, w.parent, w.wren, "Job "+strconv.Itoa(i))
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, donePath(first), nil), http.StatusOK)
	if got := w.open(t, w.wren); got != 51 {
		t.Fatalf("Wren has %d open, want 51", got)
	}
	apitest.WantProblem(t, apitest.Do(t, w.parent, http.MethodPost, "/api/v1/tasks",
		wire.TaskInput{Title: "One more", PersonID: w.wren}), http.StatusConflict)
}

// TestThingsAreWhatCanSeeAsks: every person's to-dos is a thing a parent can
// hide, and a rule on it hides exactly that person's tasks; one on the root
// hides everyone's.
func TestThingsAreWhatCanSeeAsks(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.mustAdd(t, w.parent, w.fi, "Fi's")
	w.mustAdd(t, w.parent, w.wren, "Wren's")
	vis := apitest.Decode[wire.Visibility](t, apitest.Do(t, w.parent, http.MethodGet, "/api/v1/visibility", nil))
	parent := map[string]string{}
	for _, th := range vis.Things {
		if th.Module == "me" && strings.HasPrefix(th.ID, "me.tasks") {
			parent[th.ID] = th.Parent
		}
	}
	root := "me.tasks"
	if p, ok := parent[root]; !ok || p != "" {
		t.Fatalf("root thing %q has parent %q (listed %v)", root, p, ok)
	}
	for _, id := range []int64{w.alex, w.fi, w.wren} {
		key := root + "." + strconv.FormatInt(id, 10)
		if parent[key] != root {
			t.Fatalf("%s is under %q, want %q", key, parent[key], root)
		}
	}
	hide := func(thing string) {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/visibility/"+thing,
			wire.VisibilityInput{Audience: "parents"}), http.StatusOK)
	}
	hide(root + "." + strconv.FormatInt(w.wren, 10))
	if got := len(w.todos(t, w.kidFi, "")); got != 1 {
		t.Fatalf("with Wren's hidden Fi sees %d, want 1", got)
	}
	hide(root)
	if got := len(w.todos(t, w.kidFi, "")); got != 0 {
		t.Fatalf("with the root hidden Fi sees %d, want 0", got)
	}
}

// TestARuleLeftBehindForARemovedPerson: a rule on a person who is removed stays
// in the table, is not listed, and changes nothing for anyone else.
func TestARuleLeftBehindForARemovedPerson(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.mustAdd(t, w.parent, w.fi, "Fi's")
	w.mustAdd(t, w.parent, w.wren, "Wren's")
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut,
		"/api/v1/visibility/me.tasks."+strconv.FormatInt(w.wren, 10),
		wire.VisibilityInput{Audience: "parents"}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, "/api/v1/people/"+strconv.FormatInt(w.wren, 10), nil), http.StatusNoContent)

	for name, c := range map[string]*apitest.Client{"parent": w.parent, "Fi": w.kidFi} {
		if got := len(w.todos(t, c, "")); got != 1 {
			t.Errorf("%s sees %d to-dos, want Fi's one", name, got)
		}
	}
	vis := apitest.Decode[wire.Visibility](t, apitest.Do(t, w.parent, http.MethodGet, "/api/v1/visibility", nil))
	for _, th := range vis.Things {
		if th.ID == "me.tasks."+strconv.FormatInt(w.wren, 10) {
			t.Fatalf("a removed person's to-dos is still listed: %+v", th)
		}
	}
}
