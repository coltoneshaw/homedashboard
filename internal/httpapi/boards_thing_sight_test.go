package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// thingWorld is a kid's page a parent filled with tiles that name things:
// goals, lists, a parent's training and a followed number, some the kid may
// see and some not.
type thingWorld struct {
	ts           *testServer
	key          string
	parent, kid  *apitest.Client
	wrenID       int64
	open, hidden []string
}

// thingTile is a tile with settings.
func thingTile(id, widget, settings string) wire.BoardItem {
	it := tile(id, widget)
	it.Settings = json.RawMessage(settings)
	return it
}

// makeGoal makes a household goal as a parent and answers its series.
func makeGoal(t *testing.T, c *apitest.Client, title string) int64 {
	t.Helper()
	container := apitest.Decode[wire.GoalContainer](t,
		apitest.Do(t, c, http.MethodPost, "/api/v1/goal-containers", wire.GoalContainerInput{Name: title}))
	target := int64(3000)
	resp := apitest.Do(t, c, http.MethodPost, "/api/v1/goals", wire.GoalNew{
		ContainerID: container.ID, Title: title, TypeKey: "habit", Frame: "repeating", Period: "week",
		Rhythm: "week", TargetMilli: &target, StartOn: "2026-12-14", Audience: "household", Tracking: "shared", OwnerIDs: []int64{},
	})
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.GoalDetail](t, resp).SeriesID
}

func newThingWorld(t *testing.T) *thingWorld {
	t.Helper()
	ts := newTestServer(t)
	alex, fi := ts.Person(t, "Alex"), ts.Person(t, "Fi")
	w := &thingWorld{ts: ts, key: fmt.Sprintf("me.%d", fi.ID), parent: ts.AsPerson(t, alex.ID), kid: ts.AsPerson(t, fi.ID), wrenID: ts.Person(t, "Wren").ID}
	openGoal, secretGoal := makeGoal(t, w.parent, "Read together"), makeGoal(t, w.parent, "Plan the surprise")
	if err := ts.DB.VisibilityPut(t.Context(), store.VisibilityRule{Thing: fmt.Sprintf("goals.goal.%d", secretGoal), Audience: store.AudienceParents}); err != nil {
		t.Fatal(err)
	}
	lists := kit.Lists(ts.Server.home)
	mk := func(name string, who kit.Audience) int64 {
		l, err := lists.MakeAtStart(t.Context(), &kit.MakeList{Name: name, Kind: "lists.made", WhoAdds: store.ListAddAnyone, Audience: who})
		if err != nil {
			t.Fatal(err)
		}
		return l.ID
	}
	openList, secretList := mk("Family", kit.Everyone()), mk("Gifts", kit.ParentsOnly())
	// A budget category, which only a parent sees until one shares it.
	if err := store.Exec(t.Context(), ts.DB, "keep a budget row", `
		INSERT INTO money_categories (outside_ref, month, group_ref, group_name, name, hidden, budgeted_milli,
		  spent_milli, balance_milli, target_kind, target_milli, target_percent, sort_order, created_at, updated_at)
		VALUES ('kitchen', '2026-12-01', 'g1', 'Home', 'Kitchen', false, 0, 0, 0, '', 0, 0, 0, now(), now())`); err != nil {
		t.Fatal(err)
	}
	items := []wire.BoardItem{
		tile("chores.mine", "chores.mine"),
		thingTile("goal-open", "goals.goal", fmt.Sprintf(`{"seriesId":%d}`, openGoal)),
		thingTile("goal-secret", "goals.goal", fmt.Sprintf(`{"seriesId":%d}`, secretGoal)),
		thingTile("goal-gone", "goals.pace", `{"seriesId":999999}`),
		thingTile("goal-unset", "goals.goal", `{}`),
		thingTile("list-open", "lists.list", fmt.Sprintf(`{"listId":%d}`, openList)),
		thingTile("list-secret", "lists.list", fmt.Sprintf(`{"listId":%d}`, secretList)),
		thingTile("list-gone", "lists.list", `{"listId":999999}`),
		thingTile("lifts", "fitness.week", fmt.Sprintf(`{"personId":%d}`, alex.ID)),
		thingTile("number", "basics.number", `{"follow":"money.flow"}`),
		tile("chores.week", "chores.week"),
		thingTile("money.linked", "money.linked", `{"ref":"kitchen"}`),
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/boards/"+w.key, wire.BoardInput{Items: items}), http.StatusOK)
	w.open = []string{"chores.mine", "goal-open", "goal-unset", "list-open", "chores.week"}
	w.hidden = []string{"goal-secret", "goal-gone", "list-secret", "list-gone", "lifts", "number", "money.linked"}
	return w
}

// A board leaves out, for everyone but a parent, a tile naming a thing the
// reader may not see: a goal, a list, a parent's training or a followed
// number. One whose thing is gone is left out alike. The rest close up in
// order. A tile that names nothing yet stays.
func TestABoardLeavesOutATileNamingAThingTheReaderMayNotSee(t *testing.T) {
	t.Parallel()
	w := newThingWorld(t)
	all := boardIDs(readBoard(t, w.parent, w.key))
	if len(all) != len(w.open)+len(w.hidden) {
		t.Fatalf("the parent reads %v", all)
	}
	for _, tc := range []struct {
		name   string
		reader *apitest.Client
		want   []string
	}{
		{"a parent", w.parent, all},
		{"an admin token", w.ts.AsService(t, auth.ScopeAdmin), all},
		{"the kid", w.kid, w.open},
		{"a sibling", w.ts.AsPerson(t, w.wrenID), w.open},
		{"the wall", w.ts.AsDevice(t), w.open},
		{"a read token", w.ts.AsService(t, auth.ScopeRead), w.open},
	} {
		if got := boardIDs(readBoard(t, tc.reader, w.key)); !slices.Equal(got, tc.want) {
			t.Errorf("%s reads %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A kid saving and putting back their page keeps every tile they were not
// sent, where it was.
func TestAKidsSaveAndResetKeepTheTilesNamingWhatTheyMayNotSee(t *testing.T) {
	t.Parallel()
	w := newThingWorld(t)
	before := boardIDs(readBoard(t, w.parent, w.key))
	mine := slices.Clone(w.open)
	slices.Reverse(mine)
	items := make([]wire.BoardItem, 0, len(mine))
	for _, it := range readBoard(t, w.kid, w.key).Items {
		if slices.Contains(mine, it.ID) {
			items = append(items, it)
		}
	}
	slices.Reverse(items)
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodPut, "/api/v1/boards/"+w.key, wire.BoardInput{Items: items}), http.StatusOK)
	after := boardIDs(readBoard(t, w.parent, w.key))
	for _, id := range w.hidden {
		if slices.Index(after, id) != slices.Index(before, id) {
			t.Errorf("%s moved from %d to %d: %v", id, slices.Index(before, id), slices.Index(after, id), after)
		}
	}
	if got := boardIDs(readBoard(t, w.kid, w.key)); !slices.Equal(got, mine) {
		t.Errorf("the kid reads %v after the save, want %v", got, mine)
	}

	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodDelete, "/api/v1/boards/"+w.key, nil), http.StatusNoContent)
	if got := boardIDs(readBoard(t, w.parent, w.key)); !slices.Equal(got, w.hidden) {
		t.Errorf("the parent reads %v after the kid put it back, want %v", got, w.hidden)
	}
}

// A kid sending a tile naming a thing they may not see, one that is gone
// and one of a widget they may not see are refused with one answer.
func TestAKidIsRefusedATileNamingAThingWithOneAnswer(t *testing.T) {
	t.Parallel()
	w := newThingWorld(t)
	type problem struct {
		Status int    `json:"status"`
		Title  string `json:"title"`
		Detail string `json:"detail"`
		Type   string `json:"type"`
	}
	parentItems := readBoard(t, w.parent, w.key).Items
	byID := func(id string) wire.BoardItem {
		for _, it := range parentItems {
			if it.ID == id {
				it.ID = "sent"
				return it
			}
		}
		t.Fatalf("no tile %s", id)
		return wire.BoardItem{}
	}
	sent := map[string]wire.BoardItem{"a widget they may not see": tile("sent", "money.used")}
	for _, id := range w.hidden {
		sent[id] = byID(id)
	}
	var first *problem
	for name, it := range sent {
		resp := apitest.Do(t, w.kid, http.MethodPut, "/api/v1/boards/"+w.key, wire.BoardInput{Items: []wire.BoardItem{it}})
		apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
		got := apitest.Decode[problem](t, resp)
		if first == nil {
			first = &got
		} else if got != *first {
			t.Errorf("%s is answered %+v, not %+v", name, got, *first)
		}
	}
	if got := boardIDs(readBoard(t, w.kid, w.key)); !slices.Equal(got, w.open) {
		t.Errorf("a refused save changed the board: %v", got)
	}
}

// A module that is off leaves out its tiles for a kid, though they name
// things the kid may see.
func TestAnOffModulesThingTilesAreLeftOut(t *testing.T) {
	t.Parallel()
	w := newThingWorld(t)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/modules/goals", wire.ModuleInput{IsEnabled: false}), http.StatusOK)
	want := []string{"chores.mine", "list-open", "chores.week"}
	if got := boardIDs(readBoard(t, w.kid, w.key)); !slices.Equal(got, want) {
		t.Errorf("the kid reads %v, want %v", got, want)
	}
}

// A kid's read costs the same number of statements with one tile of each
// kind as with ten: each kind is asked about once.
func TestAKidsBoardReadIsBoundedInThingTiles(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, fi := ts.Person(t, "Alex"), ts.Person(t, "Fi")
	key := fmt.Sprintf("me.%d", fi.ID)
	parent, kid := ts.AsPerson(t, alex.ID), ts.AsPerson(t, fi.ID)
	cost := func(n int) int64 {
		items := make([]wire.BoardItem, 0, 4*n)
		for i := range n {
			items = append(items,
				thingTile(fmt.Sprintf("g%d", i), "goals.goal", fmt.Sprintf(`{"seriesId":%d}`, 900000+i)),
				thingTile(fmt.Sprintf("l%d", i), "lists.list", fmt.Sprintf(`{"listId":%d}`, 900000+i)),
				thingTile(fmt.Sprintf("f%d", i), "fitness.week", fmt.Sprintf(`{"personId":%d}`, 900000+i)),
				thingTile(fmt.Sprintf("n%d", i), "basics.number", `{"follow":"money.flow"}`),
			)
		}
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: items}), http.StatusOK)
		readBoard(t, kid, key)
		before := ts.DB.Statements()
		readBoard(t, kid, key)
		return ts.DB.Statements() - before
	}
	if one, ten := cost(1), cost(10); ten > one {
		t.Errorf("a read with ten tiles of each kind sends %d statements, with one %d", ten, one)
	}
}

// askedSeer hides every tile it is asked about and keeps what it was asked.
type askedSeer struct {
	widget string
	asked  *[][]string
}

func (s askedSeer) NamingWidgets() []string { return []string{s.widget} }
func (s askedSeer) HiddenTiles(_ context.Context, tiles []home.Tile) ([]bool, error) {
	ws := make([]string, len(tiles))
	hidden := make([]bool, len(tiles))
	for i := range tiles {
		ws[i] = tiles[i].Widget
		hidden[i] = s.widget == "pets.cat"
	}
	*s.asked = append(*s.asked, ws)
	return hidden, nil
}

// A module with two tile seers has each asked once, for its own tiles.
func TestEachTileSeerIsAskedForItsOwnTiles(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	var asked [][]string
	registry := modules.Of(ts.Modules.Deps(), []modules.Module{{
		ID: "pets", Name: "Pets", About: "Core.", Core: true,
		Widgets:  []modules.Widget{{ID: "pets.cat"}, {ID: "pets.dog"}},
		Services: []any{askedSeer{"pets.cat", &asked}, askedSeer{"pets.dog", &asked}},
	}})
	s := New(Deps{Home: registry.Deps(), Modules: registry, Auth: ts.Auth})
	items := []store.BoardItem{
		{ID: "c1", Widget: "pets.cat", Settings: []byte(`{"petId":1}`)},
		{ID: "d1", Widget: "pets.dog", Settings: []byte(`{"petId":2}`)},
		{ID: "c2", Widget: "pets.cat", Settings: []byte(`{"petId":3}`)},
	}
	named := map[string]bool{}
	if err := s.namedThings(t.Context(), named, items); err != nil {
		t.Fatal(err)
	}
	if want := [][]string{{"pets.cat", "pets.cat"}, {"pets.dog"}}; !reflect.DeepEqual(asked, want) {
		t.Errorf("the seers were asked %v, want %v", asked, want)
	}
	for _, it := range items {
		if got, want := named[tileKey(it)], it.Widget == "pets.cat"; got != want {
			t.Errorf("%s hidden %v, want %v", it.ID, got, want)
		}
	}
}
