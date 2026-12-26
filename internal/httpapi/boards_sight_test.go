package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// tile is a board item for these tests.
func tile(id, widget string) wire.BoardItem {
	return wire.BoardItem{ID: id, Widget: widget, Size: "2x1"}
}

func boardIDs(b wire.Board) []string {
	ids := make([]string, 0, len(b.Items))
	for _, it := range b.Items {
		ids = append(ids, it.ID)
	}
	return ids
}

func readBoard(t *testing.T, c *apitest.Client, key string) wire.Board {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/boards/"+key, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.Board](t, resp)
}

// A board sends each reader only the tiles they may see. money.used and
// goals.money are tied to the Money page, which is the parents' until a
// parent opens it; chores.mine is everyone's. GET /modules lists the same
// widgets.
func TestABoardSendsAReaderOnlyTheTilesTheyMaySee(t *testing.T) {
	t.Parallel()
	all := []string{"chores.mine", "money.used", "goals.money", "chores.week"}
	for _, tc := range []struct {
		name string
		rule *store.VisibilityRule
		// want is, by reader, the tiles they are sent.
		want map[string][]string
	}{
		{"no rule", nil, map[string][]string{
			"a parent": all, "an admin token": all,
			"the kid": {"chores.mine", "chores.week"}, "a sibling": {"chores.mine", "chores.week"}, "the wall": {"chores.mine", "chores.week"}, "a read token": {"chores.mine", "chores.week"},
		}},
		{"Money open to everyone", &store.VisibilityRule{Thing: "money.page", Audience: store.AudienceEveryone}, map[string][]string{
			"a parent": all, "an admin token": all,
			"the kid": all, "a sibling": all, "the wall": all, "a read token": all,
		}},
		{"Money for the parents", &store.VisibilityRule{Thing: "money.page", Audience: store.AudienceParents}, map[string][]string{
			"a parent": all, "an admin token": all,
			"the kid": {"chores.mine", "chores.week"}, "a sibling": {"chores.mine", "chores.week"}, "the wall": {"chores.mine", "chores.week"}, "a read token": {"chores.mine", "chores.week"},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			fi, wren := ts.Person(t, "Fi"), ts.Person(t, "Wren")
			key := fmt.Sprintf("me.%d", fi.ID)
			parent := ts.AsParent(t)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: []wire.BoardItem{
				tile("chores.mine", "chores.mine"), tile("money.used", "money.used"), tile("goals.money", "goals.money"), tile("chores.week", "chores.week"),
			}}), http.StatusOK)
			if tc.rule != nil {
				if err := ts.DB.VisibilityPut(t.Context(), *tc.rule); err != nil {
					t.Fatal(err)
				}
			}
			readers := map[string]*apitest.Client{
				"a parent":       parent,
				"an admin token": ts.AsService(t, auth.ScopeAdmin),
				"the kid":        ts.AsPerson(t, fi.ID),
				"a sibling":      ts.AsPerson(t, wren.ID),
				"the wall":       ts.AsDevice(t),
				"a read token":   ts.AsService(t, auth.ScopeRead),
			}
			for name, c := range readers {
				got := readBoard(t, c, key)
				if want := tc.want[name]; !slices.Equal(boardIDs(got), want) || !got.IsArranged {
					t.Errorf("%s is sent %v (arranged %v), want %v", name, boardIDs(got), got.IsArranged, want)
				}
				list := apitest.Decode[wire.ModuleList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/modules", nil))
				seesMoney := slices.Contains(tc.want[name], "money.used")
				if slices.Contains(list.Widgets, "money.used") != seesMoney || slices.Contains(list.Widgets, "goals.money") != seesMoney {
					t.Errorf("%s: GET /modules widgets has money.used %v, want %v", name, !seesMoney, seesMoney)
				}
				if !slices.Contains(list.Widgets, "chores.mine") {
					t.Errorf("%s: GET /modules leaves out chores.mine", name)
				}
			}
		})
	}
}

// A kid arranging their own page keeps the tiles a parent put there that
// they were not sent: where they were, as they were, for the parent to read
// afterwards. Putting it back keeps them too, and then reads to the kid as
// their starting layout and to the parent as just those tiles.
func TestAKidArrangingTheirPageKeepsWhatTheyCannotSee(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi := ts.Person(t, "Fi")
	key := fmt.Sprintf("me.%d", fi.ID)
	parent, kid := ts.AsParent(t), ts.AsPerson(t, fi.ID)
	settings := json.RawMessage(`{"follow":"x"}`)
	money := tile("money.used", "money.used")
	money.Settings = settings
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: []wire.BoardItem{
		tile("chores.mine", "chores.mine"), money, tile("chores.week", "chores.week"),
	}}), http.StatusOK)

	// The kid moves, removes and adds.
	resp := apitest.Do(t, kid, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: []wire.BoardItem{
		tile("chores.week", "chores.week"), tile("chores.stars", "chores.stars"),
	}})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.Board](t, resp); !slices.Equal(boardIDs(got), []string{"chores.week", "chores.stars"}) {
		t.Errorf("the kid's save answers %v", boardIDs(got))
	}
	got := readBoard(t, parent, key)
	if !slices.Equal(boardIDs(got), []string{"chores.week", "money.used", "chores.stars"}) {
		t.Fatalf("the parent reads %v after the kid's save", boardIDs(got))
	}
	if !bytes.Equal(got.Items[1].Settings, settings) || got.Items[1].Widget != "money.used" || got.Items[1].Size != "2x1" {
		t.Errorf("the parent's tile came back as %+v", got.Items[1])
	}

	// A tile the kid sends under the hidden tile's id keeps it: the hidden
	// tile moves aside, which only a parent sees.
	resp = apitest.Do(t, kid, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: []wire.BoardItem{tile("money.used", "basics.note")}})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := boardIDs(apitest.Decode[wire.Board](t, resp)); !slices.Equal(got, []string{"money.used"}) {
		t.Errorf("the kid's tile is %v", got)
	}
	got = readBoard(t, parent, key)
	if !slices.Equal(boardIDs(got), []string{"money.used", "money.used-2"}) || got.Items[1].Widget != "money.used" || !bytes.Equal(got.Items[1].Settings, settings) {
		t.Errorf("the parent reads %+v", got.Items)
	}

	// Putting it back keeps the parent's tile; a second time there is
	// nothing of theirs to put back, as on a page nobody arranged.
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodDelete, "/api/v1/boards/"+key, nil), http.StatusNoContent)
	if got := readBoard(t, kid, key); got.IsArranged || len(got.Items) != 0 || !got.CanArrange {
		t.Errorf("the kid reads %+v after putting it back, want their starting layout", got)
	}
	if got := readBoard(t, parent, key); !got.IsArranged || !slices.Equal(boardIDs(got), []string{"money.used-2"}) {
		t.Errorf("the parent reads %v (arranged %v) after the kid put it back", boardIDs(got), got.IsArranged)
	}
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodDelete, "/api/v1/boards/"+key, nil), http.StatusNotFound)
	if got := readBoard(t, parent, key); !slices.Equal(boardIDs(got), []string{"money.used-2"}) {
		t.Errorf("the parent reads %v after the kid's second put back", boardIDs(got))
	}

	// A parent putting it back forgets it all.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/boards/"+key, nil), http.StatusNoContent)
	if got := readBoard(t, parent, key); got.IsArranged {
		t.Errorf("the parent reads %+v after putting it back", got)
	}
}

// A tile a kid may not see and a tile of a widget nobody has are refused
// with one answer, so a kid cannot tell which widgets there are. A parent
// may keep a tile nobody has.
func TestAKidIsRefusedATileTheyCannotSeeWithOneAnswer(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi := ts.Person(t, "Fi")
	key := fmt.Sprintf("me.%d", fi.ID)
	kid := ts.AsPerson(t, fi.ID)
	type problem struct {
		Status int    `json:"status"`
		Title  string `json:"title"`
		Detail string `json:"detail"`
		Type   string `json:"type"`
	}
	answers := map[string]problem{}
	for _, widget := range []string{"money.used", "gone.widget"} {
		resp := apitest.Do(t, kid, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: []wire.BoardItem{tile("x", widget)}})
		apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
		answers[widget] = apitest.Decode[problem](t, resp)
	}
	if answers["money.used"] != answers["gone.widget"] {
		t.Errorf("two answers: %+v and %+v", answers["money.used"], answers["gone.widget"])
	}
	if got := readBoard(t, kid, key); got.IsArranged {
		t.Errorf("a refused save was kept: %+v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, ts.AsParent(t), http.MethodPut, "/api/v1/boards/"+key,
		wire.BoardInput{Items: []wire.BoardItem{tile("x", "gone.widget")}}), http.StatusOK)
}

// A parent adding a tile the kid cannot see while the kid saves their page
// loses nothing: the kid's save reads the board under its lock, so it keeps
// whatever the parent saved first.
func TestAParentsTileSurvivesAKidSavingAtTheSameTime(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi := ts.Person(t, "Fi")
	key := fmt.Sprintf("me.%d", fi.ID)
	parent, kid := ts.AsParent(t), ts.AsPerson(t, fi.ID)
	put := func(c *apitest.Client, items []wire.BoardItem) int {
		body, err := json.Marshal(wire.BoardInput{Items: items})
		if err != nil {
			return 0
		}
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, ts.URL+"/api/v1/boards/"+key, bytes.NewReader(body))
		if err != nil {
			return 0
		}
		req.Header.Set("Content-Type", "application/json")
		c.Sign(req)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0
		}
		defer func() { _ = resp.Body.Close() }()
		return resp.StatusCode
	}
	for round := range 15 {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key,
			wire.BoardInput{Items: []wire.BoardItem{tile("chores.mine", "chores.mine")}}), http.StatusOK)
		var wg sync.WaitGroup
		codes := make([]int, 2)
		wg.Go(func() {
			codes[0] = put(parent, []wire.BoardItem{tile("chores.mine", "chores.mine"), tile("money.used", "money.used")})
		})
		wg.Go(func() {
			codes[1] = put(kid, []wire.BoardItem{tile("chores.mine", "chores.mine"), tile("chores.stars", "chores.stars")})
		})
		wg.Wait()
		if codes[0] != http.StatusOK || codes[1] != http.StatusOK {
			t.Fatalf("round %d: the saves answered %v", round, codes)
		}
		if got := boardIDs(readBoard(t, parent, key)); !slices.Contains(got, "money.used") {
			t.Fatalf("round %d: the parent's tile is gone: %v", round, got)
		}
	}
}

// The board behind a module's page answers only whoever may open that page,
// on every route; anyone else is told it is not there, as for a made board
// they may not see. A core module's board answers everyone.
func TestAPageBoardAnswersOnlyWhoMayOpenThePage(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		rule func(kid int64) *store.VisibilityRule
		// open are the readers besides the parents sent the Money board.
		open []string
	}{
		{"no rule", nil, nil},
		{"Money open to everyone", func(int64) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: "money.page", Audience: store.AudienceEveryone}
		}, []string{"the wall", "a kid", "a sibling", "a read token"}},
		{"Money open to one kid", func(kid int64) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: "money.page", Audience: store.AudiencePeople, PersonIDs: []int64{kid}}
		}, []string{"a kid"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			fi := ts.Person(t, "Fi")
			parent := ts.AsParent(t)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/money",
				wire.BoardInput{Items: []wire.BoardItem{tile("money.used", "money.used")}}), http.StatusOK)
			if tc.rule != nil {
				if err := ts.DB.VisibilityPut(t.Context(), *tc.rule(fi.ID)); err != nil {
					t.Fatal(err)
				}
			}
			readers := map[string]*apitest.Client{
				"a parent":       parent,
				"an admin token": ts.AsService(t, auth.ScopeAdmin),
				"the wall":       ts.AsDevice(t),
				"a kid":          ts.AsPerson(t, fi.ID),
				"a sibling":      ts.AsPerson(t, ts.Person(t, "Wren").ID),
				"a read token":   ts.AsService(t, auth.ScopeRead),
			}
			for name, c := range readers {
				may := name == "a parent" || name == "an admin token" || slices.Contains(tc.open, name)
				resp := apitest.Do(t, c, http.MethodGet, "/api/v1/boards/money", nil)
				if may {
					apitest.WantStatus(t, resp, http.StatusOK)
				} else {
					apitest.WantStatus(t, resp, http.StatusNotFound)
					// A read token is refused every write before any board is
					// looked at.
					if name == "a read token" {
						continue
					}
					for _, method := range []string{http.MethodPut, http.MethodDelete} {
						var body any
						if method == http.MethodPut {
							body = wire.BoardInput{Items: []wire.BoardItem{}}
						}
						apitest.WantStatus(t, apitest.Do(t, c, method, "/api/v1/boards/money", body), http.StatusNotFound)
					}
				}
				// Today is a core module's page: everyone's.
				apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, "/api/v1/boards/today", nil), http.StatusOK)
			}
			// The parents' tile survived every refused write.
			if got := boardIDs(readBoard(t, parent, "money")); !slices.Equal(got, []string{"money.used"}) {
				t.Errorf("the parent reads %v", got)
			}
		})
	}
}

// A kid is sent their own Money screen's board, which is under the Money
// page as their own screen, while the parents' Money board is not there for
// them.
func TestAKidsOwnMoneyBoardIsTheirsAndTheParentsIsNot(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		rule func(fi, wren int64) *store.VisibilityRule
		// want is, by reader, the status for Fi's own board, Wren's own
		// board and the parents' Money board.
		want map[string][3]int
	}{
		{"no rule", nil, map[string][3]int{
			"a parent": {200, 200, 200}, "an admin token": {200, 200, 200},
			"Fi": {200, 404, 404}, "Wren": {404, 200, 404},
			"the wall": {404, 404, 404}, "a read token": {404, 404, 404},
		}},
		{"Money for everyone", func(int64, int64) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: "money.page", Audience: store.AudienceEveryone}
		}, map[string][3]int{
			"a parent": {200, 200, 200}, "an admin token": {200, 200, 200},
			"Fi": {200, 404, 200}, "Wren": {404, 200, 200},
			"the wall": {200, 200, 200}, "a read token": {200, 200, 200},
		}},
		{"Money for the parents", func(int64, int64) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: "money.page", Audience: store.AudienceParents}
		}, map[string][3]int{
			"a parent": {200, 200, 200}, "an admin token": {200, 200, 200},
			"Fi": {404, 404, 404}, "Wren": {404, 404, 404},
			"the wall": {404, 404, 404}, "a read token": {404, 404, 404},
		}},
		{"the kid screen for Wren alone", func(_, wren int64) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: "money.page.kid", Audience: store.AudiencePeople, PersonIDs: []int64{wren}}
		}, map[string][3]int{
			"a parent": {200, 200, 200}, "an admin token": {200, 200, 200},
			"Fi": {404, 404, 404}, "Wren": {404, 200, 404},
			"the wall": {404, 404, 404}, "a read token": {404, 404, 404},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			fi, wren := ts.Person(t, "Fi"), ts.Person(t, "Wren")
			if tc.rule != nil {
				if err := ts.DB.VisibilityPut(t.Context(), *tc.rule(fi.ID, wren.ID)); err != nil {
					t.Fatal(err)
				}
			}
			parent := ts.AsParent(t)
			keys := [3]string{fmt.Sprintf("money.kid.%d", fi.ID), fmt.Sprintf("money.kid.%d", wren.ID), "money"}
			for _, key := range keys {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key,
					wire.BoardInput{Items: []wire.BoardItem{tile("money.kidGoal", "money.kidGoal")}}), http.StatusOK)
			}
			readers := map[string]*apitest.Client{
				"a parent":       parent,
				"an admin token": ts.AsService(t, auth.ScopeAdmin),
				"Fi":             ts.AsPerson(t, fi.ID),
				"Wren":           ts.AsPerson(t, wren.ID),
				"the wall":       ts.AsDevice(t),
				"a read token":   ts.AsService(t, auth.ScopeRead),
			}
			for name, c := range readers {
				for i, key := range keys {
					want := tc.want[name][i]
					resp := apitest.Do(t, c, http.MethodGet, "/api/v1/boards/"+key, nil)
					if resp.StatusCode != want {
						t.Errorf("%s reading %s: status %d, want %d", name, key, resp.StatusCode, want)
					}
					if want != http.StatusNotFound || name == "a read token" {
						continue
					}
					// A board they may not see is not there on any route.
					for _, method := range []string{http.MethodPut, http.MethodDelete} {
						var body any
						if method == http.MethodPut {
							body = wire.BoardInput{Items: []wire.BoardItem{}}
						}
						if resp := apitest.Do(t, c, method, "/api/v1/boards/"+key, body); resp.StatusCode != http.StatusNotFound {
							t.Errorf("%s: %s %s: status %d, want 404", name, method, key, resp.StatusCode)
						}
					}
				}
			}
			for _, key := range keys {
				if got := boardIDs(readBoard(t, parent, key)); !slices.Equal(got, []string{"money.kidGoal"}) {
					t.Errorf("%s: the parent reads %v", key, got)
				}
			}
		})
	}
}

// The page of someone a parent set inactive reads to anyone but a parent
// exactly as the page of someone who never was: nobody arranged it.
func TestAnInactivePersonsPageReadsLikeAMissingOne(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi, wren := ts.Person(t, "Fi"), ts.Person(t, "Wren")
	key := fmt.Sprintf("me.%d", fi.ID)
	parent := ts.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key,
		wire.BoardInput{Items: []wire.BoardItem{tile("chores.mine", "chores.mine")}}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/people/%d", fi.ID), wire.PersonInput{
		Name: fi.Name, Initial: fi.Initial, Color: fi.Color, Role: fi.Role, SortOrder: fi.SortOrder, Active: false, BoardLocked: true,
	}), http.StatusOK)
	missing := "me.999999"
	for name, c := range map[string]*apitest.Client{
		"the wall":     ts.AsDevice(t),
		"a sibling":    ts.AsPerson(t, wren.ID),
		"a read token": ts.AsService(t, auth.ScopeRead),
	} {
		got, want := readBoard(t, c, key), readBoard(t, c, missing)
		want.Key = key
		if mustJSON(t, got) != mustJSON(t, want) {
			t.Errorf("%s reads %s, and a missing person's page as %s", name, mustJSON(t, got), mustJSON(t, want))
		}
	}
	if got := readBoard(t, parent, key); !slices.Equal(boardIDs(got), []string{"chores.mine"}) {
		t.Errorf("a parent reads %v", boardIDs(got))
	}
}

// A kid cannot tell whether a parent put tiles they may not see on their
// page: for a page with hidden tiles and one without, every answer to every
// read and write they can make is the same (status, body, ids, order), but
// for the page's key and when it was saved. Fi's page has a hidden tile
// between her two, and her first tile gives way to it on a schedule; Wren's
// has the same two tiles and nothing else.
func TestAKidCannotTellHiddenTilesAreThere(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi, wren := ts.Person(t, "Fi"), ts.Person(t, "Wren")
	parent := ts.AsParent(t)
	week := []int{1, 1, 1, 1, 1, 1, 1}
	givesWay := tile("chores.mine", "chores.mine")
	givesWay.Schedule = &wire.Schedule{Hours: week, WhileOff: "replace", ReplaceWith: "money.used"}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/boards/me.%d", fi.ID),
		wire.BoardInput{Items: []wire.BoardItem{givesWay, tile("money.used", "money.used"), tile("chores.week", "chores.week")}}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/boards/me.%d", wren.ID),
		wire.BoardInput{Items: []wire.BoardItem{tile("chores.mine", "chores.mine"), tile("chores.week", "chores.week")}}), http.StatusOK)

	type kid struct {
		key string
		c   *apitest.Client
	}
	kids := []kid{
		{fmt.Sprintf("me.%d", fi.ID), ts.AsPerson(t, fi.ID)},
		{fmt.Sprintf("me.%d", wren.ID), ts.AsPerson(t, wren.ID)},
	}
	// answer is what a kid can see of a response: its status and its body,
	// without the board's key and when it was saved.
	answer := func(k kid, method string, body any) string {
		t.Helper()
		resp := apitest.Do(t, k.c, method, "/api/v1/boards/"+k.key, body)
		defer func() { _ = resp.Body.Close() }()
		var got map[string]any
		if resp.StatusCode != http.StatusNoContent {
			if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
		}
		delete(got, "savedAt")
		if got["key"] == k.key {
			delete(got, "key")
		}
		return fmt.Sprintf("%d %s", resp.StatusCode, mustJSON(t, got))
	}
	scheduled := func(id, with string) wire.BoardItem {
		it := tile(id, "chores.stars")
		it.Schedule = &wire.Schedule{Hours: week, WhileOff: "replace", ReplaceWith: with}
		return it
	}
	for _, step := range []struct {
		name   string
		method string
		body   any
	}{
		{"read", http.MethodGet, nil},
		{"send it back", http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{tile("chores.mine", "chores.mine"), tile("chores.week", "chores.week")}}},
		{"read again", http.MethodGet, nil},
		{"take the hidden tile's id", http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{
			tile("chores.mine", "chores.mine"), tile("money.used", "basics.note"), tile("chores.week", "chores.week"),
		}}},
		{"read after the id", http.MethodGet, nil},
		{"give way to the hidden tile's id", http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{
			scheduled("chores.stars", "money.used-2"), tile("chores.week", "chores.week"),
		}}},
		{"give way to the old hidden id", http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{
			tile("chores.week", "chores.week"), scheduled("chores.stars", "money.used"),
		}}},
		{"give way to nothing", http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{scheduled("chores.stars", "zzz")}}},
		{"a hidden widget", http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{tile("money.used", "money.used")}}},
		{"a widget nobody has", http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{tile("u", "gone.widget")}}},
		{"read before putting back", http.MethodGet, nil},
		{"put back", http.MethodDelete, nil},
		{"read after putting back", http.MethodGet, nil},
		{"put back again", http.MethodDelete, nil},
		{"arrange to nothing", http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{}}},
		{"read the empty page", http.MethodGet, nil},
	} {
		with, without := answer(kids[0], step.method, step.body), answer(kids[1], step.method, step.body)
		if with != without {
			t.Errorf("%s: with hidden tiles %s, without %s", step.name, with, without)
		}
	}
	// And the parent's tile is still on Fi's page.
	got := readBoard(t, parent, kids[0].key)
	if !slices.ContainsFunc(got.Items, func(it wire.BoardItem) bool { return it.Widget == "money.used" }) {
		t.Errorf("the parent's tile is gone: %+v", got.Items)
	}
}
