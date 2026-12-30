package meals_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// groceriesPath is the grocery list on the platform's routes. The migration
// makes it first, so in a test's own database it is list 1; groceryList
// holds that to the kind.
const groceriesPath = "/api/v1/lists/1"

func addGrocery(t *testing.T, c *apitest.Client, body wire.AddListItem) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, groceriesPath+"/items", body)
}

func groceryList(t *testing.T, c *apitest.Client) []wire.ListItem {
	t.Helper()
	got := apitest.Decode[wire.ListDetail](t, apitest.Do(t, c, http.MethodGet, groceriesPath, nil))
	if got.Kind != "meals.groceries" {
		t.Fatalf("%s is %q, not the grocery list", groceriesPath, got.Kind)
	}
	return got.Items
}

func itemPath(id int64, suffix string) string {
	return groceriesPath + "/items/" + strconv.FormatInt(id, 10) + suffix
}

// val is what a field holds, or "" when it is left out.
func val(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func added(t *testing.T, c *apitest.Client, body wire.AddListItem) wire.ListItem {
	t.Helper()
	return apitest.Decode[wire.ListItem](t, addGrocery(t, c, body))
}

func TestTheListStartsEmptyAndFillsOnlyWhenSomeoneAdds(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	upsert(t, env, stew(nil))
	if got := groceryList(t, wall); got == nil || len(got) != 0 {
		t.Fatalf("list = %v, want an empty list", got)
	}
	apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodGet, groceriesPath, nil), http.StatusUnauthorized)
}

func TestAddingToTheList(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	fi := env.Person(t, "Fi")
	kid := env.AsPerson(t, fi.ID)
	qty := func(s string) *string { return &s }
	cases := []struct {
		name   string
		client *apitest.Client
		body   wire.AddListItem
		status int
		by     bool
	}{
		{"a bare wall adds", wall, wire.AddListItem{Name: "Milk", Amount: qty("1"), Unit: str("gallon"), Label: str("Costco")}, http.StatusCreated, false},
		{"a kid adds", kid, wire.AddListItem{Name: "Bread"}, http.StatusCreated, true},
		{"a name is trimmed", wall, wire.AddListItem{Name: "  Eggs  ", Note: str(" large ")}, http.StatusCreated, false},
		{"a blank name", wall, wire.AddListItem{Name: "   "}, http.StatusUnprocessableEntity, false},
		{"an amount of zero", wall, wire.AddListItem{Name: "Rice", Amount: qty("0")}, http.StatusUnprocessableEntity, false},
		{"an amount that is not a number", wall, wire.AddListItem{Name: "Rice", Amount: qty("lots")}, http.StatusUnprocessableEntity, false},
		{"too many places", wall, wire.AddListItem{Name: "Rice", Amount: qty("1.2345")}, http.StatusUnprocessableEntity, false},
		{"a name that is too long", wall, wire.AddListItem{Name: strings.Repeat("a", 121)}, http.StatusUnprocessableEntity, false},
		{"a bad day", wall, wire.AddListItem{Name: "Rice", Day: qty("soon")}, http.StatusUnprocessableEntity, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := addGrocery(t, c.client, c.body)
			apitest.WantStatus(t, resp, c.status)
			if c.status != http.StatusCreated {
				return
			}
			got := apitest.Decode[wire.ListItem](t, resp)
			if got.ID == 0 || got.IsDone || got.TickedBy != nil || (got.AddedBy != nil) != c.by {
				t.Errorf("item = %+v", got)
			}
			if c.by && *got.AddedBy != fi.ID {
				t.Errorf("addedBy = %d, want %d", *got.AddedBy, fi.ID)
			}
		})
	}
	items := groceryList(t, wall)
	if len(items) != 3 || items[2].Name != "Eggs" || val(items[2].Note) != "large" || items[0].Amount == nil || *items[0].Amount != "1" {
		t.Errorf("list = %+v", items)
	}
}

func TestTheSameNameAndUnitIsOneItem(t *testing.T) {
	t.Parallel()
	qty := func(s string) *string { return &s }
	cases := []struct {
		name      string
		first     wire.AddListItem
		second    wire.AddListItem
		merged    bool
		want      *string
		wantItems int
	}{
		{"both have an amount", wire.AddListItem{Name: "Milk", Unit: str("gal"), Amount: qty("1")}, wire.AddListItem{Name: "Milk", Unit: str("gal"), Amount: qty("0.5")}, true, qty("1.5"), 1},
		{"case and space are ignored", wire.AddListItem{Name: "Milk", Unit: str("Gal"), Amount: qty("1")}, wire.AddListItem{Name: "  milk ", Unit: str(" gal"), Amount: qty("2")}, true, qty("3"), 1},
		{"only the first has an amount", wire.AddListItem{Name: "Milk", Amount: qty("2")}, wire.AddListItem{Name: "Milk"}, true, qty("2"), 1},
		{"only the new one has an amount", wire.AddListItem{Name: "Milk"}, wire.AddListItem{Name: "Milk", Amount: qty("2")}, true, qty("2"), 1},
		{"neither has an amount", wire.AddListItem{Name: "Salt"}, wire.AddListItem{Name: "salt"}, true, nil, 1},
		{"a different unit is a second item", wire.AddListItem{Name: "Milk", Unit: str("gal"), Amount: qty("1")}, wire.AddListItem{Name: "Milk", Unit: str("qt"), Amount: qty("1")}, false, qty("1"), 2},
		{"a different store does not matter", wire.AddListItem{Name: "Milk", Label: str("A"), Amount: qty("1")}, wire.AddListItem{Name: "Milk", Label: str("B"), Amount: qty("1")}, true, qty("2"), 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := moduletest.New(t)
			wall := env.AsDevice(t)
			first := added(t, wall, c.first)
			resp := addGrocery(t, wall, c.second)
			want := http.StatusCreated
			if c.merged {
				want = http.StatusOK
			}
			apitest.WantStatus(t, resp, want)
			got := apitest.Decode[wire.ListItem](t, resp)
			if c.merged && got.ID != first.ID {
				t.Errorf("merged into %d, want %d", got.ID, first.ID)
			}
			if (got.Amount == nil) != (c.want == nil) || (got.Amount != nil && *got.Amount != *c.want) {
				t.Errorf("quantity = %v, want %v", got.Amount, c.want)
			}
			if n := len(groceryList(t, wall)); n != c.wantItems {
				t.Errorf("%d items, want %d", n, c.wantItems)
			}
		})
	}
}

func TestAMergeLeavesTheItemsOtherFieldsAlone(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	one, day := "1", "2027-01-05"
	added(t, wall, wire.AddListItem{Name: "Milk", Amount: &one, Label: str("Costco"), Note: str("whole"), Day: &day})
	got := apitest.Decode[wire.ListItem](t, addGrocery(t, wall, wire.AddListItem{Name: "Milk", Amount: &one, Label: str("Aldi"), Note: str("2%")}))
	if val(got.Label) != "Costco" || val(got.Note) != "whole" || got.Day == nil || *got.Day != day {
		t.Errorf("item = %+v, want the first one's store, note and day", got)
	}
}

func TestTheListHoldsTwoHundredOpenItems(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	if err := store.Exec(t.Context(), env.DB, "fill", `
		INSERT INTO list_items (list_id, name, merges, created_at) SELECT (SELECT id FROM lists WHERE kind = 'meals.groceries'), 'Item ' || n, true, now() FROM generate_series(1, 199) n`); err != nil {
		t.Fatal(err)
	}
	apitest.WantStatus(t, addGrocery(t, wall, wire.AddListItem{Name: "The 200th"}), http.StatusCreated)
	resp := addGrocery(t, wall, wire.AddListItem{Name: "The 201st"})
	if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "The list is full." {
		t.Errorf("sentence = %q", got)
	}
	// An item already on the list still gains its amount.
	two := "2"
	apitest.WantStatus(t, addGrocery(t, wall, wire.AddListItem{Name: "Item 1", Amount: &two}), http.StatusOK)
	// A ticked item does not count.
	items := groceryList(t, wall)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, itemPath(items[0].ID, "/done"), nil), http.StatusNoContent)
	apitest.WantStatus(t, addGrocery(t, wall, wire.AddListItem{Name: "The 201st"}), http.StatusCreated)
}

func TestTickingAndUnticking(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	fi := env.Person(t, "Fi")
	kid := env.AsPerson(t, fi.ID)
	milk := added(t, wall, wire.AddListItem{Name: "Milk"})
	bread := added(t, wall, wire.AddListItem{Name: "Bread"})

	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPut, itemPath(milk.ID, "/done"), nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, itemPath(bread.ID, "/done"), nil), http.StatusNoContent)
	// Ticking again keeps who ticked it first.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, itemPath(milk.ID, "/done"), nil), http.StatusNoContent)
	byName := map[string]wire.ListItem{}
	for _, it := range groceryList(t, wall) {
		byName[it.Name] = it
	}
	if m := byName["Milk"]; !m.IsDone || m.TickedBy == nil || *m.TickedBy != fi.ID {
		t.Errorf("milk = %+v, want ticked by Fi", m)
	}
	if b := byName["Bread"]; !b.IsDone || b.TickedBy != nil {
		t.Errorf("bread = %+v, want ticked by nobody", b)
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, itemPath(milk.ID, "/done"), nil), http.StatusNoContent)
	if m := groceryList(t, wall)[0]; m.Name != "Milk" || m.IsDone || m.TickedBy != nil {
		t.Errorf("milk = %+v, want open and nobody's tick", m)
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, itemPath(99999, "/done"), nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, itemPath(99999, "/done"), nil), http.StatusNotFound)
}

func TestUntickingIntoAnOpenItemIsRefused(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	first := added(t, wall, wire.AddListItem{Name: "Milk", Unit: str("gal")})
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, itemPath(first.ID, "/done"), nil), http.StatusNoContent)
	added(t, wall, wire.AddListItem{Name: "milk", Unit: str("Gal")})
	resp := apitest.Do(t, wall, http.MethodDelete, itemPath(first.ID, "/done"), nil)
	if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "That is already on the list." {
		t.Errorf("sentence = %q", got)
	}
	items := groceryList(t, wall)
	if len(items) != 2 || items[1].ID != first.ID || !items[1].IsDone {
		t.Errorf("list = %+v, want the open one then the ticked one, still ticked", items)
	}
}

func TestTheListIsOpenItemsInOrderThenTickedNewestFirst(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	ids := make([]int64, 0, 5)
	for _, n := range []string{"A", "B", "C", "D", "E"} {
		ids = append(ids, added(t, wall, wire.AddListItem{Name: n}).ID)
		env.Clock.Advance(time.Minute)
	}
	for _, i := range []int{3, 0, 2} { // D, then A, then C
		apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, itemPath(ids[i], "/done"), nil), http.StatusNoContent)
		env.Clock.Advance(time.Minute)
	}
	list := groceryList(t, wall)
	names := make([]string, 0, len(list))
	for _, it := range list {
		names = append(names, it.Name)
	}
	if want := []string{"B", "E", "C", "A", "D"}; !slices.Equal(names, want) {
		t.Errorf("order = %v, want %v", names, want)
	}
}

func TestATickedItemGoesAfterFourteenDays(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	milk := added(t, wall, wire.AddListItem{Name: "Milk"})
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, itemPath(milk.ID, "/done"), nil), http.StatusNoContent)
	env.Clock.Advance(13*24*time.Hour + 23*time.Hour)
	if got := groceryList(t, wall); len(got) != 1 {
		t.Fatalf("list = %+v, want the ticked item still sent", got)
	}
	env.Clock.Advance(2 * time.Hour)
	if got := groceryList(t, wall); len(got) != 0 {
		t.Fatalf("list = %+v, want the old ticked item not sent", got)
	}
	if n := count(t, env, "list_items"); n != 1 {
		t.Fatalf("%d rows, want it kept until someone adds", n)
	}
	added(t, wall, wire.AddListItem{Name: "Bread"})
	if n := count(t, env, "list_items"); n != 1 {
		t.Errorf("%d rows after an add, want the old ticked item removed", n)
	}
}

func TestRemovingOneItem(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	const pin = "73918264"
	if err := env.Auth.SetPIN(t.Context(), env.Person(t, "Alex").ID, pin); err != nil {
		t.Fatal(err)
	}
	fi, wren := env.Person(t, "Fi"), env.Person(t, "Wren")
	wall := env.AsDevice(t)
	fiKid, wrenKid := env.AsPerson(t, fi.ID), env.AsPerson(t, wren.ID)
	cases := []struct {
		name   string
		client func() *apitest.Client
		owner  *apitest.Client // who adds the item
		ticked bool
		status int
		kind   string
	}{
		{"a kid removes their own open item", func() *apitest.Client { return fiKid }, fiKid, false, http.StatusNoContent, ""},
		{"a kid cannot remove another kid's", func() *apitest.Client { return wrenKid }, fiKid, false, http.StatusForbidden, ""},
		{"a kid cannot remove their own ticked item", func() *apitest.Client { return fiKid }, fiKid, true, http.StatusForbidden, ""},
		{"a bare wall cannot remove one", func() *apitest.Client { return env.AsDevice(t) }, wall, false, http.StatusForbidden, "parent_needed"},
		{"a bare wall cannot remove a kid's", func() *apitest.Client { return env.AsDevice(t) }, fiKid, false, http.StatusForbidden, "parent_needed"},
		{"a wrong PIN", func() *apitest.Client { return env.AsDevice(t).With("X-Parent-Pin", "64829137") }, wall, false, http.StatusUnauthorized, ""},
		{"a parent's PIN at a bare wall", func() *apitest.Client { return env.AsDevice(t).With("X-Parent-Pin", pin) }, wall, false, http.StatusNoContent, ""},
		{"a parent signed in", func() *apitest.Client { return env.AsParent(t) }, fiKid, false, http.StatusNoContent, ""},
		{"a parent removes a ticked item", func() *apitest.Client { return env.AsParent(t) }, wall, true, http.StatusNoContent, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			item := added(t, c.owner, wire.AddListItem{Name: "Milk " + c.name})
			if c.ticked {
				apitest.WantStatus(t, apitest.Do(t, c.owner, http.MethodPut, itemPath(item.ID, "/done"), nil), http.StatusNoContent)
			}
			resp := apitest.Do(t, c.client(), http.MethodDelete, itemPath(item.ID, ""), nil)
			apitest.WantStatus(t, resp, c.status)
			if c.kind != "" {
				if p := apitest.Decode[struct {
					Type string `json:"type"`
				}](t, resp); p.Type != c.kind {
					t.Errorf("type %q, want %q", p.Type, c.kind)
				}
			}
			gone := true
			for _, it := range groceryList(t, wall) {
				gone = gone && it.ID != item.ID
			}
			if gone != (c.status == http.StatusNoContent) {
				t.Errorf("gone = %v after status %d", gone, c.status)
			}
		})
	}
	t.Run("a missing item", func(t *testing.T) {
		apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodDelete, itemPath(99999, ""), nil), http.StatusNotFound)
	})
}

func TestCanRemoveIsTheReadersOwn(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	fiKid, wrenKid := env.AsPerson(t, env.Person(t, "Fi").ID), env.AsPerson(t, env.Person(t, "Wren").ID)
	added(t, fiKid, wire.AddListItem{Name: "Milk"})
	for _, c := range []struct {
		name   string
		client *apitest.Client
		want   bool
	}{
		{"the kid who added it", fiKid, true},
		{"another kid", wrenKid, false},
		{"a bare wall", env.AsDevice(t), false},
		{"a parent", env.AsParent(t), true},
	} {
		if got := groceryList(t, c.client)[0].CanRemove; got != c.want {
			t.Errorf("%s: canRemove = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestClearingTheTickedItemsIsForParents(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	const pin = "73918264"
	if err := env.Auth.SetPIN(t.Context(), env.Person(t, "Alex").ID, pin); err != nil {
		t.Fatal(err)
	}
	wall := env.AsDevice(t)
	cases := []struct {
		name   string
		client func() *apitest.Client
		status int
		kind   string
		left   int
	}{
		{"a kid", func() *apitest.Client { return env.AsPerson(t, env.Person(t, "Fi").ID) }, http.StatusForbidden, "", 2},
		{"a bare wall", func() *apitest.Client { return env.AsDevice(t) }, http.StatusForbidden, "parent_needed", 2},
		{"a parent's PIN", func() *apitest.Client { return env.AsDevice(t).With("X-Parent-Pin", pin) }, http.StatusOK, "", 1},
		{"a parent", func() *apitest.Client { return env.AsParent(t) }, http.StatusOK, "", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := store.Exec(t.Context(), env.DB, "reset", `DELETE FROM list_items`); err != nil {
				t.Fatal(err)
			}
			a := added(t, wall, wire.AddListItem{Name: "A"})
			added(t, wall, wire.AddListItem{Name: "B"})
			apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, itemPath(a.ID, "/done"), nil), http.StatusNoContent)
			resp := apitest.Do(t, c.client(), http.MethodDelete, groceriesPath+"/done", nil)
			apitest.WantStatus(t, resp, c.status)
			if c.kind != "" {
				if p := apitest.Decode[struct {
					Type string `json:"type"`
				}](t, resp); p.Type != c.kind {
					t.Errorf("type %q, want %q", p.Type, c.kind)
				}
			}
			items := groceryList(t, wall)
			if len(items) != c.left || (c.left == 1 && items[0].Name != "B") {
				t.Errorf("list = %+v, want %d left", items, c.left)
			}
		})
	}
}

func TestGroceryWritesTellMealsAndToday(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall, parent := env.AsDevice(t), env.AsParent(t)
	published := env.Published(t)
	item := added(t, wall, wire.AddListItem{Name: "Milk"})
	apitest.Do(t, wall, http.MethodPut, itemPath(item.ID, "/done"), nil)
	apitest.Do(t, wall, http.MethodDelete, itemPath(item.ID, "/done"), nil)
	apitest.Do(t, parent, http.MethodDelete, itemPath(item.ID, ""), nil)
	apitest.Do(t, parent, http.MethodDelete, groceriesPath+"/done", nil)
	// The kind's Topics add today: Today's tile shows what is still to buy.
	want := []string{
		"lists.item.added: lists,lists.1,meals,today",
		"lists.item.ticked: lists,lists.1,meals,today",
		"lists.item.unticked: lists,lists.1,meals,today",
		"lists.item.removed: lists,lists.1,meals,today",
		"lists.cleared: lists,lists.1,meals,today",
	}
	if got := published(); !slices.Equal(got, want) {
		t.Errorf("published %v, want %v", got, want)
	}
}

// A tick on the grocery list reaches today only for those who may see the
// list: hidden to the parents, its event goes to the parents alone.
func TestATickReachesTodayForTheListsAudience(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall, parent := env.AsDevice(t), env.AsParent(t)
	item := added(t, wall, wire.AddListItem{Name: "Milk"})
	cases := []struct {
		name     string
		audience string
		parents  bool
	}{
		{"open to everyone", "", false},
		{"hidden to the parents", "parents", true},
	}
	for _, c := range cases {
		if c.audience != "" {
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/lists.1",
				wire.VisibilityInput{Audience: c.audience}), http.StatusOK)
		}
		ch, cancel := env.Bus.Subscribe()
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, itemPath(item.ID, "/done"), nil), http.StatusNoContent)
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, itemPath(item.ID, "/done"), nil), http.StatusNoContent)
		var got []events.Event
		for len(got) < 2 {
			select {
			case e := <-ch:
				got = append(got, e)
			default:
				t.Fatalf("%s: %d events, want 2", c.name, len(got))
			}
		}
		cancel()
		e := got[0]
		if e.Type != "lists.item.ticked" || !slices.Contains(e.Topics, "today") || e.Parents != c.parents || len(e.People) != 0 {
			t.Errorf("%s: event %+v, want a tick on today to parents=%v", c.name, e, c.parents)
		}
	}
}

func TestADayShowsWhatIsStillToBuyForIt(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent, wall := env.AsParent(t), env.AsDevice(t)
	today := todayOf(t, env)
	day, other := today.AddDays(1), today.AddDays(2)
	putDay(t, parent, day, wire.SetMealPlanDay{Title: str("Soup")})
	ds, os := day.String(), other.String()
	first := added(t, wall, wire.AddListItem{Name: "Leeks", Day: &ds})
	env.Clock.Advance(time.Minute)
	added(t, wall, wire.AddListItem{Name: "Stock", Day: &ds})
	added(t, wall, wire.AddListItem{Name: "Wine", Day: &os})
	added(t, wall, wire.AddListItem{Name: "Milk"})

	got := readDays(t, wall, today, other)
	if b := got[1].ToBuy; b.Count != 2 || b.FirstName != "Leeks" {
		t.Errorf("planned day toBuy = %+v, want 2 and Leeks", b)
	}
	if b := got[2].ToBuy; b.Count != 1 || b.FirstName != "Wine" || got[2].Planned {
		t.Errorf("open day toBuy = %+v (planned %v), want 1 and Wine", b, got[2].Planned)
	}
	if b := got[0].ToBuy; b.Count != 0 || b.FirstName != "" {
		t.Errorf("today toBuy = %+v, want none", b)
	}
	// A ticked item is not counted, and the first moves on.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, itemPath(first.ID, "/done"), nil), http.StatusNoContent)
	if b := readDays(t, wall, day, day)[0].ToBuy; b.Count != 1 || b.FirstName != "Stock" {
		t.Errorf("toBuy = %+v, want 1 and Stock", b)
	}
	// The answer to planning the day carries it too.
	if b := apitest.Decode[wire.MealPlanDay](t, putDay(t, parent, day, wire.SetMealPlanDay{Title: str("Stew")})).ToBuy; b.Count != 1 {
		t.Errorf("set day toBuy = %+v", b)
	}
}

func TestAnArchivedRecipeLeavesTheItem(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	recipe := upsert(t, env, stew(nil))
	if err := store.Exec(t.Context(), env.DB, "an item from the recipe", `
		INSERT INTO list_items (list_id, name, ref, merges, created_at) VALUES ((SELECT id FROM lists WHERE kind = 'meals.groceries'), 'Beef', $1::bigint::text, true, now())`, recipe); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct{ name, sql string }{
		{"archived", `UPDATE meal_recipes SET archived_at = now()`},
		{"deleted", `DELETE FROM meal_recipes`},
	} {
		if err := store.Exec(t.Context(), env.DB, step.name, step.sql); err != nil {
			t.Fatal(err)
		}
		items := groceryList(t, wall)
		if len(items) != 1 || items[0].Name != "Beef" {
			t.Fatalf("%s: list = %+v, want the item kept", step.name, items)
		}
	}
}

// raceAdds posts the bodies at once, held at a gate until every request is
// ready, and returns the answers' statuses and problem sentences.
func raceAdds(t *testing.T, c *apitest.Client, bodies []wire.AddListItem) (statuses []int, sentences []string) {
	t.Helper()
	gate := make(chan struct{})
	var wg, ready sync.WaitGroup
	var mu sync.Mutex
	for _, b := range bodies {
		wg.Add(1)
		ready.Add(1)
		go func() {
			defer wg.Done()
			ready.Done()
			<-gate
			resp := addGrocery(t, c, b)
			defer resp.Body.Close()
			var problem struct {
				Detail string `json:"detail"`
			}
			if resp.StatusCode >= 400 {
				_ = json.NewDecoder(resp.Body).Decode(&problem)
			}
			mu.Lock()
			statuses = append(statuses, resp.StatusCode)
			sentences = append(sentences, problem.Detail)
			mu.Unlock()
		}()
	}
	ready.Wait()
	close(gate)
	wg.Wait()
	return statuses, sentences
}

func TestParallelAddsOfOneThingAreOneItemWithTheSum(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	const n = 12
	one := "1"
	bodies := make([]wire.AddListItem, n)
	for i := range bodies {
		bodies[i] = wire.AddListItem{Name: "Milk", Unit: str("l"), Amount: &one}
	}
	statuses, _ := raceAdds(t, wall, bodies)
	created := 0
	for _, s := range statuses {
		switch s {
		case http.StatusCreated:
			created++
		case http.StatusOK:
		default:
			t.Errorf("status = %d, want 200 or 201", s)
		}
	}
	if created != 1 {
		t.Errorf("%d adds created the item, want 1", created)
	}
	items := groceryList(t, wall)
	if len(items) != 1 || items[0].Amount == nil || *items[0].Amount != "12" {
		t.Errorf("list = %+v, want one Milk of 12", items)
	}
}

func TestParallelAddsPastTheCapStopAtTwoHundred(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	if err := store.Exec(t.Context(), env.DB, "fill", `
		INSERT INTO list_items (list_id, name, merges, created_at) SELECT (SELECT id FROM lists WHERE kind = 'meals.groceries'), 'Item ' || n, true, now() FROM generate_series(1, 199) n`); err != nil {
		t.Fatal(err)
	}
	const n = 10
	bodies := make([]wire.AddListItem, n)
	for i := range bodies {
		bodies[i] = wire.AddListItem{Name: "New " + strconv.Itoa(i)}
	}
	statuses, sentences := raceAdds(t, wall, bodies)
	created := 0
	for i, s := range statuses {
		switch s {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			if sentences[i] != "The list is full." {
				t.Errorf("sentence = %q", sentences[i])
			}
		default:
			t.Errorf("status = %d, want 201 or 409", s)
		}
	}
	if created != 1 {
		t.Errorf("%d adds got in, want 1", created)
	}
	if got := len(groceryList(t, wall)); got != 200 {
		t.Errorf("list holds %d, want 200", got)
	}
}

func TestUntickingIntoAFullListIsRefused(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	milk := added(t, wall, wire.AddListItem{Name: "Milk"})
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, itemPath(milk.ID, "/done"), nil), http.StatusNoContent)
	if err := store.Exec(t.Context(), env.DB, "fill", `
		INSERT INTO list_items (list_id, name, merges, created_at) SELECT (SELECT id FROM lists WHERE kind = 'meals.groceries'), 'Item ' || n, true, now() FROM generate_series(1, 200) n`); err != nil {
		t.Fatal(err)
	}
	resp := apitest.Do(t, wall, http.MethodDelete, itemPath(milk.ID, "/done"), nil)
	if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "The list is full." {
		t.Errorf("sentence = %q", got)
	}
	// An item that is already open is not refused.
	open := groceryList(t, wall)[0]
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, itemPath(open.ID, "/done"), nil), http.StatusNoContent)
}
