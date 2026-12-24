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
	all := []string{"a", "m", "g", "b"}
	for _, tc := range []struct {
		name string
		rule *store.VisibilityRule
		// want is, by reader, the tiles they are sent.
		want map[string][]string
	}{
		{"no rule", nil, map[string][]string{
			"a parent": all, "an admin token": all,
			"the kid": {"a", "b"}, "a sibling": {"a", "b"}, "the wall": {"a", "b"}, "a read token": {"a", "b"},
		}},
		{"Money open to everyone", &store.VisibilityRule{Thing: "money.page", Audience: store.AudienceEveryone}, map[string][]string{
			"a parent": all, "an admin token": all,
			"the kid": all, "a sibling": all, "the wall": all, "a read token": all,
		}},
		{"Money for the parents", &store.VisibilityRule{Thing: "money.page", Audience: store.AudienceParents}, map[string][]string{
			"a parent": all, "an admin token": all,
			"the kid": {"a", "b"}, "a sibling": {"a", "b"}, "the wall": {"a", "b"}, "a read token": {"a", "b"},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			fi, wren := ts.Person(t, "Fi"), ts.Person(t, "Wren")
			key := fmt.Sprintf("me.%d", fi.ID)
			parent := ts.AsParent(t)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: []wire.BoardItem{
				tile("a", "chores.mine"), tile("m", "money.used"), tile("g", "goals.money"), tile("b", "chores.week"),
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
				seesMoney := slices.Contains(tc.want[name], "m")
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
	money := tile("m", "money.used")
	money.Settings = settings
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: []wire.BoardItem{
		tile("a", "chores.mine"), money, tile("b", "chores.week"),
	}}), http.StatusOK)

	// The kid moves, removes and adds.
	resp := apitest.Do(t, kid, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: []wire.BoardItem{
		tile("b", "chores.week"), tile("s", "chores.stars"),
	}})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.Board](t, resp); !slices.Equal(boardIDs(got), []string{"b", "s"}) {
		t.Errorf("the kid's save answers %v", boardIDs(got))
	}
	got := readBoard(t, parent, key)
	if !slices.Equal(boardIDs(got), []string{"b", "m", "s"}) {
		t.Fatalf("the parent reads %v after the kid's save", boardIDs(got))
	}
	if !bytes.Equal(got.Items[1].Settings, settings) || got.Items[1].Widget != "money.used" || got.Items[1].Size != "2x1" {
		t.Errorf("the parent's tile came back as %+v", got.Items[1])
	}

	// A tile the kid sends under the hidden tile's id gets a fresh one: no
	// refusal, nothing told.
	resp = apitest.Do(t, kid, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: []wire.BoardItem{tile("m", "chores.mine")}})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := boardIDs(apitest.Decode[wire.Board](t, resp)); !slices.Equal(got, []string{"m-2"}) {
		t.Errorf("the kid's tile is %v", got)
	}
	if got := boardIDs(readBoard(t, parent, key)); !slices.Equal(got, []string{"m-2", "m"}) {
		t.Errorf("the parent reads %v", got)
	}

	// Putting it back.
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodDelete, "/api/v1/boards/"+key, nil), http.StatusNoContent)
	if got := readBoard(t, kid, key); got.IsArranged || len(got.Items) != 0 || !got.CanArrange {
		t.Errorf("the kid reads %+v after putting it back, want their starting layout", got)
	}
	if got := readBoard(t, parent, key); !got.IsArranged || !slices.Equal(boardIDs(got), []string{"m"}) {
		t.Errorf("the parent reads %v (arranged %v) after the kid put it back", boardIDs(got), got.IsArranged)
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
			wire.BoardInput{Items: []wire.BoardItem{tile("a", "chores.mine")}}), http.StatusOK)
		var wg sync.WaitGroup
		codes := make([]int, 2)
		wg.Go(func() { codes[0] = put(parent, []wire.BoardItem{tile("a", "chores.mine"), tile("m", "money.used")}) })
		wg.Go(func() { codes[1] = put(kid, []wire.BoardItem{tile("a", "chores.mine"), tile("s", "chores.stars")}) })
		wg.Wait()
		if codes[0] != http.StatusOK || codes[1] != http.StatusOK {
			t.Fatalf("round %d: the saves answered %v", round, codes)
		}
		if got := boardIDs(readBoard(t, parent, key)); !slices.Contains(got, "m") {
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
				wire.BoardInput{Items: []wire.BoardItem{tile("u", "money.used")}}), http.StatusOK)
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
			if got := boardIDs(readBoard(t, parent, "money")); !slices.Equal(got, []string{"u"}) {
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
	ts := newTestServer(t)
	fi := ts.Person(t, "Fi")
	kid := ts.AsPerson(t, fi.ID)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodGet, fmt.Sprintf("/api/v1/boards/money.kid.%d", fi.ID), nil), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodGet, "/api/v1/boards/money", nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, ts.AsDevice(t), http.MethodGet, fmt.Sprintf("/api/v1/boards/money.kid.%d", fi.ID), nil), http.StatusNotFound)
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
		wire.BoardInput{Items: []wire.BoardItem{tile("a", "chores.mine")}}), http.StatusOK)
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
	if got := readBoard(t, parent, key); !slices.Equal(boardIDs(got), []string{"a"}) {
		t.Errorf("a parent reads %v", boardIDs(got))
	}
}
