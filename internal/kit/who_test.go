package kit_test

import (
	"context"
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
)

func as(t *testing.T, p auth.Principal) context.Context {
	t.Helper()
	return auth.With(t.Context(), auth.Identity{Principal: p})
}

func TestWhoMayActForWhom(t *testing.T) {
	t.Parallel()
	const fi, wren = 3, 4
	callers := map[string]auth.Principal{
		"the wall":       {Kind: auth.KindDevice, DeviceID: 1},
		"a parent":       {Kind: auth.KindPIN, PersonID: 1, Role: auth.RoleParent},
		"a parent (sso)": {Kind: auth.KindSSO, PersonID: 2, Role: auth.RoleParent},
		"fi":             {Kind: auth.KindPIN, PersonID: fi, Role: auth.RoleKid},
		"a write token":  {Kind: auth.KindService, Scope: auth.ScopeWrite},
	}
	// Whose thing, then who may change it.
	want := map[string]map[int64]bool{
		"the wall":       {fi: true, wren: true, 0: true},
		"a parent":       {fi: true, wren: true, 0: true},
		"a parent (sso)": {fi: true, wren: true, 0: true},
		"fi":             {fi: true, wren: false, 0: true},
		"a write token":  {fi: true, wren: true, 0: true},
	}
	for name, caller := range callers {
		for person, may := range want[name] {
			err := kit.ActFor(as(t, caller), person)
			if may && err != nil || !may && !errors.Is(err, home.ErrForbidden) {
				t.Errorf("%s acting for person %d: %v, want allowed %v", name, person, err, may)
			}
		}
	}
}

func TestOnlyTheOwnerSeesWhatIsPrivate(t *testing.T) {
	t.Parallel()
	const alex, jo = 1, 2
	for name, tc := range map[string]struct {
		caller auth.Principal
		may    bool
	}{
		"the owner":        {auth.Principal{Kind: auth.KindPIN, PersonID: alex, Role: auth.RoleParent}, true},
		"the other parent": {auth.Principal{Kind: auth.KindPIN, PersonID: jo, Role: auth.RoleParent}, false},
		"the wall":         {auth.Principal{Kind: auth.KindDevice, DeviceID: 1}, false},
		"an admin token":   {auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin}, false},
		"nobody":           {auth.Principal{}, false},
	} {
		err := kit.OnlyOwner(as(t, tc.caller), alex)
		if tc.may != (err == nil) || !tc.may && !errors.Is(err, home.ErrForbidden) {
			t.Errorf("%s: %v, want allowed %v", name, err, tc.may)
		}
		if kit.IsOwner(as(t, tc.caller), alex) != tc.may {
			t.Errorf("%s: IsOwner disagrees with OnlyOwner", name)
		}
	}
}

func TestActorIsWhoeverSignedIn(t *testing.T) {
	t.Parallel()
	if id, ok := kit.Actor(as(t, auth.Principal{Kind: auth.KindPIN, PersonID: 3, Role: auth.RoleKid})); !ok || id != 3 {
		t.Errorf("a kid signed in: %d, %v", id, ok)
	}
	for name, caller := range map[string]auth.Principal{
		"the wall": {Kind: auth.KindDevice, DeviceID: 1}, "a token": {Kind: auth.KindService, Scope: auth.ScopeAdmin},
		"a proxy user with no person": {Kind: auth.KindSSO, Role: auth.RoleParent},
	} {
		if id, ok := kit.Actor(as(t, caller)); ok || id != 0 {
			t.Errorf("%s is an actor: %d", name, id)
		}
	}
}
