package httpapi

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A page is a thing like any other a parent can show or hide. Each reader
// is sent the pages they may open and no word of the rest: a parent every
// page, a child what is for everyone and what names them, the wall with
// nobody signed in only what is for everyone.
func TestPagesAreSentToWhoMaySeeThem(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent, wall := ts.AsParent(t), ts.AsDevice(t)
	fi, wren := ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	pages := func(c *apitest.Client) map[string][]string {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/modules", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		out := map[string][]string{}
		for _, m := range apitest.Decode[wire.ModuleList](t, resp).Modules {
			out[m.ID] = m.Pages
		}
		return out
	}
	want := func(who string, c *apitest.Client, module string, paths ...string) {
		t.Helper()
		if got := pages(c)[module]; !slices.Equal(got, append([]string{}, paths...)) {
			t.Fatalf("%s is sent the %s pages %v, want %v", who, module, got, paths)
		}
	}
	rule := func(thing string, in wire.VisibilityInput) {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+thing, in), http.StatusOK)
	}
	goals := []string{"/goals/year", "/goals/reset", "/goals/:personId?"}

	// They are listed for a parent with everything else that can be shown
	// or hidden: a page under the page it is reached from, Money's the
	// parents' own to begin with, and nothing for a module that is always on.
	listed := apitest.Decode[wire.Visibility](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/visibility", nil)).Things
	has := func(id, module, under string, open bool) bool {
		return slices.ContainsFunc(listed, func(thing wire.VisibleThing) bool {
			return thing.ID == id && thing.Module == module && thing.Parent == under && thing.IsOpen == open
		})
	}
	if !has("money.page", "money", "", false) || !has("money.page.kid", "money", "money.page", true) || !has("goals.page", "goals", "", true) ||
		!has("goals.page.year", "goals", "goals.page", true) || !has("meals.page.stock", "meals", "meals.page", true) ||
		slices.ContainsFunc(listed, func(thing wire.VisibleThing) bool {
			return thing.Module == "today" || thing.Module == "admin" || thing.Module == "me" && strings.Contains(thing.ID, ".page")
		}) {
		t.Fatalf("the pages as things: %+v", listed)
	}

	// With no rule: Money is the parents', and everything else is everyone's.
	want("a parent", parent, "money", "/money")
	want("the wall", wall, "money")
	// A child signed in as themselves is listed it: it is their own screen.
	want("a child", ts.AsPerson(t, fi), "money", "/money")
	want("a token that only reads", ts.AsService(t, "read"), "money")
	want("a token with the admin scope", ts.AsService(t, "admin"), "money", "/money")
	want("the wall", wall, "goals", goals...)
	want("the wall", wall, "today", "/today")
	apitest.WantStatus(t, apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/modules", nil), http.StatusUnauthorized)

	// Given to one child, it is his and still nobody else's.
	events := ts.Published(t)
	rule("money.page", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fi}})
	if got := events(); !slices.Equal(got, []string{"visibility.updated: visibility,modules,todos,people,dashboard,log,calendar,chores,goals,projects,contacts,house,movies,fitness,money,me,idle"}) {
		t.Fatalf("a rule on a page told %v", got)
	}
	want("the child it was given to", ts.AsPerson(t, fi), "money", "/money")
	want("another child", ts.AsPerson(t, wren), "money")
	want("the wall", wall, "money")
	want("a parent", parent, "money", "/money")

	// A page kept for the parents takes the pages under it with it, for
	// everyone but them; a rule on one of those is nearer, and wins.
	rule("goals.page", wire.VisibilityInput{Audience: "parents"})
	want("the wall", wall, "goals")
	want("a child", ts.AsPerson(t, fi), "goals")
	want("a parent", parent, "goals", goals...)
	rule("goals.page.year", wire.VisibilityInput{Audience: "everyone"})
	want("the wall", wall, "goals", "/goals/year")
	rule("goals.page.reset", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{wren}})
	want("the child it was given to", ts.AsPerson(t, wren), "goals", "/goals/year", "/goals/reset")
	want("another child", ts.AsPerson(t, fi), "goals", "/goals/year")

	// Back to how it starts.
	for _, thing := range []string{"goals.page", "goals.page.year", "goals.page.reset", "money.page"} {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/visibility/"+thing, nil), http.StatusNoContent)
	}
	want("the wall", wall, "goals", goals...)
	want("a child", ts.AsPerson(t, fi), "money", "/money")

	// A page that is always there cannot be taken away: a rule written
	// under the id it would have covers nothing.
	rule("today.page", wire.VisibilityInput{Audience: "parents"})
	rule("admin.page", wire.VisibilityInput{Audience: "parents"})
	want("the wall", wall, "today", "/today")
	// Admin's page is for a parent and the bare wall, and no rule changes it.
	want("the wall", wall, "admin", "/admin/*")
	want("a parent", parent, "admin", "/admin/*")

	// A module that is switched off has no pages for anyone.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/money", wire.ModuleInput{IsEnabled: false}), http.StatusOK)
	want("a parent, with Money off", parent, "money")
}

// Admin's page is a core module's page, and the only one marked
// ParentsOrWallOnly: GET /modules sends it to a parent and the bare wall, not
// to a signed-in kid or a token that only reads. Every other
// core page is still everyone's.
func TestAdminPageIsSentToParentsAndTheBareWall(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	_, _, fi := pinPeople(t, ts)
	device := ts.AsDevice(t)
	tests := []struct {
		name   string
		client *apitest.Client
		admin  bool
	}{
		{"a parent signed in", ts.AsParent(t), true},
		{"a token with the admin scope", ts.AsService(t, "admin"), true},
		{"a kid signed in", ts.AsPerson(t, fi.ID), false},
		{"a kid signed in at the wall", signedInOn(t, ts, device, fi.ID), false},
		{"the wall with nobody signed in", device, true},
		{"a token that only reads", ts.AsService(t, "read"), false},
		// A read refuses the header, so it makes nobody a parent.
		{"the wall with a parent's PIN in the header", withPIN(device, alexPIN), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			resp := apitest.Do(t, tt.client, http.MethodGet, "/api/v1/modules", nil)
			if tt.name == "the wall with a parent's PIN in the header" {
				if resp.StatusCode == http.StatusOK {
					t.Fatalf("a read with X-Parent-Pin answered %d, want a refusal", resp.StatusCode)
				}
				return
			}
			apitest.WantStatus(t, resp, http.StatusOK)
			got := map[string][]string{}
			for _, m := range apitest.Decode[wire.ModuleList](t, resp).Modules {
				got[m.ID] = m.Pages
			}
			if has := slices.Contains(got["admin"], "/admin/*"); has != tt.admin {
				t.Errorf("admin pages %v, want present: %v", got["admin"], tt.admin)
			}
			for module, path := range map[string]string{"today": "/today", "me": "/me/:personId"} {
				if !slices.Contains(got[module], path) {
					t.Errorf("%s pages %v lost %s", module, got[module], path)
				}
			}
		})
	}
	// A browser nobody enrolled is nobody: every read refuses it.
	apitest.WantStatus(t, apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/modules", nil), http.StatusUnauthorized)
}
