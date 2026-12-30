package kit_test

import (
	"context"
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The start entries are for a module's seed or start: each works only
// outside a request and with nobody signed in, so no route reaches one.
func TestTheStartEntriesAreNoRoute(t *testing.T) {
	t.Parallel()
	w := newListWorld(t)
	entries := []struct {
		name string
		call func(ctx context.Context, tx store.Tx, n string) error
	}{
		{"BoardsKit.MakeAtStartTx", func(ctx context.Context, tx store.Tx, n string) error {
			_, err := kit.Boards(w.d).MakeAtStartTx(ctx, tx, "garden", &kit.MakeBoard{Key: "beds-" + n, Name: "Beds " + n})
			return err
		}},
		{"ListsKit.MakeAtStartTx", func(ctx context.Context, tx store.Tx, n string) error {
			_, err := kit.Lists(w.d).MakeAtStartTx(ctx, tx, &kit.MakeList{Name: "Own " + n, Kind: "lists.made", WhoAdds: store.ListAddAnyone})
			return err
		}},
		{"ShowAtStart", func(ctx context.Context, tx store.Tx, n string) error {
			return kit.ShowAtStart(ctx, tx, "garden", kit.ParentsOnly(), "garden.bed."+n)
		}},
	}
	contexts := []struct {
		name string
		ctx  func(t *testing.T) context.Context
		ok   bool
	}{
		{"at start", func(t *testing.T) context.Context { return t.Context() }, true},
		{"in a request", func(t *testing.T) context.Context { return kit.WithRequestID(t.Context(), "r1") }, false},
		{"as a parent", func(t *testing.T) context.Context { return w.as(t, parent) }, false},
		{"as a bare wall", func(t *testing.T) context.Context { return w.as(t, wall) }, false},
	}
	for _, e := range entries {
		for i, c := range contexts {
			t.Run(e.name+"/"+c.name, func(t *testing.T) {
				t.Parallel()
				ctx := c.ctx(t)
				err := w.db.InTx(ctx, func(tx store.Tx) error {
					return e.call(ctx, tx, string(rune('a'+i)))
				})
				if (err == nil) != c.ok {
					t.Errorf("err = %v, want ok %v", err, c.ok)
				}
			})
		}
	}
}

// ShowAtStart writes a rule only on the module's own new thing, and only
// narrows: Everyone writes nothing and a thing with a rule is refused.
func TestShowAtStartOnlyNarrowsItsOwn(t *testing.T) {
	t.Parallel()
	w := newListWorld(t)
	cases := []struct {
		name     string
		module   string
		thing    string
		a        kit.Audience
		before   bool // the thing already has a rule
		wantErr  error
		wantRule string
	}{
		{"parents", "garden", "garden.bed.1", kit.ParentsOnly(), false, nil, store.AudienceParents},
		{"locked", "garden", "garden.bed.2", kit.LockedToParents(), false, nil, store.AudienceParents},
		{"people", "garden", "garden.bed.3", kit.OnlyPeople(w.kid), false, nil, store.AudiencePeople},
		{"everyone writes nothing", "garden", "garden.bed.4", kit.Everyone(), false, nil, ""},
		{"another module's thing", "garden", "goals.goal.5", kit.ParentsOnly(), false, kit.ErrNotYours, ""},
		{"the bare module", "garden", "garden.", kit.ParentsOnly(), false, kit.ErrNotYours, ""},
		{"no module", "", "garden.bed.6", kit.ParentsOnly(), false, kit.ErrNotYours, ""},
		{"a rule already there", "garden", "garden.bed.7", kit.Everyone(), true, nil, store.AudienceParents},
		{"never replaced", "garden", "garden.bed.8", kit.OnlyPeople(w.kid), true, store.ErrConflict, store.AudienceParents},
		{"an everyone rule is a row", "garden", "garden.bed.9", kit.EveryoneRule(), false, nil, store.AudienceEveryone},
		{"an everyone rule never replaces", "garden", "garden.bed.10", kit.EveryoneRule(), true, store.ErrConflict, store.AudienceParents},
		{"an everyone rule on another's", "garden", "goals.goal.11", kit.EveryoneRule(), false, kit.ErrNotYours, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			if tc.before {
				if err := w.db.VisibilityPut(ctx, store.VisibilityRule{Thing: tc.thing, Audience: store.AudienceParents}); err != nil {
					t.Fatal(err)
				}
			}
			err := w.db.InTx(ctx, func(tx store.Tx) error {
				return kit.ShowAtStart(ctx, tx, tc.module, tc.a, tc.thing)
			})
			if tc.wantErr == nil && err != nil || tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			var got string
			err = w.db.InTx(ctx, func(tx store.Tx) error {
				rules, err := store.VisibilityRulesOf(ctx, tx, []string{tc.thing})
				if len(rules) == 1 {
					got = rules[0].Audience
				}
				return err
			})
			if err != nil || got != tc.wantRule {
				t.Errorf("rule %q, %v; want %q", got, err, tc.wantRule)
			}
		})
	}
}

// An everyone rule under a locked rule opens nothing: the lock above stays
// the answer. Under a plain parents rule it opens the thing to everyone.
func TestEveryoneRuleNeverReachesPastALock(t *testing.T) {
	t.Parallel()
	w := newListWorld(t)
	cases := []struct {
		name   string
		above  kit.Audience
		box    string
		wantAt string
	}{
		{"under a locked rule", kit.LockedToParents(), "garden.locked", store.AudienceParents},
		{"under a parents rule", kit.ParentsOnly(), "garden.plain", store.AudienceEveryone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			thing := tc.box + ".1"
			var got kit.Effective
			err := w.db.InTx(ctx, func(tx store.Tx) error {
				if err := kit.ShowAtStart(ctx, tx, "garden", tc.above, tc.box); err != nil {
					return err
				}
				if err := kit.ShowAtStart(ctx, tx, "garden", kit.EveryoneRule(), thing); err != nil {
					return err
				}
				held, err := store.VisibilityRulesOf(ctx, tx, []string{thing, tc.box})
				rules := map[string]store.VisibilityRule{}
				for _, r := range held {
					rules[r.Thing] = r
				}
				got = kit.Resolve(rules, true, thing, tc.box)
				return err
			})
			if err != nil || got.Audience != tc.wantAt {
				t.Errorf("resolves to %q, %v; want %q", got.Audience, err, tc.wantAt)
			}
		})
	}
}

// A board made at start is the module's, held under its own thing only.
func TestBoardsMakeAtStartTxIsTheModules(t *testing.T) {
	t.Parallel()
	w := newListWorld(t)
	cases := []struct {
		name    string
		module  string
		under   string
		wantErr bool
	}{
		{"its own", "garden", "", false},
		{"under its own thing", "garden", "garden.bed.1", false},
		{"under another's thing", "garden", "projects.1", true},
		{"no module", "", "", true},
		{"a bad module", "Garden!", "", true},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			var b store.MadeBoard
			err := w.db.InTx(ctx, func(tx store.Tx) error {
				var err error
				b, err = kit.Boards(w.d).MakeAtStartTx(ctx, tx, tc.module, &kit.MakeBoard{Key: "plot", Name: "Plot " + string(rune('a'+i)), Under: tc.under})
				return err
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, want an error %v", err, tc.wantErr)
			}
			if err == nil && (b.Module != tc.module || b.MadeBy != 0) {
				t.Errorf("board %+v, want held by %s and made by nobody", b, tc.module)
			}
		})
	}
}
