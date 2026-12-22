package kit_test

import (
	"errors"
	"net/http"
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

func newKid(t *testing.T, db *store.DB, name, colour string) auth.Principal {
	t.Helper()
	p, err := db.PersonCreate(t.Context(), store.PersonParams{Name: name, Initial: name[:1], Color: colour, Role: "kid"})
	if err != nil {
		t.Fatalf("create %s: %v", name, err)
	}
	return auth.Principal{Kind: auth.KindPIN, PersonID: p.ID, Role: auth.RoleKid}
}

func sightOf(t *testing.T, db *store.DB, viewer auth.Principal) kit.Sight {
	t.Helper()
	sight, err := kit.SeesAs(t.Context(), db, viewer)
	if err != nil {
		t.Fatalf("sees: %v", err)
	}
	return sight
}

func TestShowWritesTheRuleWithTheThing(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	finn, wren := newKid(t, db, "Finn", "#7b5cd6"), newKid(t, db, "Wren", "#d6805c")
	parent := auth.Principal{Kind: auth.KindPIN, PersonID: 1, Role: auth.RoleParent}

	err := db.InTx(t.Context(), func(tx store.Tx) error {
		if err := kit.Show(t.Context(), tx, "test.parents", store.AudienceParents, nil); err != nil {
			return err
		}
		return kit.Show(t.Context(), tx, "test.finn", store.AudiencePeople, []int64{finn.PersonID})
	})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		who   string
		thing string
		by    auth.Principal
		want  bool
	}{
		{"the wall", "test.parents", theWall, false},
		{"a parent", "test.parents", parent, true},
		{"a kid", "test.parents", finn, false},
		{"Finn", "test.finn", finn, true},
		{"Wren", "test.finn", wren, false},
		{"the wall", "test.finn", theWall, false},
		{"a parent", "test.finn", parent, true},
	}
	for _, c := range cases {
		if got := sightOf(t, db, c.by).Can(true, c.thing); got != c.want {
			t.Errorf("%s on %s: Can = %v, want %v", c.who, c.thing, got, c.want)
		}
	}
}

func TestAFailedCreateLeavesNoRule(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	boom := errors.New("the create failed")
	err := db.InTx(t.Context(), func(tx store.Tx) error {
		if err := kit.Show(t.Context(), tx, "test.gone", store.AudienceParents, nil); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	rules, err := db.VisibilityList(t.Context())
	if err != nil || len(rules) != 0 {
		t.Fatalf("rules after a failed create: %+v, %v", rules, err)
	}
}

func TestShowRefusesWhatIsNotAnAudience(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	show := func(audience string, ids []int64) error {
		return db.InTx(t.Context(), func(tx store.Tx) error {
			return kit.Show(t.Context(), tx, "test.thing", audience, ids)
		})
	}
	for name, err := range map[string]error{
		"an unknown audience": show("kids", nil),
		"people with nobody":  show(store.AudiencePeople, nil),
	} {
		var he interface{ GetStatus() int }
		if !errors.As(err, &he) || he.GetStatus() != http.StatusUnprocessableEntity {
			t.Errorf("%s: err = %v, want a 422", name, err)
		}
	}
	if err := show(store.AudiencePeople, []int64{987654}); !errors.Is(err, store.ErrReferenced) {
		t.Errorf("an unknown person: err = %v, want ErrReferenced", err)
	}
	if rules, _ := db.VisibilityList(t.Context()); len(rules) != 0 {
		t.Errorf("a refused Show left rules: %+v", rules)
	}
}

func TestShowNeverReplacesARule(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	if err := db.VisibilityPut(t.Context(), store.VisibilityRule{Thing: "test.set", Audience: store.AudienceParents}); err != nil {
		t.Fatal(err)
	}
	err := db.InTx(t.Context(), func(tx store.Tx) error {
		return kit.Show(t.Context(), tx, "test.set", store.AudienceEveryone, nil)
	})
	if !errors.Is(err, store.ErrConflict) {
		t.Fatalf("err = %v, want ErrConflict", err)
	}
	rules, err := db.VisibilityList(t.Context())
	if err != nil || len(rules) != 1 || rules[0].Audience != store.AudienceParents {
		t.Fatalf("rules after a refused Show: %+v, %v", rules, err)
	}
}
