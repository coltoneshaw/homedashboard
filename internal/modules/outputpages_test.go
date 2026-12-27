package modules_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// An output may name only its module's plain pages. A child's own screen
// and a page for parents or the wall ask more of a reader than the rule on
// their thing, so an output that names one is read by a parent alone: it
// never answers more than the page does.
func TestAnOutputNamesOnlyItsPlainPages(t *testing.T) {
	t.Parallel()
	kid := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 1, Role: auth.RoleKid}
	parent := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 2, Role: auth.RoleParent}
	wall := auth.Principal{Kind: auth.KindDevice, DeviceID: 1}
	plain, own, desk := []string{"vault.page"}, []string{"vault.page.kid", "vault.page"}, []string{"vault.page.desk"}
	cases := []struct {
		name   string
		viewer auth.Principal
		chain  []string
		want   bool
	}{
		{"the plain page, by a kid", kid, plain, true},
		{"the plain page, by the wall", wall, plain, true},
		{"a child's own screen, by the wall", wall, own, false},
		{"a child's own screen, by a kid", kid, own, false},
		{"a child's own screen, by a parent", parent, own, true},
		{"a page for parents or the wall, by a kid", kid, desk, false},
		{"a page for parents or the wall, by a parent", parent, desk, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			db := storetest.Open(t)
			registry := modules.Of(home.Deps{DB: db, Log: slog.New(slog.DiscardHandler)}, []modules.Module{{
				ID: "vault", Name: "Vault", About: "What is kept.",
				Pages: []modules.Page{
					{Path: "/vault", KidName: "A child's own Vault screen"},
					{Path: "/vault/desk", Key: "desk", ParentsOrWallOnly: true},
				},
			}})
			sight, err := kit.SeesAs(t.Context(), db, c.viewer)
			if err != nil {
				t.Fatal(err)
			}
			o := &home.Output{
				Key: "vault.kept", Module: "vault",
				Reveals: func(context.Context, home.GoalPicked, int64) ([][]string, error) { return [][]string{c.chain}, nil },
			}
			got, err := kit.MayRead(t.Context(), registry.Deps(), sight, o, home.GoalPicked{}, 0)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("may read %v, want %v", got, c.want)
			}
		})
	}
}
