package httpapi

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// priced is a list for everyone that anyone adds to, whose rows carry a
// note, a person and a price.
func (w *listsWorld) priced(t *testing.T, name string) wire.ListSummary {
	t.Helper()
	return w.makeList(t, &wire.MakeList{Name: name, Fields: []string{"note", "person", "price"}, IsForEveryone: true, WhoAdds: "anyone"})
}

// Who may add or change a row may set its price, change it and clear it,
// 0 a real price; nothing new decides who.
func TestListsRoutesPrice(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	for _, reader := range []string{"parent", "kid", "wall"} {
		t.Run(reader, func(t *testing.T) {
			t.Parallel()
			c := w.client(reader)
			l := w.priced(t, "Shop for "+reader)
			row := w.add(t, c, l.ID, wire.AddListItem{Name: "Kite", PriceCents: ptr[int64](1299)})
			if row.PriceCents == nil || *row.PriceCents != 1299 {
				t.Fatalf("price = %v, want 1299", row.PriceCents)
			}
			free := w.add(t, c, l.ID, wire.AddListItem{Name: "Sticker", PriceCents: ptr[int64](0)})
			if free.PriceCents == nil || *free.PriceCents != 0 {
				t.Fatalf("a price of 0 = %v", free.PriceCents)
			}
			none := w.add(t, c, l.ID, wire.AddListItem{Name: "Ribbon"})
			if none.PriceCents != nil {
				t.Fatalf("no price = %v", *none.PriceCents)
			}
			if reader == "wall" {
				// A row the wall added is a parent's to change.
				c = w.parent
			}
			for _, tc := range []struct {
				name   string
				change wire.ChangeListItem
				want   *int64
			}{
				{"changed", wire.ChangeListItem{PriceCents: ptr[int64](999)}, ptr[int64](999)},
				{"a name leaves it", wire.ChangeListItem{Name: ptr("Red kite")}, ptr[int64](999)},
				{"cleared", wire.ChangeListItem{ClearPrice: true}, nil},
				{"set again", wire.ChangeListItem{PriceCents: ptr[int64](5)}, ptr[int64](5)},
			} {
				resp := apitest.Do(t, c, http.MethodPatch, itemPath(l.ID, row.ID), tc.change)
				apitest.WantStatus(t, resp, http.StatusOK)
				got := apitest.Decode[wire.ListItem](t, resp).PriceCents
				if (got == nil) != (tc.want == nil) || got != nil && *got != *tc.want {
					t.Fatalf("%s: price = %v, want %v", tc.name, got, tc.want)
				}
			}
		})
	}
}

// A price is refused on a list that does not use price, out of range, and
// on a list that merges rows: two rows made one would have no one price.
func TestListsRoutesPriceRefused(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	plain := w.makeList(t, &wire.MakeList{Name: "Plain", Fields: []string{"note"}, IsForEveryone: true, WhoAdds: "anyone"})
	priced := w.priced(t, "Priced")
	shop := w.makeList(t, &wire.MakeList{Name: "Shop", Fields: []string{"amount"}, IsForEveryone: true, WhoAdds: "anyone"})
	row := w.add(t, w.parent, plain.ID, wire.AddListItem{Name: "Tape"})
	tests := []struct {
		name, method, path string
		body               any
		want               int
	}{
		{"a price on a list without one", http.MethodPost, listPath(plain.ID) + "/items", wire.AddListItem{Name: "Glue", PriceCents: ptr[int64](100)}, http.StatusUnprocessableEntity},
		{"a price changed onto a list without one", http.MethodPatch, itemPath(plain.ID, row.ID), wire.ChangeListItem{PriceCents: ptr[int64](100)}, http.StatusUnprocessableEntity},
		{"below 0", http.MethodPost, listPath(priced.ID) + "/items", wire.AddListItem{Name: "Glue", PriceCents: ptr[int64](-1)}, http.StatusUnprocessableEntity},
		{"above the most", http.MethodPost, listPath(priced.ID) + "/items", wire.AddListItem{Name: "Glue", PriceCents: ptr[int64](100_000_000)}, http.StatusUnprocessableEntity},
		{"a made list with amount and price", http.MethodPost, "/api/v1/lists", wire.MakeList{Name: "Both", Fields: []string{"amount", "price"}, WhoAdds: "anyone"}, http.StatusUnprocessableEntity},
		{"price added to a list that merges", http.MethodPatch, listPath(shop.ID), wire.ChangeList{Fields: []string{"amount", "price"}}, http.StatusUnprocessableEntity},
		{"amount added to a list with price", http.MethodPatch, listPath(priced.ID), wire.ChangeList{Fields: []string{"amount", "price"}}, http.StatusUnprocessableEntity},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			apitest.WantStatus(t, apitest.Do(t, w.parent, tc.method, tc.path, tc.body), tc.want)
		})
	}
	// A list gains price when it does not merge, and loses it while no open
	// row has one. Its own list, as the rows above run after this.
	later := w.makeList(t, &wire.MakeList{Name: "Later", Fields: []string{"note"}, IsForEveryone: true, WhoAdds: "anyone"})
	resp := apitest.Do(t, w.parent, http.MethodPatch, listPath(later.ID), wire.ChangeList{Fields: []string{"note", "price"}})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.ListSummary](t, resp); got.Totals == nil || *got.Totals != (wire.ListTotals{}) {
		t.Fatalf("totals after gaining price = %+v", got.Totals)
	}
	w.add(t, w.parent, later.ID, wire.AddListItem{Name: "Glue", PriceCents: ptr[int64](100)})
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, listPath(later.ID), wire.ChangeList{Fields: []string{"note"}}), http.StatusUnprocessableEntity)
}

// The totals add up the rows each reader sees, open and ticked, a row with
// no price counting 0, in the list's read and in its summary alike; a list
// without price has none.
func TestListsRoutesTotals(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	l := w.priced(t, "Party")
	for _, r := range []wire.AddListItem{
		{Name: "Cake", PriceCents: ptr[int64](2500)},
		{Name: "Candles", PriceCents: ptr[int64](0)},
		{Name: "Balloons"},
		{Name: "Cups", PriceCents: ptr[int64](450)},
		{Name: "Hats", PriceCents: ptr[int64](300)},
	} {
		row := w.add(t, w.parent, l.ID, r)
		if r.Name == "Cups" || r.Name == "Balloons" {
			apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, itemPath(l.ID, row.ID)+"/done", nil), http.StatusNoContent)
		}
	}
	want := wire.ListTotals{OpenCents: 2800, DoneCents: 450}
	for _, reader := range []string{"parent", "kid", "wall"} {
		t.Run(reader, func(t *testing.T) {
			t.Parallel()
			c := w.client(reader)
			detail := apitestGet[wire.ListDetail](t, c, listPath(l.ID))
			if detail.Totals == nil || *detail.Totals != want {
				t.Fatalf("the list's totals = %+v, want %+v", detail.Totals, want)
			}
			for _, s := range apitestGet[wire.ListSummaries](t, c, "/api/v1/lists").Lists {
				switch {
				case s.ID == l.ID && (s.Totals == nil || *s.Totals != want):
					t.Fatalf("the summary's totals = %+v, want %+v", s.Totals, want)
				case s.ID != l.ID && s.Totals != nil:
					t.Fatalf("list %q without price has totals %+v", s.Name, *s.Totals)
				}
			}
		})
	}
}

// Today's rows never carry a price: a price is the list's, not a task's.
func TestListTodosCarryNoPrice(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	l := w.priced(t, "Errands")
	w.add(t, w.parent, l.ID, wire.AddListItem{Name: "Stamps", PersonID: &w.kidID, PriceCents: ptr[int64](73)})
	if got := listTodos(t, w.kid, w.kidID, ""); got["Stamps"].Title == "" {
		t.Fatalf("the row is not on the kid's Today: %+v", got)
	}
	resp := apitest.Do(t, w.kid, http.MethodGet, "/api/v1/todos", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(body)), "price") {
		t.Fatalf("Today carries a price: %s", body)
	}
}

func apitestGet[T any](t *testing.T, c *apitest.Client, path string) T {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, path, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[T](t, resp)
}
