package store_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("25_visibility", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		kid, err := db.PersonCreate(ctx, store.PersonParams{Name: "Seen", Initial: "S", Color: colorOf("Seen"), Role: "kid"})
		if err != nil {
			t.Errorf("create person: %v", err)
			return
		}
		err = db.VisibilityPut(ctx, store.VisibilityRule{
			Thing: "c-kids", Audience: store.AudiencePeople, PersonIDs: []int64{kid.ID},
		})
		if err != nil {
			t.Errorf("put visibility: %v", err)
		}
		// A locked rule, so Down is run with the column and its CHECK
		// holding data.
		err = db.InTx(ctx, func(tx store.Tx) error {
			return store.VisibilityShowTx(ctx, tx, store.VisibilityRule{
				Thing: "goals.goal.locked", Audience: store.AudienceParents, Locked: true,
			})
		})
		if err != nil {
			t.Errorf("show locked: %v", err)
		}
	})
}

func TestVisibility(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	kid, err := db.PersonCreate(ctx, store.PersonParams{Name: "Fi", Initial: "F", Color: "#7b5cd6", Role: "kid"})
	if err != nil {
		t.Fatal(err)
	}
	if rules, err := db.VisibilityList(ctx); err != nil || len(rules) != 0 {
		t.Fatalf("before any rule: %+v, %v", rules, err)
	}

	if err := db.VisibilityPut(ctx, store.VisibilityRule{Thing: "money.categories", Audience: store.AudienceEveryone}); err != nil {
		t.Fatal(err)
	}
	named := store.VisibilityRule{Thing: "c-kids", Audience: store.AudiencePeople, PersonIDs: []int64{kid.ID}}
	if err := db.VisibilityPut(ctx, named); err != nil {
		t.Fatal(err)
	}
	rules, err := db.VisibilityList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 2 || rules[0].Thing != "c-kids" || !slices.Equal(rules[0].PersonIDs, []int64{kid.ID}) ||
		rules[1].Audience != store.AudienceEveryone || len(rules[1].PersonIDs) != 0 {
		t.Fatalf("read back: %+v", rules)
	}

	// Putting again replaces the rule, and names are kept only where they mean something.
	named.Audience = store.AudienceParents
	if err := db.VisibilityPut(ctx, named); err != nil {
		t.Fatal(err)
	}
	if rules, err = db.VisibilityList(ctx); err != nil || rules[0].Audience != store.AudienceParents || len(rules[0].PersonIDs) != 0 {
		t.Fatalf("after replacing: %+v, %v", rules, err)
	}

	// Nobody who is not in the family can be named, and a refused put changes nothing.
	ghost := store.VisibilityRule{Thing: "c-kids", Audience: store.AudiencePeople, PersonIDs: []int64{kid.ID + 999}}
	if err := db.VisibilityPut(ctx, ghost); !errors.Is(err, store.ErrReferenced) {
		t.Fatalf("someone who does not exist: %v, want ErrReferenced", err)
	}
	if rules, err = db.VisibilityList(ctx); err != nil || rules[0].Audience != store.AudienceParents {
		t.Fatalf("after a refused put: %+v, %v", rules, err)
	}

	if err := db.VisibilityDelete(ctx, "c-kids"); err != nil {
		t.Fatal(err)
	}
	if err := db.VisibilityDelete(ctx, "c-kids"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("forgetting twice: %v, want ErrNotFound", err)
	}
}
