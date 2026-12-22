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
	if got := events(); !slices.Equal(got, []string{"visibility.updated: visibility,modules,calendar,chores,goals,money"}) {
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
