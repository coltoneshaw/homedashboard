package kit_test

import (
	"context"
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// beds is a kind its module keeps: garden makes and puts its lists away.
var beds = home.ListKind{
	Key: "garden.beds", Module: "garden", Label: "Beds", Fields: []home.ListField{home.ListNote, home.ListAmount},
	Cap: 2, Merges: true, ModuleManaged: true,
}

func newManagedWorld(t *testing.T) *listWorld {
	t.Helper()
	w := newListWorld(t)
	w.d.Src.ListKinds = append(w.d.Src.ListKinds, beds)
	return w
}

// in is a write of module by r, as the platform stamps it; no module is no
// write at all.
func (w *listWorld) in(t *testing.T, r reader, module string) context.Context {
	t.Helper()
	ctx := w.as(t, r)
	if module != "" {
		ctx, _ = kit.WithLogLines(ctx, module)
	}
	return ctx
}

func bedsList(rows ...string) *kit.MakeList {
	m := &kit.MakeList{Name: "Beds", Kind: beds.Key, WhoAdds: store.ListAddAnyone, Fields: []home.ListField{home.ListAmount}, Audience: kit.Everyone()}
	for _, r := range rows {
		m.Rows = append(m.Rows, kit.ListRow{Name: r})
	}
	return m
}

// mayWrite is the table every module-managed write is asked: only a parent
// in the kind's own module's write passes.
var mayWrite = []struct {
	name   string
	r      reader
	module string
	parent bool // refused for wanting a parent, not for being the wrong module
	ok     bool
}{
	{name: "parent in garden", r: parent, module: "garden", ok: true},
	{name: "parent in another module", r: parent, module: "meals"},
	{name: "parent on the lists routes", r: parent, module: home.PlatformListModule},
	{name: "parent outside a write", r: parent},
	{name: "kid in garden", r: kid, module: "garden", parent: true},
	{name: "wall in garden", r: wall, module: "garden", parent: true},
}

func wantMay(t *testing.T, err error, parent, ok bool) {
	t.Helper()
	switch {
	case ok && err != nil:
		t.Fatalf("refused: %v", err)
	case ok:
	case parent && !errors.Is(err, home.ErrNeedsParent):
		t.Fatalf("err = %v, want a parent needed", err)
	case !parent && !errors.Is(err, kit.ErrNotYours):
		t.Fatalf("err = %v, want not yours", err)
	}
}

// MakeTx makes a managed list, with its first rows merged, only in a
// parent's write of its own module.
func TestManagedListIsMadeOnlyInItsModulesWrite(t *testing.T) {
	t.Parallel()
	for _, c := range mayWrite {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newManagedWorld(t)
			ctx := w.in(t, c.r, c.module)
			var made store.List
			err := w.db.InTx(ctx, func(tx store.Tx) error {
				var err error
				made, err = kit.Lists(w.d).MakeTx(ctx, tx, bedsList("Kale", "kale", "Leeks"))
				return err
			})
			wantMay(t, err, c.parent, c.ok)
			open, err := store.ListsOpen(t.Context(), w.db, beds.Key)
			if err != nil {
				t.Fatal(err)
			}
			if !c.ok {
				if len(open) != 0 {
					t.Fatalf("%d lists made by a refused write", len(open))
				}
				return
			}
			if n, err := store.ListOpenCount(t.Context(), w.db, made.ID); err != nil || n != 2 {
				t.Fatalf("%d rows (%v), want Kale merged and Leeks", n, err)
			}
		})
	}
}

// The plain Make is refused a managed kind too, and from the lists routes.
func TestManagedKindIsNotMadeFromTheListsRoutes(t *testing.T) {
	t.Parallel()
	w := newManagedWorld(t)
	_, err := kit.Lists(w.d).Make(w.in(t, parent, home.PlatformListModule), bedsList())
	if !errors.Is(err, kit.ErrNotYours) {
		t.Fatalf("err = %v, want not yours", err)
	}
}

// A refused row or a failure after MakeTx takes the whole write back.
func TestMakeTxRollsBackWhole(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	cases := map[string]struct {
		rows  []string
		after error
	}{
		"a later step fails": {rows: []string{"Kale"}, after: boom},
		"over the cap":       {rows: []string{"Kale", "Leeks", "Chard"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newManagedWorld(t)
			ctx := w.in(t, parent, "garden")
			err := w.db.InTx(ctx, func(tx store.Tx) error {
				if _, err := kit.Lists(w.d).MakeTx(ctx, tx, bedsList(c.rows...)); err != nil {
					return err
				}
				return c.after
			})
			if err == nil {
				t.Fatal("the write passed")
			}
			if open, err := store.ListsOpen(t.Context(), w.db, beds.Key); err != nil || len(open) != 0 {
				t.Fatalf("%d lists left (%v), want none", len(open), err)
			}
		})
	}
}

// ArchiveTx and BringBackTx follow the same table; Archive from /lists is
// refused for everyone, a parent included, and the view says CanEdit false.
func TestManagedListIsPutAwayOnlyInItsModulesWrite(t *testing.T) {
	t.Parallel()
	for _, c := range mayWrite {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newManagedWorld(t)
			k := kit.Lists(w.d)
			own := w.in(t, parent, "garden")
			var made store.List
			if err := w.db.InTx(own, func(tx store.Tx) error {
				var err error
				made, err = k.MakeTx(own, tx, bedsList())
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if v, err := k.Get(w.as(t, parent), made.ID); err != nil || v.CanEdit {
				t.Fatalf("view = %+v (%v), want CanEdit false", v, err)
			}
			if err := k.Archive(w.in(t, parent, home.PlatformListModule), made.ID); statusOf(t, err) != 409 {
				t.Fatalf("archive from /lists: %v, want refused", err)
			}
			ctx := w.in(t, c.r, c.module)
			away := func(do func(context.Context, store.Tx, int64) error) error {
				return w.db.InTx(ctx, func(tx store.Tx) error { return do(ctx, tx, made.ID) })
			}
			wantMay(t, away(k.ArchiveTx), c.parent, c.ok)
			if c.ok {
				if open, _ := store.ListsOpen(t.Context(), w.db, beds.Key); len(open) != 0 {
					t.Fatal("still open after ArchiveTx")
				}
			} else if err := away(k.BringBackTx); err == nil {
				t.Fatal("a refused write brought it back")
			}
			if !c.ok {
				return
			}
			wantMay(t, away(k.BringBackTx), c.parent, c.ok)
			if open, _ := store.ListsOpen(t.Context(), w.db, beds.Key); len(open) != 1 {
				t.Fatal("not open after BringBackTx")
			}
		})
	}
}

// ArchiveTx is for a managed kind only: a plain list is a parent's to put
// away from /lists, and a module may not reach it this way.
func TestArchiveTxRefusesAPlainList(t *testing.T) {
	t.Parallel()
	w := newManagedWorld(t)
	plain := w.make(t, &kit.MakeList{Name: "Hardware"})
	ctx := w.in(t, parent, "garden")
	err := w.db.InTx(ctx, func(tx store.Tx) error { return kit.Lists(w.d).ArchiveTx(ctx, tx, plain.ID) })
	if !errors.Is(err, kit.ErrNotYours) {
		t.Fatalf("err = %v, want not yours", err)
	}
	if v, err := kit.Lists(w.d).Get(w.as(t, parent), plain.ID); err != nil || !v.CanEdit {
		t.Fatalf("view = %+v (%v), want CanEdit true", v, err)
	}
}

// A kind that declares itself single has one open list at a time: a second
// is refused, and so is bringing one back while another is open.
func TestASingleKindHasOneOpenList(t *testing.T) {
	t.Parallel()
	shed := beds
	shed.Key, shed.Single = "garden.shed", true
	w := newListWorld(t)
	w.d.Src.ListKinds = append(w.d.Src.ListKinds, shed)
	k := kit.Lists(w.d)
	ctx := w.in(t, parent, "garden")
	inTx := func(do func(store.Tx) error) error { return w.db.InTx(ctx, do) }
	m := bedsList()
	m.Kind = shed.Key
	var first store.List
	if err := inTx(func(tx store.Tx) error {
		var err error
		first, err = k.MakeTx(ctx, tx, m)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	second := func(tx store.Tx) error { _, err := k.MakeTx(ctx, tx, m); return err }
	if err := inTx(second); statusOf(t, err) != 409 {
		t.Fatalf("a second open list: %v, want refused", err)
	}
	if err := inTx(func(tx store.Tx) error { return k.ArchiveTx(ctx, tx, first.ID) }); err != nil {
		t.Fatal(err)
	}
	if err := inTx(second); err != nil {
		t.Fatalf("a new list once the first is away: %v", err)
	}
	if err := inTx(func(tx store.Tx) error { return k.BringBackTx(ctx, tx, first.ID) }); statusOf(t, err) != 409 {
		t.Fatalf("bringing back beside an open one: %v, want refused", err)
	}
}

// A list or a held board sits under a thing only of its own module, a list
// only of a managed kind, and then it has no rule of its own.
func TestUnderIsOnlyTheModulesOwnThing(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, under string
		board       bool
		kind        home.ListKind
		ok          bool
	}{
		{name: "list under its module's thing", under: "garden.7", kind: beds, ok: true},
		{name: "list under another module's thing", under: "meals.7", kind: beds},
		{name: "list under the bare module", under: "garden.", kind: beds},
		{name: "list of a plain kind", under: "garden.7", kind: plants},
		{name: "board under its module's thing", under: "garden.7", board: true, ok: true},
		{name: "board under another module's thing", under: "meals.7", board: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newManagedWorld(t)
			ctx := w.in(t, parent, "garden")
			var thing string
			err := w.db.InTx(ctx, func(tx store.Tx) error {
				if c.board {
					b, err := kit.Boards(w.d).MakeTx(ctx, tx, &kit.MakeBoard{Key: "bed", Name: "Bed", Under: c.under})
					thing = "board." + b.Key
					return err
				}
				m := bedsList()
				m.Kind, m.Under = c.kind.Key, c.under
				l, err := kit.Lists(w.d).MakeTx(ctx, tx, m)
				thing = kit.ListThing(l.ID)
				return err
			})
			wantMay(t, err, false, c.ok)
			if !c.ok {
				return
			}
			rules, err := store.VisibilityRulesOf(t.Context(), w.db, []string{thing})
			if err != nil || len(rules) != 0 {
				t.Fatalf("rules on %s: %v (%v), want none", thing, rules, err)
			}
		})
	}
}
