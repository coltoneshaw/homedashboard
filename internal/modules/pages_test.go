package modules_test

import (
	"context"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// pager is a date contributor whose dates point where it is told.
type pager struct{ pages map[string]string }

func (p pager) Dates(context.Context, dates.Date, dates.Date, auth.Principal) ([]home.Event, error) {
	out := make([]home.Event, 0, len(p.pages))
	for title, page := range p.pages {
		out = append(out, home.Event{Title: title, Page: page})
	}
	return out, nil
}

// A date keeps its page only when the page is its module's own, listed
// and sent to the reader, or a board its module holds that the reader may
// open. Anything else is left out, for every reader; the dates themselves
// are all there.
func TestADatesPageIsKeptOnlyWhenTheReaderMayOpenIt(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	kid, err := db.PersonCreate(ctx, store.PersonParams{Name: "Kid", Initial: "K", Color: "#a1b2c4", Role: "kid", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	held := func(module, name string, everyone, archived bool) string {
		t.Helper()
		var key string
		if err := db.InTx(ctx, func(tx store.Tx) error {
			b, err := store.MadeBoardCreateHeldTx(ctx, tx, &store.HeldBoard{Module: module, KeyBase: name, Name: name, Thing: kit.BoardThing, Everyone: everyone})
			if err != nil {
				return err
			}
			key = b.Key
			if archived {
				at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
				return store.MadeBoardArchiveTx(ctx, tx, module, key, &at)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		return key
	}
	family, err := db.MadeBoardCreate(ctx, "family", "Family", 0, kit.BoardThing("family"), true)
	if err != nil {
		t.Fatal(err)
	}
	var boards kit.BoardsKit
	pages := map[string]string{
		"own page":            "/pets",
		"closed page":         "/pets/vet",
		"page with a param":   "/pets/:id",
		"a filled param":      "/pets/7",
		"a word for a param":  "/pets/abc",
		"a zero param":        "/pets/0",
		"a leading zero":      "/pets/07",
		"a plus sign":         "/pets/+7",
		"a minus sign":        "/pets/-7",
		"nineteen digits":     "/pets/1234567890123456789",
		"a param and more":    "/pets/7/more",
		"a filled closed one": "/pets/vet/7",
		"another's page":      "/plants",
		"no page at all":      "/elsewhere",
		"own board":           boards.Page(held("pets", "walks", true, false)),
		"own parents' board":  boards.Page(held("pets", "bills", false, false)),
		"own put-away board":  boards.Page(held("pets", "old", true, true)),
		"another's board":     boards.Page(held("plants", "beds", true, false)),
		"a family board":      boards.Page(family.Key),
		"a missing board":     boards.Page("nowhere"),
		"a deeper path":       boards.Page("walks/more"),
		"no page":             "",
	}
	registry := modules.Of(home.Deps{DB: db, Clock: clock.Fixed(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))}, []modules.Module{
		{ID: "pets", Name: "Pets", About: "Who is fed.", Services: []any{pager{pages}}, Pages: []modules.Page{
			{Path: "/pets"},
			{Path: "/pets/vet", Key: "vet", Under: "/pets", Closed: true},
			{Path: "/pets/:id", Key: "one", Under: "/pets"},
			{Path: "/pets/vet/:id", Key: "visit", Under: "/pets/vet", Closed: true},
		}},
		{ID: "plants", Name: "Plants", About: "What is watered.", Pages: []modules.Page{{Path: "/plants"}}},
	})
	contributors := registry.Deps().Src.Contributors
	if len(contributors) != 1 {
		t.Fatalf("contributors: %d", len(contributors))
	}
	day := dates.MustParse("2026-12-14")

	for _, tc := range []struct {
		name   string
		viewer auth.Principal
		want   []string
	}{
		{"a parent", auth.Principal{Kind: auth.KindPIN, Role: auth.RoleParent}, []string{"own page", "closed page", "a filled param", "a filled closed one", "own board", "own parents' board"}},
		{"a kid", auth.Principal{Kind: auth.KindPIN, PersonID: kid.ID, Role: auth.RoleKid}, []string{"own page", "a filled param", "own board"}},
		{"the bare wall", auth.Principal{Kind: auth.KindDevice, DeviceID: 1}, []string{"own page", "a filled param", "own board"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := contributors[0].Dates(ctx, day, day, tc.viewer)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(pages) {
				t.Fatalf("dates: %d, want %d: the dates stay, only pages go", len(got), len(pages))
			}
			kept := map[string]bool{}
			for _, title := range tc.want {
				kept[title] = true
			}
			for _, e := range got {
				want := ""
				if kept[e.Title] {
					want = pages[e.Title]
				}
				if e.Page != want {
					t.Errorf("%s: page %q, want %q", e.Title, e.Page, want)
				}
			}
		})
	}
}
