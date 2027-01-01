package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// listTodos is what a reader's Today holds from the lists for a person.
func listTodos(t *testing.T, c *apitest.Client, personID int64, date string) map[string]wire.Todo {
	t.Helper()
	path := "/api/v1/todos?source=list&personId=" + strconv.FormatInt(personID, 10)
	if date != "" {
		path += "&date=" + date
	}
	got := apitest.Decode[wire.TodoList](t, apitest.Do(t, c, http.MethodGet, path, nil))
	out := map[string]wire.Todo{}
	for _, todo := range got.Items {
		out[todo.Title] = todo
	}
	return out
}

// todayOf is the household's today, as the server says it.
func todayOf(t *testing.T, c *apitest.Client) dates.Date {
	t.Helper()
	got := apitest.Decode[wire.TodoList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/todos", nil))
	return dates.MustParse(got.Date)
}

// A row given to a person is on their Today for whoever may see its list:
// due by its day, its list's name under it, and nobody else's.
func TestListTodosWhoSees(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	today := todayOf(t, w.parent)
	day := func(n int) *string { s := today.AddDays(n).String(); return &s }
	jobs, err := kit.Lists(w.ts.Server.home).MakeAtStart(t.Context(), &kit.MakeList{
		Name: "Jobs", Kind: "lists.made", WhoAdds: store.ListAddParents, Ticks: true,
		Fields: []home.ListField{home.ListNote, home.ListPerson, home.ListDay}, Audience: kit.Everyone(),
	})
	if err != nil {
		t.Fatal(err)
	}
	note := "Use the blue bin"
	w.add(t, w.parent, jobs.ID, wire.AddListItem{Name: "Bins", PersonID: &w.kidID, Note: &note})
	w.add(t, w.parent, jobs.ID, wire.AddListItem{Name: "Dishes", PersonID: &w.kidID, Day: day(-1)})
	w.add(t, w.parent, jobs.ID, wire.AddListItem{Name: "Lawn", PersonID: &w.kidID, Day: day(2)})
	w.add(t, w.parent, jobs.ID, wire.AddListItem{Name: "Nobody's"})
	w.add(t, w.parent, jobs.ID, wire.AddListItem{Name: "Wren's", PersonID: &w.otherID})
	w.add(t, w.parent, w.parents.ID, wire.AddListItem{Name: "Gift", PersonID: &w.kidID})

	tests := []struct {
		reader string
		want   map[string]string // title to due
	}{
		{reader: "wall", want: map[string]string{"Bins": "today", "Dishes": "late", "Lawn": "later"}},
		{reader: "kid", want: map[string]string{"Bins": "today", "Dishes": "late", "Lawn": "later"}},
		{reader: "parent", want: map[string]string{"Bins": "today", "Dishes": "late", "Lawn": "later", "Gift": "today"}},
	}
	for _, tc := range tests {
		t.Run(tc.reader, func(t *testing.T) {
			got := listTodos(t, w.client(tc.reader), w.kidID, "")
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for title, due := range tc.want {
				if got[title].Due != due || got[title].PersonID != w.kidID {
					t.Fatalf("%s: %+v, want due %s", title, got[title], due)
				}
			}
		})
	}
	got := listTodos(t, w.kid, w.kidID, "")
	if got["Bins"].Note != note || got["Dishes"].Note != "Jobs" {
		t.Fatalf("notes: %+v, %+v", got["Bins"].Note, got["Dishes"].Note)
	}
	if got["Bins"].GivenBy == nil || *got["Bins"].GivenBy != w.parentID {
		t.Fatalf("given by: %+v", got["Bins"])
	}
}

// Ticking from Today ticks the row by the list's rules: on a list only the
// parents add to, the person and a parent may and a sibling may not; a parent
// naming someone else may not, and a done row is on Today only that day.
func TestListTodosTick(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	today := todayOf(t, w.parent)
	jobs := w.make(t, "Jobs", store.ListAddParents, kit.Everyone())
	row := w.add(t, w.parent, jobs.ID, wire.AddListItem{Name: "Feed the cat", PersonID: &w.kidID})
	open := w.add(t, w.parent, jobs.ID, wire.AddListItem{Name: "Trash", PersonID: &w.kidID})
	done := fmt.Sprintf("/api/v1/todos/list/%d-%d/done", jobs.ID, row.ID)

	apitest.WantStatus(t, apitest.Do(t, w.other, http.MethodPut, done, nil), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, done, wire.TodoTickInput{PersonID: &w.otherID}), http.StatusConflict)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, fmt.Sprintf("/api/v1/todos/list/%d-%d/done", jobs.ID, row.ID+999), nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, fmt.Sprintf("/api/v1/todos/list/%d-%d/done", w.parents.ID+999, row.ID), nil), http.StatusNotFound)

	resp := apitest.Do(t, w.kid, http.MethodPut, done, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.TodoResult](t, resp); !got.Todo.Done || got.Todo.Source != kit.ListTodoKey {
		t.Fatalf("tick: %+v", got.Todo)
	}
	if got := listTodos(t, w.kid, w.kidID, ""); !got["Feed the cat"].Done || got["Trash"].Done {
		t.Fatalf("today after a tick: %+v", got)
	}
	if got := listTodos(t, w.kid, w.kidID, today.AddDays(1).String()); len(got) != 1 || got["Trash"].ID != fmt.Sprintf("%d-%d", jobs.ID, open.ID) {
		t.Fatalf("a done row on another day: %+v", got)
	}
	item := apitest.Decode[wire.ListDetail](t, apitest.Do(t, w.kid, http.MethodGet, fmt.Sprintf("/api/v1/lists/%d", jobs.ID), nil))
	for _, it := range item.Items {
		if it.ID == row.ID && !it.IsDone {
			t.Fatalf("the list's row is not ticked: %+v", it)
		}
	}

	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, done, nil), http.StatusOK)
	if got := listTodos(t, w.kid, w.kidID, ""); got["Feed the cat"].Done {
		t.Fatalf("untick: %+v", got["Feed the cat"])
	}
}

// Ticking from Today needs someone signed in, as every source does. On a
// list anyone adds to, whoever may add may tick (q1125): a sibling too.
func TestListTodosTickWho(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		who  string
		want int
	}{
		{"the bare wall is asked to tap a face", "wall", http.StatusConflict},
		{"a sibling may tick it", "other", http.StatusOK},
		{"the row's person may tick it", "kid", http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newListsWorld(t)
			row := w.add(t, w.parent, w.family.ID, wire.AddListItem{Name: "Bins", PersonID: &w.kidID})
			done := fmt.Sprintf("/api/v1/todos/list/%d-%d/done", w.family.ID, row.ID)
			apitest.WantStatus(t, apitest.Do(t, w.client(c.who), http.MethodPut, done, nil), c.want)
			if got := listTodos(t, w.kid, w.kidID, "")["Bins"].Done; got != (c.want == http.StatusOK) {
				t.Fatalf("done = %v after %d", got, c.want)
			}
		})
	}
}

// A project's list has the project's rule: a project closed to parents
// puts nothing on a kid's Today and nothing in their left count; one for
// everyone puts the row there, with the template's rows for anyone, never
// one for a parent.
func TestListTodosProjectClosed(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	if err := w.ts.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	left := func() int {
		got := apitest.Decode[wire.TodoList](t, apitest.Do(t, w.kid, http.MethodGet,
			"/api/v1/todos?personId="+strconv.FormatInt(w.kidID, 10), nil))
		if got.List == nil {
			t.Fatal("no list for the kid")
		}
		return got.List.Left
	}
	before := left()
	tpls := apitest.Decode[wire.ProjectTemplates](t, apitest.Do(t, w.parent, http.MethodGet, "/api/v1/projects/templates", nil))
	resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", wire.ProjectNew{
		TemplateID: tpls.Templates[0].ID, Name: "Party", Day: new(todayOf(t, w.parent).AddDays(3).String()), PersonIDs: []int64{w.kidID},
	})
	apitest.WantStatus(t, resp, http.StatusCreated)
	p := apitest.Decode[wire.Project](t, resp)
	w.add(t, w.parent, p.Lists[0].ListID, wire.AddListItem{Name: "Cake", PersonID: &w.kidID})
	if got := listTodos(t, w.parent, w.kidID, ""); got["Cake"].Title == "" {
		t.Fatalf("a parent sees the kid's project row: %+v", got)
	}
	if got := listTodos(t, w.kid, w.kidID, ""); len(got) != 0 {
		t.Fatalf("the kid sees a closed project's row: %+v", got)
	}
	if got := left(); got != before {
		t.Fatalf("left = %d, want %d", got, before)
	}

	resp = apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", wire.ProjectNew{
		TemplateID: tpls.Templates[0].ID, Name: "Picnic", Day: new(todayOf(t, w.parent).AddDays(3).String()),
		PersonIDs: []int64{w.kidID}, IsForEveryone: true,
	})
	apitest.WantStatus(t, resp, http.StatusCreated)
	open := apitest.Decode[wire.Project](t, resp)
	w.add(t, w.parent, open.Lists[0].ListID, wire.AddListItem{Name: "Rug", PersonID: &w.kidID})
	// The kid is a helper on it, so the template's rows for anyone are
	// handed to them too; a row for a parent never is.
	got := listTodos(t, w.kid, w.kidID, "")
	if got["Rug"].Title == "" {
		t.Fatalf("the kid's Today with a project for everyone: %+v", got)
	}
	if k := tpls.Templates[0].Key; k == nil || *k != "hosting" {
		t.Fatalf("the first template is %v, want hosting", k)
	}
	parentRows := map[string]bool{"Pick a menu": true, "Ask about allergies": true, "Shop for food": true}
	for title, row := range got {
		if !strings.HasPrefix(row.ID, strconv.FormatInt(open.Lists[0].ListID, 10)+"-") {
			t.Errorf("%s: not from the open project's list: %s", title, row.ID)
		}
		if parentRows[title] {
			t.Errorf("%s: a parent's row reached the kid", title)
		}
	}
}
