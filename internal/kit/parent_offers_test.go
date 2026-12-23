package kit_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
)

func TestOffersParent(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		p    auth.Principal
		want bool
	}{
		{"a bare screen", auth.Principal{Kind: auth.KindDevice}, true},
		{"a parent by PIN", auth.Principal{Kind: auth.KindPIN, Role: auth.RoleParent}, true},
		{"a parent by the household sign-in", auth.Principal{Kind: auth.KindSSO, Role: auth.RoleParent}, true},
		{"a kid by PIN", auth.Principal{Kind: auth.KindPIN, Role: auth.RoleKid}, false},
		{"a kid by the household sign-in", auth.Principal{Kind: auth.KindSSO, Role: auth.RoleKid}, false},
		{"an admin token", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin}, false},
		{"a write token", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeWrite}, false},
		{"nobody", auth.Principal{Kind: auth.KindNone}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := kit.OffersParent(tc.p); got != tc.want {
				t.Errorf("OffersParent = %v, want %v", got, tc.want)
			}
		})
	}
}
