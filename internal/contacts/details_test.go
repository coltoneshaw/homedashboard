package contacts_test

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The private part, as a parent types it. Each value is long and made up,
// so finding it anywhere is a leak and not chance.
var rosesDetails = wire.PeopleDetailsInput{
	Phone:   ptr("555-0199"),
	Email:   ptr("rose.quokka@example.com"),
	Address: ptr("77 Marmalade Row, Exampleville"),
	Notes:   ptr("Keeps the spare key under the blue heron"),
}

// detailValues are the stored forms of rosesDetails, checked whole.
func detailValues() []string {
	return []string{*rosesDetails.Phone, *rosesDetails.Email, *rosesDetails.Address, *rosesDetails.Notes}
}

// rawBody is a response's body as it came, closed after.
func rawBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// leaks names what of the private part text carries: the details or touch
// key, or any of the values.
func leaks(text string) []string {
	var out []string
	if strings.Contains(text, `"touch"`) {
		out = append(out, "the touch key")
	}
	if strings.Contains(text, `"details"`) {
		out = append(out, "the details key")
	}
	for _, v := range detailValues() {
		if apitest.HoldsValue(text, v) {
			out = append(out, v)
		}
	}
	return out
}

// withRose is a world with Rose, related to Jo as her mother, whose private
// part a parent has saved.
func withRose(t *testing.T) (*world, string) {
	t.Helper()
	w := newWorld(t)
	rose := w.add(t, wire.PeopleContactInput{
		Name: "Rose", Who: ptr("A neighbor"), RelatedTo: ptr(w.ts.Person(t, "Jo").ID), AsTheir: ptr("mother"),
		Likes: ptr("Lemon cake"), Allergies: ptr("No nuts"), Group: ptr("family"),
		Dates: []wire.PeopleDateInput{birthday(3, 12, ptr(1950))},
	})
	path := fmt.Sprintf("/api/v1/contacts/%d", rose.ID)
	apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPut, path+"/details", rosesDetails), http.StatusOK)
	return w, path
}

// Every route, for every kind of reader: the private part goes to a parent
// signed in as a person, by GET /contacts/{id} and the answers of their
// writes, and to nobody else by any route. For anyone else the key is
// absent, and the raw answer holds none of the values.
func TestTheDetailsGoToAParentAlone(t *testing.T) {
	t.Parallel()
	const (
		none    = iota // the answer has no details key
		details        // the answer has the details, all four
		refused        // the route says no
	)
	type step struct {
		method, route string
		body          any
		ok, gets      int
	}
	steps := func(ok int, asParent, write, addOK, detailsOK int) []step {
		return []step{
			{http.MethodGet, "list", nil, http.StatusOK, none},
			{http.MethodGet, "one", nil, http.StatusOK, asParent},
			{http.MethodPost, "add", wire.PeopleContactInput{Name: "Ray"}, http.StatusCreated, addOK},
			{http.MethodPatch, "one", wire.PeopleContactChange{Likes: ptr("Black tea")}, http.StatusOK, write},
			{
				http.MethodPut, "dates",
				wire.PeopleDatesInput{Dates: []wire.PeopleDateInput{birthday(3, 12, nil)}},
				http.StatusOK, write,
			},
			{http.MethodPut, "details", rosesDetails, http.StatusOK, detailsOK},
			{http.MethodDelete, "one", nil, http.StatusNoContent, ok},
		}
	}
	// addOK is what POST answers: a new contact's empty part for a parent.
	const emptyPart = 3
	readers := []struct {
		name  string
		as    func(w *world) *apitest.Client
		steps []step
	}{
		{"parent", func(w *world) *apitest.Client { return w.parent() }, steps(none, details, details, emptyPart, details)},
		{"admin token", func(w *world) *apitest.Client { return w.readers["admin token"] }, steps(none, none, none, none, refused)},
		{"kid", func(w *world) *apitest.Client { return w.readers["kid"] }, steps(refused, none, refused, refused, refused)},
		{"bare wall", func(w *world) *apitest.Client { return w.readers["bare wall"] }, steps(refused, none, refused, refused, refused)},
		{"kid locked wall", func(w *world) *apitest.Client { return w.ts.AsLockedWall(t) }, steps(refused, none, refused, refused, refused)},
		{"read token", func(w *world) *apitest.Client { return w.readers["read token"] }, steps(refused, none, refused, refused, refused)},
		{"write token", func(w *world) *apitest.Client { return w.readers["write token"] }, steps(refused, none, refused, refused, refused)},
	}
	for _, r := range readers {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			w, one := withRose(t)
			c := r.as(w)
			paths := map[string]string{
				"list": "/api/v1/contacts", "one": one, "add": "/api/v1/contacts",
				"dates": one + "/dates", "details": one + "/details",
			}
			for _, s := range r.steps {
				resp := apitest.Do(t, c, s.method, paths[s.route], s.body)
				status, body := resp.StatusCode, rawBody(t, resp)
				what := s.method + " " + paths[s.route]
				if s.gets == refused {
					if status < 400 {
						t.Errorf("%s answered %d, want a refusal", what, status)
					}
				} else if status != s.ok {
					t.Errorf("%s answered %d, want %d: %s", what, status, s.ok, body)
				}
				switch s.gets {
				case details:
					var got wire.PeopleContact
					if err := json.Unmarshal([]byte(body), &got); err != nil {
						t.Fatalf("%s: %v", what, err)
					}
					if got.Details == nil || deref(got.Details.Phone) != *rosesDetails.Phone ||
						deref(got.Details.Email) != *rosesDetails.Email || deref(got.Details.Address) != *rosesDetails.Address ||
						deref(got.Details.Notes) != *rosesDetails.Notes {
						t.Errorf("%s: details %+v, want all four", what, got.Details)
					}
				case emptyPart:
					if !strings.Contains(body, `"details":{}`) {
						t.Errorf("%s: want an empty details part for a parent: %s", what, body)
					}
				default:
					if found := leaks(body); len(found) > 0 {
						t.Errorf("%s holds %v: %s", what, found, body)
					}
				}
			}
		})
	}
}

// Saving the private part keeps the whole part sent, and an empty body
// clears it: the key stays for a parent, with nothing in it.
func TestTheDetailsAreOneSave(t *testing.T) {
	t.Parallel()
	w, one := withRose(t)
	for _, tc := range []struct {
		name string
		body wire.PeopleDetailsInput
		want wire.PeopleDetails
	}{
		{"only a phone keeps only the phone", wire.PeopleDetailsInput{Phone: ptr(" 555-0100 ")}, wire.PeopleDetails{Phone: ptr("555-0100")}},
		{"an empty field clears it", wire.PeopleDetailsInput{Phone: ptr(""), Notes: ptr("Call first")}, wire.PeopleDetails{Notes: ptr("Call first")}},
		{"an empty body clears it all", wire.PeopleDetailsInput{}, wire.PeopleDetails{}},
	} {
		resp := apitest.Do(t, w.parent(), http.MethodPut, one+"/details", tc.body)
		apitest.WantStatus(t, resp, http.StatusOK)
		put := apitest.Decode[wire.PeopleContact](t, resp)
		got := apitest.Decode[wire.PeopleContact](t, apitest.Do(t, w.parent(), http.MethodGet, one, nil))
		for _, c := range []wire.PeopleContact{put, got} {
			if c.Details == nil || fmt.Sprint(deref(c.Details.Phone), deref(c.Details.Email), deref(c.Details.Address),
				deref(c.Details.Notes)) != fmt.Sprint(deref(tc.want.Phone), deref(tc.want.Email), deref(tc.want.Address),
				deref(tc.want.Notes)) {
				t.Errorf("%s: %+v", tc.name, c.Details)
			}
		}
	}
}

// The values go to the table and back to the parent, and nowhere else: not
// the server's log, not Admin's log, not an event, not a notice, not the
// calendar or Today. The check is proved to find a value first.
func TestTheDetailsAreNeverLoggedOrTold(t *testing.T) {
	t.Parallel()
	var logged apitest.LogBuffer
	log := slog.New(slog.NewJSONHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
	ts := moduletest.New(t, apitest.WithLog(log))
	if err := ts.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	ts.Clock.Set(time.Date(2027, time.March, 10, 18, 0, 0, 0, time.UTC))
	parent := ts.AsPerson(t, ts.Person(t, "Alex").ID)
	published := ts.Published(t)

	// The check finds a value it is shown: a planted line.
	log.Info("planted", "note", *rosesDetails.Notes)
	if found := leaks(logged.String()); len(found) != 1 {
		t.Fatalf("the check found %v in a planted line, want the notes", found)
	}
	before := len(logged.String())

	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/contacts", wire.PeopleContactInput{
		Name: "Rose", Dates: []wire.PeopleDateInput{birthday(3, 12, nil)},
	})
	apitest.WantStatus(t, resp, http.StatusCreated)
	one := fmt.Sprintf("/api/v1/contacts/%d", apitest.Decode[wire.PeopleContact](t, resp).ID)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, one+"/details", rosesDetails), http.StatusOK)
	// A refused save, too long, is not logged with its values either.
	long := rosesDetails
	long.Phone = ptr(strings.Repeat("5", 41))
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, one+"/details", long), http.StatusUnprocessableEntity)

	read := func(path string) string {
		t.Helper()
		resp := apitest.Do(t, parent, http.MethodGet, path, nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return rawBody(t, resp)
	}
	logs := read("/api/v1/logs")
	if !strings.Contains(logs, "Rose: details changed") {
		t.Errorf("Admin's log has no line for the save: %s", logs)
	}
	events := strings.Join(published(), "\n")
	if events == "" {
		t.Error("nothing was published: the save should have been told")
	}
	for _, where := range []struct{ name, text string }{
		{"the server's log", logged.String()[before:]},
		{"GET /logs", logs},
		{"the events", events},
		{"GET /notices", read("/api/v1/notices")},
		{"GET /contacts", read("/api/v1/contacts")},
		{"the calendar", read("/api/v1/calendar/events?from=2027-03-10&to=2027-03-24")},
		{"Today", read(fmt.Sprintf("/api/v1/today/day?personId=%d", ts.Person(t, "Fi").ID))},
	} {
		for _, v := range detailValues() {
			if apitest.HoldsValue(where.text, v) {
				t.Errorf("%s holds %q", where.name, v)
			}
		}
	}
}

// who is written by the server from the related person when both halves
// are set, and the typed line shows again when that person goes.
func TestWhoFollowsTheRelatedPerson(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		after func(t *testing.T, w *world, wren int64)
		want  string
	}{
		{"related and as whose", func(*testing.T, *world, int64) {}, "Wren's mother"},
		{"the person set inactive", func(t *testing.T, w *world, wren int64) {
			t.Helper()
			if err := w.ts.DB.InTx(t.Context(), func(tx store.Tx) error {
				p, err := w.ts.DB.PersonGet(t.Context(), wren)
				if err != nil {
					return err
				}
				_, err = w.ts.DB.PersonUpdateTx(t.Context(), tx, wren, store.PersonParams{
					Name: p.Name, Initial: p.Initial, Color: p.Color, Role: p.Role, SortOrder: p.SortOrder,
				})
				return err
			}); err != nil {
				t.Fatal(err)
			}
		}, "A neighbor"},
		{"the person removed", func(t *testing.T, w *world, wren int64) {
			t.Helper()
			if err := w.ts.DB.PersonDelete(t.Context(), wren, false); err != nil {
				t.Fatal(err)
			}
		}, "A neighbor"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			wren := w.ts.Person(t, "Wren").ID
			rose := w.add(t, wire.PeopleContactInput{
				Name: "Rose", Who: ptr("A neighbor"), RelatedTo: ptr(wren), AsTheir: ptr("mother"),
			})
			tc.after(t, w, wren)
			one := fmt.Sprintf("/api/v1/contacts/%d", rose.ID)
			for name, c := range w.readers {
				got := apitest.Decode[wire.PeopleContact](t, apitest.Do(t, c, http.MethodGet, one, nil))
				if deref(got.Who) != tc.want {
					t.Errorf("%s reads who %v, want %q", name, deref(got.Who), tc.want)
				}
			}
		})
	}
}

// A change to the new fields keeps what it is not sent, clears what it is
// told to, and refuses a relation to someone not in the household.
func TestTheNewFieldsMustMakeSense(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rose := w.add(t, wire.PeopleContactInput{Name: "Rose", Likes: ptr("Tea"), Group: ptr("friend")})
	one := fmt.Sprintf("/api/v1/contacts/%d", rose.ID)
	for _, tc := range []struct {
		name   string
		method string
		path   string
		body   any
		status int
	}{
		{"a clear flag beside its field", http.MethodPatch, one, wire.PeopleContactChange{Likes: ptr("Cake"), ClearLikes: true}, 422},
		{"no such person", http.MethodPatch, one, wire.PeopleContactChange{RelatedTo: ptr(int64(999999))}, 422},
		{"a group not on the list", http.MethodPatch, one, map[string]any{"group": "club"}, 422},
		{"asTheir too long", http.MethodPatch, one, wire.PeopleContactChange{AsTheir: ptr(strings.Repeat("a", 41))}, 422},
		{"likes too long", http.MethodPost, "/api/v1/contacts", wire.PeopleContactInput{Name: "Ray", Likes: ptr(strings.Repeat("a", 201))}, 422},
		{"allergies too long", http.MethodPost, "/api/v1/contacts", wire.PeopleContactInput{Name: "Ray", Allergies: ptr(strings.Repeat("a", 201))}, 422},
		{"an email not shaped like one", http.MethodPut, one + "/details", wire.PeopleDetailsInput{Email: ptr("rose at home")}, 422},
		{"an email too long", http.MethodPut, one + "/details", wire.PeopleDetailsInput{Email: ptr(strings.Repeat("a", 190) + "@example.com")}, 422},
		{"an address too long", http.MethodPut, one + "/details", wire.PeopleDetailsInput{Address: ptr(strings.Repeat("a", 301))}, 422},
		{"notes too long", http.MethodPut, one + "/details", wire.PeopleDetailsInput{Notes: ptr(strings.Repeat("a", 2001))}, 422},
		{"details of no contact", http.MethodPut, "/api/v1/contacts/999999/details", wire.PeopleDetailsInput{}, 404},
	} {
		resp := apitest.Do(t, w.parent(), tc.method, tc.path, tc.body)
		if resp.StatusCode != tc.status {
			t.Errorf("%s: answered %d, want %d", tc.name, resp.StatusCode, tc.status)
		}
		_ = resp.Body.Close()
	}
	resp := apitest.Do(t, w.parent(), http.MethodPatch, one, wire.PeopleContactChange{ClearGroup: true, Allergies: ptr("No nuts")})
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.PeopleContact](t, resp)
	if got.Group != nil || deref(got.Likes) != "Tea" || deref(got.Allergies) != "No nuts" {
		t.Errorf("after the change: group %v likes %v allergies %v", deref(got.Group), deref(got.Likes), deref(got.Allergies))
	}
}
