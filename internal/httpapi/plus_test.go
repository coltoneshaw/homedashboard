package httpapi

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const plusPath = "/api/v1/plus"

func plusOf(t *testing.T, c *apitest.Client) []wire.PlusAction {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, plusPath, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.PlusActions](t, resp).Actions
}

// A parent's list is kept in order, ids the server has never heard of
// included, and every reader of the wall gets it.
func TestAParentOrdersThePlusButton(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	_, _, fi := pinPeople(t, ts)
	wall := ts.AsDevice(t)
	if got := plusOf(t, wall); got == nil || len(got) != 0 {
		t.Fatalf("before anyone sets it = %#v, want an empty list", got)
	}
	want := []wire.PlusAction{
		{ID: "meals.grocery", On: true},
		{ID: "me.todo", On: false},
		{ID: "nobody.knowsThis", On: true},
	}
	resp := apitest.Do(t, ts.AsParent(t), http.MethodPut, plusPath, wire.PlusActions{Actions: want})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.PlusActions](t, resp).Actions; !slices.Equal(got, want) {
		t.Errorf("put answered %v, want %v", got, want)
	}
	readers := map[string]*apitest.Client{
		"the bare wall": wall, "a kid": signedInOn(t, ts, wall, fi.ID), "a parent": ts.AsParent(t),
	}
	for name, c := range readers {
		if got := plusOf(t, c); !slices.Equal(got, want) {
			t.Errorf("%s reads %v, want %v", name, got, want)
		}
	}
}

// A list with an id whose module is off is saved and read back unchanged: the
// entry and its place are kept.
func TestPlusKeepsAnOffModulesEntry(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		list []wire.PlusAction
	}{
		{"offered, in the middle", []wire.PlusAction{{ID: "me.todo", On: true}, {ID: "meals.grocery", On: true}, {ID: "me.log", On: true}}},
		{"hidden, first", []wire.PlusAction{{ID: "meals.grocery"}, {ID: "me.todo", On: true}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			parent := ts.AsParent(t)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/meals",
				wire.ModuleInput{IsEnabled: false}), http.StatusOK)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, plusPath,
				wire.PlusActions{Actions: tc.list}), http.StatusOK)
			if got := plusOf(t, parent); !slices.Equal(got, tc.list) {
				t.Errorf("read back %v, want %v", got, tc.list)
			}
		})
	}
}

func TestOnlyAParentChangesThePlusButton(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, _, fi := pinPeople(t, ts)
	wall := ts.AsDevice(t)
	body := wire.PlusActions{Actions: []wire.PlusAction{{ID: "me.todo", On: true}}}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, plusPath, body), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, signedInOn(t, ts, wall, fi.ID), http.MethodPut, plusPath, body), http.StatusForbidden)

	apitest.WantStatus(t, apitest.Do(t, signedInOn(t, ts, wall, alex.ID), http.MethodPut, "/api/v1/session/lock",
		wire.ScreenLock{IsLocked: true}), http.StatusOK)
	// A parent's route asks for a parent before the lock is looked at.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, plusPath, body), http.StatusForbidden)
	if got := plusOf(t, wall); len(got) != 0 {
		t.Errorf("refused writes left %v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, withPIN(wall, alexPIN), http.MethodPut, plusPath, body), http.StatusOK)
}

func TestABadPlusListIsRefused(t *testing.T) {
	t.Parallel()
	many := make([]wire.PlusAction, 65)
	for i := range many {
		many[i] = wire.PlusAction{ID: "me.a" + strconv.Itoa(i)}
	}
	tests := []struct {
		name string
		body any
	}{
		{"twice", wire.PlusActions{Actions: []wire.PlusAction{{ID: "me.todo"}, {ID: "me.todo", On: true}}}},
		{"no dot", wire.PlusActions{Actions: []wire.PlusAction{{ID: "todo"}}}},
		{"two dots", wire.PlusActions{Actions: []wire.PlusAction{{ID: "me.to.do"}}}},
		{"capital module", wire.PlusActions{Actions: []wire.PlusAction{{ID: "Me.todo"}}}},
		{"too long", wire.PlusActions{Actions: []wire.PlusAction{{ID: "me" + strings.Repeat("e", 28) + "." + strings.Repeat("a", 34)}}}},
		{"too many", wire.PlusActions{Actions: many}},
		{"no list", map[string]any{}},
		{"null list", map[string]any{"actions": nil}},
		{"no on", map[string]any{"actions": []any{map[string]any{"id": "me.todo"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			parent := ts.AsParent(t)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, plusPath, tc.body), http.StatusUnprocessableEntity)
			if got := plusOf(t, parent); len(got) != 0 {
				t.Errorf("a refused list left %v", got)
			}
		})
	}
}
