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
				PersonID: &p.ID, Title: "Something for " + p.Name, Count: 2, Audience: audience,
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
				if len(list.Notices) != 1 || list.Notices[0].Count != 2 {
					t.Errorf("%s: notices %+v, want the one for everyone", face.Name, list.Notices)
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
