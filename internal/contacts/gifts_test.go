package contacts_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/contacts"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// gift adds a gift idea for a contact as a parent and answers the contact.
func (w *world) gift(t *testing.T, id int64, name string) wire.PeopleContact {
	t.Helper()
	resp := apitest.Do(t, w.parent(), http.MethodPost, fmt.Sprintf("/api/v1/contacts/%d/gifts", id), wire.PeopleGiftInput{Name: name})
	apitest.WantStatus(t, resp, http.StatusCreated)
	c := apitest.Decode[wire.PeopleContact](t, resp)
	if c.GiftListID == nil {
		t.Fatalf("no giftListId: %+v", c)
	}
	return c
}

// giftItems is the gift list as the reader reads it, and the status.
func giftItems(t *testing.T, c *apitest.Client, listID int64) (wire.ListDetail, int) {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/lists/%d", listID), nil)
	if resp.StatusCode != http.StatusOK {
		_ = rawBody(t, resp)
		return wire.ListDetail{}, resp.StatusCode
	}
	return apitest.Decode[wire.ListDetail](t, resp), http.StatusOK
}

func itemNamed(t *testing.T, d wire.ListDetail, name string) wire.ListItem {
	t.Helper()
	for _, it := range d.Items {
		if it.Name == name {
			return it
		}
	}
	t.Fatalf("no row %q in %+v", name, d.Items)
	return wire.ListItem{}
}

// The first idea makes the list, the next joins it, and the contact says
// which list is its own. A tick says the day.
func TestTheFirstIdeaMakesTheGiftList(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rose := w.add(t, wire.PeopleContactInput{Name: "Rose"})
	if rose.GiftListID != nil {
		t.Fatalf("a new contact has a gift list: %+v", rose)
	}
	first := w.gift(t, rose.ID, "Tea sampler")
	second := w.gift(t, rose.ID, "Bird feeder")
	if *first.GiftListID != *second.GiftListID {
		t.Fatalf("two lists: %d and %d", *first.GiftListID, *second.GiftListID)
	}
	resp := apitest.Do(t, w.parent(), http.MethodGet, fmt.Sprintf("/api/v1/contacts/%d", rose.ID), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.PeopleContact](t, resp).GiftListID; got == nil || *got != *first.GiftListID {
		t.Errorf("GET says giftListId %v", got)
	}
	list := *first.GiftListID
	d, _ := giftItems(t, w.parent(), list)
	if d.Kind != contacts.GiftsKind || d.Name != "Gift ideas" || len(d.Items) != 2 || !d.CanAdd || d.CanEdit {
		t.Fatalf("the list %+v", d)
	}
	tea := itemNamed(t, d, "Tea sampler")
	apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPut, fmt.Sprintf("/api/v1/lists/%d/items/%d/done", list, tea.ID), nil), http.StatusNoContent)
	d, _ = giftItems(t, w.parent(), list)
	if got := itemNamed(t, d, "Tea sampler"); !got.IsDone || got.DoneOn == nil || *got.DoneOn != "2027-03-10" {
		t.Errorf("ticked %+v, want done on 2027-03-10", got)
	}
	for _, c := range []wire.PeopleGiftInput{{Name: ""}, {Name: strings.Repeat("x", 121)}} {
		resp := apitest.Do(t, w.parent(), http.MethodPost, fmt.Sprintf("/api/v1/contacts/%d/gifts", rose.ID), c)
		apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPost, "/api/v1/contacts/999999/gifts", wire.PeopleGiftInput{Name: "X"}), http.StatusNotFound)
}

// Who reads a contact's gift ideas and who changes them, for every kind of
// reader: whoever may see the contact reads them; a parent, or a token with
// the admin scope as with every other contact write, changes them, by the
// contact's route and the list's own; everyone else is refused every write
// and the list stays as it was. A parents-only mark or the module kept to
// parents keeps the list to parents, and a flip is followed at once.
func TestWhoReadsAndChangesGiftIdeas(t *testing.T) {
	t.Parallel()
	states := []struct {
		name          string
		marked        bool
		allKept       bool
		flipTo        *bool
		othersSeeList bool
	}{
		{"open", false, false, nil, true},
		{"marked", true, false, nil, false},
		{"the module kept to parents", false, true, nil, false},
		{"marked after the first idea", false, false, ptr(true), false},
		{"opened after the first idea", true, false, ptr(false), true},
	}
	for _, st := range states {
		t.Run(st.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			rose := w.add(t, wire.PeopleContactInput{Name: "Rose", IsParentsOnly: st.marked})
			list := *w.gift(t, rose.ID, "First").GiftListID
			if st.flipTo != nil {
				resp := apitest.Do(t, w.parent(), http.MethodPatch, fmt.Sprintf("/api/v1/contacts/%d", rose.ID),
					wire.PeopleContactChange{IsParentsOnly: st.flipTo})
				apitest.WantStatus(t, resp, http.StatusOK)
			}
			if st.allKept {
				apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPut, "/api/v1/visibility/contacts.all",
					wire.VisibilityInput{Audience: "parents"}), http.StatusOK)
			}
			readers := map[string]*apitest.Client{"kid locked wall": w.ts.AsLockedWall(t)}
			for who, c := range w.readers {
				readers[who] = c
			}
			for who, c := range readers {
				changes := who == "parent" || who == "admin token"
				sees := changes || st.othersSeeList
				d, status := giftItems(t, c, list)
				if sees != (status == http.StatusOK) {
					t.Errorf("%s reads the list: %d, want seen %v", who, status, sees)
				}
				if sees && !changes {
					if d.CanAdd || d.CanEdit || slices.ContainsFunc(d.Items, func(it wire.ListItem) bool { return it.CanTick || it.CanRemove }) {
						t.Errorf("%s is offered a change: %+v", who, d)
					}
				}
				w.tryGiftWrites(t, who, c, rose.ID, list, changes, sees)
			}
		})
	}
}

// tryGiftWrites makes an open row and a ticked row as a parent, then has c
// add, rename, tick, untick and remove. It checks each answer, that a
// reader the list is hidden from is told it is not there (404) by every
// list route, and that the list is as the parent left it when c may not
// change it.
func (w *world) tryGiftWrites(t *testing.T, who string, c *apitest.Client, contactID, list int64, changes, sees bool) {
	t.Helper()
	p := w.parent()
	open, ticked := who+" open", who+" ticked"
	for _, n := range []string{open, ticked} {
		apitest.WantStatus(t, apitest.Do(t, p, http.MethodPost, fmt.Sprintf("/api/v1/lists/%d/items", list), wire.AddListItem{Name: n}), http.StatusCreated)
	}
	before, _ := giftItems(t, p, list)
	o, k := itemNamed(t, before, open), itemNamed(t, before, ticked)
	item := func(id int64) string { return fmt.Sprintf("/api/v1/lists/%d/items/%d", list, id) }
	apitest.WantStatus(t, apitest.Do(t, p, http.MethodPut, item(k.ID)+"/done", nil), http.StatusNoContent)
	before, _ = giftItems(t, p, list)
	steps := []struct {
		method, path string
		body         any
		ok           int
		listRoute    bool
	}{
		{http.MethodPost, fmt.Sprintf("/api/v1/contacts/%d/gifts", contactID), wire.PeopleGiftInput{Name: who + " by contact"}, http.StatusCreated, false},
		{http.MethodPost, fmt.Sprintf("/api/v1/lists/%d/items", list), wire.AddListItem{Name: who + " by list"}, http.StatusCreated, true},
		{http.MethodPatch, item(o.ID), wire.ChangeListItem{Name: ptr(open + " renamed")}, http.StatusOK, true},
		{http.MethodPut, item(o.ID) + "/done", nil, http.StatusNoContent, true},
		{http.MethodDelete, item(k.ID) + "/done", nil, http.StatusNoContent, true},
		{http.MethodDelete, item(k.ID), nil, http.StatusNoContent, true},
	}
	for _, s := range steps {
		resp := apitest.Do(t, c, s.method, s.path, s.body)
		body := rawBody(t, resp)
		if changes && resp.StatusCode != s.ok {
			t.Errorf("%s %s %s: %d, want %d: %s", who, s.method, s.path, resp.StatusCode, s.ok, body)
		}
		switch {
		case changes:
		case gated[who] != 0 && s.listRoute:
			if resp.StatusCode != gated[who] {
				t.Errorf("%s %s %s: %d, want %d: %s", who, s.method, s.path, resp.StatusCode, gated[who], body)
			}
		case !sees && s.listRoute && resp.StatusCode != http.StatusNotFound:
			t.Errorf("%s %s %s: %d, want 404 for a hidden list: %s", who, s.method, s.path, resp.StatusCode, body)
		case resp.StatusCode < 400:
			t.Errorf("%s %s %s: %d, want a refusal", who, s.method, s.path, resp.StatusCode)
		}
	}
	if changes {
		return
	}
	after, _ := giftItems(t, p, list)
	if a, b := mustJSON(t, after.Items), mustJSON(t, before.Items); a != b {
		t.Errorf("%s changed the list:\n%s\nwas\n%s", who, a, b)
	}
}

// gated are the readers the platform stops before any list code runs: a
// read token writes nothing and a locked wall asks for a parent's PIN.
var gated = map[string]int{"read token": http.StatusForbidden, "kid locked wall": http.StatusLocked}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A gift list stays with its contact: never in the household's lists (the
// lists page and every list picker read GET /lists), the sharing list, a
// list tile, Today or Talk.
func TestAGiftListStaysWithItsContact(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rose := w.add(t, wire.PeopleContactInput{Name: "Rose"})
	list := *w.gift(t, rose.ID, "Tea sampler").GiftListID
	kid := w.readers["kid"]
	if _, status := giftItems(t, kid, list); status != http.StatusOK {
		t.Fatalf("the kid reads the list: %d", status)
	}
	t.Run("lists", func(t *testing.T) {
		t.Parallel()
		for _, c := range []*apitest.Client{w.parent(), kid} {
			resp := apitest.Do(t, c, http.MethodGet, "/api/v1/lists", nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			for _, l := range apitest.Decode[wire.ListSummaries](t, resp).Lists {
				if l.ID == list || l.Kind == contacts.GiftsKind {
					t.Errorf("GET /lists holds %+v", l)
				}
			}
		}
	})
	t.Run("sharing", func(t *testing.T) {
		t.Parallel()
		resp := apitest.Do(t, w.parent(), http.MethodGet, "/api/v1/visibility", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		for _, th := range apitest.Decode[wire.Visibility](t, resp).Things {
			if th.ID == fmt.Sprintf("lists.%d", list) {
				t.Errorf("GET /visibility holds %+v", th)
			}
		}
	})
	t.Run("tile", func(t *testing.T) {
		t.Parallel()
		key := fmt.Sprintf("/api/v1/boards/me.%d", w.fi)
		settings := json.RawMessage(fmt.Sprintf(`{"listId":%d}`, list))
		items := []wire.BoardItem{{ID: "gifts", Widget: "lists.list", Size: "2x2", Settings: settings}}
		apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPut, key, wire.BoardInput{Items: items}), http.StatusOK)
		resp := apitest.Do(t, kid, http.MethodGet, key, nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		for _, it := range apitest.Decode[wire.Board](t, resp).Items {
			if it.ID == "gifts" {
				t.Errorf("the kid's board shows the gift list's tile")
			}
		}
	})
	t.Run("today", func(t *testing.T) {
		t.Parallel()
		for _, c := range []*apitest.Client{w.parent(), kid} {
			resp := apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/today/day?personId=%d", w.fi), nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			for _, it := range apitest.Decode[wire.PersonDay](t, resp).Items {
				if it.Title == "Tea sampler" {
					t.Errorf("Today holds %+v", it)
				}
			}
		}
	})
	t.Run("talk", func(t *testing.T) {
		t.Parallel()
		if _, ok := any(contacts.New(home.Deps{})).(home.Sayable); ok {
			t.Errorf("contacts offers Talk a saying")
		}
	})
}

// Removing a contact removes its gift list, rows and all, and the Admin
// log names the ideas. A contact with none says nothing of them.
func TestRemovingAContactTakesItsGiftIdeas(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rose := w.add(t, wire.PeopleContactInput{Name: "Rose"})
	ray := w.add(t, wire.PeopleContactInput{Name: "Ray"})
	list := *w.gift(t, rose.ID, "Tea sampler").GiftListID
	w.gift(t, rose.ID, "Bird feeder")
	for _, id := range []int64{rose.ID, ray.ID} {
		apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodDelete, fmt.Sprintf("/api/v1/contacts/%d", id), nil), http.StatusNoContent)
	}
	if _, status := giftItems(t, w.parent(), list); status != http.StatusNotFound {
		t.Errorf("the list after remove: %d", status)
	}
	for _, q := range []string{`SELECT count(*) FROM lists WHERE id = $1`, `SELECT count(*) FROM list_items WHERE list_id = $1`} {
		n, err := store.QueryOne(t.Context(), w.ts.DB, "count left", store.Value[int64], q, list)
		if err != nil || n != 0 {
			t.Errorf("%s: %d, %v", q, n, err)
		}
	}
	resp := apitest.Do(t, w.parent(), http.MethodGet, "/api/v1/logs?source=api&module=contacts", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var removed []string
	for _, e := range apitest.Decode[wire.LogList](t, resp).Entries {
		if e.Kind == "remove" {
			removed = append(removed, e.Message)
		}
	}
	slices.Sort(removed)
	if want := []string{"Removed Ray", "Removed Rose with its gift ideas"}; !slices.Equal(removed, want) {
		t.Errorf("log lines %q, want %q", removed, want)
	}
}
