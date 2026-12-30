package kit_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// listWorld is a database with a parent and two kids, and the deps kit.Lists
// takes. plants is a module's kind, on while plantsOn says so.
type listWorld struct {
	db                 *store.DB
	clk                *clock.Manual
	d                  home.Deps
	parent, kid, other int64
	plantsOn           bool
}

var plants = home.ListKind{
	Key: "garden.plants", Module: "garden", Label: "Plants", Fields: []home.ListField{home.ListNote, home.ListLabel},
	LabelName: "Nursery", Cap: 3, Ticks: true, TidyAfterDays: 7,
}

func newListWorld(t *testing.T) *listWorld {
	t.Helper()
	w := &listWorld{clk: clock.Fixed(time.Date(2027, 3, 1, 9, 0, 0, 0, time.UTC)), plantsOn: true}
	w.db = storetest.OpenAt(t, w.clk)
	w.parent = newPerson(t, w.db, "Alex", "#ffd480", auth.RoleParent, true)
	w.kid = newPerson(t, w.db, "Wren", "#9ec9ff", auth.RoleKid, true)
	w.other = newPerson(t, w.db, "Fi", "#ffb3c7", auth.RoleKid, true)
	w.d = home.Deps{
		DB: w.db, Log: slog.New(slog.DiscardHandler), Bus: events.NewBus(w.clk, slog.New(slog.DiscardHandler)),
		Src: &home.Sources{
			ListKinds: []home.ListKind{plants},
			ModuleOn: func(_ context.Context, id string) (bool, error) {
				return id != "garden" || w.plantsOn, nil
			},
		},
	}
	return w
}

// reader is who asks: a bare wall, a kid, the other kid or a parent.
type reader string

const (
	wall   reader = "wall"
	kid    reader = "kid"
	other  reader = "other kid"
	parent reader = "parent"
)

var readers = []reader{wall, kid, other, parent}

func (w *listWorld) as(t *testing.T, r reader) context.Context {
	t.Helper()
	p := auth.Principal{Kind: auth.KindDevice, DeviceID: 1}
	switch r {
	case wall:
	case kid:
		p = auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: w.kid, Role: auth.RoleKid}
	case other:
		p = auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: w.other, Role: auth.RoleKid}
	case parent:
		p = auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: w.parent, Role: auth.RoleParent}
	}
	return auth.With(t.Context(), auth.Identity{Principal: p})
}

func (w *listWorld) make(t *testing.T, m *kit.MakeList) store.List {
	t.Helper()
	if m.Name == "" {
		m.Name = "Things"
	}
	if m.Kind == "" {
		m.Kind = "lists.plain"
	}
	if m.WhoAdds == "" {
		m.WhoAdds = store.ListAddAnyone
	}
	if m.Audience.String() == "" {
		m.Audience = kit.Everyone()
	}
	l, err := kit.Lists(w.d).Make(w.as(t, parent), m)
	if err != nil {
		t.Fatalf("make: %v", err)
	}
	return l
}

func (w *listWorld) add(t *testing.T, r reader, id int64, row *kit.ListRow) store.ListItem {
	t.Helper()
	it, _, err := kit.Lists(w.d).Add(w.as(t, r), id, row)
	if err != nil {
		t.Fatalf("add as %s: %v", r, err)
	}
	return it
}

// statusOf is the HTTP status kit.Fail would answer for err; 200 for nil.
func statusOf(t *testing.T, err error) int {
	t.Helper()
	if err == nil {
		return http.StatusOK
	}
	var status huma.StatusError
	if !errors.As(kit.Fail(t.Context(), slog.New(slog.DiscardHandler), err), &status) {
		t.Fatalf("no status for %v", err)
	}
	return status.GetStatus()
}

// Every rule of who may do what to a list, asked of each kind of reader.
func TestListsWhoMay(t *testing.T) {
	t.Parallel()
	w := newListWorld(t)
	k := kit.Lists(w.d)
	type want map[reader]int
	const ok, forbidden, conflict, invalid = http.StatusOK, http.StatusForbidden, http.StatusConflict, http.StatusUnprocessableEntity
	cases := []struct {
		name string
		// do makes what it needs as a parent and then asks as r.
		do   func(t *testing.T, r reader) error
		want want
	}{
		{"add to anyone's family list", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{})
			_, _, err := k.Add(w.as(t, r), l.ID, &kit.ListRow{Name: "Tape"})
			return err
		}, want{wall: ok, kid: ok, other: ok, parent: ok}},
		{"add to a signed-in list", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{WhoAdds: store.ListAddSignedIn})
			_, _, err := k.Add(w.as(t, r), l.ID, &kit.ListRow{Name: "Tape"})
			return err
		}, want{wall: conflict, kid: ok, other: ok, parent: ok}},
		{"add to a parents' list", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{WhoAdds: store.ListAddParents})
			_, _, err := k.Add(w.as(t, r), l.ID, &kit.ListRow{Name: "Tape"})
			return err
		}, want{wall: forbidden, kid: forbidden, other: forbidden, parent: ok}},
		{"add to the kid's own list", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{PersonID: w.kid})
			_, _, err := k.Add(w.as(t, r), l.ID, &kit.ListRow{Name: "Tape"})
			return err
		}, want{wall: ok, kid: ok, other: forbidden, parent: ok}},
		{"add a row given the kid", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Fields: []home.ListField{home.ListPerson}})
			_, _, err := k.Add(w.as(t, r), l.ID, &kit.ListRow{Name: "Tape", PersonID: w.kid})
			return err
		}, want{wall: ok, kid: ok, other: forbidden, parent: ok}},
		{"add a field the list does not use", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{})
			_, _, err := k.Add(w.as(t, r), l.ID, &kit.ListRow{Name: "Tape", Note: "wide"})
			return err
		}, want{wall: invalid, kid: invalid, other: invalid, parent: invalid}},
		{"tick on anyone's list", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Ticks: true})
			it := w.add(t, parent, l.ID, &kit.ListRow{Name: "Tape"})
			return k.Tick(w.as(t, r), l.ID, it.ID)
		}, want{wall: ok, kid: ok, other: ok, parent: ok}},
		{"tick on a signed-in list", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Ticks: true, WhoAdds: store.ListAddSignedIn})
			it := w.add(t, parent, l.ID, &kit.ListRow{Name: "Tape"})
			return k.Tick(w.as(t, r), l.ID, it.ID)
		}, want{wall: conflict, kid: ok, other: ok, parent: ok}},
		{"tick on a list that does not tick", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{})
			it := w.add(t, parent, l.ID, &kit.ListRow{Name: "Tape"})
			return k.Tick(w.as(t, r), l.ID, it.ID)
		}, want{wall: conflict, kid: conflict, other: conflict, parent: conflict}},
		{"tick on a sibling's list", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Ticks: true, PersonID: w.other})
			it := w.add(t, parent, l.ID, &kit.ListRow{Name: "Tape"})
			return k.Tick(w.as(t, r), l.ID, it.ID)
		}, want{wall: ok, kid: forbidden, other: ok, parent: ok}},
		{"tick the kid's given row on a parents' list", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Ticks: true, WhoAdds: store.ListAddParents, Fields: []home.ListField{home.ListPerson}})
			it := w.add(t, parent, l.ID, &kit.ListRow{Name: "Tape", PersonID: w.kid})
			return k.Tick(w.as(t, r), l.ID, it.ID)
		}, want{wall: forbidden, kid: ok, other: forbidden, parent: ok}},
		{"tick an ungiven row on a parents' list", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Ticks: true, WhoAdds: store.ListAddParents, Fields: []home.ListField{home.ListPerson}})
			it := w.add(t, parent, l.ID, &kit.ListRow{Name: "Tape"})
			return k.Tick(w.as(t, r), l.ID, it.ID)
		}, want{wall: forbidden, kid: forbidden, other: forbidden, parent: ok}},
		{"tick the kid's given row on a signed-in list", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Ticks: true, WhoAdds: store.ListAddSignedIn, Fields: []home.ListField{home.ListPerson}})
			it := w.add(t, parent, l.ID, &kit.ListRow{Name: "Tape", PersonID: w.kid})
			return k.Tick(w.as(t, r), l.ID, it.ID)
		}, want{wall: conflict, kid: ok, other: ok, parent: ok}},
		{"untick the kid's given row on a parents' list", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Ticks: true, WhoAdds: store.ListAddParents, Fields: []home.ListField{home.ListPerson}})
			it := w.add(t, parent, l.ID, &kit.ListRow{Name: "Tape", PersonID: w.kid})
			if err := k.Tick(w.as(t, parent), l.ID, it.ID); err != nil {
				t.Fatal(err)
			}
			return k.Untick(w.as(t, r), l.ID, it.ID)
		}, want{wall: forbidden, kid: ok, other: forbidden, parent: ok}},
		{"make a list", func(t *testing.T, r reader) error {
			_, err := k.Make(w.as(t, r), &kit.MakeList{Name: "New", Kind: "lists.plain", WhoAdds: store.ListAddAnyone})
			return err
		}, want{wall: forbidden, kid: forbidden, other: forbidden, parent: ok}},
		{"put a list away", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{})
			return k.Archive(w.as(t, r), l.ID)
		}, want{wall: forbidden, kid: forbidden, other: forbidden, parent: ok}},
		{"untick on a signed-in list", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Ticks: true, WhoAdds: store.ListAddSignedIn})
			it := w.add(t, parent, l.ID, &kit.ListRow{Name: "Tape"})
			if err := k.Tick(w.as(t, parent), l.ID, it.ID); err != nil {
				t.Fatal(err)
			}
			return k.Untick(w.as(t, r), l.ID, it.ID)
		}, want{wall: conflict, kid: ok, other: ok, parent: ok}},
		{"change the kid's open row", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{})
			it := w.add(t, kid, l.ID, &kit.ListRow{Name: "Tape"})
			_, err := k.Change(w.as(t, r), l.ID, it.ID, &kit.ListChange{Name: kit.Ptr("Glue")})
			return err
		}, want{wall: forbidden, kid: ok, other: forbidden, parent: ok}},
		{"change the kid's ticked row", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Ticks: true})
			it := w.add(t, kid, l.ID, &kit.ListRow{Name: "Tape"})
			if err := k.Tick(w.as(t, kid), l.ID, it.ID); err != nil {
				t.Fatal(err)
			}
			_, err := k.Change(w.as(t, r), l.ID, it.ID, &kit.ListChange{Name: kit.Ptr("Glue")})
			return err
		}, want{wall: forbidden, kid: forbidden, other: forbidden, parent: ok}},
		{"give a row to the kid", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Fields: []home.ListField{home.ListPerson}})
			it := w.add(t, parent, l.ID, &kit.ListRow{Name: "Tape"})
			_, err := k.Change(w.as(t, r), l.ID, it.ID, &kit.ListChange{PersonID: kit.Ptr(w.kid)})
			return err
		}, want{wall: forbidden, kid: forbidden, other: forbidden, parent: ok}},
		{"remove the kid's open row", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{})
			it := w.add(t, kid, l.ID, &kit.ListRow{Name: "Tape"})
			return k.Remove(w.as(t, r), l.ID, it.ID)
		}, want{wall: forbidden, kid: ok, other: forbidden, parent: ok}},
		{"remove the kid's ticked row", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Ticks: true})
			it := w.add(t, kid, l.ID, &kit.ListRow{Name: "Tape"})
			if err := k.Tick(w.as(t, kid), l.ID, it.ID); err != nil {
				t.Fatal(err)
			}
			return k.Remove(w.as(t, r), l.ID, it.ID)
		}, want{wall: forbidden, kid: forbidden, other: forbidden, parent: ok}},
		{"remove a row the wall added", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{})
			it := w.add(t, wall, l.ID, &kit.ListRow{Name: "Tape"})
			return k.Remove(w.as(t, r), l.ID, it.ID)
		}, want{wall: forbidden, kid: forbidden, other: forbidden, parent: ok}},
		{"clear the ticked rows", func(t *testing.T, r reader) error {
			l := w.make(t, &kit.MakeList{Ticks: true})
			_, err := k.Clear(w.as(t, r), l.ID)
			return err
		}, want{wall: forbidden, kid: forbidden, other: forbidden, parent: ok}},
	}
	for _, tc := range cases {
		for _, r := range readers {
			t.Run(tc.name+" as "+string(r), func(t *testing.T) {
				t.Parallel()
				if got := statusOf(t, tc.do(t, r)); got != tc.want[r] {
					t.Fatalf("status = %d, want %d", got, tc.want[r])
				}
			})
		}
	}
}

// A list a reader may not see is not found to them, for a read and for a
// write, and is absent from ByKind. An archived list is nobody's.
func TestListsUnseenIsNotFound(t *testing.T) {
	t.Parallel()
	w := newListWorld(t)
	k := kit.Lists(w.d)
	archived := w.make(t, &kit.MakeList{Name: "Old"})
	if err := k.Archive(w.as(t, parent), archived.ID); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		list store.List
		sees map[reader]bool
	}{
		{"everyone's", w.make(t, &kit.MakeList{Name: "All", Audience: kit.Everyone()}), map[reader]bool{wall: true, kid: true, other: true, parent: true}},
		{"the parents'", w.make(t, &kit.MakeList{Name: "Gifts", Audience: kit.ParentsOnly()}), map[reader]bool{parent: true}},
		{"the kid's", w.make(t, &kit.MakeList{Name: "Mine", Audience: kit.OnlyPeople(w.kid)}), map[reader]bool{kid: true, parent: true}},
		{"archived", archived, map[reader]bool{}},
	}
	for _, tc := range cases {
		for _, r := range readers {
			t.Run(tc.name+" as "+string(r), func(t *testing.T) {
				t.Parallel()
				ctx := w.as(t, r)
				_, err := k.Get(ctx, tc.list.ID)
				if seen := err == nil; seen != tc.sees[r] {
					t.Fatalf("get: seen = %v (%v), want %v", seen, err, tc.sees[r])
				}
				if !tc.sees[r] && !errors.Is(err, store.ErrNotFound) {
					t.Fatalf("get = %v, want not found", err)
				}
				if _, _, err := k.Add(ctx, tc.list.ID, &kit.ListRow{Name: "Tape"}); !tc.sees[r] && !errors.Is(err, store.ErrNotFound) {
					t.Fatalf("add = %v, want not found", err)
				}
				all, err := k.ByKind(ctx, "")
				if err != nil {
					t.Fatal(err)
				}
				listed := false
				for i := range all {
					listed = listed || all[i].ID == tc.list.ID
				}
				if listed != tc.sees[r] {
					t.Fatalf("listed = %v, want %v", listed, tc.sees[r])
				}
			})
		}
	}
}

// A shopping list merges an open row of the same name and unit; a module's
// kind holds its cap; a module that is off takes its lists with it.
func TestListsMergeCapAndModuleOff(t *testing.T) {
	t.Parallel()
	w := newListWorld(t)
	k := kit.Lists(w.d)
	ctx := w.as(t, parent)
	shop := w.make(t, &kit.MakeList{Kind: "lists.shopping", Fields: []home.ListField{home.ListAmount, home.ListLabel}, Ticks: true})
	cases := []struct {
		row        kit.ListRow
		wantMerged bool
		wantAmount string
	}{
		{kit.ListRow{Name: "Milk", Amount: "1", Unit: "l"}, false, "1"},
		{kit.ListRow{Name: " milk", Amount: "1.5", Unit: "L"}, true, "2.5"},
		{kit.ListRow{Name: "Milk", Unit: "carton"}, false, ""},
		{kit.ListRow{Name: "Milk", Unit: "carton", Amount: "2"}, true, "2"},
	}
	for _, tc := range cases {
		it, merged, err := k.Add(ctx, shop.ID, &tc.row)
		if err != nil {
			t.Fatalf("add %+v: %v", tc.row, err)
		}
		got := ""
		if it.Milli != nil {
			got = kit.AmountText(*it.Milli)
		}
		if merged != tc.wantMerged || got != tc.wantAmount {
			t.Fatalf("add %+v: merged %v at %q, want %v at %q", tc.row, merged, got, tc.wantMerged, tc.wantAmount)
		}
	}
	garden := w.make(t, &kit.MakeList{Kind: plants.Key, Fields: []home.ListField{home.ListLabel}, Ticks: true})
	for _, name := range []string{"Fern", "Moss", "Ivy"} {
		w.add(t, parent, garden.ID, &kit.ListRow{Name: name})
	}
	_, _, err := k.Add(ctx, garden.ID, &kit.ListRow{Name: "Sage"})
	if got := statusOf(t, err); got != http.StatusConflict {
		t.Fatalf("past the cap = %d (%v), want 409", got, err)
	}
	if _, err := k.Make(ctx, &kit.MakeList{Name: "Bad", Kind: plants.Key, WhoAdds: store.ListAddAnyone, Fields: []home.ListField{home.ListDay}}); statusOf(t, err) != http.StatusUnprocessableEntity {
		t.Fatalf("a field the kind does not allow = %v, want 422", err)
	}
	v, err := k.Get(ctx, garden.ID)
	if err != nil {
		t.Fatal(err)
	}
	if v.Kind.LabelName != "Nursery" || v.Left != 3 || !v.CanAdd {
		t.Fatalf("view = %+v", v)
	}
	w.plantsOn = false
	if _, err := k.Get(ctx, garden.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a list of a module that is off = %v, want not found", err)
	}
}

// Ticking twice keeps the first tick; unticking beside an open twin is a
// conflict; old ticked rows drop out of Items and are tidied on the next add.
func TestListsTickUntickAndTidy(t *testing.T) {
	t.Parallel()
	w := newListWorld(t)
	k := kit.Lists(w.d)
	shop := w.make(t, &kit.MakeList{Kind: "lists.shopping", Fields: []home.ListField{home.ListAmount}, Ticks: true})
	milk := w.add(t, kid, shop.ID, &kit.ListRow{Name: "Milk", Unit: "l"})
	if err := k.Tick(w.as(t, kid), shop.ID, milk.ID); err != nil {
		t.Fatal(err)
	}
	if err := k.Tick(w.as(t, other), shop.ID, milk.ID); err != nil {
		t.Fatalf("second tick: %v", err)
	}
	_, items, err := k.Items(w.as(t, parent), shop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].TickedBy != w.kid {
		t.Fatalf("items = %+v, want milk ticked by the kid", items)
	}
	w.add(t, parent, shop.ID, &kit.ListRow{Name: "milk", Unit: "L"})
	err = k.Untick(w.as(t, parent), shop.ID, milk.ID)
	if got := statusOf(t, err); got != http.StatusConflict {
		t.Fatalf("untick beside an open twin = %d (%v), want 409", got, err)
	}
	w.clk.Advance(15 * 24 * time.Hour)
	_, items, err = k.Items(w.as(t, parent), shop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].TickedAt != nil {
		t.Fatalf("items after 15 days = %+v, want only the open row", items)
	}
	w.add(t, parent, shop.ID, &kit.ListRow{Name: "Eggs"})
	if err := k.Untick(w.as(t, parent), shop.ID, milk.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("the tidied row = %v, want not found", err)
	}
}

// Each list is a thing under lists.everything, closed as made: what a
// parent chose is the rule, and an archived list leaves Visibility.
func TestListsAreThings(t *testing.T) {
	t.Parallel()
	w := newListWorld(t)
	k := kit.Lists(w.d)
	ctx := w.as(t, parent)
	first := w.make(t, &kit.MakeList{Name: "Hardware", Audience: kit.ParentsOnly()})
	gone := w.make(t, &kit.MakeList{Name: "Gone"})
	if err := k.Archive(ctx, gone.ID); err != nil {
		t.Fatal(err)
	}
	things, err := k.Things(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []home.Thing{
		{ID: "lists.everything", Name: "Lists"},
		// The grocery list the migrations make. This kit knows no Meals,
		// so not its kind's openness either.
		{ID: kit.ListThing(first.ID - 1), Name: "Groceries", Parent: "lists.everything"},
		{ID: kit.ListThing(first.ID), Name: "Hardware", Parent: "lists.everything"},
	}
	if len(things) != len(want) {
		t.Fatalf("things = %+v, want %+v", things, want)
	}
	for i := range want {
		if things[i] != want[i] {
			t.Fatalf("thing %d = %+v, want %+v", i, things[i], want[i])
		}
	}
	rules, err := store.VisibilityRulesOf(ctx, w.db, []string{kit.ListThing(first.ID)})
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 || rules[0].Audience != store.AudienceParents {
		t.Fatalf("rules = %+v, want the parents", rules)
	}
}

// Make keeps where a list shows, and a list shows nowhere unless asked.
func TestListsMakeKeepsWhereItShows(t *testing.T) {
	t.Parallel()
	w := newListWorld(t)
	cases := []struct {
		name       string
		plus, page bool
	}{
		{"nowhere", false, false},
		{"on the plus", true, false},
		{"its own page", false, true},
		{"both", true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			l := w.make(t, &kit.MakeList{IsOnPlus: tc.plus, HasPage: tc.page})
			got, err := store.ListGet(t.Context(), w.db, l.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.IsOnPlus != tc.plus || got.HasPage != tc.page {
				t.Errorf("plus %v page %v, want %v %v", got.IsOnPlus, got.HasPage, tc.plus, tc.page)
			}
		})
	}
}

// MakeAtStart is for a module's seed or start: it makes a list only outside
// a request and with nobody signed in.
func TestListsMakeAtStartIsNoRoute(t *testing.T) {
	t.Parallel()
	w := newListWorld(t)
	k := kit.Lists(w.d)
	cases := []struct {
		name string
		ctx  func(t *testing.T) context.Context
		ok   bool
	}{
		{"at start", func(t *testing.T) context.Context { return t.Context() }, true},
		{"in a request", func(t *testing.T) context.Context { return kit.WithRequestID(t.Context(), "r1") }, false},
		{"as a parent", func(t *testing.T) context.Context { return w.as(t, parent) }, false},
		{"as a bare wall", func(t *testing.T) context.Context { return w.as(t, wall) }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := k.MakeAtStart(tc.ctx(t), &kit.MakeList{Name: "Own", Kind: "lists.plain", WhoAdds: store.ListAddAnyone})
			if (err == nil) != tc.ok {
				t.Errorf("err = %v, want ok %v", err, tc.ok)
			}
		})
	}
}
