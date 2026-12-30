package httpapi

import (
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func listPath(id int64) string { return fmt.Sprintf("/api/v1/lists/%d", id) }

// makeList makes a list as a parent through the route.
func (w *listsWorld) makeList(t *testing.T, in *wire.MakeList) wire.ListSummary {
	t.Helper()
	resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/lists", in)
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.ListSummary](t, resp)
}

func ptr[T any](v T) *T { return &v }

// Making, changing and putting away a list is a parent's: the bare wall and a
// kid are refused, and what a parent makes is the platform's own kind.
func TestListsRoutesMakeChangePutAwayWhoMay(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	tests := []struct {
		reader             string
		make, change, away int
	}{
		{reader: "wall", make: http.StatusForbidden, change: http.StatusForbidden, away: http.StatusForbidden},
		{reader: "kid", make: http.StatusForbidden, change: http.StatusForbidden, away: http.StatusForbidden},
		{reader: "parent", make: http.StatusCreated, change: http.StatusOK, away: http.StatusNoContent},
	}
	for _, tc := range tests {
		t.Run(tc.reader, func(t *testing.T) {
			t.Parallel()
			c := w.client(tc.reader)
			in := wire.MakeList{Name: "Trip " + tc.reader, Fields: []string{"note", "label"}, IsForEveryone: true, WhoAdds: "anyone"}
			resp := apitest.Do(t, c, http.MethodPost, "/api/v1/lists", in)
			apitest.WantStatus(t, resp, tc.make)
			target := w.makeList(t, &wire.MakeList{Name: "Target " + tc.reader, Fields: []string{"note"}, IsForEveryone: true, WhoAdds: "anyone"})
			if tc.make == http.StatusCreated {
				got := apitest.Decode[wire.ListSummary](t, resp)
				if got.Kind != home.PlatformMadeKind || got.LabelName == nil || *got.LabelName != "Store" || !got.CanEdit {
					t.Fatalf("made: %+v", got)
				}
			}
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodPatch, listPath(target.ID), wire.ChangeList{Name: ptr("Renamed")}), tc.change)
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, listPath(target.ID), nil), tc.away)
			lists := apitest.Decode[wire.ListSummaries](t, apitest.Do(t, w.parent, http.MethodGet, "/api/v1/lists", nil))
			kept := slices.ContainsFunc(lists.Lists, func(l wire.ListSummary) bool { return l.ID == target.ID })
			if kept != (tc.away != http.StatusNoContent) {
				t.Fatalf("still listed after put away %d: %v", tc.away, kept)
			}
			if tc.away == http.StatusNoContent {
				apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodGet, listPath(target.ID), nil), http.StatusNotFound)
			}
		})
	}
}

// Only a summary a parent may edit carries whoAdds and isForEveryone: a kid's
// GET /lists never does.
func TestListsRoutesEditFieldsOnlyForAParent(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	w.makeList(t, &wire.MakeList{Name: "Chores", Fields: []string{"note"}, IsForEveryone: true, WhoAdds: "signedIn"})
	for _, r := range listReaders {
		t.Run(r, func(t *testing.T) {
			t.Parallel()
			resp := apitest.Do(t, w.client(r), http.MethodGet, "/api/v1/lists", nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			raw, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			body := string(raw)
			has := strings.Contains(body, `"whoAdds"`) || strings.Contains(body, `"isForEveryone"`)
			if has != (r == "parent") {
				t.Fatalf("%s sees the edit fields: %v\n%s", r, has, body)
			}
			if r == "parent" && !strings.Contains(body, `"whoAdds":"signedIn"`) {
				t.Fatalf("parent's whoAdds: %s", body)
			}
		})
	}
}

// Adding a field is always fine; taking one away is refused while an open row
// uses it and allowed once none does.
func TestListsRoutesFieldRemoval(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	l := w.makeList(t, &wire.MakeList{Name: "Week", Fields: []string{"note", "day"}, IsForEveryone: true, WhoAdds: "anyone"})
	day := "2027-01-04"
	row := w.add(t, w.parent, l.ID, wire.AddListItem{Name: "Bins", Day: &day})
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, listPath(l.ID), wire.ChangeList{Fields: []string{"note", "day", "amount"}}), http.StatusOK)
	resp := apitest.Do(t, w.parent, http.MethodPatch, listPath(l.ID), wire.ChangeList{Fields: []string{"note", "amount"}})
	apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
	if raw, _ := io.ReadAll(resp.Body); !strings.Contains(string(raw), "An open row still has a day.") {
		t.Fatalf("refusal: %s", raw)
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, itemPath(l.ID, row.ID)+"/done", nil), http.StatusNoContent)
	resp = apitest.Do(t, w.parent, http.MethodPatch, listPath(l.ID), wire.ChangeList{Fields: []string{"note", "amount"}})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.ListSummary](t, resp); slices.Contains(got.Fields, "day") || !slices.Contains(got.Fields, "amount") {
		t.Fatalf("fields: %v", got.Fields)
	}
}

// A parent makes a kid's own list: the kid sees it, adds and ticks; the
// sibling and the bare wall do not see it at all.
func TestListsRoutesPersonsList(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	l := w.makeList(t, &wire.MakeList{Name: "Fi's packing", Fields: []string{"note"}, WhoAdds: "anyone", PersonID: &w.kidID})
	row := w.add(t, w.kid, l.ID, wire.AddListItem{Name: "Socks"})
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodPut, itemPath(l.ID, row.ID)+"/done", nil), http.StatusNoContent)
	for _, r := range []string{"other kid", "wall"} {
		c := w.client(r)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, listPath(l.ID), nil), http.StatusNotFound)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodPost, listPath(l.ID)+"/items", wire.AddListItem{Name: "Peek"}), http.StatusNotFound)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, itemPath(l.ID, row.ID)+"/done", nil), http.StatusNotFound)
	}
	// Made for everyone, the sibling sees it; back to the kid, not again.
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, listPath(l.ID), wire.ChangeList{IsForEveryone: ptr(true)}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.other, http.MethodGet, listPath(l.ID), nil), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, listPath(l.ID), wire.ChangeList{IsForEveryone: ptr(false)}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.other, http.MethodGet, listPath(l.ID), nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodGet, listPath(l.ID), nil), http.StatusOK)
	// Without a person it is the parents'.
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, listPath(l.ID), wire.ChangeList{ClearPerson: true}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodGet, listPath(l.ID), nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, listPath(l.ID), wire.ChangeList{ClearPerson: true, PersonID: &w.kidID}), http.StatusUnprocessableEntity)
}

// A made list merges a second add of the same row exactly when it uses
// amount.
func TestListsRoutesMadeListMerges(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	tests := []struct {
		fields []string
		second int
	}{
		{fields: []string{"note", "amount", "label"}, second: http.StatusOK},
		{fields: []string{"note", "label"}, second: http.StatusCreated},
	}
	for i, tc := range tests {
		t.Run(strings.Join(tc.fields, ","), func(t *testing.T) {
			t.Parallel()
			l := w.makeList(t, &wire.MakeList{Name: fmt.Sprintf("Shop %d", i), Fields: tc.fields, IsForEveryone: true, WhoAdds: "anyone"})
			w.add(t, w.kid, l.ID, wire.AddListItem{Name: "Milk"})
			apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodPost, listPath(l.ID)+"/items", wire.AddListItem{Name: "milk"}), tc.second)
		})
	}
}

// The grocery list is Meals' to keep: the /lists routes refuse to change it
// or put it away, a parent included.
func TestListsRoutesModuleManagedRefused(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	lists := apitest.Decode[wire.ListSummaries](t, apitest.Do(t, w.parent, http.MethodGet, "/api/v1/lists", nil))
	i := slices.IndexFunc(lists.Lists, func(l wire.ListSummary) bool { return l.Kind == "meals.groceries" })
	if i < 0 {
		t.Fatal("no grocery list")
	}
	g := lists.Lists[i]
	if g.CanEdit || g.WhoAdds != nil || g.IsForEveryone != nil {
		t.Fatalf("grocery summary: %+v", g)
	}
	for _, r := range listReaders {
		want := http.StatusConflict
		if r != "parent" {
			want = http.StatusForbidden
		}
		c := w.client(r)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodPatch, listPath(g.ID), wire.ChangeList{Name: ptr("Mine")}), want)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, listPath(g.ID), nil), want)
	}
}

// Making, changing and putting away are told on the lists topic and the
// list's own, and nothing else.
func TestListsRoutesMakeChangePutAwayTell(t *testing.T) {
	t.Parallel()
	w := newListsWorld(t)
	heard := w.ts.Published(t)
	l := w.makeList(t, &wire.MakeList{Name: "Tell", Fields: []string{"note"}, IsForEveryone: true, WhoAdds: "anyone"})
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, listPath(l.ID), wire.ChangeList{Name: ptr("Told")}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, listPath(l.ID), nil), http.StatusNoContent)
	topics := home.PlatformListModule + "," + kit.ListTopic(l.ID)
	want := []string{
		kit.ListMade + ": " + topics,
		kit.ListMade + ": visibility",
		kit.ListChanged + ": " + topics,
		kit.ListPutAway + ": " + topics,
	}
	if got := heard(); !slices.Equal(got, want) {
		t.Fatalf("told:\n%v\nwant:\n%v", got, want)
	}
}
