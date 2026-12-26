package httpapi_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestTheNumberOnAFaceIsTheListOnItsPage holds the face's number and the list
// a person's page shows equal, for every sample person and every kind of
// reader, in the seeded world with notices up for them.
func TestTheNumberOnAFaceIsTheListOnItsPage(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	people := env.People(t)
	for _, p := range people {
		// One notice everyone is told and one only parents are told, for each.
		for _, audience := range []string{store.AudienceEveryone, store.AudienceParents} {
			if _, _, err := env.DB.NoticeRaise(t.Context(), store.NoticeParams{
				Type: "photos.stuck", Subject: audience + strconv.FormatInt(p.ID, 10), Kind: "standing", Level: "attention",
				PersonID: &p.ID, Title: "Something for " + p.Name, Detail: "Two to sort", Count: 2, Audience: audience,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}

	readers := []struct {
		name   string
		client *apitest.Client
	}{
		{"the wall with nobody signed in", env.AsDevice(t)},
		{"a parent", env.AsParent(t)},
		{"a kid", env.AsPerson(t, kidOf(t, people).ID)},
		{"a service token", env.AsService(t, "read")},
	}
	for _, r := range readers {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			faces := apitest.Decode[wire.PersonList](t, apitest.Do(t, r.client, http.MethodGet, "/api/v1/people", nil))
			for _, face := range faces.People {
				resp := apitest.Do(t, r.client, http.MethodGet, "/api/v1/todos?personId="+strconv.FormatInt(face.ID, 10), nil)
				apitest.WantStatus(t, resp, http.StatusOK)
				list := apitest.Decode[wire.TodoList](t, resp).List
				if list == nil {
					t.Fatalf("%s: no list", face.Name)
				}
				if list.Left != face.LeftCount {
					t.Errorf("%s: the list says %d left, the face %d", face.Name, list.Left, face.LeftCount)
				}
				sum := len(list.Overdue) + len(list.Today)
				for _, n := range list.Notices {
					sum += n.Count
				}
				if sum != list.Left {
					t.Errorf("%s: the groups add to %d, left is %d", face.Name, sum, list.Left)
				}
				// The parents-only notice is on no list; the one for everyone is.
				// The seed's own notices, such as a leave alert, may be there too.
				var photos []wire.TodoNotice
				for _, n := range list.Notices {
					if n.Module == "photos" {
						photos = append(photos, n)
					}
				}
				if len(photos) != 1 || photos[0].Count != 2 || photos[0].Detail != "Two to sort" || photos[0].Level != "attention" {
					t.Errorf("%s: photos notices %+v, want the one for everyone", face.Name, photos)
				}
			}
		})
	}
}

func kidOf(t *testing.T, people []store.Person) store.Person {
	t.Helper()
	for _, p := range people {
		if p.Role == "kid" {
			return p
		}
	}
	t.Fatal("the seeded family has no kid")
	return store.Person{}
}

// An empty list is empty groups, not null.
func TestAnEmptyListHasEmptyGroups(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	person := env.People(t)[0]
	resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/todos?personId="+strconv.FormatInt(person.ID, 10), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	list := apitest.Decode[wire.TodoList](t, resp).List
	if list == nil || list.Left != 0 || list.Overdue == nil || list.Today == nil || list.Notices == nil || list.ComingUp == nil {
		t.Fatalf("an empty list: %+v", list)
	}
}

// A giver is named only when GET /people names them to the reader too: the
// same ids for a kid, a parent and the bare wall, and none for an inactive
// person.
func TestGivenByNamesOnlyWhoThePeopleListNames(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	people := env.People(t)
	kid := kidOf(t, people)
	due := "2026-12-28"
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/tasks",
		wire.TaskInput{Title: "Pack the library book", PersonID: kid.ID, Due: &due}), http.StatusCreated)
	readers := map[string]*apitest.Client{
		"the wall with nobody signed in": env.AsDevice(t), "a parent": env.AsParent(t), "a kid": env.AsPerson(t, kid.ID),
	}
	for name, client := range readers {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			faces := apitest.Decode[wire.PersonList](t, apitest.Do(t, client, http.MethodGet, "/api/v1/people", nil))
			known := map[int64]bool{}
			for _, f := range faces.People {
				known[f.ID] = true
			}
			list := apitest.Decode[wire.TodoList](t, apitest.Do(t, client, http.MethodGet, "/api/v1/todos?personId="+strconv.FormatInt(kid.ID, 10), nil))
			for _, group := range [][]wire.Todo{list.Items, list.List.Overdue, list.List.Today, list.List.ComingUp} {
				for _, item := range group {
					if item.GivenBy != nil && !known[*item.GivenBy] {
						t.Errorf("%q names %d, whom /people does not", item.Title, *item.GivenBy)
					}
				}
			}
		})
	}
}

// A reader with no enrolled device is turned away, and gets no list.
func TestAnUnenrolledBrowserGetsNoList(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	person := env.People(t)[0]
	path := "/api/v1/todos?personId=" + strconv.FormatInt(person.ID, 10)
	apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodGet, path, nil), http.StatusUnauthorized)
	apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodGet, "/api/v1/people", nil), http.StatusUnauthorized)
}

// A notice for a module a parent switched off is on no face and no list; it
// comes back when the module does.
func TestASwitchedOffModulesNoticeDoesNotCount(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	person := env.People(t)[0]
	if _, _, err := env.DB.NoticeRaise(t.Context(), store.NoticeParams{
		Type: "photos.stuck", Subject: "s", Kind: "standing", Level: "attention",
		PersonID: &person.ID, Title: "Photos are stuck", Count: 3, Audience: store.AudienceEveryone,
	}); err != nil {
		t.Fatal(err)
	}
	reader := env.AsDevice(t)
	look := func() (face int, list *wire.PersonTodoList, todos *wire.TodoList) {
		t.Helper()
		for _, f := range apitest.Decode[wire.PersonList](t, apitest.Do(t, reader, http.MethodGet, "/api/v1/people", nil)).People {
			if f.ID == person.ID {
				face = f.LeftCount
			}
		}
		l := apitest.Decode[wire.TodoList](t, apitest.Do(t, reader, http.MethodGet, "/api/v1/todos?personId="+strconv.FormatInt(person.ID, 10), nil))
		return face, l.List, &l
	}
	for _, step := range []struct {
		on      bool
		notices int
		left    int
	}{{true, 1, 3}, {false, 0, 0}, {true, 1, 3}} {
		if err := env.DB.ModuleSwitch(t.Context(), "photos", step.on); err != nil {
			t.Fatal(err)
		}
		face, list, _ := look()
		if face != step.left || list.Left != step.left || len(list.Notices) != step.notices {
			t.Errorf("photos on=%v: face %d, left %d, notices %d; want %d left, %d notices",
				step.on, face, list.Left, len(list.Notices), step.left, step.notices)
		}
	}
}

// A to-do from a module the reader may not see is in neither the list nor
// what is left.
func TestAHiddenTodoIsInNeitherListNorLeft(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	kid := kidOf(t, env.People(t))
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/tasks",
		wire.TaskInput{Title: "A private errand", PersonID: kid.ID}), http.StatusCreated)
	if err := env.DB.VisibilityPut(t.Context(), store.VisibilityRule{
		Thing: "me.tasks." + strconv.FormatInt(kid.ID, 10), Audience: store.AudienceParents,
	}); err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/todos?personId=" + strconv.FormatInt(kid.ID, 10)
	for name, c := range map[string]*apitest.Client{
		"the kid": env.AsPerson(t, kid.ID), "the bare wall": env.AsDevice(t), "a service token": env.AsService(t, "read"),
	} {
		l := apitest.Decode[wire.TodoList](t, apitest.Do(t, c, http.MethodGet, path, nil))
		if len(l.Items) != 0 || l.List.Left != 0 || len(l.List.Today) != 0 {
			t.Errorf("%s sees it: items %d, left %d", name, len(l.Items), l.List.Left)
		}
	}
	l := apitest.Decode[wire.TodoList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, path, nil))
	if len(l.Items) != 1 || l.List.Left != 1 {
		t.Errorf("a parent: items %d, left %d, want 1 and 1", len(l.Items), l.List.Left)
	}
}

// The list is the face's, which is today's: for another date it is left out.
func TestTheListIsOnlyForToday(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	person := env.People(t)[0]
	base := "/api/v1/todos?personId=" + strconv.FormatInt(person.ID, 10)
	today := apitest.Decode[wire.TodoList](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, base, nil))
	if today.List == nil {
		t.Fatal("no list for today")
	}
	same := apitest.Decode[wire.TodoList](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, base+"&date="+today.Date, nil))
	if same.List == nil {
		t.Error("no list when date is today")
	}
	for _, date := range []string{"2020-01-01", "2099-01-01"} {
		other := apitest.Decode[wire.TodoList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, base+"&date="+date, nil))
		if other.List != nil || other.Date != date {
			t.Errorf("date %s: list %+v, date %s", date, other.List, other.Date)
		}
	}
}

// deactivate sets a person inactive, the way Admin does.
func deactivate(t *testing.T, env *apitest.Env, id int64) {
	t.Helper()
	person, err := env.DB.PersonGet(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	err = env.DB.InTx(t.Context(), func(tx store.Tx) error {
		_, err := env.DB.PersonUpdateTx(t.Context(), tx, id, store.PersonParams{
			Name: person.Name, Initial: person.Initial, Color: person.Color, Role: person.Role,
			SortOrder: person.SortOrder, Active: false,
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// A day before today is a parent's to look at, as it is on GET /chores: a
// screen with nobody signed in, a kid and a token are refused with the
// chores' sentence, and today and a day ahead stay open to everyone.
func TestADayBeforeTodayIsForParents(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	kid := kidOf(t, env.People(t))
	today := apitest.Decode[wire.TodoList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/todos", nil)).Date
	readers := []struct {
		name   string
		client *apitest.Client
		past   bool
	}{
		{"a parent", env.AsParent(t), true},
		{"the wall with nobody signed in", env.AsDevice(t), false},
		{"a kid", env.AsPerson(t, kid.ID), false},
		{"a read token", env.AsService(t, "read"), false},
		{"a write token", env.AsService(t, "write"), false},
	}
	for _, r := range readers {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			resp := apitest.Do(t, r.client, http.MethodGet, "/api/v1/todos?date=2020-01-01", nil)
			if r.past {
				apitest.WantStatus(t, resp, http.StatusOK)
			} else if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "Only a parent can look at another week." {
				t.Errorf("sentence %q", got)
			}
			for _, date := range []string{today, "2099-01-01"} {
				apitest.WantStatus(t, apitest.Do(t, r.client, http.MethodGet, "/api/v1/todos?date="+date, nil), http.StatusOK)
			}
		})
	}
}

// Nobody who is not active is named on the list: not as the owner, a helper,
// the giver or whoever ticked, on the items or in a person's groups.
func TestNoTodoNamesAnInactivePerson(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	people := env.People(t)
	gone := kidOf(t, people)
	for _, p := range people {
		if p.ID != gone.ID && p.Role == "kid" {
			gone = p
		}
	}
	var stayer int64
	for _, p := range people {
		if p.ID != gone.ID {
			stayer = p.ID
			break
		}
	}
	due := "2026-12-28"
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/tasks",
		wire.TaskInput{Title: "Gone's", PersonID: gone.ID, Due: &due}), http.StatusCreated)
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/tasks",
		wire.TaskInput{Title: "Stayer's", PersonID: stayer, Due: &due}), http.StatusCreated)
	deactivate(t, env, gone.ID)
	readers := []struct {
		name   string
		client *apitest.Client
	}{
		{"the wall with nobody signed in", env.AsDevice(t)},
		{"a parent", env.AsParent(t)},
		{"a kid", env.AsPerson(t, stayer)},
		{"a read token", env.AsService(t, "read")},
	}
	for _, r := range readers {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			list := apitest.Decode[wire.TodoList](t, apitest.Do(t, r.client, http.MethodGet, "/api/v1/todos", nil))
			if len(list.Items) == 0 {
				t.Fatal("no to-dos to read")
			}
			for _, item := range list.Items {
				named := append([]int64{item.PersonID}, item.HelperIDs...)
				for _, id := range named {
					if id == gone.ID {
						t.Errorf("%s %q names the inactive person", item.Source, item.Title)
					}
				}
			}
		})
	}
}
