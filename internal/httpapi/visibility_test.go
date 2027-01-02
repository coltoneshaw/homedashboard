package httpapi

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestVisibility(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	wall := ts.AsDevice(t)
	events := ts.Published(t)
	kid := ts.People(t)[len(ts.People(t))-1]

	// What can be shown and to whom is the parents' to read as well as to say.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, "/api/v1/visibility", nil), http.StatusForbidden)
	got := apitest.Decode[wire.Visibility](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/visibility", nil))
	if len(got.Rules) != 0 {
		t.Fatalf("before any rule: %+v", got)
	}

	in := wire.VisibilityInput{Audience: "people", PersonIDs: []int64{kid.ID}}

	// Only a parent says who sees what.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/visibility/c-kids", in), http.StatusForbidden)
	if got := events(); len(got) != 0 {
		t.Fatalf("a refused write published %v", got)
	}

	resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/c-kids", in)
	apitest.WantStatus(t, resp, http.StatusOK)
	saved := apitest.Decode[wire.Visibility](t, resp)
	if len(saved.Rules) != 1 || saved.Rules[0].Thing != "c-kids" || !slices.Equal(saved.Rules[0].PersonIDs, []int64{kid.ID}) {
		t.Fatalf("saved: %+v", saved)
	}
	if got := events(); !slices.Equal(got, []string{"visibility.updated: visibility,modules,todos,people,dashboard,log,calendar,chores,goals,contacts,projects,house,movies,fitness,money,me,idle"}) {
		t.Fatalf("events: %v", got)
	}

	got = apitest.Decode[wire.Visibility](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/visibility", nil))
	if len(got.Rules) != 1 || got.Rules[0].Audience != "people" {
		t.Fatalf("read back: %+v", got)
	}

	ghost := wire.VisibilityInput{Audience: "people", PersonIDs: []int64{kid.ID + 999}}
	if got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/c-kids", ghost), http.StatusConflict); got != "One of those people is not in the family." {
		t.Fatalf("detail %q", got)
	}
	nobody := wire.VisibilityInput{Audience: "friends"}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/c-kids", nobody), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/Not%20A%20Thing", in), http.StatusUnprocessableEntity)
	if got := events(); len(got) != 0 {
		t.Fatalf("refused writes published %v", got)
	}

	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/visibility/c-kids", nil), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/visibility/c-kids", nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/visibility/c-kids", nil), http.StatusNotFound)
}

// TestVisibilityListsWhatTheServerApplies holds the listing's effective
// audience to what a child is actually sent: an open page under a closed one
// is for everyone, a rule on the child wins over one above it, and a rule
// equal to what is inherited is still written.
func TestVisibilityListsWhatTheServerApplies(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	kid := ts.People(t)[len(ts.People(t))-1]

	thing := func(v wire.Visibility, id string) wire.VisibleThing {
		t.Helper()
		for _, th := range v.Things {
			if th.ID == id {
				return th
			}
		}
		t.Fatalf("no thing %s in %+v", id, v.Things)
		return wire.VisibleThing{}
	}
	read := func() wire.Visibility {
		return apitest.Decode[wire.Visibility](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/visibility", nil))
	}
	put := func(id, audience string, people ...int64) {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+id,
			wire.VisibilityInput{Audience: audience, PersonIDs: people}), http.StatusOK)
	}

	// Money's page is closed and the child's own screen under it is open:
	// the screen is its own answer, with no rule above it.
	v := read()
	if top := thing(v, "money.page"); top.Effective.Audience != "parents" || top.Rule != nil {
		t.Fatalf("money page: %+v", top)
	}
	if own := thing(v, "money.page.kid"); own.Effective.Audience != "everyone" || own.InheritedFrom != "" || own.Rule != nil {
		t.Fatalf("child's own screen: %+v", own)
	}

	// A rule above reaches what has none, and says where it came from.
	put("money.page", "people", kid.ID)
	v = read()
	if own := thing(v, "money.page.kid"); own.Effective.Audience != "people" ||
		!slices.Equal(own.Effective.PersonIDs, []int64{kid.ID}) || own.InheritedFrom != "money.page" || own.Rule != nil {
		t.Fatalf("a rule on money.page did not reach the screen under it: %+v", own)
	}
	put("money.page", "parents")
	put("money.page.kid", "parents")
	own := thing(read(), "money.page.kid")
	if own.Rule == nil || own.Rule.Audience != "parents" || own.Effective.Audience != "parents" || own.InheritedFrom != "" {
		t.Fatalf("pinned: %+v", own)
	}

	// A rule equal to what would be inherited is still kept, and clearing it
	// goes back to inheriting.
	put("money.page", "everyone")
	put("money.page.kid", "everyone")
	own = thing(read(), "money.page.kid")
	if own.Rule == nil || own.Rule.Audience != "everyone" {
		t.Fatalf("an equal rule was not written: %+v", own)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/visibility/money.page.kid", nil), http.StatusNoContent)
	own = thing(read(), "money.page.kid")
	if own.Rule != nil || own.Effective.Audience != "everyone" || own.InheritedFrom != "money.page" {
		t.Fatalf("cleared: %+v", own)
	}
}
