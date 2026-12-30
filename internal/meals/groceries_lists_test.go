package meals_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// groceryListID is the grocery list's id as a screen finds it: in GET /lists
// by its kind, which every reader of the grocery list can add to.
func groceryListID(t *testing.T, c *apitest.Client) int64 {
	t.Helper()
	got := apitest.Decode[wire.ListSummaries](t, apitest.Do(t, c, http.MethodGet, "/api/v1/lists", nil))
	var id int64
	for _, l := range got.Lists {
		if l.Kind != "meals.groceries" {
			continue
		}
		if id != 0 {
			t.Fatal("two grocery lists")
		}
		if !l.CanAdd {
			t.Fatalf("cannot add to %+v", l)
		}
		id = l.ID
	}
	if id == 0 {
		t.Fatal("no grocery list in GET /lists")
	}
	return id
}

// Who may add, tick, untick, remove and clear the grocery list on
// /lists/{id}: anyone adds and ticks, removing is a parent's or the adder's
// while open, clearing a parent's.
func TestWhoMayOnTheGroceryList(t *testing.T) {
	t.Parallel()
	const (
		add = iota
		tick
		untick
		remove
		clearAll
	)
	cases := []struct {
		name       string
		action     int
		who, owner string
		ticked     bool
		status     int
	}{
		{name: "a bare wall adds", action: add, who: "wall", status: http.StatusCreated},
		{name: "a kid adds", action: add, who: "fi", status: http.StatusCreated},
		{name: "a bare wall ticks", action: tick, who: "wall", owner: "fi", status: http.StatusNoContent},
		{name: "a kid ticks another's", action: tick, who: "wren", owner: "fi", status: http.StatusNoContent},
		{name: "a bare wall unticks", action: untick, who: "wall", owner: "fi", ticked: true, status: http.StatusNoContent},
		{name: "a kid unticks", action: untick, who: "wren", owner: "fi", ticked: true, status: http.StatusNoContent},
		{name: "a kid removes their own open item", action: remove, who: "fi", owner: "fi", status: http.StatusNoContent},
		{name: "a kid cannot remove another's", action: remove, who: "wren", owner: "fi", status: http.StatusForbidden},
		{name: "a kid cannot remove their own ticked item", action: remove, who: "fi", owner: "fi", ticked: true, status: http.StatusForbidden},
		{name: "a bare wall cannot remove a kid's", action: remove, who: "wall", owner: "fi", status: http.StatusForbidden},
		{name: "a parent removes a kid's ticked item", action: remove, who: "parent", owner: "fi", ticked: true, status: http.StatusNoContent},
		{name: "a kid cannot clear", action: clearAll, who: "fi", owner: "fi", ticked: true, status: http.StatusForbidden},
		{name: "a bare wall cannot clear", action: clearAll, who: "wall", owner: "fi", ticked: true, status: http.StatusForbidden},
		{name: "a parent clears", action: clearAll, who: "parent", owner: "fi", ticked: true, status: http.StatusOK},
	}
	env := moduletest.New(t)
	clients := map[string]*apitest.Client{
		"wall":   env.AsDevice(t),
		"fi":     env.AsPerson(t, env.Person(t, "Fi").ID),
		"wren":   env.AsPerson(t, env.Person(t, "Wren").ID),
		"parent": env.AsParent(t),
	}
	for who, c := range clients {
		if id := groceryListID(t, c); id == 0 {
			t.Fatalf("%s has no grocery list", who)
		}
	}
	base := fmt.Sprintf("/api/v1/lists/%d", groceryListID(t, clients["wall"]))
	item := func(id int64) string { return fmt.Sprintf("%s/items/%d", base, id) }
	put := func(c *apitest.Client, name string) int64 {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodPost, base+"/items", wire.AddListItem{Name: name})
		apitest.WantStatus(t, resp, http.StatusCreated)
		return apitest.Decode[struct {
			ID int64 `json:"id"`
		}](t, resp).ID
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			who := clients[c.who]
			if c.action == add {
				apitest.WantStatus(t, apitest.Do(t, who, http.MethodPost, base+"/items", wire.AddListItem{Name: c.name}), c.status)
				return
			}
			if c.action == clearAll {
				if err := store.Exec(t.Context(), env.DB, "reset", `DELETE FROM list_items`); err != nil {
					t.Fatal(err)
				}
			}
			it := put(clients[c.owner], fmt.Sprintf("Item %d", i))
			if c.ticked {
				apitest.WantStatus(t, apitest.Do(t, clients[c.owner], http.MethodPut, item(it)+"/done", nil), http.StatusNoContent)
			}
			var method, path string
			switch c.action {
			case tick:
				method, path = http.MethodPut, item(it)+"/done"
			case untick:
				method, path = http.MethodDelete, item(it)+"/done"
			case remove:
				method, path = http.MethodDelete, item(it)
			default:
				method, path = http.MethodDelete, base+"/done"
			}
			apitest.WantStatus(t, apitest.Do(t, who, method, path, nil), c.status)
		})
	}
}

// The grocery list is one list: the schema refuses a second open one of
// its kind.
func TestThereIsOneGroceryList(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	err := store.Exec(t.Context(), env.DB, "second grocery list",
		`INSERT INTO lists (name, kind, who_adds, uses_note, uses_amount, uses_label, uses_day, uses_person, ticks, is_single, created_at)
		 VALUES ('More', 'meals.groceries', 'anyone', true, true, true, true, false, true, true, now())`)
	if !errors.Is(err, store.ErrConflict) {
		t.Fatalf("a second grocery list: %v, want a conflict", err)
	}
}

// A parent may hide the grocery list through who-sees. A reader who may not
// see it does not find it in GET /lists, cannot read it and cannot write to
// it. The parent still sees every row.
func TestAHiddenGroceryListIsHiddenFromThoseItIsHiddenFrom(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent, wall := env.AsParent(t), env.AsDevice(t)
	list := groceryListID(t, parent)
	milk := added(t, parent, wire.AddListItem{Name: "Milk"})
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/visibility/lists.%d", list),
		wire.VisibilityInput{Audience: "parents"}), http.StatusOK)

	if got := groceryList(t, parent); len(got) != 1 {
		t.Fatalf("the parent sees %+v, want Milk", got)
	}
	lists := apitest.Decode[wire.ListSummaries](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/lists", nil))
	for _, l := range lists.Lists {
		if l.Kind == "meals.groceries" {
			t.Fatalf("the wall finds %+v in GET /lists", l)
		}
	}
	for _, w := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, groceriesPath, nil},
		{http.MethodPost, groceriesPath + "/items", wire.AddListItem{Name: "Bread"}},
		{http.MethodPut, itemPath(milk.ID, "/done"), nil},
		{http.MethodDelete, itemPath(milk.ID, "/done"), nil},
		{http.MethodDelete, itemPath(milk.ID, ""), nil},
		{http.MethodDelete, groceriesPath + "/done", nil},
	} {
		apitest.WantStatus(t, apitest.Do(t, wall, w.method, w.path, w.body), http.StatusNotFound)
	}
}
