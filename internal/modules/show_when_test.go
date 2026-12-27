package modules_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestATileShowsWhenARealNumberSays drives a showWhen tile on a kid's page
// through the listed modules, over the server: the parent saves it on
// Chores' stars, and each reader is sent it, and told shown or hidden,
// exactly as they may read the stars. The wall with nobody signed in reads
// it as the kid does, a locked wall too, with no PIN; the page set to the
// kid alone takes it from the wall, the page set to the parents takes it
// from the kid as well, and the module switched off takes it from both and
// tells a parent why.
func TestATileShowsWhenARealNumberSays(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	var kidID int64
	for _, p := range env.People(t) {
		if p.Role == auth.RoleKid && p.Active {
			kidID = p.ID
			break
		}
	}
	if kidID == 0 {
		t.Fatal("no kid in the seeded family")
	}
	parent, kid := env.AsParent(t), env.AsPerson(t, kidID)
	wall, locked := env.AsDevice(t), env.AsLockedWall(t)
	key := fmt.Sprintf("me.%d", kidID)
	big := int64(1_000_000_000_000)
	when := func(id, test string) wire.BoardItem {
		return wire.BoardItem{ID: id, Widget: "basics.note", Size: "2x1", ShowWhen: &wire.ShowWhen{
			Ask:  wire.OutputAsk{Key: "chores.stars"},
			Test: test, ValueMilli: &big, WhileOff: store.WhileOffCloseUp,
		}}
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key,
		wire.BoardInput{Items: []wire.BoardItem{when("under", store.ShowUnder), when("over", store.ShowOver)}}), http.StatusOK)
	ok := func(method, path string, body any) {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, parent, method, path, body), http.StatusOK)
	}
	both := map[string]wire.ShownState{"under": {State: "shown"}, "over": {State: "hidden"}}
	none := map[string]wire.ShownState{}
	off := map[string]wire.ShownState{"under": {State: "unknown", Reason: "off"}, "over": {State: "unknown", Reason: "off"}}
	steps := []struct {
		name                string
		change              func()
		kid, wall, asParent map[string]wire.ShownState
	}{
		{"as saved", func() {}, both, both, both},
		{"the page for the kid alone", func() {
			ok(http.MethodPut, "/api/v1/visibility/chores.page", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{kidID}})
		}, both, none, both},
		{"the page set to the parents", func() {
			ok(http.MethodPut, "/api/v1/visibility/chores.page", wire.VisibilityInput{Audience: "parents"})
		}, none, none, both},
		{"the page opened again", func() {
			ok(http.MethodPut, "/api/v1/visibility/chores.page", wire.VisibilityInput{Audience: "everyone"})
		}, both, both, both},
		{"the module off", func() {
			ok(http.MethodPut, "/api/v1/modules/chores", wire.ModuleInput{IsEnabled: false})
		}, none, none, off},
		{"the module on", func() {
			ok(http.MethodPut, "/api/v1/modules/chores", wire.ModuleInput{IsEnabled: true})
		}, both, both, both},
	}
	for _, step := range steps {
		step.change()
		for _, r := range []struct {
			who  string
			c    *apitest.Client
			want map[string]wire.ShownState
		}{{"kid", kid, step.kid}, {"wall", wall, step.wall}, {"locked wall", locked, step.wall}, {"parent", parent, step.asParent}} {
			resp := apitest.Do(t, r.c, http.MethodGet, "/api/v1/boards/"+key, nil)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("%s, %s: read the board: %d", step.name, r.who, resp.StatusCode)
			}
			b := apitest.Decode[wire.Board](t, resp)
			got := map[string]wire.ShownState{}
			for _, it := range b.Items {
				if it.Shown == nil {
					t.Errorf("%s, %s: %s is sent with no shown", step.name, r.who, it.ID)
					continue
				}
				got[it.ID] = *it.Shown
			}
			if fmt.Sprint(got) != fmt.Sprint(r.want) {
				t.Errorf("%s, %s: got %v, want %v", step.name, r.who, got, r.want)
			}
		}
	}
}
