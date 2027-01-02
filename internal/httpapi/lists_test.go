package httpapi

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// listsWorld is a server with three lists and a client for each kind of
// reader: a bare wall, a kid, the other kid and a parent.
type listsWorld struct {
	ts                       *testServer
	wall, kid, other, parent *apitest.Client
	kidID, otherID, parentID int64
	family, kidOnly, parents store.List
}

func newListsWorld(t *testing.T) *listsWorld {
	t.Helper()
	ts := newTestServer(t)
	w := &listsWorld{ts: ts}
	w.kidID = ts.Person(t, "Fi").ID
	w.otherID = ts.Person(t, "Wren").ID
	w.parentID = ts.Person(t, "Alex").ID
	w.wall = ts.AsDevice(t)
	w.kid = ts.AsPerson(t, w.kidID)
	w.other = ts.AsPerson(t, w.otherID)
	w.parent = ts.AsPerson(t, w.parentID)
	w.family = w.make(t, "Family", store.ListAddAnyone, kit.Everyone())
	w.kidOnly = w.make(t, "Fi's", store.ListAddAnyone, kit.OnlyPeople(w.kidID))
	w.parents = w.make(t, "Parents'", store.ListAddAnyone, kit.ParentsOnly())
	return w
}

func (w *listsWorld) make(t *testing.T, name, whoAdds string, who kit.Audience) store.List {
	t.Helper()
	l, err := kit.Lists(w.ts.Server.home).MakeAtStart(t.Context(), &kit.MakeList{
		Name: name, Kind: "lists.made", WhoAdds: whoAdds, Ticks: true,
		Fields: []home.ListField{home.ListNote, home.ListPerson}, Audience: who,
	})
	if err != nil {
		t.Fatalf("make %s: %v", name, err)
	}
	return l
}

func (w *listsWorld) client(r string) *apitest.Client {
	switch r {
	case "wall":
		return w.wall
	case "kid":
		return w.kid
	case "other kid":
		return w.other
	default:
		return w.parent
	}
}

func (w *listsWorld) add(t *testing.T, c *apitest.Client, list int64, in wire.AddListItem) wire.ListItem {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodPost, fmt.Sprintf("/api/v1/lists/%d/items", list), in)
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.ListItem](t, resp)
}

func itemPath(list, item int64) string { return fmt.Sprintf("/api/v1/lists/%d/items/%d", list, item) }

var listReaders = []string{"wall", "kid", "other kid", "parent"}

// Each reader is sent the lists they may see, and an unseen list is a 404 on
// every route.
func TestListsRoutesWhoSees(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	hidden := w.add(t, w.parent, w.parents.ID, wire.AddListItem{Name: "Gift"})
	// Groceries is Meals' list, open to everyone as the grocery list was.
	seen := map[string][]string{
		"wall":      {"Family", "Groceries"},
		"kid":       {"Family", "Fi's", "Groceries"},
		"other kid": {"Family", "Groceries"},
		"parent":    {"Family", "Fi's", "Groceries", "Parents'"},
	}
	for _, r := range listReaders {
		t.Run(r, func(t *testing.T) {
			t.Parallel()
			c := w.client(r)
			got := apitest.Decode[wire.ListSummaries](t, apitest.Do(t, c, http.MethodGet, "/api/v1/lists", nil))
			var names []string
			for _, l := range got.Lists {
				names = append(names, l.Name)
				if l.Kind == "meals.groceries" && !l.CanAdd {
					t.Errorf("%s cannot add to the grocery list", r)
				}
			}
			slices.Sort(names)
			want := slices.Sorted(slices.Values(seen[r]))
			if !slices.Equal(names, want) {
				t.Fatalf("lists: got %v, want %v", names, want)
			}
			if r == "parent" {
				return
			}
			id := w.parents.ID
			for _, call := range []struct{ method, path string }{
				{http.MethodGet, fmt.Sprintf("/api/v1/lists/%d", id)},
				{http.MethodPost, fmt.Sprintf("/api/v1/lists/%d/items", id)},
				{http.MethodPatch, itemPath(id, hidden.ID)},
				{http.MethodPut, itemPath(id, hidden.ID) + "/done"},
				{http.MethodDelete, itemPath(id, hidden.ID) + "/done"},
				{http.MethodDelete, itemPath(id, hidden.ID)},
				{http.MethodDelete, fmt.Sprintf("/api/v1/lists/%d/done", id)},
			} {
				var body any
				switch call.method {
				case http.MethodPost:
					body = wire.AddListItem{Name: "Peek"}
				case http.MethodPatch:
					name := "Peek"
					body = wire.ChangeListItem{Name: &name}
				}
				apitest.WantStatus(t, apitest.Do(t, c, call.method, call.path, body), http.StatusNotFound)
			}
		})
	}
}

// Adding, ticking, changing, removing and clearing, as each reader, with
// what the wire says each may do.
func TestListsRoutesWhoMay(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	id := w.family.ID
	tests := []struct {
		reader string
		// tick and change are the statuses for the kid's own row and for
		// the parent's row given to nobody.
		tickOwn, tickOther, change, clear int
	}{
		{reader: "wall", tickOwn: http.StatusNoContent, tickOther: http.StatusNoContent, change: http.StatusForbidden, clear: http.StatusForbidden},
		{reader: "kid", tickOwn: http.StatusNoContent, tickOther: http.StatusNoContent, change: http.StatusOK, clear: http.StatusForbidden},
		{reader: "other kid", tickOwn: http.StatusNoContent, tickOther: http.StatusNoContent, change: http.StatusForbidden, clear: http.StatusForbidden},
		{reader: "parent", tickOwn: http.StatusNoContent, tickOther: http.StatusNoContent, change: http.StatusOK, clear: http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.reader, func(t *testing.T) {
			// One list for every row, so the rows run one after another.
			c := w.client(tc.reader)
			own := w.add(t, w.kid, id, wire.AddListItem{Name: "Own " + tc.reader})
			theirs := w.add(t, w.parent, id, wire.AddListItem{Name: "Theirs " + tc.reader})

			apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, itemPath(id, own.ID)+"/done", nil), tc.tickOwn)
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, itemPath(id, own.ID)+"/done", nil), tc.tickOwn)
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, itemPath(id, theirs.ID)+"/done", nil), tc.tickOther)

			name := "Changed " + tc.reader
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodPatch, itemPath(id, own.ID), wire.ChangeListItem{Name: &name}), tc.change)

			resp := apitest.Do(t, c, http.MethodDelete, fmt.Sprintf("/api/v1/lists/%d/done", id), nil)
			if tc.clear == http.StatusForbidden {
				if p := apitest.WantProblem(t, resp, tc.clear); p != "This needs a parent." {
					t.Fatalf("clear said %q", p)
				}
				return
			}
			apitest.WantStatus(t, resp, tc.clear)
			if got := apitest.Decode[wire.ListsCleared](t, resp); got.Removed < 1 {
				t.Fatalf("cleared %d", got.Removed)
			}
		})
	}
}

// A row given to a kid on a list only the parents add to: that kid may tick
// it, the other kid may not, and the wire says so.
func TestListsRoutesGivenRow(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	l := w.make(t, "Jobs", store.ListAddParents, kit.Everyone())
	given := w.add(t, w.parent, l.ID, wire.AddListItem{Name: "Feed the cat", PersonID: &w.kidID})
	tests := []struct {
		reader  string
		canTick bool
		canAdd  bool
		tick    int
	}{
		{reader: "wall", tick: http.StatusForbidden},
		{reader: "other kid", tick: http.StatusForbidden},
		{reader: "kid", canTick: true, tick: http.StatusNoContent},
		{reader: "parent", canTick: true, canAdd: true, tick: http.StatusNoContent},
	}
	for _, tc := range tests {
		t.Run(tc.reader, func(t *testing.T) {
			c := w.client(tc.reader)
			got := apitest.Decode[wire.ListDetail](t, apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/lists/%d", l.ID), nil))
			if len(got.Items) != 1 || got.Items[0].CanTick != tc.canTick || got.CanAdd != tc.canAdd {
				t.Fatalf("detail: %+v", got)
			}
			if got.IsOnPlus || got.HasPage {
				t.Fatalf("plus and page on a list made without them: %+v", got.ListSummary)
			}
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, itemPath(l.ID, given.ID)+"/done", nil), tc.tick)
			if tc.tick == http.StatusNoContent {
				apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, itemPath(l.ID, given.ID)+"/done", nil), http.StatusNoContent)
			}
		})
	}
}

// A ticked row says the day it was done in the household's zone (Chicago
// here, so 03:30 UTC is still the day before), and an open row says none.
func TestListsRoutesDoneOn(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	w.ts.Clock.Set(time.Date(2027, time.March, 2, 3, 30, 0, 0, time.UTC))
	done := w.add(t, w.parent, w.family.ID, wire.AddListItem{Name: "Milk"})
	open := w.add(t, w.parent, w.family.ID, wire.AddListItem{Name: "Eggs"})
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, itemPath(w.family.ID, done.ID)+"/done", nil), http.StatusNoContent)
	got := apitest.Decode[wire.ListDetail](t, apitest.Do(t, w.parent, http.MethodGet, fmt.Sprintf("/api/v1/lists/%d", w.family.ID), nil))
	want := map[int64]string{done.ID: "2027-03-01", open.ID: ""}
	for _, it := range got.Items {
		if it.DoneOn == nil {
			it.DoneOn = new("")
		}
		if *it.DoneOn != want[it.ID] {
			t.Errorf("%s doneOn %q, want %q", it.Name, *it.DoneOn, want[it.ID])
		}
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, itemPath(w.family.ID, done.ID)+"/done", nil), http.StatusNoContent)
	got = apitest.Decode[wire.ListDetail](t, apitest.Do(t, w.parent, http.MethodGet, fmt.Sprintf("/api/v1/lists/%d", w.family.ID), nil))
	for _, it := range got.Items {
		if it.DoneOn != nil {
			t.Errorf("%s unticked says doneOn %q", it.Name, *it.DoneOn)
		}
	}
}

// A second add of the same open row merges (200), a field the list does not
// use is a 422, and every write is told on the platform's topic and the
// list's own.
func TestListsRoutesAddAndTell(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	shop, err := kit.Lists(w.ts.Server.home).MakeAtStart(t.Context(), &kit.MakeList{
		Name: "Shop", Kind: "lists.made", WhoAdds: store.ListAddAnyone, Ticks: true,
		Fields: []home.ListField{home.ListNote, home.ListAmount}, Audience: kit.Everyone(),
	})
	if err != nil {
		t.Fatal(err)
	}
	id := shop.ID
	heard := w.ts.Published(t)
	topics := home.PlatformListModule + "," + kit.ListTopic(id)

	first := w.add(t, w.kid, id, wire.AddListItem{Name: "Milk"})
	if !first.CanRemove || !first.CanTick || first.AddedBy == nil || *first.AddedBy != w.kidID {
		t.Fatalf("first: %+v", first)
	}
	resp := apitest.Do(t, w.kid, http.MethodPost, fmt.Sprintf("/api/v1/lists/%d/items", id), wire.AddListItem{Name: " milk "})
	apitest.WantStatus(t, resp, http.StatusOK)
	if again := apitest.Decode[wire.ListItem](t, resp); again.ID != first.ID {
		t.Fatalf("merge made a new row: %d, want %d", again.ID, first.ID)
	}
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodPost, fmt.Sprintf("/api/v1/lists/%d/items", id), wire.AddListItem{Name: "Eggs", PersonID: &w.kidID}), http.StatusUnprocessableEntity)

	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodPut, itemPath(id, first.ID)+"/done", nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodDelete, itemPath(id, first.ID)+"/done", nil), http.StatusNoContent)
	note := "Oat"
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodPatch, itemPath(id, first.ID), wire.ChangeListItem{Note: &note}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodPut, itemPath(id, first.ID)+"/done", nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, fmt.Sprintf("/api/v1/lists/%d/done", id), nil), http.StatusOK)
	gone := w.add(t, w.kid, id, wire.AddListItem{Name: "Bread"})
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodDelete, itemPath(id, gone.ID), nil), http.StatusNoContent)

	want := []string{
		kit.ListItemAdded + ": " + topics,
		kit.ListItemAdded + ": " + topics, // the merge
		kit.ListItemTicked + ": " + topics,
		kit.ListItemUnticked + ": " + topics,
		kit.ListItemChanged + ": " + topics,
		kit.ListItemTicked + ": " + topics,
		kit.ListCleared + ": " + topics,
		kit.ListItemAdded + ": " + topics,
		kit.ListItemRemoved + ": " + topics,
	}
	if got := heard(); !slices.Equal(got, want) {
		t.Fatalf("told:\n%v\nwant:\n%v", got, want)
	}
}
