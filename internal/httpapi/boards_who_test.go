package httpapi

import (
	"fmt"
	"net/http"
	"net/netip"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A person arranges their own page unless a parent has locked it; a parent
// arranges anything; nobody else arranges anything. The server says so on
// the read (canArrange) and holds it on the write.
func TestBoardsAreArrangedByWhoMay(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi, wren := ts.Person(t, "Fi"), ts.Person(t, "Wren")
	parent := ts.AsParent(t)
	wall := ts.AsDevice(t)
	kid := ts.AsPerson(t, fi.ID)

	own := fmt.Sprintf("me.%d", fi.ID)
	brothers := fmt.Sprintf("me.%d", wren.ID)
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
	want("a child", kid, "calendar", false)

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
		resp := apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/people/%d", fi.ID), wire.PersonInput{
			Name: fi.Name, Initial: fi.Initial, Color: fi.Color, Role: fi.Role,
			SortOrder: fi.SortOrder, Active: true, BoardLocked: locked,
		})
		apitest.WantStatus(t, resp, http.StatusOK)
		if got := apitest.Decode[wire.PersonDetail](t, resp); got.BoardLocked != locked {
			t.Fatalf("locking: boardLocked = %v, want %v", got.BoardLocked, locked)
		}
	}
	lock(true)
	want("a locked child", kid, own, false)
	want("a parent, of a locked page", parent, own, true)
	want("the brother", ts.AsPerson(t, wren.ID), brothers, true)

	// A refused arrangement left nothing behind.
	if got := apitest.Decode[wire.Board](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/boards/"+own, nil)); got.IsArranged {
		t.Errorf("a refused arrangement was kept: %+v", got)
	}

	// Unlocked again, it is theirs again.
	lock(false)
	want("an unlocked child", ts.AsPerson(t, fi.ID), own, true)

	// A child cannot unlock themselves: people are a parent's to change.
	resp := apitest.Do(t, ts.AsPerson(t, fi.ID), http.MethodPut, fmt.Sprintf("/api/v1/people/%d", fi.ID),
		wire.PersonInput{Name: fi.Name, Initial: fi.Initial, Color: fi.Color, Role: fi.Role, Active: true})
	apitest.WantStatus(t, resp, http.StatusForbidden)
}

// A kid arranging a board only a parent may arrange is told a parent is
// needed, where a parent could step in at the screen: a kid on a wall. A kid
// on their own phone and a token get the plain 403.
func TestArrangingARefusedBoardSaysParentNeededOnlyWhereAParentCouldStepIn(t *testing.T) {
	t.Parallel()
	const secret = "0123456789abcdef0123456789abcdef"
	ts := newTestServer(t, func(cfg *auth.Config) {
		cfg.SSOEnabled = true
		cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
		cfg.SSOProxySecret = secret
		cfg.SSOSecretHeader = "X-HD-Proxy-Secret"
		cfg.SSOUserHeader = "X-authentik-username"
		cfg.SSOGroupsHeader = "X-authentik-groups"
		cfg.SSOParentGroup = "dashboard-parents"
	})
	subject := "pip"
	if _, err := ts.DB.PersonCreate(t.Context(), store.PersonParams{
		Name: "Pip", Initial: "P", Color: "#0c8599", Role: "kid", SSOSubject: &subject, SortOrder: 9, Active: true,
	}); err != nil {
		t.Fatal(err)
	}
	fi := ts.Person(t, "Fi")
	in := wire.BoardInput{Items: []wire.BoardItem{{ID: "chores.mine", Widget: "chores.mine", Size: "2x2"}}}
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		status int
		typ    string
	}{
		{"a kid on a wall", func() *apitest.Client { return ts.AsPerson(t, fi.ID) }, http.StatusForbidden, kit.ParentNeeded},
		{"a kid on their own phone", func() *apitest.Client {
			return ts.Anonymous().With("X-HD-Proxy-Secret", secret).
				With("X-authentik-username", subject).With("X-authentik-groups", "family")
		}, http.StatusForbidden, ""},
		{"a write token", func() *apitest.Client { return ts.AsService(t, auth.ScopeWrite) }, http.StatusForbidden, ""},
		{"a parent", func() *apitest.Client { return ts.AsParent(t) }, http.StatusOK, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, tc.client(), http.MethodPut, "/api/v1/boards/today", in)
			if resp.StatusCode != tc.status {
				t.Fatalf("status %d, want %d", resp.StatusCode, tc.status)
			}
			if tc.status == http.StatusOK {
				return
			}
			problem := apitest.Decode[struct {
				Type string `json:"type"`
			}](t, resp)
			if problem.Type != tc.typ {
				t.Errorf("type %q, want %q", problem.Type, tc.typ)
			}
		})
	}
}
