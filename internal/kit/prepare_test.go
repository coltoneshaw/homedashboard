package kit_test

import (
	"fmt"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// A list read with Prepare reads the rules once, and every answer is the one
// Can gives without it, for every reader: Can, Names, ForEveryone and Kept.
func TestPrepareReadsOnceAndAnswersTheSame(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	wren := newPerson(t, db, "Wren", "#9ec9ff", auth.RoleKid, true)
	fi := newPerson(t, db, "Fi", "#ffb3c7", auth.RoleKid, true)
	if err := showIn(aWriteOf(t, "goals"), db, kit.LockedToParents(), "goals.container.c", "goals.top"); err != nil {
		t.Fatal(err)
	}
	for _, r := range []store.VisibilityRule{
		{Thing: "goals.container.a", Audience: store.AudienceEveryone},
		{Thing: "goals.container.b", Audience: store.AudiencePeople, PersonIDs: []int64{wren}},
		{Thing: "goals.goal.3", Audience: store.AudienceParents},
		{Thing: "goals.goal.5", Audience: store.AudiencePeople, PersonIDs: []int64{fi}},
		{Thing: "goals.goal.9", Audience: store.AudienceEveryone},
	} {
		if err := db.VisibilityPut(t.Context(), r); err != nil {
			t.Fatal(err)
		}
	}
	// Twenty goals over four containers; goals 3, 5 and 9 have rules.
	containers := []string{"goals.container.a", "goals.container.b", "goals.container.c", "goals.container.d"}
	chains := make([][]string, 0, 20)
	for i := range 20 {
		chains = append(chains, []string{fmt.Sprintf("goals.goal.%d", i), containers[i%4], "goals.top"})
	}
	const ruled = 3
	readers := []struct {
		name   string
		viewer auth.Principal
	}{
		{"a parent", auth.Principal{Kind: auth.KindPIN, Role: auth.RoleParent, PersonID: 1}},
		{"the wall", theWall},
		{"Wren", auth.Principal{Kind: auth.KindPIN, Role: auth.RoleKid, PersonID: wren}},
		{"Fi", auth.Principal{Kind: auth.KindSSO, Role: auth.RoleKid, PersonID: fi}},
		{"a token that reads", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeRead}},
	}
	type answer struct{ can, names, everyone bool }
	ask := func(t *testing.T, sight kit.Sight) ([]answer, bool) {
		t.Helper()
		out := make([]answer, len(chains))
		for i, chain := range chains {
			out[i] = answer{sight.Can(true, chain...), sight.Names(chain...), sight.ForEveryone(chain...)}
		}
		return out, sight.Kept()
	}
	for _, r := range readers {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			plain, err := kit.SeesAs(t.Context(), db, r.viewer)
			if err != nil {
				t.Fatal(err)
			}
			want, wantKept := ask(t, plain)
			prepared, err := kit.SeesAs(t.Context(), db, r.viewer)
			if err != nil {
				t.Fatal(err)
			}
			if err := prepared.Prepare(chains...); err != nil {
				t.Fatal(err)
			}
			got, gotKept := ask(t, prepared)
			if fmt.Sprint(got) != fmt.Sprint(want) || gotKept != wantKept {
				t.Fatalf("prepared %v kept %v, want %v kept %v", got, gotKept, want, wantKept)
			}
			wantPlain, wantPrepared := len(chains)-ruled, 1
			if r.viewer.Parent() {
				wantPlain, wantPrepared = 0, 0
			}
			if n := kit.RulesReadAgain(plain); n != wantPlain {
				t.Errorf("without Prepare the rules were read %d times, want %d", n, wantPlain)
			}
			if n := kit.RulesReadAgain(prepared); n != wantPrepared {
				t.Errorf("with Prepare the rules were read %d times, want %d", n, wantPrepared)
			}
			// A second Prepare of the same list reads nothing.
			if err := prepared.Prepare(chains...); err != nil {
				t.Fatal(err)
			}
			if n := kit.RulesReadAgain(prepared); n != wantPrepared {
				t.Errorf("a second Prepare read again: %d", n)
			}
		})
	}
}

// Prepare keeps what Can's reread gave: a thing made, with its rule, after
// the Sight was read and before the list was, is held to its rule.
func TestPrepareSeesAThingMadeSinceTheSight(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	wall, err := kit.SeesAs(t.Context(), db, theWall)
	if err != nil {
		t.Fatal(err)
	}
	if err := showIn(aWriteOf(t, "goals"), db, kit.ParentsOnly(), "goals.goal.new", "goals.top"); err != nil {
		t.Fatal(err)
	}
	chains := [][]string{{"goals.goal.old", "goals.top"}, {"goals.goal.new", "goals.top"}}
	if err := wall.Prepare(chains...); err != nil {
		t.Fatal(err)
	}
	if !wall.Can(true, chains[0]...) || wall.Can(true, chains[1]...) {
		t.Fatal("the wall was not held to the new thing's rule")
	}
	if n := kit.RulesReadAgain(wall); n != 1 {
		t.Fatalf("read %d times, want 1", n)
	}
}

// A locked rule decides for everything beneath it, so a prepared Sight must
// answer as a plain one does with the lock on the head, on the module root,
// and mixed with nearer rules. Each row is a database of rules (nearer first,
// so a lock can go on above them) and the chains asked about.
func TestPrepareAnswersTheSameWithLockedRules(t *testing.T) {
	t.Parallel()
	chain := func(ids ...string) []string { return ids }
	tests := []struct {
		name   string
		rules  []store.VisibilityRule
		chains [][]string
	}{
		{"a lock on the head", []store.VisibilityRule{
			{Thing: "goals.goal.1", Audience: store.AudienceParents, Locked: true},
		}, [][]string{
			chain("goals.goal.1", "goals.container.a", "goals.top"),
			chain("goals.goal.2", "goals.container.a", "goals.top"),
		}},
		{"a lock on the module root", []store.VisibilityRule{
			{Thing: "goals.top", Audience: store.AudienceParents, Locked: true},
		}, [][]string{
			chain("goals.goal.1", "goals.container.a", "goals.top"),
			chain("goals.goal.2", "goals.container.b", "goals.top"),
			chain("goals.top"),
		}},
		{"a lock with nearer rules of every kind", []store.VisibilityRule{
			{Thing: "goals.goal.1", Audience: store.AudienceEveryone},
			{Thing: "goals.container.a", Audience: store.AudienceEveryone},
			{Thing: "goals.container.b", Audience: store.AudiencePeople, PersonIDs: []int64{1}},
			{Thing: "goals.top", Audience: store.AudienceParents, Locked: true},
		}, [][]string{
			chain("goals.goal.1", "goals.container.a", "goals.top"),
			chain("goals.goal.2", "goals.container.a", "goals.top"),
			chain("goals.goal.3", "goals.container.b", "goals.top"),
			chain("goals.goal.4", "goals.container.c", "goals.top"),
		}},
		{"a lock in the middle with rules on both sides", []store.VisibilityRule{
			{Thing: "goals.goal.1", Audience: store.AudienceEveryone},
			{Thing: "goals.container.a", Audience: store.AudienceParents, Locked: true},
			{Thing: "goals.top", Audience: store.AudienceEveryone},
		}, [][]string{
			chain("goals.goal.1", "goals.container.a", "goals.top"),
			chain("goals.goal.2", "goals.container.a", "goals.top"),
			chain("goals.goal.3", "goals.container.b", "goals.top"),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			db := storetest.Open(t)
			wren := newPerson(t, db, "Wren", "#9ec9ff", auth.RoleKid, true)
			for _, r := range tt.rules {
				if len(r.PersonIDs) > 0 {
					r.PersonIDs = []int64{wren}
				}
				if err := db.VisibilityPut(t.Context(), r); err != nil {
					t.Fatal(err)
				}
			}
			readers := map[string]auth.Principal{
				"a parent": {Kind: auth.KindPIN, Role: auth.RoleParent, PersonID: 1},
				"the wall": theWall,
				"Wren":     {Kind: auth.KindPIN, Role: auth.RoleKid, PersonID: wren},
				"a token":  {Kind: auth.KindService, Scope: auth.ScopeRead},
			}
			for name, viewer := range readers {
				plain, err := kit.SeesAs(t.Context(), db, viewer)
				if err != nil {
					t.Fatal(err)
				}
				prepared, err := kit.SeesAs(t.Context(), db, viewer)
				if err != nil {
					t.Fatal(err)
				}
				if err := prepared.Prepare(tt.chains...); err != nil {
					t.Fatal(err)
				}
				for _, c := range tt.chains {
					for _, open := range []bool{true, false} {
						if got, want := prepared.Can(open, c...), plain.Can(open, c...); got != want {
							t.Errorf("%s, %v open %v: prepared %v, plain %v", name, c, open, got, want)
						}
					}
					if got, want := prepared.Names(c...), plain.Names(c...); got != want {
						t.Errorf("%s, %v: Names prepared %v, plain %v", name, c, got, want)
					}
					if got, want := prepared.ForEveryone(c...), plain.ForEveryone(c...); got != want {
						t.Errorf("%s, %v: ForEveryone prepared %v, plain %v", name, c, got, want)
					}
				}
				if prepared.Kept() != plain.Kept() {
					t.Errorf("%s: Kept prepared %v, plain %v", name, prepared.Kept(), plain.Kept())
				}
			}
		})
	}
}
