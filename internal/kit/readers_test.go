package kit_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// TestReaderOfSeesAsTheRequest holds the principal ReaderOf and BareWall
// build equal to the one a real sign-in resolves to, by what kit.Sees answers
// for each.
func TestReaderOfSeesAsTheRequest(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	fi, err := db.PersonCreate(t.Context(), store.PersonParams{Name: "Fi", Initial: "F", Color: "#7b5cd6", Role: "kid"})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []store.VisibilityRule{
		{Thing: "t.parents", Audience: store.AudienceParents},
		{Thing: "t.fi", Audience: store.AudiencePeople, PersonIDs: []int64{fi.ID}},
		{Thing: "t.all", Audience: store.AudienceEveryone},
	} {
		if err := db.VisibilityPut(t.Context(), r); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name    string
		request auth.Principal
		built   auth.Principal
	}{
		{"a parent", auth.Principal{Kind: auth.KindPIN, PersonID: 1, Role: auth.RoleParent}, kit.ReaderOf(1, "parent")},
		{"a kid", auth.Principal{Kind: auth.KindPIN, PersonID: fi.ID, Role: auth.RoleKid}, kit.ReaderOf(fi.ID, "kid")},
		{"another kid", auth.Principal{Kind: auth.KindPIN, PersonID: fi.ID + 1, Role: auth.RoleKid}, kit.ReaderOf(fi.ID+1, "kid")},
		{"the wall", auth.Principal{Kind: auth.KindDevice, DeviceID: 1}, kit.BareWall()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := auth.With(t.Context(), auth.Identity{Principal: tc.request})
			want, err := kit.Sees(ctx, db)
			if err != nil {
				t.Fatal(err)
			}
			got, err := kit.SeesAs(t.Context(), db, tc.built)
			if err != nil {
				t.Fatal(err)
			}
			if got.Parent() != want.Parent() || got.Wall() != want.Wall() || got.Child() != want.Child() {
				t.Fatalf("built sees as parent %v wall %v child %v, request as %v %v %v",
					got.Parent(), got.Wall(), got.Child(), want.Parent(), want.Wall(), want.Child())
			}
			for _, thing := range []string{"t.parents", "t.fi", "t.all", "t.none"} {
				for _, open := range []bool{true, false} {
					if got.Can(open, thing) != want.Can(open, thing) {
						t.Errorf("%s open %v: built %v, request %v", thing, open, got.Can(open, thing), want.Can(open, thing))
					}
				}
			}
		})
	}
}
