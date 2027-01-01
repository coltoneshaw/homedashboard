package kit_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// NamesOf names only lists of a kind the reading module manages, by the
// read stamp the platform puts on a request. Another module, the lists
// routes, a family list and a context with no read stamp get nothing.
func TestNamesOfAnswersOnlyTheReadingModule(t *testing.T) {
	t.Parallel()
	w := newManagedWorld(t)
	own := w.in(t, parent, "garden")
	var bed store.List
	if err := w.db.InTx(own, func(tx store.Tx) error {
		var err error
		bed, err = kit.Lists(w.d).MakeTx(own, tx, bedsList())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	family := w.make(t, &kit.MakeList{Name: "Groceries"})
	ids := []int64{bed.ID, family.ID, bed.ID + family.ID + 100}
	cases := []struct {
		name string
		ctx  func() context.Context
		want map[int64]string
	}{
		{name: "garden reads", ctx: func() context.Context { return kit.WithReader(w.as(t, kid), "garden") }, want: map[int64]string{bed.ID: "Beds"}},
		{name: "another module reads", ctx: func() context.Context { return kit.WithReader(w.as(t, parent), "meals") }, want: map[int64]string{}},
		{name: "the lists routes read", ctx: func() context.Context { return kit.WithReader(w.as(t, parent), home.PlatformListModule) }, want: map[int64]string{}},
		{name: "the platform reads", ctx: func() context.Context { return kit.WithReader(w.as(t, parent), "platform") }, want: map[int64]string{}},
		{name: "a write stamp only", ctx: func() context.Context { return own }, want: map[int64]string{}},
		{name: "no stamp", ctx: func() context.Context { return t.Context() }, want: map[int64]string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, err := kit.Lists(w.d).NamesOf(c.ctx(), w.db, ids)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(c.want) || got[bed.ID] != c.want[bed.ID] {
				t.Fatalf("names = %v, want %v", got, c.want)
			}
		})
	}
}

// The read stamp is a key of its own: a read of garden passes none of the
// write gates that a write of garden passes.
func TestTheReadStampIsNoWrite(t *testing.T) {
	t.Parallel()
	w := newManagedWorld(t)
	k := kit.Lists(w.d)
	own := w.in(t, parent, "garden")
	var bed store.List
	if err := w.db.InTx(own, func(tx store.Tx) error {
		var err error
		bed, err = k.MakeTx(own, tx, bedsList())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	read := kit.WithReader(w.as(t, parent), "garden")
	gates := []struct {
		name string
		do   func(tx store.Tx) error
	}{
		{name: "MakeTx", do: func(tx store.Tx) error { _, err := k.MakeTx(read, tx, bedsList()); return err }},
		{name: "RenameTx", do: func(tx store.Tx) error { _, err := k.RenameTx(read, tx, bed.ID, "Beds", "Rows"); return err }},
		{name: "ArchiveTx", do: func(tx store.Tx) error { return k.ArchiveTx(read, tx, bed.ID) }},
	}
	for _, g := range gates {
		t.Run(g.name, func(t *testing.T) {
			t.Parallel()
			err := w.db.InTx(read, g.do)
			wantMay(t, err, false, false)
		})
	}
}
