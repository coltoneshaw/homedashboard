package kit_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// aWriteOf is the context of a write by a module's operation, as the
// platform hands it to the handler.
func aWriteOf(t *testing.T, module string) context.Context {
	t.Helper()
	ctx, _ := kit.WithLogLines(t.Context(), module)
	return ctx
}

// showIn asks kit.Show in a transaction of its own.
func showIn(ctx context.Context, db *store.DB, a kit.Audience, chain ...string) error {
	return db.InTx(ctx, func(tx store.Tx) error { return kit.Show(ctx, tx, a, true, chain...) })
}

func newPerson(t *testing.T, db *store.DB, name, color, role string, active bool) int64 {
	t.Helper()
	p, err := db.PersonCreate(t.Context(), store.PersonParams{
		Name: name, Initial: name[:1], Color: color, Role: role, Active: active,
	})
	if err != nil {
		t.Fatalf("person %s: %v", name, err)
	}
	return p.ID
}

// In a request an everyone rule is Everyone: Show writes no row for either.
func TestShowWritesNoEveryoneRow(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	cases := []struct {
		name  string
		a     kit.Audience
		thing string
	}{
		{"everyone", kit.Everyone(), "goals.goal.21"},
		{"an everyone rule", kit.EveryoneRule(), "goals.goal.22"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := showIn(aWriteOf(t, "goals"), db, tc.a, tc.thing, "goals.container.2"); err != nil {
				t.Fatalf("show: %v", err)
			}
			held, err := store.VisibilityRulesOf(t.Context(), db, []string{tc.thing})
			if err != nil || len(held) != 0 {
				t.Errorf("rules %v, %v; want none", held, err)
			}
		})
	}
}

// A thing shown to the parents as it is made is the parents' alone: every
// kind of reader is asked.
func TestShowParentsOnlyHoldsForEveryReader(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	kid := newPerson(t, db, "Wren", "#9ec9ff", auth.RoleKid, true)
	ctx := aWriteOf(t, "goals")
	if err := showIn(ctx, db, kit.ParentsOnly(), "goals.goal.1", "goals.container.1"); err != nil {
		t.Fatalf("show: %v", err)
	}
	// What it is in is for everyone; the rule on the thing is nearer.
	if err := db.VisibilityPut(t.Context(), store.VisibilityRule{Thing: "goals.container.1", Audience: store.AudienceEveryone}); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		viewer auth.Principal
		want   bool
	}{
		{"a parent by PIN", auth.Principal{Kind: auth.KindPIN, Role: auth.RoleParent, PersonID: 1}, true},
		{"a parent through the proxy", auth.Principal{Kind: auth.KindSSO, Role: auth.RoleParent}, true},
		{"an admin token", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin}, true},
		{"the wall", theWall, false},
		{"a kid by PIN", auth.Principal{Kind: auth.KindPIN, Role: auth.RoleKid, PersonID: kid}, false},
		{"a kid through the proxy", auth.Principal{Kind: auth.KindSSO, Role: auth.RoleKid, PersonID: kid}, false},
		{"a token that writes", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeWrite}, false},
		{"a token that reads", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeRead}, false},
		{"nobody", auth.Principal{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sight, err := kit.SeesAs(t.Context(), db, tt.viewer)
			if err != nil {
				t.Fatal(err)
			}
			if got := sight.Can(true, "goals.goal.1", "goals.container.1"); got != tt.want {
				t.Fatalf("can = %v, want %v", got, tt.want)
			}
			if !sight.Can(true, "goals.goal.2", "goals.container.1") {
				t.Fatal("a goal beside it with no rule was kept back")
			}
		})
	}
}

// The rule is in the transaction: a create that fails after Show leaves no
// rule, and a reader whose Sight was read before the create committed is not
// shown the thing by the rule above it once its row is there.
func TestShowIsInTheTransaction(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := aWriteOf(t, "goals")
	broke := errors.New("the row would not go in")
	err := db.InTx(ctx, func(tx store.Tx) error {
		if err := kit.Show(ctx, tx, kit.LockedToParents(), true, "goals.goal.7", "goals.container.1"); err != nil {
			return err
		}
		return broke
	})
	if !errors.Is(err, broke) {
		t.Fatalf("create: %v, want its own failure", err)
	}
	if rules, _ := db.VisibilityList(t.Context()); len(rules) != 0 {
		t.Fatalf("a failed create left rules %+v", rules)
	}

	// A reader reads its Sight; the thing and its rule commit together; the
	// reader then reads the row and asks about it.
	wall, err := kit.SeesAs(t.Context(), db, theWall)
	if err != nil {
		t.Fatal(err)
	}
	if !wall.Can(true, "goals.container.1") {
		t.Fatal("the wall could not see the container")
	}
	if err := showIn(ctx, db, kit.ParentsOnly(), "goals.goal.8", "goals.container.1"); err != nil {
		t.Fatalf("show: %v", err)
	}
	if wall.Can(true, "goals.goal.8", "goals.container.1") {
		t.Fatal("a Sight read before the create was shown the new thing by the rule above it")
	}
}

// Show only narrows, only at creation, and only a module's own thing.
func TestShowRefuses(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	wren := newPerson(t, db, "Wren", "#9ec9ff", auth.RoleKid, true)
	fi := newPerson(t, db, "Fi", "#ffb3c7", auth.RoleKid, true)
	gone := newPerson(t, db, "Old", "#c3e88d", auth.RoleKid, false)
	if err := db.VisibilityPut(t.Context(), store.VisibilityRule{Thing: "goals.container.wren", Audience: store.AudiencePeople, PersonIDs: []int64{wren}}); err != nil {
		t.Fatal(err)
	}
	if err := db.VisibilityPut(t.Context(), store.VisibilityRule{Thing: "goals.goal.taken", Audience: store.AudienceEveryone}); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		// module is whose write it is, "" for none.
		module string
		a      kit.Audience
		chain  []string
		want   error
		status int
	}{
		{"another module's thing", "goals", kit.ParentsOnly(), []string{"money.group.x"}, kit.ErrNotYours, 0},
		{"a module whose id is a prefix", "goal", kit.ParentsOnly(), []string{"goals.goal.1"}, kit.ErrNotYours, 0},
		{"outside a write", "", kit.ParentsOnly(), []string{"goals.goal.1"}, kit.ErrNotYours, 0},
		{"no thing", "goals", kit.ParentsOnly(), nil, kit.ErrNotYours, 0},
		{"a thing that has a rule", "goals", kit.ParentsOnly(), []string{"goals.goal.taken"}, store.ErrConflict, 0},
		{"someone no longer in the family", "goals", kit.OnlyPeople(gone), []string{"goals.goal.2"}, nil, http.StatusUnprocessableEntity},
		{"someone who is not there", "goals", kit.OnlyPeople(99999), []string{"goals.goal.3"}, nil, http.StatusUnprocessableEntity},
		{
			"someone who cannot see what it is in", "goals", kit.OnlyPeople(fi),
			[]string{"goals.goal.4", "goals.container.wren"},
			nil, http.StatusUnprocessableEntity,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			if tt.module != "" {
				ctx = aWriteOf(t, tt.module)
			}
			err := showIn(ctx, db, tt.a, tt.chain...)
			if err == nil {
				t.Fatal("show was not refused")
			}
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Fatalf("show: %v, want %v", err, tt.want)
			}
			if tt.status != 0 {
				var se huma.StatusError
				var refused home.Refused
				got := 0
				switch {
				case errors.As(err, &se):
					got = se.GetStatus()
				case errors.As(err, &refused):
					got = http.StatusConflict
				}
				if got != tt.status {
					t.Fatalf("show: %v, want a %d", err, tt.status)
				}
			}
		})
	}
	rules, err := db.VisibilityList(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 2 || rules[1].Thing != "goals.goal.taken" || rules[1].Audience != store.AudienceEveryone {
		t.Fatalf("a refused show changed the rules: %+v", rules)
	}
}

// What Show may write: everyone writes nothing, people names who may see
// what it is in, and Forget takes the rule away with the thing.
func TestShowWrites(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	wren := newPerson(t, db, "Wren", "#9ec9ff", auth.RoleKid, true)
	ctx := aWriteOf(t, "goals")
	if err := showIn(ctx, db, kit.Everyone(), "goals.goal.1"); err != nil {
		t.Fatal(err)
	}
	if err := showIn(ctx, db, kit.OnlyPeople(wren, wren), "goals.goal.2"); err != nil {
		t.Fatal(err)
	}
	if err := showIn(ctx, db, kit.LockedToParents(), "goals.goal.3"); err != nil {
		t.Fatal(err)
	}
	rules, err := db.VisibilityList(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("[{goals.goal.2 people [%d] false} {goals.goal.3 parents [] true}]", wren)
	if got := fmt.Sprint(rules); got != want {
		t.Fatalf("rules %s, want %s", got, want)
	}
	err = db.InTx(ctx, func(tx store.Tx) error { return kit.Forget(ctx, tx, "goals.goal.3") })
	if err != nil {
		t.Fatal(err)
	}
	err = db.InTx(ctx, func(tx store.Tx) error { return kit.Forget(ctx, tx, "money.goal.3") })
	if !errors.Is(err, kit.ErrNotYours) {
		t.Fatalf("forget another module's thing: %v", err)
	}
	if rules, _ := db.VisibilityList(t.Context()); len(rules) != 1 {
		t.Fatalf("forget left %+v", rules)
	}
}

// keeper is a module for the test: its write makes a thing locked to the
// parents, or names another module's thing.
type keeper struct{ deps home.Deps }

const keeperID = "keeper"

type keepInput struct {
	Body struct {
		Thing string `json:"thing"`
	}
}

// Things lists a box and a step in it, so Admin knows the step's chain.
func (keeper) Things(context.Context) ([]home.Thing, error) {
	return []home.Thing{
		{ID: "keeper.box.1", Name: "Box", Open: true},
		{ID: "keeper.step.1", Name: "Step", Parent: "keeper.box.1", Open: true},
	}, nil
}

func (k keeper) Routes(api huma.API) {
	huma.Register(api, kit.Op("keep-thing", http.MethodPost, "/keeper", "Make a thing", "Keeper", auth.CapWall,
		kit.Quiet("a test")), func(ctx context.Context, in *keepInput) (*struct{}, error) {
		err := k.deps.DB.InTx(ctx, func(tx store.Tx) error {
			return kit.Show(ctx, tx, kit.LockedToParents(), true, in.Body.Thing)
		})
		if err != nil {
			return nil, kit.Fail(ctx, k.deps.Log, err)
		}
		return nil, nil
	})
}

// Through the server: a module's write makes a thing locked to the parents,
// which a parent then cannot open in Admin; naming another module's thing
// is a 500 that names nothing.
func TestShowThroughTheServer(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		return []modules.Module{{ID: keeperID, Name: "Keeper", Services: []any{keeper{deps: deps}}}}
	}))
	kid := env.AsPerson(t, env.Person(t, "Fi").ID)

	// A kid's write may keep what it makes for the parents.
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPost, "/api/v1/keeper", map[string]string{"thing": "keeper.box.1"}), http.StatusNoContent)

	writers := []struct {
		name string
		as   func() *apitest.Client
	}{
		{"a parent signed in", func() *apitest.Client { return env.AsParent(t) }},
		{"a parent's PIN on the request", func() *apitest.Client { return env.AsParentWithPIN(t) }},
		{"an admin token", func() *apitest.Client { return env.AsService(t, auth.ScopeAdmin) }},
	}
	put := func(c *apitest.Client, thing, audience string) *http.Response {
		return apitest.Do(t, c, http.MethodPut, "/api/v1/visibility/"+thing,
			map[string]any{"audience": audience, "personIds": []int64{env.Person(t, "Fi").ID}})
	}
	const locked = "This is for the parents only and cannot be opened."
	for _, w := range writers {
		t.Run(w.name, func(t *testing.T) {
			c := w.as()
			for _, thing := range []string{"keeper.box.1", "keeper.step.1"} {
				for _, audience := range []string{store.AudienceEveryone, store.AudiencePeople} {
					if got := apitest.WantProblem(t, put(c, thing, audience), http.StatusConflict); got != locked {
						t.Fatalf("opening %s to %s: %q", thing, audience, got)
					}
				}
			}
			apitest.WantProblem(t, apitest.Do(t, c, http.MethodDelete, "/api/v1/visibility/keeper.box.1", nil), http.StatusConflict)
			// The parents again is fine, and keeps the lock; a rule on the
			// step for the parents may be set and cleared.
			apitest.WantStatus(t, put(c, "keeper.box.1", store.AudienceParents), http.StatusOK)
			apitest.WantStatus(t, put(c, "keeper.step.1", store.AudienceParents), http.StatusOK)
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, "/api/v1/visibility/keeper.step.1", nil), http.StatusNoContent)
		})
	}
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/visibility", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.Visibility](t, resp)
	if len(got.Rules) != 1 || !got.Rules[0].IsLocked || got.Rules[0].Audience != store.AudienceParents {
		t.Fatalf("rules %+v, want the one locked rule", got.Rules)
	}
	listed := false
	for _, th := range got.Things {
		if th.ID != "keeper.step.1" {
			continue
		}
		listed = true
		if th.Effective.Audience != store.AudienceParents || th.InheritedFrom != "keeper.box.1" {
			t.Fatalf("the step: %+v, want the parents, from the box", th)
		}
	}
	if !listed {
		t.Fatal("the keeper's step is not listed")
	}
	parent := env.AsParent(t)

	// Another module's thing: a 500 that does not say which.
	resp = apitest.Do(t, parent, http.MethodPost, "/api/v1/keeper", map[string]string{"thing": "money.group.secret"})
	apitest.WantStatus(t, resp, http.StatusInternalServerError)
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if body := string(raw); strings.Contains(body, "money") || strings.Contains(body, "secret") || strings.Contains(body, keeperID) {
		t.Fatalf("the 500 named the thing: %q", body)
	}
	rules, err := env.DB.VisibilityList(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 {
		t.Fatalf("rules %+v, want only the keeper's", rules)
	}
}

// A lock covers what is under it: a rule on something in a locked thing,
// written before the lock or around the Admin route, never reaches past it.
// Every reader but a parent is refused, nobody is told it was given to them,
// and Show under it lets only the parents through.
func TestALockCoversWhatIsInIt(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	wren := newPerson(t, db, "Wren", "#9ec9ff", auth.RoleKid, true)
	ctx := aWriteOf(t, "goals")
	if err := showIn(ctx, db, kit.LockedToParents(), "goals.goal.1", "goals.container.1"); err != nil {
		t.Fatal(err)
	}
	// Straight to the store, as a rule written before the lock would be.
	for _, r := range []store.VisibilityRule{
		{Thing: "goals.step.open", Audience: store.AudienceEveryone},
		{Thing: "goals.step.wren", Audience: store.AudiencePeople, PersonIDs: []int64{wren}},
		{Thing: "goals.container.1", Audience: store.AudienceEveryone},
	} {
		if err := db.VisibilityPut(t.Context(), r); err != nil {
			t.Fatal(err)
		}
	}
	readers := []struct {
		name   string
		viewer auth.Principal
		want   bool
	}{
		{"a parent", auth.Principal{Kind: auth.KindPIN, Role: auth.RoleParent, PersonID: 1}, true},
		{"the wall", theWall, false},
		{"the kid named", auth.Principal{Kind: auth.KindPIN, Role: auth.RoleKid, PersonID: wren}, false},
		{"a token that reads", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeRead}, false},
	}
	for _, step := range []string{"goals.step.open", "goals.step.wren", "goals.step.none"} {
		chain := []string{step, "goals.goal.1", "goals.container.1"}
		for _, r := range readers {
			t.Run(step+" "+r.name, func(t *testing.T) {
				t.Parallel()
				sight, err := kit.SeesAs(t.Context(), db, r.viewer)
				if err != nil {
					t.Fatal(err)
				}
				if got := sight.Can(true, chain...); got != r.want {
					t.Fatalf("can = %v, want %v", got, r.want)
				}
				if sight.Names(chain...) || sight.ForEveryone(chain...) {
					t.Fatal("a thing under a lock was said to be given out")
				}
			})
		}
	}
	rules, err := db.VisibilityList(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]store.VisibilityRule{}
	for _, r := range rules {
		byID[r.Thing] = r
	}
	if e := kit.Resolve(byID, true, "goals.step.open", "goals.goal.1", "goals.container.1"); e.Audience != store.AudienceParents || e.From != "goals.goal.1" {
		t.Fatalf("resolve under the lock: %+v", e)
	}

	// Show under the lock: the parents, yes; a kid, no.
	if err := showIn(ctx, db, kit.ParentsOnly(), "goals.step.new", "goals.goal.1", "goals.container.1"); err != nil {
		t.Fatalf("parents only under a lock: %v", err)
	}
	err = showIn(ctx, db, kit.OnlyPeople(wren), "goals.step.kid", "goals.goal.1", "goals.container.1")
	var se huma.StatusError
	if !errors.As(err, &se) || se.GetStatus() != http.StatusUnprocessableEntity {
		t.Fatalf("a kid under a lock: %v, want a 422", err)
	}
}

// Where the lock sits on the chain does not matter: on the thing, on what it
// is in or on the root, it wins over every rule nearer the thing.
func TestALockWinsWhereverItSits(t *testing.T) {
	t.Parallel()
	chain := []string{"goals.step.1", "goals.goal.1", "goals.container.1"}
	open := map[string]store.VisibilityRule{
		"goals.step.1":      {Thing: "goals.step.1", Audience: store.AudienceEveryone},
		"goals.goal.1":      {Thing: "goals.goal.1", Audience: store.AudiencePeople, PersonIDs: []int64{7}},
		"goals.container.1": {Thing: "goals.container.1", Audience: store.AudienceEveryone},
	}
	for _, at := range chain {
		t.Run(at, func(t *testing.T) {
			t.Parallel()
			rules := maps.Clone(open)
			rules[at] = store.VisibilityRule{Thing: at, Audience: store.AudienceParents, Locked: true}
			if e := kit.Resolve(rules, true, chain...); e.Audience != store.AudienceParents || e.From != at {
				t.Fatalf("resolve with the lock on %s: %+v", at, e)
			}
		})
	}

	// The root, through a reader's Sight.
	db := storetest.Open(t)
	ctx := aWriteOf(t, "goals")
	if err := showIn(ctx, db, kit.LockedToParents(), "goals.container.1"); err != nil {
		t.Fatal(err)
	}
	for _, r := range []store.VisibilityRule{open["goals.step.1"], {Thing: "goals.goal.1", Audience: store.AudienceEveryone}} {
		if err := db.VisibilityPut(t.Context(), r); err != nil {
			t.Fatal(err)
		}
	}
	wall, err := kit.SeesAs(t.Context(), db, theWall)
	if err != nil {
		t.Fatal(err)
	}
	if wall.Can(true, chain...) || wall.ForEveryone(chain...) {
		t.Fatal("the wall was shown a thing under a locked root")
	}
}

// A module reads the chain of a thing from its own tree before the
// transaction that makes it, so what is in the chain may have changed by the
// time Show runs: a container opened to everyone, or moved. For a thing made
// ParentsOnly or LockedToParents that changes nothing: the rule is written on
// the thing itself, whatever the chain, and is nearer than anything above.
// Opening the container before Show, after it, or both, never shows the thing
// to a kid or the wall.
func TestShowHoldsWhenWhatItIsInIsOpenedMeanwhile(t *testing.T) {
	t.Parallel()
	for _, audience := range []struct {
		name string
		a    kit.Audience
	}{{"parents only", kit.ParentsOnly()}, {"locked to parents", kit.LockedToParents()}} {
		for _, order := range []string{"opened before Show", "opened after Show", "opened both sides"} {
			t.Run(audience.name+", "+order, func(t *testing.T) {
				t.Parallel()
				db := storetest.Open(t)
				kid := newPerson(t, db, "Wren", "#9ec9ff", auth.RoleKid, true)
				ctx := aWriteOf(t, "goals")
				open := func(thing string) {
					t.Helper()
					if err := db.VisibilityPut(t.Context(), store.VisibilityRule{Thing: thing, Audience: store.AudienceEveryone}); err != nil {
						t.Fatal(err)
					}
				}
				if order != "opened after Show" {
					open("goals.container.1")
				}
				// A chain naming a container the thing is no longer in is no
				// different: the rule goes on the thing.
				if err := showIn(ctx, db, audience.a, "goals.goal.1", "goals.container.9"); err != nil {
					t.Fatal(err)
				}
				if order != "opened before Show" {
					open("goals.container.1")
				}
				for name, viewer := range map[string]auth.Principal{
					"a kid": {Kind: auth.KindPIN, Role: auth.RoleKid, PersonID: kid}, "the wall": theWall,
				} {
					sight, err := kit.SeesAs(t.Context(), db, viewer)
					if err != nil {
						t.Fatal(err)
					}
					if sight.Can(true, "goals.goal.1", "goals.container.1") || sight.Can(true, "goals.goal.1", "goals.container.9") {
						t.Errorf("%s was shown the thing", name)
					}
				}
			})
		}
	}
}
