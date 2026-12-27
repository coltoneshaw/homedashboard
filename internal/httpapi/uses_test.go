package httpapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// fakeGoalUser answers what Goals would, and remembers the last question.
type fakeGoalUser struct{ asked *home.GoalUseQuery }

func (f fakeGoalUser) GoalUses(_ context.Context, q home.GoalUseQuery) (home.GoalUseAnswer, error) {
	*f.asked = q
	return home.GoalUseAnswer{Goals: []home.GoalUse{{ID: 7, Title: "Run more"}}, Hidden: 1}, nil
}

// plant puts tiles on a board.
func plant(t *testing.T, ts *testServer, key string, items ...store.BoardItem) {
	t.Helper()
	if _, _, err := ts.DB.BoardChange(t.Context(), key, func(*store.Board) (*store.Board, error) {
		return &store.Board{Key: key, Items: items}, nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestUses(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	src := ts.Server.home.Src
	src.Visibles = append(src.Visibles, home.ModuleThings{Module: "money", Source: fakeThings{
		{ID: "money.pot", Name: "Pot", Open: true}, {ID: "money.safe", Name: "Safe", Open: false},
	}})
	pot := fakeOutput("count", home.GoalChoice{Value: "1", Label: "Pot", Thing: "money.pot"})
	pot.Reveals = func(context.Context, home.GoalPicked, int64) ([][]string, error) {
		return [][]string{{"money.pot"}}, nil
	}
	src.Outputs = append(src.Outputs, pot)
	asked := &home.GoalUseQuery{}
	ts.Server.home.Src.GoalUser = fakeGoalUser{asked}
	kid := ts.Person(t, "Fi")
	items := []store.BoardItem{
		{ID: "a", Widget: "money.used", Cols: 2, Rows: 1},
		{ID: "b", Widget: "basics.note", Cols: 2, Rows: 1, Settings: []byte(`{"follow":"money.flow"}`)},
		{ID: "c", Widget: "basics.note", Cols: 2, Rows: 1, Settings: []byte(`{"follow":{"key":"zz.count","picked":{"which":["1"]}}}`)},
		{ID: "d", Widget: "basics.note", Cols: 2, Rows: 1, Settings: []byte(`{"follow":"nothing"}`)},
	}
	parent := func() *apitest.Client { return ts.AsParent(t) }
	plant(t, ts, "me."+itoa(kid.ID), items...)

	for _, tc := range []struct {
		name   string
		path   string
		client func() *apitest.Client
		status int
		tiles  int
		ask    home.GoalUseQuery
	}{
		{"a module with goals and tiles", "/modules/money/uses", parent, http.StatusOK, 2, home.GoalUseQuery{Module: "money"}},
		{"a module with no tiles", "/modules/chores/uses", parent, http.StatusOK, 0, home.GoalUseQuery{Module: "chores"}},
		{"a thing a pick names", "/visibility/money.pot/uses", parent, http.StatusOK, 1, home.GoalUseQuery{Thing: "money.pot"}},
		{"a thing nothing reads", "/visibility/money.safe/uses", parent, http.StatusOK, 0, home.GoalUseQuery{Thing: "money.safe"}},
		{"a kid", "/modules/money/uses", func() *apitest.Client { return ts.AsPerson(t, kid.ID) }, http.StatusForbidden, 0, home.GoalUseQuery{}},
		{"the wall", "/visibility/money.pot/uses", func() *apitest.Client { return ts.AsDevice(t) }, http.StatusForbidden, 0, home.GoalUseQuery{}},
		{"an unknown module", "/modules/nope/uses", parent, http.StatusNotFound, 0, home.GoalUseQuery{}},
		{"an unknown thing", "/visibility/money.nope/uses", parent, http.StatusNotFound, 0, home.GoalUseQuery{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*asked = home.GoalUseQuery{}
			resp := apitest.Do(t, tc.client(), http.MethodGet, "/api/v1"+tc.path, nil)
			apitest.WantStatus(t, resp, tc.status)
			if tc.status != http.StatusOK {
				return
			}
			got := apitest.Decode[wire.Uses](t, resp)
			if got.Tiles != tc.tiles || len(got.Goals) != 1 || got.Goals[0].ID != 7 || got.HiddenGoals != 1 {
				t.Errorf("answered %+v, want %d tiles", got, tc.tiles)
			}
			if *asked != tc.ask {
				t.Errorf("Goals was asked %+v, want %+v", *asked, tc.ask)
			}
		})
	}
}
