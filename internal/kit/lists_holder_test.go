package kit_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// heldKinds are garden's held kinds: shed's lists show as any list does,
// kept's stay with their holder.
var (
	shed = home.ListKind{
		Key: "garden.shed", Module: "garden", Label: "Shed", Fields: []home.ListField{home.ListPerson},
		Cap: 10, Ticks: true, ModuleManaged: true,
	}
	kept = home.ListKind{
		Key: "garden.kept", Module: "garden", Label: "Kept", Fields: []home.ListField{home.ListPerson},
		Cap: 10, Ticks: true, ModuleManaged: true, StaysHeld: true,
	}
)

// holder is garden's HeldSeer in a test: it answers reply (every thing
// asked when reply is nil), or err.
type holder struct {
	reply   []string
	err     error
	parents bool
	tellErr error
}

func (h *holder) SeenHeld(_ context.Context, unders []string) ([]string, error) {
	if h.err != nil {
		return nil, h.err
	}
	if h.reply == nil {
		return unders, nil
	}
	return h.reply, nil
}

func (h *holder) HeldForParents(context.Context, string) (bool, error) { return h.parents, h.tellErr }

// heldWorld is a list world with garden's held kinds and h as its holder,
// or no holder at all when h is nil.
func heldWorld(t *testing.T, h *holder) *listWorld {
	t.Helper()
	w := newListWorld(t)
	w.d.Clock = w.clk
	w.d.Src.ListKinds = append(w.d.Src.ListKinds, shed, kept)
	w.d.Src.HeldSeers = map[string]home.HeldSeer{}
	if h != nil {
		w.d.Src.HeldSeers["garden"] = h
	}
	return w
}

// heldList makes a list of kind under garden.1, in garden's own write,
// with one open row for the kid. forParents keeps garden.1 to the parents.
func (w *listWorld) heldList(t *testing.T, kind string, forParents bool) store.List {
	t.Helper()
	own := w.in(t, parent, "garden")
	m := &kit.MakeList{
		Name: "Tools", Kind: kind, Under: "garden.1", WhoAdds: store.ListAddParents, Ticks: true,
		Fields: []home.ListField{home.ListPerson}, Rows: []kit.ListRow{{Name: "Rake", PersonID: w.kid}},
	}
	var made store.List
	if err := w.db.InTx(own, func(tx store.Tx) error {
		var err error
		made, err = kit.Lists(w.d).MakeTx(own, tx, m)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if forParents {
		if err := w.db.InTx(own, func(tx store.Tx) error {
			return store.VisibilityShowTx(own, tx, store.VisibilityRule{Thing: "garden.1", Audience: store.AudienceParents})
		}); err != nil {
			t.Fatal(err)
		}
	}
	return made
}

// A held list is seen when its chain and its holder both say yes: the
// holder narrows, never opens, and fails closed. Every read and write of
// the list goes through the one test.
func TestAHeldListIsSeenWhenChainAndHolderSayYes(t *testing.T) {
	t.Parallel()
	holders := []struct {
		name string
		h    *holder
		yes  bool
	}{
		{"holder says yes", &holder{}, true},
		{"holder says no", &holder{reply: []string{}}, false},
		{"holder names another thing", &holder{reply: []string{"garden.2"}}, false},
		{"holder fails", &holder{err: errors.New("down")}, false},
		{"no holder", nil, false},
	}
	audiences := []struct {
		name       string
		forParents bool
	}{
		{"for everyone", false},
		{"for parents", true},
	}
	for _, h := range holders {
		for _, a := range audiences {
			for _, r := range readers {
				t.Run(h.name+"/"+a.name+"/"+string(r), func(t *testing.T) {
					t.Parallel()
					w := heldWorld(t, h.h)
					l := w.heldList(t, shed.Key, a.forParents)
					want := h.yes && (!a.forParents || r == parent)
					ctx := w.as(t, r)
					lists := kit.Lists(w.d)

					_, err := lists.Get(ctx, l.ID)
					if got := err == nil; got != want || (err != nil && !errors.Is(err, store.ErrNotFound)) {
						t.Fatalf("Get: seen %v, want %v (%v)", got, want, err)
					}
					_, _, err = lists.Items(ctx, l.ID)
					if got := err == nil; got != want {
						t.Fatalf("Items: seen %v, want %v (%v)", got, want, err)
					}
					all, err := lists.ByKind(ctx, "")
					if err != nil {
						t.Fatal(err)
					}
					if got := slices.ContainsFunc(all, func(v kit.ListView) bool { return v.ID == l.ID }); got != want {
						t.Fatalf("ByKind: seen %v, want %v", got, want)
					}
					hidden, err := kit.NewListTiles(w.d).HiddenTiles(ctx, []home.Tile{listTile(l.ID)})
					if err != nil {
						t.Fatal(err)
					}
					if hidden[0] == want {
						t.Fatalf("tile hidden %v, want seen %v", hidden[0], want)
					}
					todos, err := kit.ListTodoSource(w.d).Todos(ctx, home.TodoQuery{PersonID: w.kid, Date: dates.MustParse("2027-03-01"), Viewer: auth.From(ctx)})
					if err != nil {
						t.Fatal(err)
					}
					if got := len(todos) == 1; got != want {
						t.Fatalf("Today: %d rows, want seen %v", len(todos), want)
					}
					// A parent's write passes only on a list the parent sees;
					// anyone else is refused either way.
					_, _, err = lists.Add(ctx, l.ID, &kit.ListRow{Name: "Hoe"})
					switch {
					case !want && !errors.Is(err, store.ErrNotFound) && !errors.Is(err, home.ErrNeedsParent):
						t.Fatalf("Add on an unseen list: %v", err)
					case want && r == parent && err != nil:
						t.Fatalf("parent Add: %v", err)
					case r != parent && err == nil:
						t.Fatal("Add passed for someone not a parent")
					}
				})
			}
		}
	}
}

// A kind that stays held keeps its lists with their holder: read by id,
// never among the household's lists, tiles or Today. A held kind that does
// not stay held, as a project's, shows everywhere a list does.
func TestAListThatStaysHeldIsNotAmongTheHouseholdsLists(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		kind  home.ListKind
		shown bool
	}{{shed, true}, {kept, false}} {
		t.Run(c.kind.Key, func(t *testing.T) {
			t.Parallel()
			w := heldWorld(t, &holder{})
			l := w.heldList(t, c.kind.Key, false)
			for _, r := range readers {
				ctx := w.as(t, r)
				lists := kit.Lists(w.d)
				if _, err := lists.Get(ctx, l.ID); err != nil {
					t.Fatalf("%s Get: %v", r, err)
				}
				for _, of := range []string{"", c.kind.Key} {
					all, err := lists.ByKind(ctx, of)
					if err != nil {
						t.Fatal(err)
					}
					if got := slices.ContainsFunc(all, func(v kit.ListView) bool { return v.ID == l.ID }); got != c.shown {
						t.Fatalf("%s ByKind(%q): %v, want %v", r, of, got, c.shown)
					}
				}
				hidden, err := kit.NewListTiles(w.d).HiddenTiles(ctx, []home.Tile{listTile(l.ID)})
				if err != nil {
					t.Fatal(err)
				}
				if hidden[0] == c.shown {
					t.Fatalf("%s tile hidden %v", r, hidden[0])
				}
				todos, err := kit.ListTodoSource(w.d).Todos(ctx, home.TodoQuery{PersonID: w.kid, Date: dates.MustParse("2027-03-01"), Viewer: auth.From(ctx)})
				if err != nil {
					t.Fatal(err)
				}
				if got := len(todos) == 1; got != c.shown {
					t.Fatalf("%s Today: %d rows", r, len(todos))
				}
			}
		})
	}
}

// A write to a held list is told to the parents alone when the holder
// keeps the thing to them or cannot say; otherwise as its rule says.
func TestAHeldListsWriteIsToldNoWiderThanItsHolder(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		h       *holder
		parents bool
	}{
		{"holder open", &holder{}, false},
		{"holder keeps to parents", &holder{parents: true}, true},
		{"holder fails", &holder{tellErr: errors.New("down")}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := heldWorld(t, c.h)
			l := w.heldList(t, shed.Key, false)
			events, stop := w.d.Bus.Subscribe()
			defer stop()
			if _, _, err := kit.Lists(w.d).Add(w.as(t, parent), l.ID, &kit.ListRow{Name: "Hoe"}); err != nil {
				t.Fatal(err)
			}
			e := <-events
			if e.Parents != c.parents || len(e.People) != 0 {
				t.Fatalf("told parents %v people %v, want parents %v", e.Parents, e.People, c.parents)
			}
		})
	}
}

func listTile(id int64) home.Tile {
	return home.Tile{Widget: "lists.list", Settings: []byte(`{"listId":` + strconv.FormatInt(id, 10) + `}`)}
}

// RemoveTx deletes only a list held under the calling module's own thing,
// of a kind that module declared, in a parent's write: another module's
// list, a household list and a project's list are refused and stay, rows
// and all.
func TestRemoveTxTakesOnlyTheModulesOwnHeldList(t *testing.T) {
	t.Parallel()
	pond := home.ListKind{Key: "pond.kept", Module: "pond", Label: "Pond", Cap: 10, Ticks: true, ModuleManaged: true, StaysHeld: true}
	tasks := home.ListKind{Key: "projects.tasks", Module: "projects", Label: "Tasks", Cap: 10, Ticks: true, ModuleManaged: true}
	held := func(w *listWorld, module string, kind home.ListKind, under string) store.List {
		own := w.in(t, parent, module)
		var l store.List
		if err := w.db.InTx(own, func(tx store.Tx) error {
			var err error
			l, err = kit.Lists(w.d).MakeTx(own, tx, &kit.MakeList{
				Name: "Held", Kind: kind.Key, Under: under, WhoAdds: store.ListAddParents, Ticks: true,
				Rows: []kit.ListRow{{Name: "One"}},
			})
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return l
	}
	cases := []struct {
		name string
		by   reader
		make func(w *listWorld) store.List
		ok   bool
	}{
		{"its own", parent, func(w *listWorld) store.List { return held(w, "garden", kept, "garden.1") }, true},
		{"its own, by a kid", kid, func(w *listWorld) store.List { return held(w, "garden", kept, "garden.1") }, false},
		{"another module's", parent, func(w *listWorld) store.List { return held(w, "pond", pond, "pond.1") }, false},
		{"a household list", parent, func(w *listWorld) store.List { return w.make(t, &kit.MakeList{}) }, false},
		{"a project's", parent, func(w *listWorld) store.List { return held(w, "projects", tasks, "projects.1") }, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := heldWorld(t, &holder{})
			w.d.Src.ListKinds = append(w.d.Src.ListKinds, pond, tasks)
			l := c.make(w)
			ctx := w.in(t, c.by, "garden")
			err := w.db.InTx(ctx, func(tx store.Tx) error { return kit.Lists(w.d).RemoveTx(ctx, tx, l.ID) })
			if (err == nil) != c.ok {
				t.Fatalf("RemoveTx: %v, want ok %v", err, c.ok)
			}
			lists, err := store.QueryOne(t.Context(), w.db, "count lists", store.Value[int64], `SELECT count(*) FROM lists WHERE id = $1`, l.ID)
			if err != nil {
				t.Fatal(err)
			}
			rows, err := store.QueryOne(t.Context(), w.db, "count rows", store.Value[int64], `SELECT count(*) FROM list_items WHERE list_id = $1`, l.ID)
			if err != nil {
				t.Fatal(err)
			}
			if gone := lists == 0 && rows == 0; gone != c.ok {
				t.Errorf("list %d and %d rows left, want gone %v", lists, rows, c.ok)
			}
		})
	}
}
