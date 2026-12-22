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
