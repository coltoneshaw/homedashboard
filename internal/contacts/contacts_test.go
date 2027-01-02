package contacts_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// world is a test server with its modules started and a client for each
// kind of reader.
type world struct {
	ts      *apitest.Env
	fi      int64
	readers map[string]*apitest.Client
}

func newWorld(t *testing.T) *world {
	t.Helper()
	ts := moduletest.New(t)
	if err := ts.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	// Noon UTC is the same day in the household's zone.
	ts.Clock.Set(time.Date(2027, time.March, 10, 18, 0, 0, 0, time.UTC))
	w := &world{ts: ts, fi: ts.Person(t, "Fi").ID}
	w.readers = map[string]*apitest.Client{
		"parent":      ts.AsPerson(t, ts.Person(t, "Alex").ID),
		"admin token": ts.AsService(t, "admin"),
		"kid":         ts.AsPerson(t, w.fi),
		"bare wall":   ts.AsDevice(t),
		"read token":  ts.AsService(t, "read"),
		"write token": ts.AsService(t, "write"),
	}
	return w
}

func (w *world) parent() *apitest.Client { return w.readers["parent"] }

func ptr[T any](v T) *T { return &v }

func birthday(month, day int, year *int) wire.PeopleDateInput {
	return wire.PeopleDateInput{Kind: "birthday", Month: month, Day: day, Year: year}
}

func (w *world) add(t *testing.T, in wire.PeopleContactInput) wire.PeopleContact {
	t.Helper()
	resp := apitest.Do(t, w.parent(), http.MethodPost, "/api/v1/contacts", in)
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.PeopleContact](t, resp)
}

func names(list []wire.PeopleContact) []string {
	out := make([]string, 0, len(list))
	for _, c := range list {
		out = append(out, c.Name)
	}
	return out
}

func (w *world) list(t *testing.T, c *apitest.Client) []string {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/contacts", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return names(apitest.Decode[wire.PeopleContactList](t, resp).Contacts)
}

// calendar is the special dates the reader's calendar holds over the next
// two weeks, each as its title and the page a tap opens.
func (w *world) calendar(t *testing.T, c *apitest.Client) []string {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/calendar/events?from=2027-03-10&to=2027-03-24", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	out := []string{}
	for _, e := range apitest.Decode[wire.CalendarEventList](t, resp).Events {
		if e.Kind != "special_date" {
			continue
		}
		if !e.IsAllDay || !strings.HasPrefix(e.ID, "contact-date-") {
			t.Errorf("a special date %+v", e)
		}
		out = append(out, e.Title+" "+e.Page)
	}
	slices.Sort(out)
	return out
}

// today is the special dates on Fi's day as the reader sees it, each as its
// title and the page a tap opens.
func (w *world) today(t *testing.T, c *apitest.Client) []string {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/today/day?personId=%d", w.fi), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	out := []string{}
	for _, it := range apitest.Decode[wire.PersonDay](t, resp).Items {
		if it.Kind == "special_date" {
			out = append(out, it.Title+" "+it.Page)
		}
	}
	slices.Sort(out)
	return out
}

// next says what a contact's soonest date is, with the clock on a day.
func TestTheNextDateIsCountedFromToday(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		now   time.Time
		dates []wire.PeopleDateInput
		want  wire.PeopleNextDate
	}{
		{
			"today counts", time.Date(2027, 3, 10, 18, 0, 0, 0, time.UTC),
			[]wire.PeopleDateInput{birthday(3, 10, ptr(1990))},
			wire.PeopleNextDate{Kind: "birthday", Date: "2027-03-10", DaysAway: 0, Years: ptr(37)},
		},
		{
			"tomorrow", time.Date(2027, 3, 10, 18, 0, 0, 0, time.UTC),
			[]wire.PeopleDateInput{birthday(3, 11, ptr(1990))},
			wire.PeopleNextDate{Kind: "birthday", Date: "2027-03-11", DaysAway: 1, Years: ptr(37)},
		},
		{
			"yesterday is next year", time.Date(2027, 3, 10, 18, 0, 0, 0, time.UTC),
			[]wire.PeopleDateInput{birthday(3, 9, ptr(1990))},
			wire.PeopleNextDate{Kind: "birthday", Date: "2028-03-09", DaysAway: 365, Years: ptr(38)},
		},
		{
			"over the year's turn", time.Date(2027, 12, 31, 18, 0, 0, 0, time.UTC),
			[]wire.PeopleDateInput{birthday(1, 1, ptr(2000))},
			wire.PeopleNextDate{Kind: "birthday", Date: "2028-01-01", DaysAway: 1, Years: ptr(28)},
		},
		{
			"February 29 on the 28th in another year", time.Date(2027, 2, 1, 18, 0, 0, 0, time.UTC),
			[]wire.PeopleDateInput{birthday(2, 29, ptr(2000))},
			wire.PeopleNextDate{Kind: "birthday", Date: "2027-02-28", DaysAway: 27, Years: ptr(27)},
		},
		{
			"February 29 in a leap year", time.Date(2028, 2, 1, 18, 0, 0, 0, time.UTC),
			[]wire.PeopleDateInput{birthday(2, 29, ptr(2000))},
			wire.PeopleNextDate{Kind: "birthday", Date: "2028-02-29", DaysAway: 28, Years: ptr(28)},
		},
		{
			"no year, no years", time.Date(2027, 3, 10, 18, 0, 0, 0, time.UTC),
			[]wire.PeopleDateInput{birthday(4, 1, nil)},
			wire.PeopleNextDate{Kind: "birthday", Date: "2027-04-01", DaysAway: 22},
		},
		{
			"the soonest of two", time.Date(2027, 3, 10, 18, 0, 0, 0, time.UTC),
			[]wire.PeopleDateInput{birthday(9, 1, nil), {Kind: "other", Label: ptr("Moved in"), Month: 3, Day: 20}},
			wire.PeopleNextDate{Kind: "other", Label: ptr("Moved in"), Date: "2027-03-20", DaysAway: 10},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			w.ts.Clock.Set(c.now)
			w.readers["parent"] = w.ts.AsPerson(t, w.ts.Person(t, "Alex").ID)
			made := w.add(t, wire.PeopleContactInput{Name: "Sam", Dates: c.dates})
			resp := apitest.Do(t, w.parent(), http.MethodGet, fmt.Sprintf("/api/v1/contacts/%d", made.ID), nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			got := apitest.Decode[wire.PeopleContact](t, resp).Next
			if got == nil {
				t.Fatal("no next date")
			}
			c.want.DateID = got.DateID
			if got.DateID == 0 || got.Kind != c.want.Kind || got.Date != c.want.Date || got.DaysAway != c.want.DaysAway ||
				fmt.Sprint(deref(got.Years)) != fmt.Sprint(deref(c.want.Years)) || fmt.Sprint(deref(got.Label)) != fmt.Sprint(deref(c.want.Label)) {
				t.Errorf("next %+v (years %v), want %+v (years %v)", *got, deref(got.Years), c.want, deref(c.want.Years))
			}
		})
	}
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

// The list comes soonest first, and a contact with no dates last.
func TestTheListIsSoonestFirst(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.add(t, wire.PeopleContactInput{Name: "Ann"})
	w.add(t, wire.PeopleContactInput{Name: "Bea", Dates: []wire.PeopleDateInput{birthday(5, 1, nil)}})
	w.add(t, wire.PeopleContactInput{Name: "Cal", Dates: []wire.PeopleDateInput{birthday(3, 12, nil)}})
	if got := w.list(t, w.parent()); !slices.Equal(got, []string{"Cal", "Bea", "Ann"}) {
		t.Errorf("list %v", got)
	}
}

// Who sees a contact, for every reader: a contact marked for parents only,
// the whole module kept to the parents in Admin, and both. A parent and an
// admin token see everything; nobody else sees a marked contact or any of
// its dates, and with the module kept to parents they see nothing at all.
func TestWhoSeesAContact(t *testing.T) {
	t.Parallel()
	states := []struct {
		name          string
		flag, allKept bool
	}{
		{"nothing kept", false, false},
		{"the contact marked", true, false},
		{"the module kept to parents", false, true},
		{"both", true, true},
	}
	type sees struct{ open, marked bool }
	for _, st := range states {
		t.Run(st.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			open := w.add(t, wire.PeopleContactInput{Name: "Rose", Dates: []wire.PeopleDateInput{birthday(3, 12, ptr(1950))}})
			marked := w.add(t, wire.PeopleContactInput{
				Name: "Dana", IsParentsOnly: st.flag,
				Dates: []wire.PeopleDateInput{birthday(3, 10, nil), {Kind: "anniversary", Month: 3, Day: 14}},
			})
			if st.allKept {
				apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPut, "/api/v1/visibility/contacts.all",
					wire.VisibilityInput{Audience: "parents"}), http.StatusOK)
			}
			everything := sees{true, true}
			others := sees{!st.allKept, !st.allKept && !st.flag}
			want := map[string]sees{
				"parent": everything, "admin token": everything,
				"kid": others, "bare wall": others, "read token": others, "write token": others,
			}
			for who, c := range w.readers {
				s := want[who]
				var list, cal, day []string
				rose, dana := fmt.Sprintf(" /people/%d", open.ID), fmt.Sprintf(" /people/%d", marked.ID)
				if s.open {
					list = append(list, "Rose")
					cal = append(cal, "Rose's birthday"+rose)
				}
				if s.marked {
					list = append([]string{"Dana"}, list...)
					cal = append(cal, "Dana's anniversary"+dana, "Dana's birthday"+dana)
					day = append(day, "Dana's birthday"+dana)
				}
				slices.Sort(cal)
				if got := w.list(t, c); !slices.Equal(got, nonNil(list)) {
					t.Errorf("%s: list %v, want %v", who, got, list)
				}
				for _, one := range []struct {
					c    wire.PeopleContact
					sees bool
				}{{open, s.open}, {marked, s.marked}} {
					status := http.StatusNotFound
					if one.sees {
						status = http.StatusOK
					}
					apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/contacts/%d", one.c.ID), nil), status)
				}
				if got := w.calendar(t, c); !slices.Equal(got, nonNil(cal)) {
					t.Errorf("%s: calendar %v, want %v", who, got, cal)
				}
				if got := w.today(t, c); !slices.Equal(got, nonNil(day)) {
					t.Errorf("%s: today %v, want %v", who, got, day)
				}
			}
		})
	}
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// Only a parent adds, changes, dates or removes a contact.
func TestOnlyParentsWrite(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	made := w.add(t, wire.PeopleContactInput{Name: "Rose"})
	id := fmt.Sprintf("/api/v1/contacts/%d", made.ID)
	writes := []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/api/v1/contacts", wire.PeopleContactInput{Name: "Ray"}},
		{http.MethodPatch, id, wire.PeopleContactChange{Name: ptr("Rosa")}},
		{http.MethodPut, id + "/dates", wire.PeopleDatesInput{Dates: []wire.PeopleDateInput{birthday(1, 2, nil)}}},
		{http.MethodDelete, id, nil},
	}
	for _, who := range []string{"kid", "bare wall", "read token", "write token"} {
		for _, wr := range writes {
			resp := apitest.Do(t, w.readers[who], wr.method, wr.path, wr.body)
			if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("%s: %s %s answered %d", who, wr.method, wr.path, resp.StatusCode)
			}
			_ = resp.Body.Close()
		}
	}
	if got := w.list(t, w.parent()); !slices.Equal(got, []string{"Rose"}) {
		t.Errorf("after refused writes: %v", got)
	}
}

// A parent's writes: each answers the contact as it now is, says what it did
// in the log by name, and a removed contact takes its dates with it.
func TestAParentKeepsAContact(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.parent()
	made := w.add(t, wire.PeopleContactInput{Name: "Rose", Who: ptr("Jo's mother"), Dates: []wire.PeopleDateInput{birthday(3, 12, nil)}})
	if made.Who == nil || *made.Who != "Jo's mother" || len(made.Dates) != 1 || made.Next == nil || made.IsParentsOnly {
		t.Fatalf("added %+v", made)
	}
	path := fmt.Sprintf("/api/v1/contacts/%d", made.ID)

	resp := apitest.Do(t, p, http.MethodPatch, path, wire.PeopleContactChange{Name: ptr("Grandma Rose"), IsParentsOnly: ptr(true)})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.PeopleContact](t, resp); got.Name != "Grandma Rose" || !got.IsParentsOnly || got.Who == nil {
		t.Errorf("renamed %+v", got)
	}
	resp = apitest.Do(t, p, http.MethodPatch, path, wire.PeopleContactChange{ClearWho: true})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.PeopleContact](t, resp); got.Who != nil || got.Name != "Grandma Rose" {
		t.Errorf("who cleared %+v", got)
	}

	resp = apitest.Do(t, p, http.MethodPut, path+"/dates", wire.PeopleDatesInput{Dates: []wire.PeopleDateInput{
		{Kind: "anniversary", Month: 6, Day: 1, Year: ptr(1975)}, birthday(2, 29, ptr(1948)),
	}})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.PeopleContact](t, resp); len(got.Dates) != 2 || got.Dates[0].Kind != "birthday" || got.Dates[1].Kind != "anniversary" {
		t.Errorf("dates saved %+v", got.Dates)
	}
	resp = apitest.Do(t, p, http.MethodPut, path+"/dates", wire.PeopleDatesInput{Dates: []wire.PeopleDateInput{}})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.PeopleContact](t, resp); len(got.Dates) != 0 || got.Next != nil {
		t.Errorf("dates emptied %+v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, p, http.MethodPut, path+"/dates",
		wire.PeopleDatesInput{Dates: []wire.PeopleDateInput{birthday(3, 12, nil)}}), http.StatusOK)

	apitest.WantStatus(t, apitest.Do(t, p, http.MethodDelete, path, nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, p, http.MethodGet, path, nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, p, http.MethodDelete, path, nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, p, http.MethodPatch, path, wire.PeopleContactChange{Name: ptr("X")}), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, p, http.MethodPut, path+"/dates", wire.PeopleDatesInput{Dates: []wire.PeopleDateInput{}}), http.StatusNotFound)
	left, err := store.QueryOne(t.Context(), w.ts.DB, "count dates", store.Value[int64], `SELECT count(*) FROM contact_dates`)
	if err != nil || left != 0 {
		t.Errorf("dates left after remove: %d, %v", left, err)
	}

	resp = apitest.Do(t, p, http.MethodGet, "/api/v1/logs?source=api&module=contacts", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	entries := apitest.Decode[wire.LogList](t, resp).Entries
	lines := make([]string, 0, len(entries))
	for _, e := range entries {
		if strings.HasPrefix(e.Message, "Request ") {
			continue // the platform's line for each request
		}
		lines = append(lines, e.Kind+": "+e.Message)
	}
	slices.Sort(lines)
	want := []string{
		"add: Added Rose", "change: Changed Grandma Rose", "change: Renamed Rose to Grandma Rose",
		"dates: Saved Grandma Rose's dates", "dates: Saved Grandma Rose's dates", "dates: Saved Grandma Rose's dates",
		"remove: Removed Grandma Rose",
	}
	if !slices.Equal(lines, want) {
		t.Errorf("log lines %q, want %q", lines, want)
	}
}

// What the server refuses, before anything is saved.
func TestAContactMustMakeSense(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	made := w.add(t, wire.PeopleContactInput{Name: "Rose"})
	cases := []struct {
		name  string
		dates []wire.PeopleDateInput
	}{
		{"an other date without a label", []wire.PeopleDateInput{{Kind: "other", Month: 1, Day: 1}}},
		{"a birthday with a label", []wire.PeopleDateInput{{Kind: "birthday", Label: ptr("Big one"), Month: 1, Day: 1}}},
		{"April 31", []wire.PeopleDateInput{birthday(4, 31, nil)}},
		{"February 30", []wire.PeopleDateInput{birthday(2, 30, nil)}},
		{"February 29 in a year without one", []wire.PeopleDateInput{birthday(2, 29, ptr(2001))}},
		{"a year still to come", []wire.PeopleDateInput{birthday(1, 1, ptr(2028))}},
		{"month 13", []wire.PeopleDateInput{birthday(13, 1, nil)}},
		{"an unknown kind", []wire.PeopleDateInput{{Kind: "wedding", Month: 1, Day: 1}}},
	}
	for _, c := range cases {
		resp := apitest.Do(t, w.parent(), http.MethodPost, "/api/v1/contacts", wire.PeopleContactInput{Name: "Ray", Dates: c.dates})
		if resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("add with %s: %d", c.name, resp.StatusCode)
		}
		_ = resp.Body.Close()
		resp = apitest.Do(t, w.parent(), http.MethodPut, fmt.Sprintf("/api/v1/contacts/%d/dates", made.ID), wire.PeopleDatesInput{Dates: c.dates})
		if resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("dates with %s: %d", c.name, resp.StatusCode)
		}
		_ = resp.Body.Close()
	}
	for _, body := range []any{
		wire.PeopleContactInput{Name: ""},
		wire.PeopleContactInput{Name: strings.Repeat("a", 81)},
	} {
		resp := apitest.Do(t, w.parent(), http.MethodPost, "/api/v1/contacts", body)
		if resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("add %+v: %d", body, resp.StatusCode)
		}
		_ = resp.Body.Close()
	}
	resp := apitest.Do(t, w.parent(), http.MethodPatch, fmt.Sprintf("/api/v1/contacts/%d", made.ID),
		wire.PeopleContactChange{Who: ptr("Aunt"), ClearWho: true})
	apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
	if got := w.list(t, w.parent()); !slices.Equal(got, []string{"Rose"}) {
		t.Errorf("after refusals: %v", got)
	}
}

// The schema refuses what validation refuses, for a write that goes around it.
func TestTheSchemaHoldsTheDates(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	made := w.add(t, wire.PeopleContactInput{Name: "Rose"})
	cases := []struct {
		name, kind string
		label      *string
		month, day int
		year       *int
		ok         bool
	}{
		{"a birthday", "birthday", nil, 3, 12, ptr(1950), true},
		{"February 29 with no year", "birthday", nil, 2, 29, nil, true},
		{"February 29 in a leap year", "birthday", nil, 2, 29, ptr(2000), true},
		{"an other date with a label", "other", ptr("Moved in"), 7, 4, nil, true},
		{"February 29 in 1900", "birthday", nil, 2, 29, ptr(1900), false},
		{"February 30", "birthday", nil, 2, 30, nil, false},
		{"June 31", "birthday", nil, 6, 31, nil, false},
		{"month 0", "birthday", nil, 0, 1, nil, false},
		{"an other date without a label", "other", nil, 1, 1, nil, false},
		{"a birthday with a label", "birthday", ptr("Big"), 1, 1, nil, false},
		{"an unknown kind", "wedding", nil, 1, 1, nil, false},
		{"a blank label", "other", ptr("  "), 1, 1, nil, false},
	}
	for _, c := range cases {
		err := store.Exec(t.Context(), w.ts.DB, "write a contact date", `
			INSERT INTO contact_dates (contact_id, kind, label, month, day, year, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, now())`, made.ID, c.kind, c.label, c.month, c.day, c.year)
		if (err == nil) != c.ok {
			t.Errorf("%s: err %v, want ok %v", c.name, err, c.ok)
		}
	}
	for _, name := range []string{"", "  ", strings.Repeat("a", 81)} {
		err := store.Exec(t.Context(), w.ts.DB, "write a contact", `
			INSERT INTO contacts (name, created_at, updated_at) VALUES ($1, now(), now())`, name)
		if err == nil {
			t.Errorf("the schema took a contact named %q", name)
		}
	}
}

// A date's tap opens the contact's page only for a reader who may open
// that page: with the person page kept to the parents, a kid and the bare
// wall still have the date, with no page.
func TestADatesPageFollowsThePersonPage(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rose := w.add(t, wire.PeopleContactInput{Name: "Rose", Dates: []wire.PeopleDateInput{birthday(3, 12, ptr(1950))}})
	apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPut, "/api/v1/visibility/contacts.page.person",
		wire.VisibilityInput{Audience: "parents"}), http.StatusOK)
	page := fmt.Sprintf("Rose's birthday /people/%d", rose.ID)
	for _, tc := range []struct {
		who  string
		want string
	}{
		{"parent", page},
		{"kid", "Rose's birthday "},
		{"bare wall", "Rose's birthday "},
	} {
		if got := w.calendar(t, w.readers[tc.who]); !slices.Equal(got, []string{tc.want}) {
			t.Errorf("%s: calendar %q, want %q", tc.who, got, tc.want)
		}
	}
}
