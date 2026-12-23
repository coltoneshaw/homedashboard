package httpapi

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const madeBoards = "/api/v1/made-boards"

func TestMadeBoardsFollowVisibility(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi, wren := ts.Person(t, "Fi"), ts.Person(t, "Wren")
	parent, wall := ts.AsParent(t), ts.AsDevice(t)
	kid, other := ts.AsPerson(t, fi.ID), ts.AsPerson(t, wren.ID)

	// Making is a parent's alone.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Garden"}), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Garden"}), http.StatusForbidden)

	resp := apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "  Garden plans "})
	apitest.WantStatus(t, resp, http.StatusCreated)
	garden := apitest.Decode[wire.MadeBoard](t, resp)
	if garden.Key != "garden-plans" || garden.Name != "Garden plans" {
		t.Fatalf("made: %+v", garden)
	}
	path := "/api/v1/boards/" + garden.Key
	in := wire.BoardInput{Items: []wire.BoardItem{{ID: "chores.mine", Widget: "chores.mine", Size: "2x2"}}}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, path, in), http.StatusOK)

	// It starts for parents alone: nobody else is told it exists.
	list := func(c *apitest.Client) []string {
		t.Helper()
		got := apitest.Decode[wire.MadeBoardList](t, apitest.Do(t, c, http.MethodGet, madeBoards, nil)).Boards
		keys := make([]string, 0, len(got))
		for _, b := range got {
			keys = append(keys, b.Key)
		}
		return keys
	}
	for who, c := range map[string]*apitest.Client{"wall": wall, "kid": kid, "other": other} {
		if got := list(c); len(got) != 0 {
			t.Errorf("%s was listed %v", who, got)
		}
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, path, nil), http.StatusNotFound)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, path, in), http.StatusNotFound)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, path, nil), http.StatusNotFound)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, madeBoards+"/"+garden.Key, wire.MadeBoardRename{Name: "x"}), http.StatusNotFound)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, madeBoards+"/"+garden.Key, nil), http.StatusNotFound)
	}
	if got := list(parent); !slices.Equal(got, []string{"garden-plans"}) {
		t.Fatalf("parent: %v", got)
	}

	// It is a thing in Admin, Visibility.
	vis := apitest.Decode[wire.Visibility](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/visibility", nil))
	found := false
	for _, th := range vis.Things {
		if th.ID == "board.garden-plans" && th.Name == "Garden plans" && !th.IsOpen {
			found = true
		}
	}
	if !found {
		t.Fatalf("not in visibility: %+v", vis.Things)
	}

	// Give it to one child.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/board.garden-plans",
		wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fi.ID}}), http.StatusOK)
	if got := list(kid); !slices.Equal(got, []string{"garden-plans"}) {
		t.Fatalf("the named child: %v", got)
	}
	if got := list(wall); len(got) != 0 {
		t.Fatalf("wall: %v", got)
	}
	if got := list(other); len(got) != 0 {
		t.Fatalf("other child: %v", got)
	}
	read := apitest.Decode[wire.Board](t, apitest.Do(t, kid, http.MethodGet, path, nil))
	if len(read.Items) != 1 || read.CanArrange {
		t.Fatalf("the child reads: %+v", read)
	}
	apitest.WantStatus(t, apitest.Do(t, other, http.MethodGet, path, nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, path, nil), http.StatusNotFound)

	// A child who may see it may not arrange, rename or remove it.
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPut, path, in), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodDelete, path, nil), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPut, madeBoards+"/garden-plans", wire.MadeBoardRename{Name: "Mine"}), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodDelete, madeBoards+"/garden-plans", nil), http.StatusForbidden)
	if got := list(parent); !slices.Equal(got, []string{"garden-plans"}) {
		t.Fatalf("after refused writes: %v", got)
	}

	// Rename keeps the key and the rule.
	renamed := apitest.Decode[wire.MadeBoard](t, apitest.Do(t, parent, http.MethodPut, madeBoards+"/garden-plans", wire.MadeBoardRename{Name: "Yard"}))
	if renamed.Key != "garden-plans" || renamed.Name != "Yard" {
		t.Fatalf("renamed: %+v", renamed)
	}
	if got := list(kid); !slices.Equal(got, []string{"garden-plans"}) {
		t.Fatalf("rule lost on rename: %v", got)
	}
}

func TestMadeBoardNames(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	// "" and 41 characters are refused by the schema, the rest by the module.
	for _, name := range []string{"", "   ", "x\ny", fmt.Sprintf("%041d", 0)} {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: name}), http.StatusUnprocessableEntity)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: fmt.Sprintf("%040d", 0)}), http.StatusCreated)

	// A name that would take an address something else has gets another one.
	keys := map[string]bool{}
	for _, name := range []string{"Today", "Money", "Same", "Same", "same!"} {
		b := apitest.Decode[wire.MadeBoard](t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: name}))
		if keys[b.Key] || b.Key == "today" || b.Key == "money" {
			t.Errorf("%q was given %q", name, b.Key)
		}
		keys[b.Key] = true
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, madeBoards+"/nothing", wire.MadeBoardRename{Name: "A"}), http.StatusNotFound)
	b := apitest.Decode[wire.MadeBoardList](t, apitest.Do(t, parent, http.MethodGet, madeBoards, nil))
	for _, name := range []string{"", " ", fmt.Sprintf("%041d", 0)} {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, madeBoards+"/"+b.Boards[0].Key, wire.MadeBoardRename{Name: name}), http.StatusUnprocessableEntity)
	}
}

func TestMadeBoardEveryoneAtMakeTime(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent, wall := ts.AsParent(t), ts.AsDevice(t)
	b := apitest.Decode[wire.MadeBoard](t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Family", Everyone: true}))
	got := apitest.Decode[wire.MadeBoardList](t, apitest.Do(t, wall, http.MethodGet, madeBoards, nil))
	if len(got.Boards) != 1 || got.Boards[0].Key != b.Key {
		t.Fatalf("wall: %+v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, "/api/v1/boards/"+b.Key, nil), http.StatusOK)
	// The wall may see it but not arrange it.
	in := wire.BoardInput{Items: []wire.BoardItem{}}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/boards/"+b.Key, in), http.StatusForbidden)
}

func TestRemovingABoardLeavesOtherDataAlone(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi := ts.Person(t, "Fi")
	parent, kid := ts.AsParent(t), ts.AsPerson(t, fi.ID)
	a := apitest.Decode[wire.MadeBoard](t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "One", Everyone: true}))
	b := apitest.Decode[wire.MadeBoard](t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Two", Everyone: true}))
	in := wire.BoardInput{Items: []wire.BoardItem{{ID: "chores.mine", Widget: "chores.mine", Size: "2x2"}}}
	for _, k := range []string{a.Key, b.Key, "today"} {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+k, in), http.StatusOK)
	}
	events := ts.Published(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, madeBoards+"/"+a.Key, nil), http.StatusNoContent)
	if got := events(); len(got) == 0 {
		t.Fatal("nothing was published")
	}

	// It is gone: not listed, not read, and its rule is gone with it.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, madeBoards+"/"+a.Key, nil), http.StatusNotFound)
	if l := apitest.Decode[wire.MadeBoardList](t, apitest.Do(t, kid, http.MethodGet, madeBoards, nil)); len(l.Boards) != 1 || l.Boards[0].Key != b.Key {
		t.Fatalf("list: %+v", l)
	}
	if got := apitest.Decode[wire.Board](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/boards/"+a.Key, nil)); got.IsArranged {
		t.Fatalf("arrangement kept: %+v", got)
	}
	vis := apitest.Decode[wire.Visibility](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/visibility", nil))
	for _, r := range vis.Rules {
		if r.Thing == "board."+a.Key {
			t.Fatalf("rule kept: %+v", r)
		}
	}
	// The other board, its rule and Today are as they were.
	for _, k := range []string{b.Key, "today"} {
		if got := apitest.Decode[wire.Board](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/boards/"+k, nil)); len(got.Items) != 1 {
			t.Fatalf("%s: %+v", k, got)
		}
	}
	if len(vis.Rules) != 1 || vis.Rules[0].Thing != "board."+b.Key {
		t.Fatalf("rules: %+v", vis.Rules)
	}
}
