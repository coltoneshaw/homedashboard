package kit_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// plots is a kind garden keeps whose rows have days.
var plots = home.ListKind{
	Key: "garden.plots", Module: "garden", Label: "Plots", Fields: []home.ListField{home.ListDay}, Cap: 10, ModuleManaged: true,
}

// datedBeds is a garden list with an open dated row, a done dated row and
// an open row with no day, made in garden's own write.
func datedBeds(t *testing.T, w *listWorld) (store.List, dates.Date) {
	t.Helper()
	day := dates.MustParse("2027-03-10")
	w.d.Src.ListKinds = append(w.d.Src.ListKinds, plots)
	m := bedsList()
	m.Kind, m.Fields = plots.Key, []home.ListField{home.ListDay}
	m.Rows = []kit.ListRow{{Name: "open", Day: &day}, {Name: "done", Day: &day}, {Name: "no day"}}
	own := w.in(t, parent, "garden")
	var made store.List
	if err := w.db.InTx(own, func(tx store.Tx) error {
		var err error
		made, err = kit.Lists(w.d).MakeTx(own, tx, m)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, it := range rowsOf(t, w, made.ID) {
		if it.Name == "done" {
			if err := store.ListItemTick(t.Context(), w.db, made.ID, it.ID, w.clk.Now(), 0); err != nil {
				t.Fatal(err)
			}
		}
	}
	return made, day
}

func rowsOf(t *testing.T, w *listWorld, id int64) map[string]store.ListItem {
	t.Helper()
	items, err := store.ListItems(t.Context(), w.db, id, w.clk.Now().AddDate(-1, 0, 0))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]store.ListItem{}
	for _, it := range items {
		out[it.Name] = it
	}
	return out
}

// ShiftDaysTx moves a held list's open dated rows, and only in a parent's
// write of the kind's own module: done rows and rows with no day stay.
func TestHeldListDaysMoveOnlyInItsModulesWrite(t *testing.T) {
	t.Parallel()
	for _, c := range mayWrite {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newManagedWorld(t)
			made, day := datedBeds(t, w)
			ctx := w.in(t, c.r, c.module)
			var moved int
			err := w.db.InTx(ctx, func(tx store.Tx) error {
				var err error
				moved, err = kit.Lists(w.d).ShiftDaysTx(ctx, tx, made.ID, 3)
				return err
			})
			wantMay(t, err, c.parent, c.ok)
			want := map[string]string{"open": day.String(), "done": day.String(), "no day": ""}
			wantMoved := 0
			if c.ok {
				want["open"], wantMoved = day.AddDays(3).String(), 1
			}
			if moved != wantMoved {
				t.Errorf("moved %d, want %d", moved, wantMoved)
			}
			for name, it := range rowsOf(t, w, made.ID) {
				got := ""
				if it.Day != nil {
					got = it.Day.String()
				}
				if got != want[name] {
					t.Errorf("%s on %q, want %q", name, got, want[name])
				}
			}
		})
	}
}

// RenameTx renames a held list only in its own module's write, and only
// while it still has the name the module says it had.
func TestHeldListIsRenamedOnlyInItsModulesWrite(t *testing.T) {
	t.Parallel()
	for _, c := range mayWrite {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newManagedWorld(t)
			made, _ := datedBeds(t, w)
			ctx := w.in(t, c.r, c.module)
			rename := func(from, to string) (bool, error) {
				var done bool
				err := w.db.InTx(ctx, func(tx store.Tx) error {
					var err error
					done, err = kit.Lists(w.d).RenameTx(ctx, tx, made.ID, from, to)
					return err
				})
				return done, err
			}
			done, err := rename("Other", "Rows")
			wantMay(t, err, c.parent, c.ok)
			if done {
				t.Error("renamed a list whose name differs")
			}
			done, err = rename("Beds", "  Rows  ")
			wantMay(t, err, c.parent, c.ok)
			want := "Beds"
			if c.ok {
				want = "Rows"
			}
			if done != c.ok {
				t.Errorf("renamed %v, want %v", done, c.ok)
			}
			if got, err := store.ListGet(t.Context(), w.db, made.ID); err != nil || got.Name != want {
				t.Errorf("name %q (%v), want %q", got.Name, err, want)
			}
		})
	}
}

// RenameTx renames a held board only in its own module's write; a name
// another board has is made free.
func TestHeldBoardIsRenamedOnlyInItsModulesWrite(t *testing.T) {
	t.Parallel()
	for _, c := range mayWrite {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newManagedWorld(t)
			own := w.in(t, parent, "garden")
			boards := kit.Boards(w.d)
			var held store.MadeBoard
			if err := w.db.InTx(own, func(tx store.Tx) error {
				if _, err := boards.MakeTx(own, tx, &kit.MakeBoard{Key: "rows", Name: "Rows"}); err != nil {
					return err
				}
				var err error
				held, err = boards.MakeTx(own, tx, &kit.MakeBoard{Key: "bed", Name: "Bed"})
				return err
			}); err != nil {
				t.Fatal(err)
			}
			ctx := w.in(t, c.r, c.module)
			rename := func(name string) error {
				return w.db.InTx(ctx, func(tx store.Tx) error {
					_, err := boards.RenameTx(ctx, tx, held.Key, name)
					return err
				})
			}
			if c.ok {
				if err := rename("   "); statusOf(t, err) != 422 {
					t.Errorf("empty name: %v, want 422", err)
				}
			}
			wantMay(t, rename("rows"), c.parent, c.ok)
			want := "Bed"
			if c.ok {
				want = "rows 2"
			}
			var got store.MadeBoard
			if err := w.db.InTx(t.Context(), func(tx store.Tx) error {
				var err error
				got, err = store.MadeBoardGetTx(t.Context(), tx, held.Key)
				return err
			}); err != nil || got.Name != want {
				t.Errorf("name %q (%v), want %q", got.Name, err, want)
			}
		})
	}
}

