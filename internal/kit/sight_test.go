package kit_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// theWall is a device with nobody signed in at it.
var theWall = auth.Principal{Kind: auth.KindDevice, DeviceID: 1}

// sightWith is what viewer may see on a fresh database holding rules.
func sightWith(t *testing.T, viewer auth.Principal, rules ...store.VisibilityRule) kit.Sight {
	t.Helper()
	db := storetest.Open(t)
	for _, r := range rules {
		if err := db.VisibilityPut(t.Context(), r); err != nil {
			t.Fatalf("put rule %s: %v", r.Thing, err)
		}
	}
	sight, err := kit.SeesAs(t.Context(), db, viewer)
	if err != nil {
		t.Fatalf("sees: %v", err)
	}
	return sight
}

func TestKeptIsFalseForAParent(t *testing.T) {
	t.Parallel()
	parents := map[string]auth.Principal{
		"a parent by PIN": {Kind: auth.KindPIN, PersonID: 1, Role: auth.RoleParent},
		"an admin token":  {Kind: auth.KindService, Scope: auth.ScopeAdmin},
	}
	for name, viewer := range parents {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sight := sightWith(t, viewer, store.VisibilityRule{Thing: "test.closed", Audience: store.AudienceParents})
			if !sight.Can(false, "test.closed") {
				t.Error("a parent was refused a thing under a parents rule")
			}
			if sight.Kept() {
				t.Error("Kept is true for a parent")
			}
		})
	}
}

func TestKeptIsFalseWhenEverythingIsSeen(t *testing.T) {
	t.Parallel()
	sight := sightWith(t, theWall)
	for _, thing := range []string{"test.a", "test.b", "test.c"} {
		if !sight.Can(true, thing) {
			t.Errorf("the wall was refused open thing %s", thing)
		}
	}
	if sight.Kept() {
		t.Error("Kept is true though nothing was refused")
	}
}

func TestKeptIsTrueAfterOneNo(t *testing.T) {
	t.Parallel()
	sight := sightWith(t, theWall, store.VisibilityRule{Thing: "test.closed", Audience: store.AudienceParents})
	if !sight.Can(true, "test.a") || !sight.Can(true, "test.b") {
		t.Fatal("the wall was refused an open thing")
	}
	if sight.Kept() {
		t.Fatal("Kept is true before anything was refused")
	}
	if sight.Can(true, "test.closed") {
		t.Fatal("the wall was shown a thing under a parents rule")
	}
	if !sight.Kept() {
		t.Error("Kept is false after a no")
	}
	if !sight.Can(true, "test.c") {
		t.Fatal("the wall was refused an open thing")
	}
	if !sight.Kept() {
		t.Error("Kept went back to false after a later yes")
	}
}

// askAbout is a function handed a Sight by value, as Module.PagesFor is.
func askAbout(sight kit.Sight, thing string) bool {
	return sight.Can(true, thing)
}

func TestKeptIsSharedByCopies(t *testing.T) {
	t.Parallel()
	sight := sightWith(t, theWall, store.VisibilityRule{Thing: "test.closed", Audience: store.AudienceParents})
	if askAbout(sight, "test.closed") {
		t.Fatal("the wall was shown a thing under a parents rule")
	}
	if !sight.Kept() {
		t.Error("a no asked through a copy is not seen by the caller")
	}
}

func TestAZeroSightDoesNotPanic(t *testing.T) {
	t.Parallel()
	var sight kit.Sight
	if sight.Can(false, "x") {
		t.Error("a zero Sight was shown a closed thing")
	}
	if sight.Kept() {
		t.Error("a zero Sight says it kept something")
	}
}

// theTree is a small tree of things: open and closed, with rules to put at
// several depths.
var theTree = []struct {
	id, parent string
	open       bool
}{
	{"t.top", "", true},
	{"t.top.a", "t.top", true},
	{"t.top.a.x", "t.top.a", true},
	{"t.top.b", "t.top", false},
	{"t.top.b.y", "t.top.b", true},
	{"t.shut", "", false},
	{"t.shut.c", "t.shut", true},
	{"t.shut.c.z", "t.shut.c", false},
}

// TestEffectiveAndCanAgree holds the listing's answer (Resolve) and what a
// viewer is told (Sight.Can) to the same thing, over a tree, whatever the
// rules and whoever reads.
func TestEffectiveAndCanAgree(t *testing.T) {
	t.Parallel()
	parentOf := map[string]string{}
	for _, n := range theTree {
		parentOf[n.id] = n.parent
	}
	chain := func(id string) []string {
		out := []string{id}
		for p := parentOf[id]; p != ""; p = parentOf[p] {
			out = append(out, p)
		}
		return out
	}
	rule := func(thing, audience string, people ...int64) store.VisibilityRule {
		return store.VisibilityRule{Thing: thing, Audience: audience, PersonIDs: people}
	}
	cases := map[string]func(kidA, kidB int64) []store.VisibilityRule{
		"no rules": func(_, _ int64) []store.VisibilityRule { return nil },
		"a closed parent over an open": func(_, _ int64) []store.VisibilityRule {
			return []store.VisibilityRule{rule("t.top", store.AudienceParents)}
		},
		"an open child under closed": func(_, _ int64) []store.VisibilityRule {
			return []store.VisibilityRule{rule("t.shut", store.AudienceEveryone)}
		},
		"nearest wins over the top": func(_, _ int64) []store.VisibilityRule {
			return []store.VisibilityRule{rule("t.top", store.AudienceParents), rule("t.top.a", store.AudienceEveryone)}
		},
		"a pin under an open rule": func(_, _ int64) []store.VisibilityRule {
			return []store.VisibilityRule{rule("t.top", store.AudienceEveryone), rule("t.top.a.x", store.AudienceParents)}
		},
		"named people at depth": func(a, _ int64) []store.VisibilityRule {
			return []store.VisibilityRule{rule("t.shut", store.AudienceParents), rule("t.shut.c", store.AudiencePeople, a)}
		},
		"rules at every depth": func(_, b int64) []store.VisibilityRule {
			return []store.VisibilityRule{
				rule("t.top", store.AudiencePeople, b), rule("t.top.a", store.AudienceParents),
				rule("t.top.a.x", store.AudienceEveryone),
			}
		},
	}
	for name, makeRules := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			db := storetest.Open(t)
			var kids [2]int64
			for i, c := range []string{"#7b5cd6", "#d65c7b"} {
				p, err := db.PersonCreate(t.Context(), store.PersonParams{Name: "Kid" + string(rune('A'+i)), Initial: "K", Color: c, Role: "kid"})
				if err != nil {
					t.Fatal(err)
				}
				kids[i] = p.ID
			}
			byID := map[string]store.VisibilityRule{}
			for _, r := range makeRules(kids[0], kids[1]) {
				byID[r.Thing] = r
				if err := db.VisibilityPut(t.Context(), r); err != nil {
					t.Fatalf("rule %s: %v", r.Thing, err)
				}
			}
			viewers := map[string]auth.Principal{
				"the wall": theWall,
				"kid A":    {Kind: auth.KindPIN, PersonID: kids[0], Role: auth.RoleKid},
				"kid B":    {Kind: auth.KindPIN, PersonID: kids[1], Role: auth.RoleKid},
			}
			for vname, viewer := range viewers {
				sight, err := kit.SeesAs(t.Context(), db, viewer)
				if err != nil {
					t.Fatal(err)
				}
				for _, n := range theTree {
					want := kit.Resolve(byID, n.open, chain(n.id)...).Allows(viewer.PersonID)
					if got := sight.Can(n.open, chain(n.id)...); got != want {
						t.Errorf("%s reading %s: Can %v, Resolve %v", vname, n.id, got, want)
					}
				}
			}
		})
	}
}

func TestResolveNamesWhereItCameFrom(t *testing.T) {
	t.Parallel()
	rules := map[string]store.VisibilityRule{"t.top": {Thing: "t.top", Audience: store.AudienceParents}}
	for _, tc := range []struct {
		name  string
		open  bool
		chain []string
		aud   string
		from  string
	}{
		{"a rule on itself", true, []string{"t.top"}, store.AudienceParents, "t.top"},
		{"a rule above", true, []string{"t.top.a", "t.top"}, store.AudienceParents, "t.top"},
		{"no rule and open", true, []string{"t.x"}, store.AudienceEveryone, ""},
		{"no rule and closed", false, []string{"t.x"}, store.AudienceParents, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := kit.Resolve(rules, tc.open, tc.chain...); got.Audience != tc.aud || got.From != tc.from {
				t.Errorf("got %+v", got)
			}
		})
	}
}
