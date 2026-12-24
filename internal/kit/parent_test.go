package kit_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// PINSuffices, the one rule: a PIN on the request, a parent signed in by
// PIN, or the household sign-in naming a parent; with EveryTime, not a
// session. Nobody else, a token of any scope included.
func TestPINSuffices(t *testing.T) {
	t.Parallel()
	parentPIN := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 1, Role: auth.RoleParent}
	kidPIN := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 2, Role: auth.RoleKid}
	bare := auth.Principal{Kind: auth.KindDevice, DeviceID: 1}
	ssoParent := auth.Principal{Kind: auth.KindSSO, PersonID: 1, Role: auth.RoleParent}
	ssoKid := auth.Principal{Kind: auth.KindSSO, PersonID: 2, Role: auth.RoleKid}
	admin := auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin}
	for _, tc := range []struct {
		name  string
		ask   kit.PINAsk
		fresh bool
		p     auth.Principal
		want  bool
	}{
		{"a parent signed in by PIN", kit.SessionOrPIN, false, parentPIN, true},
		{"a parent signed in by PIN, every time", kit.EveryTime, false, parentPIN, false},
		{"a parent's PIN on the request", kit.SessionOrPIN, true, parentPIN, true},
		{"a parent's PIN on the request, every time", kit.EveryTime, true, parentPIN, true},
		{"a kid signed in", kit.SessionOrPIN, false, kidPIN, false},
		{"a bare screen", kit.SessionOrPIN, false, bare, false},
		{"the household sign-in, a parent", kit.SessionOrPIN, false, ssoParent, true},
		{"the household sign-in, a parent, every time", kit.EveryTime, false, ssoParent, true},
		{"the household sign-in, a kid", kit.SessionOrPIN, false, ssoKid, false},
		{"an admin token", kit.SessionOrPIN, false, admin, false},
		{"an admin token, every time", kit.EveryTime, false, admin, false},
		{"nobody", kit.SessionOrPIN, false, auth.Principal{Kind: auth.KindNone}, false},
	} {
		if got := kit.PINSuffices(tc.ask, tc.fresh, tc.p); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
