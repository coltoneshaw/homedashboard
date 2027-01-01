package projects_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func listsPath(id int64) string { return fmt.Sprintf("/api/v1/projects/%d/lists", id) }

func projectListPath(id, listID int64) string {
	return fmt.Sprintf("/api/v1/projects/%d/lists/%d", id, listID)
}

// addList adds a list to a project as a parent and wants it made.
func (w *world) addList(t *testing.T, id int64, name string) wire.ProjectList {
	t.Helper()
	resp := apitest.Do(t, w.parent, http.MethodPost, listsPath(id), wire.ProjectListNew{Name: name})
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.ProjectList](t, resp)
}

// project is the project as a parent reads it now.
func (w *world) project(t *testing.T, id int64) wire.Project {
	t.Helper()
	for _, p := range get[wire.Projects](t, w.parent, "/api/v1/projects").Projects {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("project %d not listed", id)
	return wire.Project{}
}

func listNames(p wire.Project) []string {
	out := make([]string, len(p.Lists))
	for i, l := range p.Lists {
		out[i] = l.Name
	}
	return out
}

// A project starts with its tasks list; more lists follow it in the order
// added, and the project sends them all.
func TestAProjectsLists(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "moving", "Away", "2027-03-10", true)
	if len(p.Lists) != 1 || !p.Lists[0].IsTasks || p.Lists[0].Name != "Away" {
		t.Fatalf("made with %+v", p.Lists)
	}
	wish := w.addList(t, p.ID, "  Wish list ")
	if wish.Name != "Wish list" || wish.IsTasks {
		t.Errorf("added %+v", wish)
	}
	w.addList(t, p.ID, "Packing")
	got := w.project(t, p.ID)
	if want := []string{"Away", "Wish list", "Packing"}; !slices.Equal(listNames(got), want) {
		t.Errorf("lists %q, want %q", listNames(got), want)
	}
	detail := get[wire.ListDetail](t, w.kid, listPath(wish.ListID))
	if detail.Name != "Wish list" {
		t.Errorf("the kid reads %q", detail.Name)
	}
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodPost, listPath(wish.ListID)+"/items",
		wire.AddListItem{Name: "Kite"}), http.StatusCreated)
}

// The three list routes are a parent's; a kid and the wall are refused,
// and a project the reader may not see answers as not there.
func TestAProjectsListsWhoMay(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "moving", "Away", "2027-03-10", true)
	hidden := w.make(t, "moving", "Secret", "2027-03-10", false)
	extra := w.addList(t, p.ID, "Wish list")
	cases := []struct {
		name, who, method, path string
		body                    any
		want                    int
	}{
		{"kid adds", "kid", http.MethodPost, listsPath(p.ID), wire.ProjectListNew{Name: "Mine"}, http.StatusForbidden},
		{"wall adds", "wall", http.MethodPost, listsPath(p.ID), wire.ProjectListNew{Name: "Mine"}, http.StatusForbidden},
		{"kid renames", "kid", http.MethodPatch, projectListPath(p.ID, extra.ListID), wire.ProjectListChange{Name: "Mine"}, http.StatusForbidden},
		{"wall puts away", "wall", http.MethodDelete, projectListPath(p.ID, extra.ListID), nil, http.StatusForbidden},
		{"kid brings back", "kid", http.MethodPost, backPath(p.ID, extra.ListID), nil, http.StatusForbidden},
		{"wall brings back", "wall", http.MethodPost, backPath(p.ID, extra.ListID), nil, http.StatusForbidden},
		{"back on another project", "parent", http.MethodPost, backPath(hidden.ID, extra.ListID), nil, http.StatusNotFound},
		{"no project", "parent", http.MethodPost, listsPath(p.ID + 100), wire.ProjectListNew{Name: "Mine"}, http.StatusNotFound},
		{"another project's list", "parent", http.MethodPatch, projectListPath(hidden.ID, extra.ListID), wire.ProjectListChange{Name: "Mine"}, http.StatusNotFound},
		{"a list not there", "parent", http.MethodDelete, projectListPath(p.ID, extra.ListID+100), nil, http.StatusNotFound},
		{"a blank name", "parent", http.MethodPost, listsPath(p.ID), wire.ProjectListNew{Name: "   "}, http.StatusUnprocessableEntity},
		{"a long name", "parent", http.MethodPost, listsPath(p.ID), wire.ProjectListNew{Name: string(make([]byte, 61))}, http.StatusUnprocessableEntity},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			apitest.WantStatus(t, apitest.Do(t, w.client(c.who), c.method, c.path, c.body), c.want)
		})
	}
	if got := listNames(w.project(t, p.ID)); !slices.Equal(got, []string{"Away", "Wish list"}) {
		t.Errorf("lists %q after the refusals", got)
	}
}

// What a project's lists refuse: a seventh, a second of one name (case and
// outer space aside), putting the tasks list away, and any change to an
// over project.
func TestAProjectsListsRefuse(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "moving", "Away", "2027-03-10", true)
	wish := w.addList(t, p.ID, "Wish list")
	other := w.addList(t, p.ID, "Packing")
	cases := []struct {
		name, method, path string
		body               any
	}{
		{"a second name on add", http.MethodPost, listsPath(p.ID), wire.ProjectListNew{Name: " WISH LIST"}},
		{"the tasks list's name", http.MethodPost, listsPath(p.ID), wire.ProjectListNew{Name: "away"}},
		{"a second name on rename", http.MethodPatch, projectListPath(p.ID, other.ListID), wire.ProjectListChange{Name: "wish list "}},
		{"the tasks list", http.MethodDelete, projectListPath(p.ID, p.Lists[0].ListID), nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, w.parent, c.method, c.path, c.body), http.StatusConflict)
		})
	}
	resp := apitest.Do(t, w.parent, http.MethodPatch, projectListPath(p.ID, wish.ListID), wire.ProjectListChange{Name: "Wish List"})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.ProjectList](t, resp); got.Name != "Wish List" || got.ListID != wish.ListID {
		t.Errorf("renamed to %+v", got)
	}
	for i := range 3 {
		w.addList(t, p.ID, fmt.Sprintf("More %d", i))
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, listsPath(p.ID), wire.ProjectListNew{Name: "Seventh"}), http.StatusConflict)

	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, statePath(p.ID), wire.ProjectState{State: "over"}), http.StatusOK)
	over := []struct {
		name, method, path string
		body               any
	}{
		{"add", http.MethodPost, listsPath(p.ID), wire.ProjectListNew{Name: "Late"}},
		{"rename", http.MethodPatch, projectListPath(p.ID, wish.ListID), wire.ProjectListChange{Name: "Late"}},
		{"put away", http.MethodDelete, projectListPath(p.ID, wish.ListID), nil},
	}
	for _, c := range over {
		t.Run("over "+c.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, w.parent, c.method, c.path, c.body), http.StatusConflict)
		})
	}
	if got := w.project(t, p.ID); len(got.Lists) != 6 {
		t.Errorf("an over project sends %d lists", len(got.Lists))
	}
}

// putAwayCap is how many put-away lists a project keeps.
const putAwayCap = 20

func backPath(id, listID int64) string { return projectListPath(id, listID) + "/back" }

func awayNames(p wire.Project) []string {
	out := make([]string, 0, len(p.PutAwayLists))
	for _, l := range p.PutAwayLists {
		out = append(out, l.Name)
	}
	return out
}

// Putting a list away archives it with its rows and keeps it on the
// project for a parent to bring back; its name is free meanwhile. A kid and
// the wall never hear of it, and its rows leave Today until it is back, at
// the end of the order.
func TestPuttingAListAwayAndBack(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "moving", "Away", "2027-03-10", true)
	wish := w.addList(t, p.ID, "Wish list")
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, listPath(wish.ListID)+"/items",
		wire.AddListItem{Name: "Kite", PersonID: &w.kidID}), http.StatusCreated)
	onToday := func() bool {
		for _, td := range listTodos(t, w.kid) {
			if td.Title == "Kite" {
				return true
			}
		}
		return false
	}
	if !onToday() {
		t.Fatal("the row is not on the kid's Today")
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, projectListPath(p.ID, wish.ListID), nil), http.StatusNoContent)

	got := w.project(t, p.ID)
	if !slices.Equal(listNames(got), []string{"Away"}) || !slices.Equal(awayNames(got), []string{"Wish list"}) ||
		got.PutAwayLists[0].ListID != wish.ListID {
		t.Errorf("lists %q, put away %+v", listNames(got), got.PutAwayLists)
	}
	for _, who := range []string{"kid", "wall"} {
		for _, q := range get[wire.Projects](t, w.client(who), "/api/v1/projects").Projects {
			if q.ID == p.ID && q.PutAwayLists != nil {
				t.Errorf("the %s hears of put-away lists %+v", who, q.PutAwayLists)
			}
		}
	}
	for _, l := range get[wire.ListSummaries](t, w.parent, "/api/v1/lists").Lists {
		if l.ID == wish.ListID {
			t.Errorf("the put away list is still listed")
		}
	}
	if onToday() {
		t.Error("a put-away list's row is on Today")
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, projectListPath(p.ID, wish.ListID), nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, backPath(p.ID, p.Lists[0].ListID), nil), http.StatusNotFound)

	again := w.addList(t, p.ID, "wish list")
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, backPath(p.ID, wish.ListID), nil), http.StatusConflict)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, projectListPath(p.ID, again.ListID),
		wire.ProjectListChange{Name: "Packing"}), http.StatusOK)
	w.addList(t, p.ID, "Later")

	resp := apitest.Do(t, w.parent, http.MethodPost, backPath(p.ID, wish.ListID), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if back := apitest.Decode[wire.ProjectList](t, resp); back.ListID != wish.ListID || back.Name != "Wish list" || back.IsTasks {
		t.Errorf("brought back %+v", back)
	}
	got = w.project(t, p.ID)
	if want := []string{"Away", "Packing", "Later", "Wish list"}; !slices.Equal(listNames(got), want) || got.PutAwayLists != nil {
		t.Errorf("lists %q, put away %+v", listNames(got), got.PutAwayLists)
	}
	if _, ok := rowDays(t, w, wish.ListID)["Kite"]; !ok || !onToday() {
		t.Error("the row did not come back")
	}
}

// Bringing back refuses a seventh list in use and an over project; putting
// away refuses a 21st put-away list rather than drop one.
func TestPutAwayListsRefuse(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "moving", "Away", "2027-03-10", true)
	for i := range putAwayCap {
		l := w.addList(t, p.ID, fmt.Sprintf("Old %d", i))
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, projectListPath(p.ID, l.ListID), nil), http.StatusNoContent)
	}
	last := w.addList(t, p.ID, "One more")
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, projectListPath(p.ID, last.ListID), nil), http.StatusConflict)
	if got := w.project(t, p.ID); len(got.PutAwayLists) != putAwayCap || got.PutAwayLists[0].Name != "Old 0" {
		t.Fatalf("put away %d, first %+v", len(got.PutAwayLists), got.PutAwayLists[0])
	}
	old := w.project(t, p.ID).PutAwayLists[0].ListID
	for i := range 4 {
		w.addList(t, p.ID, fmt.Sprintf("More %d", i))
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, backPath(p.ID, old), nil), http.StatusConflict)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, projectListPath(p.ID, last.ListID), nil), http.StatusConflict)

	q := w.make(t, "moving", "Beach", "2027-03-10", true)
	gone := w.addList(t, q.ID, "Wish list")
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, projectListPath(q.ID, gone.ListID), nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, statePath(q.ID), wire.ProjectState{State: "over"}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, backPath(q.ID, gone.ListID), nil), http.StatusConflict)
}

// A put-away list stays put away when its project is over and going again,
// and a moved day leaves its rows where they were.
func TestAPutAwayListStaysPutAway(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "moving", "Away", "2027-03-10", true)
	wish := w.addList(t, p.ID, "Wish list")
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, listPath(wish.ListID)+"/items",
		wire.AddListItem{Name: "Kite", Day: new("2027-03-08")}), http.StatusCreated)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, projectListPath(p.ID, wish.ListID), nil), http.StatusNoContent)
	for _, state := range []string{"over", "going"} {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, statePath(p.ID), wire.ProjectState{State: state}), http.StatusOK)
	}
	tasks := len(rowDays(t, w, p.Lists[0].ListID))
	if moved := w.change(t, p.ID, wire.ProjectChange{Day: new("2027-03-12")}); moved.RowsMoved != tasks {
		t.Errorf("moved %d rows, want %d", moved.RowsMoved, tasks)
	}
	got := w.project(t, p.ID)
	if !slices.Equal(listNames(got), []string{"Away"}) || !slices.Equal(awayNames(got), []string{"Wish list"}) {
		t.Errorf("lists %q, put away %q", listNames(got), awayNames(got))
	}
	for _, l := range get[wire.ListSummaries](t, w.parent, "/api/v1/lists").Lists {
		if l.ID == wish.ListID {
			t.Error("going again brought back a put-away list")
		}
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, backPath(p.ID, wish.ListID), nil), http.StatusOK)
	if got := rowDays(t, w, wish.ListID)["Kite"]; got != "2027-03-08" {
		t.Errorf("the put-away row moved to %q", got)
	}
}

// Over and going again, and a moved day, act on every list; a rename
// renames the tasks list only, and leaves it when the new name is another
// list's.
func TestEveryListFollowsTheProject(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "moving", "Away", "2027-03-10", true)
	wish := w.addList(t, p.ID, "Wish list")
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, listPath(wish.ListID)+"/items",
		wire.AddListItem{Name: "Kite", Day: new("2027-03-08")}), http.StatusCreated)
	tasks := len(rowDays(t, w, p.Lists[0].ListID))

	moved := w.change(t, p.ID, wire.ProjectChange{Day: new("2027-03-12")})
	if moved.RowsMoved != tasks+1 {
		t.Errorf("moved %d rows, want %d", moved.RowsMoved, tasks+1)
	}
	if got := rowDays(t, w, wish.ListID)["Kite"]; got != "2027-03-10" {
		t.Errorf("the extra list's row is on %q", got)
	}

	w.change(t, p.ID, wire.ProjectChange{Name: new("Beach")})
	if got := listNames(w.project(t, p.ID)); !slices.Equal(got, []string{"Beach", "Wish list"}) {
		t.Errorf("lists %q after a rename", got)
	}
	w.change(t, p.ID, wire.ProjectChange{Name: new("Wish List")})
	if got := listNames(w.project(t, p.ID)); !slices.Equal(got, []string{"Beach", "Wish list"}) {
		t.Errorf("lists %q after a colliding rename", got)
	}

	listed := func() bool {
		for _, l := range get[wire.ListSummaries](t, w.parent, "/api/v1/lists").Lists {
			if l.ID == wish.ListID {
				return true
			}
		}
		return false
	}
	for _, s := range []struct {
		state string
		shown bool
	}{{"over", false}, {"going", true}} {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, statePath(p.ID), wire.ProjectState{State: s.state}), http.StatusOK)
		if listed() != s.shown {
			t.Errorf("%s: the extra list listed %v", s.state, !s.shown)
		}
	}
	if got := rowDays(t, w, wish.ListID); len(got) != 1 {
		t.Errorf("the extra list came back with %v", got)
	}
}

// Saving as a template keeps every list in use with its rows and leaves
// out a put-away list and its tile; prices are not kept, and a tile on an
// extra list comes back pointing at that list.
func TestSavingKeepsTheListsInUse(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "hosting", "Party", "2027-03-10", true)
	resp := apitest.Do(t, w.parent, http.MethodPost, listsPath(p.ID), wire.ProjectListNew{Name: "Shop", UsesPrice: true})
	apitest.WantStatus(t, resp, http.StatusCreated)
	shop := apitest.Decode[wire.ProjectList](t, resp)
	gone := w.addList(t, p.ID, "Old ideas")
	price := int64(250)
	for _, add := range []struct {
		list  int64
		name  string
		price *int64
	}{{shop.ListID, "Cake", &price}, {gone.ListID, "Kite", nil}} {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, listPath(add.list)+"/items",
			wire.AddListItem{Name: add.name, PriceCents: add.price}), http.StatusCreated)
	}
	w.arrange(t, p)
	board := get[wire.Board](t, w.parent, "/api/v1/boards/"+p.BoardKey)
	items := board.Items
	for _, l := range []int64{shop.ListID, gone.ListID} {
		settings, err := json.Marshal(map[string]any{"listId": l})
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, wire.BoardItem{ID: fmt.Sprintf("lists.%d", l), Widget: "lists.list", Size: "2x2", Settings: settings})
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/boards/"+p.BoardKey, wire.BoardInput{Items: items}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, projectListPath(p.ID, gone.ListID), nil), http.StatusNoContent)

	saved := w.save(t, p, "Party again")
	d := get[wire.ProjectTemplateDetail](t, w.parent, templatePath(saved.ID))
	if saved.Lists != 2 || len(d.Lists) != 2 || !d.Lists[0].IsTasks || d.Lists[0].Name != nil {
		t.Fatalf("saved lists %+v", d.Lists)
	}
	if l := d.Lists[1]; l.Name == nil || *l.Name != "Shop" || !l.UsesPrice || len(l.Rows) != 1 || l.Rows[0].Name != "Cake" {
		t.Errorf("the shop list %+v", l)
	}
	if len(d.Lists[0].Rows) != len(rowDays(t, w, p.Lists[0].ListID)) {
		t.Errorf("saved %d tasks", len(d.Lists[0].Rows))
	}
	var at []int
	for _, tile := range d.Tiles {
		if tile.Widget == "lists.list" && tile.ListAt != nil {
			at = append(at, *tile.ListAt)
		}
	}
	if !slices.Equal(at, []int{0, 1}) {
		t.Errorf("list tiles at %v, want [0 1]", at)
	}
}

// An extra list may have a price column and totals; the tasks list has none.
func TestAProjectsListWithAPrice(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "moving", "Party", "2027-03-10", true)
	resp := apitest.Do(t, w.parent, http.MethodPost, listsPath(p.ID), wire.ProjectListNew{Name: "Shop", UsesPrice: true})
	apitest.WantStatus(t, resp, http.StatusCreated)
	shop := apitest.Decode[wire.ProjectList](t, resp)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, listPath(shop.ListID)+"/items",
		wire.AddListItem{Name: "Cake", PriceCents: new(int64(2500))}), http.StatusCreated)
	tests := []struct {
		name   string
		id     int64
		priced bool
		totals *wire.ListTotals
	}{
		{"the extra list", shop.ListID, true, &wire.ListTotals{OpenCents: 2500}},
		{"the tasks list", p.Lists[0].ListID, false, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := get[wire.ListDetail](t, w.parent, listPath(tc.id))
			if slices.Contains(got.Fields, "price") != tc.priced {
				t.Errorf("fields %q", got.Fields)
			}
			if (got.Totals == nil) != (tc.totals == nil) || got.Totals != nil && *got.Totals != *tc.totals {
				t.Errorf("totals %+v, want %+v", got.Totals, tc.totals)
			}
		})
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, listPath(p.Lists[0].ListID)+"/items",
		wire.AddListItem{Name: "Glue", PriceCents: new(int64(100))}), http.StatusUnprocessableEntity)
}

// An extra list of a parents-only project is no kid's: its page answers 404
// and a row given to the kid is not on their Today.
func TestAParentsOnlyProjectsExtraList(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "moving", "Gift", "2027-03-10", false)
	wish := w.addList(t, p.ID, "Wish list")
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, listPath(wish.ListID)+"/items",
		wire.AddListItem{Name: "Kite", PersonID: &w.kidID}), http.StatusCreated)
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodGet, listPath(wish.ListID), nil), http.StatusNotFound)
	for _, td := range listTodos(t, w.kid) {
		if td.Title == "Kite" {
			t.Fatal("the row is on the kid's Today")
		}
	}
}
