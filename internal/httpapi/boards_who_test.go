package httpapi

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A person arranges their own page unless a parent has locked it; a parent
// arranges anything; nobody else arranges anything. The server says so on
// the read (canArrange) and holds it on the write.
func TestBoardsAreArrangedByWhoMay(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	philip, winston := ts.Person(t, "Philip"), ts.Person(t, "Winston")
	parent := ts.AsParent(t)
	wall := ts.AsDevice(t)
	kid := ts.AsPerson(t, philip.ID)

	own := fmt.Sprintf("me.%d", philip.ID)
	brothers := fmt.Sprintf("me.%d", winston.ID)
	in := wire.BoardInput{Items: []wire.BoardItem{{ID: "chores.mine", Widget: "chores.mine", Size: "2x2"}}}

	// want asks the read and both writes of one board as one reader, and
	// holds all three to the same answer.
	want := func(who string, c *apitest.Client, key string, may bool) {
		t.Helper()
		got := apitest.Decode[wire.Board](t, apitest.Do(t, c, http.MethodGet, "/api/v1/boards/"+key, nil))
		if got.CanArrange != may {
			t.Errorf("%s reading %s: canArrange = %v, want %v", who, key, got.CanArrange, may)
		}
		put, del := http.StatusForbidden, http.StatusForbidden
		if may {
			put, del = http.StatusOK, http.StatusNoContent
		}
		resp := apitest.Do(t, c, http.MethodPut, "/api/v1/boards/"+key, in)
		if resp.StatusCode != put {
			t.Errorf("%s arranging %s: status %d, want %d", who, key, resp.StatusCode, put)
		}
		if may && !apitest.Decode[wire.Board](t, resp).CanArrange {
			t.Errorf("%s arranged %s and was told they may not", who, key)
		}
		resp = apitest.Do(t, c, http.MethodDelete, "/api/v1/boards/"+key, nil)
		if resp.StatusCode != del {
			t.Errorf("%s putting %s back: status %d, want %d", who, key, resp.StatusCode, del)
		}
	}

	// A parent: every board, their own or not.
	want("a parent", parent, "today", true)
	want("a parent", parent, own, true)

	// A child: their own page, and nothing else.
	want("a child", kid, own, true)
	want("a child", kid, brothers, false)
	want("a child", kid, "today", false)
	want("a child", kid, "money", false)

	// The wall with nobody signed in is nobody: it arranges nothing, not
	// even the page of the person whose face was tapped.
	want("the wall", wall, "today", false)
	want("the wall", wall, own, false)

	// A token is nobody too, unless it may do what a parent may.
	want("a write token", ts.AsService(t, "write"), "today", false)
	want("a write token", ts.AsService(t, "write"), own, false)
	want("an admin token", ts.AsService(t, "admin"), own, true)

	// A key that only looks like a person's page is the family's.
	want("a child", kid, "me.x", false)
	want("a child", kid, "me.0", false)
	want("a child", kid, own+".more", false)

	// A parent locks the child's page: the child no longer arranges it, the
	// parent still does, and the brother's page is as it was.
	lock := func(locked bool) {
		t.Helper()
		resp := apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/people/%d", philip.ID), wire.PersonInput{
			Name: philip.Name, Initial: philip.Initial, Color: philip.Color, Role: philip.Role,
			SortOrder: philip.SortOrder, Active: true, BoardLocked: locked,
		})
		apitest.WantStatus(t, resp, http.StatusOK)
		if got := apitest.Decode[wire.PersonDetail](t, resp); got.BoardLocked != locked {
			t.Fatalf("locking: boardLocked = %v, want %v", got.BoardLocked, locked)
		}
	}
	lock(true)
	want("a locked child", kid, own, false)
	want("a parent, of a locked page", parent, own, true)
	want("the brother", ts.AsPerson(t, winston.ID), brothers, true)

	// A refused arrangement left nothing behind.
	if got := apitest.Decode[wire.Board](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/boards/"+own, nil)); got.IsArranged {
		t.Errorf("a refused arrangement was kept: %+v", got)
	}

	// Unlocked again, it is theirs again.
	lock(false)
	want("an unlocked child", ts.AsPerson(t, philip.ID), own, true)

	// A child cannot unlock themselves: people are a parent's to change.
	resp := apitest.Do(t, ts.AsPerson(t, philip.ID), http.MethodPut, fmt.Sprintf("/api/v1/people/%d", philip.ID),
		wire.PersonInput{Name: philip.Name, Initial: philip.Initial, Color: philip.Color, Role: philip.Role, Active: true})
	apitest.WantStatus(t, resp, http.StatusForbidden)
}
