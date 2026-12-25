package httpapi

import (
	"context"
	"fmt"
	"hash/fnv"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// personInput is a kid with a color of their own, from their name: no two
// people share a color.
func personInput(name string) wire.PersonInput {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	return wire.PersonInput{Name: name, Initial: name[:1], Color: fmt.Sprintf("#%06x", h.Sum32()&0xffffff), Role: "kid", SortOrder: 9, Active: true}
}

func TestPeopleLifecycle(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	events := ts.Published(t)

	// Create.
	in := personInput("Ada")
	in.Birthday = kit.Ptr("2019-02-03")
	in.SSOSubject = kit.Ptr("  ada@example.test  ")
	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/people", in)
	apitest.WantStatus(t, resp, http.StatusCreated)
	ada := apitest.Decode[wire.PersonDetail](t, resp)
	if ada.ID == 0 || ada.Name != "Ada" || ada.Role != "kid" || ada.HasPin || !ada.Active || ada.SortOrder != 9 ||
		ada.Birthday == nil || *ada.Birthday != "2019-02-03" || ada.SSOSubject == nil || *ada.SSOSubject != "ada@example.test" {
		t.Fatalf("created: %+v", ada)
	}
	if got := events(); !slices.Equal(got, []string{"person.created: people"}) {
		t.Fatalf("events after create: %v", got)
	}

	// A color is one person's: nobody else can be made with it, and the answer says so.
	twin := personInput("Bea")
	twin.Color = ada.Color
	resp = apitest.Do(t, parent, http.MethodPost, "/api/v1/people", twin)
	if said := apitest.WantProblemOf(t, resp, http.StatusConflict); said.Detail != "Someone else is already that color." || said.Type != "color_taken" {
		t.Fatalf("a taken color: %q, type %q", said.Detail, said.Type)
	}

	// Update: every field replaced, the optional ones cleared.
	in = wire.PersonInput{Name: " Ada L ", Initial: "AL", Color: "#112233", Role: "kid", SortOrder: 3, Active: false}
	resp = apitest.Do(t, parent, http.MethodPut, "/api/v1/people/"+itoa(ada.ID), in)
	apitest.WantStatus(t, resp, http.StatusOK)
	updated := apitest.Decode[wire.PersonDetail](t, resp)
	if updated.Name != "Ada L" || updated.Initial != "AL" || updated.Color != "#112233" || updated.SortOrder != 3 ||
		updated.Active || updated.Birthday != nil || updated.SSOSubject != nil {
		t.Fatalf("updated: %+v", updated)
	}
	if got := events(); !slices.Equal(got, []string{"person.updated: people,dashboard"}) {
		t.Fatalf("events after update: %v", got)
	}

	// The two lists: Admin's has everyone; the wall's has the active, in
	// sort order.
	details := apitest.Decode[wire.PersonDetailList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/people/details", nil))
	if len(details.People) != 5 {
		t.Fatalf("%d people in details, want 5", len(details.People))
	}
	wall := apitest.Decode[wire.PersonList](t, apitest.Do(t, ts.AsDevice(t), http.MethodGet, "/api/v1/people", nil))
	names := make([]string, 0, len(wall.People))
	for _, p := range wall.People {
		names = append(names, p.Name)
	}
	if !slices.Equal(names, []string{"Alex", "Jo", "Fi", "Wren"}) {
		t.Fatalf("the wall's people: %v", names)
	}

	// Delete.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/people/"+itoa(ada.ID), nil), http.StatusNoContent)
	if got := events(); !slices.Equal(got, []string{"person.deleted: people"}) {
		t.Fatalf("events after delete: %v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/people/"+itoa(ada.ID), nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/people/"+itoa(ada.ID), in), http.StatusNotFound)
	if got := events(); len(got) != 0 {
		t.Fatalf("a refused write published %v", got)
	}
}

func TestPeopleValidation(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	events := ts.Published(t)

	bad := map[string]func(*wire.PersonInput){
		"an empty name":          func(p *wire.PersonInput) { p.Name = "" },
		"a blank name":           func(p *wire.PersonInput) { p.Name = "   " },
		"a name too long":        func(p *wire.PersonInput) { p.Name = strings.Repeat("a", 41) },
		"no initial":             func(p *wire.PersonInput) { p.Initial = "" },
		"a blank initial":        func(p *wire.PersonInput) { p.Initial = " " },
		"an initial too long":    func(p *wire.PersonInput) { p.Initial = "ABC" },
		"a color name":           func(p *wire.PersonInput) { p.Color = "blue" },
		"an upper-case color":    func(p *wire.PersonInput) { p.Color = "#AABBCC" },
		"a short color":          func(p *wire.PersonInput) { p.Color = "#abc" },
		"an unknown role":        func(p *wire.PersonInput) { p.Role = "pet" },
		"a birthday not a date":  func(p *wire.PersonInput) { p.Birthday = kit.Ptr("3 Feb 2019") },
		"a birthday not real":    func(p *wire.PersonInput) { p.Birthday = kit.Ptr("2019-02-30") },
		"a sign-in name too big": func(p *wire.PersonInput) { p.SSOSubject = kit.Ptr(strings.Repeat("a", 121)) },
		"a negative sort order":  func(p *wire.PersonInput) { p.SortOrder = -1 },
		"a huge sort order":      func(p *wire.PersonInput) { p.SortOrder = 1000 },
	}
	for name, mutate := range bad {
		in := personInput("Zed")
		mutate(&in)
		if resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/people", in); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("create with %s: status %d, want 422", name, resp.StatusCode)
		}
		if resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/people/"+itoa(ts.Person(t, "Fi").ID), in); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("update with %s: status %d, want 422", name, resp.StatusCode)
		}
	}
	// A path id that is not a positive number.
	for _, id := range []string{"0", "-4", "abc"} {
		if resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/people/"+id, personInput("Zed")); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("id %q: status %d, want 422", id, resp.StatusCode)
		}
	}

	// A name someone already has.
	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/people", personInput("Fi"))
	if got := apitest.WantProblemOf(t, resp, http.StatusConflict); got.Detail != "Someone already has that name." || got.Type != "name_taken" {
		t.Fatalf("detail %q, type %q", got.Detail, got.Type)
	}
	if got := events(); len(got) != 0 {
		t.Fatalf("refused writes published %v", got)
	}
	if n, _ := ts.DB.PeopleCount(t.Context()); n != 4 {
		t.Fatalf("%d people after only refusals, want 4", n)
	}
}

// The column holds 1 to 120 characters or NULL, and is unique: two people
// with an empty sign-in name must both be storable.
func TestAnEmptySSOSubjectIsStoredAsNone(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)

	for _, name := range []string{"Ada", "Bea"} {
		for _, subject := range []string{"", "   "} {
			in := personInput(name + subject)
			in.Name = name + itoa(int64(len(subject)))
			in.SSOSubject = kit.Ptr(subject)
			resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/people", in)
			apitest.WantStatus(t, resp, http.StatusCreated)
			created := apitest.Decode[wire.PersonDetail](t, resp)
			if created.SSOSubject != nil {
				t.Fatalf("%q came back as %q, want none", subject, *created.SSOSubject)
			}
			stored, err := ts.DB.PersonGet(t.Context(), created.ID)
			if err != nil {
				t.Fatal(err)
			}
			if stored.SSOSubject != nil {
				t.Fatalf("%q was stored as %q, want NULL", subject, *stored.SSOSubject)
			}
		}
	}

	// Clearing one that was set, on update.
	fi := ts.Person(t, "Fi")
	in := wire.PersonInput{Name: "Fi", Initial: "F", Color: "#9be7b8", Role: "kid", SortOrder: 3, Active: true, SSOSubject: kit.Ptr("fi")}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/people/"+itoa(fi.ID), in), http.StatusOK)
	in.SSOSubject = kit.Ptr("")
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/people/"+itoa(fi.ID), in), http.StatusOK)
	if stored, _ := ts.DB.PersonGet(t.Context(), fi.ID); stored.SSOSubject != nil {
		t.Fatalf("an emptied sign-in name was stored as %q", *stored.SSOSubject)
	}

	// Two people cannot share one.
	in.SSOSubject = kit.Ptr("shared")
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/people/"+itoa(fi.ID), in), http.StatusOK)
	wren := wire.PersonInput{Name: "Wren", Initial: "W", Color: "#cbb8ff", Role: "kid", SortOrder: 4, Active: true, SSOSubject: kit.Ptr("shared")}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/people/"+itoa(ts.Person(t, "Wren").ID), wren), http.StatusConflict)
}

// Whose PIN: a parent who has a PIN is the only one who can change what lets
// someone be them. It is what keeps a private goal private between parents.
func TestWhosePINRules(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	ctx := t.Context()
	alex, jo, fi := ts.Person(t, "Alex"), ts.Person(t, "Jo"), ts.Person(t, "Fi")
	// Setting or clearing a PIN asks for the asker's own PIN on the write
	// (kit.NeedsPIN(kit.EveryTime)), so Alex has one and sends it there.
	if err := ts.Auth.SetPIN(ctx, alex.ID, alexPIN); err != nil {
		t.Fatal(err)
	}
	asAlex := ts.AsPerson(t, alex.ID)
	alexTyping := withPIN(asAlex, alexPIN)
	admin := ts.AsService(t, auth.ScopeAdmin)

	pinPath := func(id int64) string { return "/api/v1/people/" + itoa(id) + "/pin" }
	joInput := func() wire.PersonInput {
		return wire.PersonInput{Name: "Jo", Initial: "J", Color: "#ffb3d4", Role: "parent", SortOrder: 2, Active: true}
	}

	// Jo has no PIN yet: any parent can set her up, including her role
	// and sign-in name.
	in := joInput()
	in.SSOSubject = kit.Ptr("jo")
	apitest.WantStatus(t, apitest.Do(t, asAlex, http.MethodPut, "/api/v1/people/"+itoa(jo.ID), in), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, alexTyping, http.MethodPut, pinPath(jo.ID), wire.SetPin{PIN: "4321"}), http.StatusNoContent)
	if stored, _ := ts.DB.PersonGet(ctx, jo.ID); !stored.HasPin() {
		t.Fatal("the PIN was not stored")
	}

	// Now she has one, and it is hers alone.
	const onlyJo = "Only Jo can change this."
	refusals := []struct {
		name   string
		client *apitest.Client
		method string
		path   string
		body   any
		// detail is the refusal's sentence when it is not onlyJo: a token
		// is refused by the PIN rule before the handler is asked.
		detail string
	}{
		{"another parent sets her PIN", alexTyping, http.MethodPut, pinPath(jo.ID), wire.SetPin{PIN: "0000"}, ""},
		{"another parent clears her PIN", alexTyping, http.MethodDelete, pinPath(jo.ID), nil, ""},
		{"another parent makes her a kid", asAlex, http.MethodPut, "/api/v1/people/" + itoa(jo.ID), func() wire.PersonInput {
			in := joInput()
			in.SSOSubject = kit.Ptr("jo")
			in.Role = "kid"
			return in
		}(), ""},
		{"another parent takes her sign-in name", asAlex, http.MethodPut, "/api/v1/people/" + itoa(jo.ID), func() wire.PersonInput {
			in := joInput()
			in.SSOSubject = kit.Ptr("alex")
			return in
		}(), ""},
		{"another parent clears her sign-in name", asAlex, http.MethodPut, "/api/v1/people/" + itoa(jo.ID), joInput(), ""},
		{"an admin token sets her PIN", admin, http.MethodPut, pinPath(jo.ID), wire.SetPin{PIN: "0000"}, tokenNoPIN},
		{"an admin token clears her PIN", admin, http.MethodDelete, pinPath(jo.ID), nil, tokenNoPIN},
		{"an admin token changes her role", admin, http.MethodPut, "/api/v1/people/" + itoa(jo.ID), func() wire.PersonInput {
			in := joInput()
			in.SSOSubject = kit.Ptr("jo")
			in.Role = "kid"
			return in
		}(), ""},
	}
	for _, r := range refusals {
		resp := apitest.Do(t, r.client, r.method, r.path, r.body)
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s: status %d, want 403", r.name, resp.StatusCode)
			continue
		}
		want := onlyJo
		if r.detail != "" {
			want = r.detail
		}
		if got := apitest.Decode[apitest.Problem](t, resp).Detail; got != want {
			t.Errorf("%s: detail %q, want %q", r.name, got, want)
		}
	}
	stored, _ := ts.DB.PersonGet(ctx, jo.ID)
	if ok, _ := auth.VerifyPIN("4321", *stored.PinHash); !ok || stored.Role != "parent" || stored.SSOSubject == nil || *stored.SSOSubject != "jo" {
		t.Fatalf("a refused change went through: %+v", stored)
	}

	// The rest of her is still any parent's to edit: her color, her place.
	in = joInput()
	in.SSOSubject = kit.Ptr("jo")
	in.Color = "#abcdef"
	in.SortOrder = 5
	apitest.WantStatus(t, apitest.Do(t, asAlex, http.MethodPut, "/api/v1/people/"+itoa(jo.ID), in), http.StatusOK)

	// She can do all of it herself.
	asJo := ts.AsPerson(t, jo.ID)
	apitest.WantStatus(t, apitest.Do(t, asJo, http.MethodPut, "/api/v1/people/"+itoa(jo.ID), joInput()), http.StatusOK)
	// A new sign-in name is a new way to be her, so like a new PIN it signs
	// her out everywhere, this screen included.
	if s := getSession(t, asJo); s.Kind != "device" {
		t.Fatalf("after changing her sign-in name she should be signed out: %+v", s)
	}
	asJo = ts.AsPerson(t, jo.ID)
	// Signed in is not enough to change a PIN: it asks for hers on the write.
	resp := apitest.Do(t, asJo, http.MethodPut, pinPath(jo.ID), wire.SetPin{PIN: "9876"})
	apitest.WantStatus(t, resp, http.StatusForbidden)
	if got := problemType(t, resp); got != kit.ParentNeeded {
		t.Fatalf("a PIN change without one on the write: type %q", got)
	}
	apitest.WantStatus(t, apitest.Do(t, withPIN(asJo, "4321"), http.MethodPut, pinPath(jo.ID), wire.SetPin{PIN: "9876"}), http.StatusNoContent)
	// A new PIN signs her out everywhere, this screen included.
	if s := getSession(t, asJo); s.Kind != "device" {
		t.Fatalf("after changing her PIN she should be signed out: %+v", s)
	}
	asJo = ts.AsPerson(t, jo.ID)
	apitest.WantStatus(t, apitest.Do(t, withPIN(asJo, "9876"), http.MethodDelete, pinPath(jo.ID), nil), http.StatusNoContent)
	if stored, _ := ts.DB.PersonGet(ctx, jo.ID); stored.HasPin() {
		t.Fatal("her PIN was not cleared")
	}
	// With no PIN she is once more any parent's to set up.
	apitest.WantStatus(t, apitest.Do(t, alexTyping, http.MethodPut, pinPath(jo.ID), wire.SetPin{PIN: "1111"}), http.StatusNoContent)

	// A kid is any parent's to set up, PIN or no PIN, and a PIN makes them
	// themselves and nothing more.
	apitest.WantStatus(t, apitest.Do(t, alexTyping, http.MethodPut, pinPath(fi.ID), wire.SetPin{PIN: "2468"}), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, alexTyping, http.MethodPut, pinPath(fi.ID), wire.SetPin{PIN: "1357"}), http.StatusNoContent)
	// A token has no PIN to type, whatever its scope.
	apitest.WantStatus(t, apitest.Do(t, admin, http.MethodPut, pinPath(fi.ID), wire.SetPin{PIN: "1357"}), http.StatusForbidden)
	wall := ts.AsDevice(t)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: "1357"}), http.StatusOK)
	if s := getSession(t, wall); s.Kind != "pin" || s.CanAdmin || *s.Role != "kid" {
		t.Fatalf("a kid with a PIN: %+v", s)
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, pinPath(fi.ID), wire.SetPin{PIN: "0000"}), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, alexTyping, http.MethodDelete, pinPath(fi.ID), nil), http.StatusNoContent)

	// Validation and unknown people.
	apitest.WantStatus(t, apitest.Do(t, alexTyping, http.MethodPut, pinPath(fi.ID), wire.SetPin{PIN: "12"}), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, apitest.Do(t, alexTyping, http.MethodPut, pinPath(fi.ID), wire.SetPin{PIN: "12345678901"}), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, apitest.Do(t, alexTyping, http.MethodPut, pinPath(999_999), wire.SetPin{PIN: "1234"}), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, alexTyping, http.MethodDelete, pinPath(999_999), nil), http.StatusNotFound)
}

// leftSource is a to-do source with a fixed list, for the left counts.
type leftSource struct{ todos []home.Todo }

func (leftSource) Key() string { return "chore" }

func (s leftSource) Todos(context.Context, home.TodoQuery) ([]home.Todo, error) { return s.todos, nil }

func (leftSource) SetDone(context.Context, string, dates.Date, bool, auth.Principal, int64) (home.TodoChange, error) {
	return home.TodoChange{}, nil
}

func TestPeopleCarryTheirLeftCount(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, fi := ts.Person(t, "Alex"), ts.Person(t, "Fi")
	ts.Src.Todos = []home.TodoSource{leftSource{todos: []home.Todo{
		{Source: "chore", ID: "1", PersonID: fi.ID, Due: home.DueToday},
		{Source: "chore", ID: "2", PersonID: fi.ID, Due: home.DueToday},
		{Source: "chore", ID: "3", PersonID: fi.ID, Due: home.DueToday, Done: true},
		{Source: "chore", ID: "4", PersonID: fi.ID, Due: home.DueLater},
		{Source: "chore", ID: "5", PersonID: alex.ID, Due: home.DueMonth},
	}}}

	list := apitest.Decode[wire.PersonList](t, apitest.Do(t, ts.AsDevice(t), http.MethodGet, "/api/v1/people", nil))
	left := map[string]int{}
	for _, p := range list.People {
		left[p.Name] = p.LeftCount
	}
	if left["Fi"] != 2 || left["Alex"] != 0 || left["Jo"] != 0 || left["Wren"] != 0 {
		t.Fatalf("left counts: %v", left)
	}
}

func TestPillars(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	list := apitest.Decode[wire.PillarList](t, apitest.Do(t, ts.AsDevice(t), http.MethodGet, "/api/v1/pillars", nil))
	keys := make([]string, 0, 3)
	for _, p := range list.Pillars {
		keys = append(keys, p.Key)
		if p.ID == 0 || p.Name == "" || p.LongName == "" {
			t.Errorf("pillar: %+v", p)
		}
	}
	if !slices.Equal(keys, []string{"financial", "physical", "relational"}) {
		t.Fatalf("pillars: %v", keys)
	}
}

// updatePerson decides whether a role changed from the row it locks, not
// from a read made before. Jo, a parent with a PIN session, sends a role
// of "kid", which differs from the "parent" read before the transaction.
// While that request waits, another change makes her a kid. With the locked
// row nothing changes, so her session stays.
func TestUpdatePersonDecidesFromTheLockedRow(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	ctx := t.Context()
	jo := ts.Person(t, "Jo")
	asJo := ts.AsPerson(t, jo.ID)

	in := wire.PersonInput{Name: jo.Name, Initial: jo.Initial, Color: jo.Color, Role: "kid", SortOrder: jo.SortOrder, Active: true}
	status := make(chan int, 1)
	err := ts.DB.InTx(ctx, func(tx store.Tx) error {
		held, err := ts.DB.PersonGetForUpdateTx(ctx, tx, jo.ID)
		if err != nil {
			return err
		}
		go func() {
			status <- apitest.Do(t, asJo, http.MethodPut, "/api/v1/people/"+itoa(jo.ID), in).StatusCode
		}()
		// Commit only once the request is blocked on the held row, which
		// Postgres reports as a backend waiting on a lock. A fixed sleep let
		// a slow machine commit first, and the request then met a session
		// that was already a kid.
		for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(5 * time.Millisecond) {
			select {
			case got := <-status:
				t.Errorf("the update did not wait for the held row: status %d", got)
				return nil
			default:
			}
			waiting, err := store.QueryOne(ctx, ts.DB, "count backends waiting on a lock", store.Value[int],
				`SELECT count(*)::int FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`)
			if err != nil {
				return err
			}
			if waiting > 0 {
				break
			}
			if time.Now().After(deadline) {
				t.Error("the update never waited on the held row")
				return nil
			}
		}
		_, err = ts.DB.PersonUpdateTx(ctx, tx, jo.ID, store.PersonParams{
			Name: held.Name, Initial: held.Initial, Color: held.Color, Role: "kid",
			SortOrder: held.SortOrder, Active: true,
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := <-status; got != http.StatusOK {
		t.Fatalf("update status %d, want 200", got)
	}
	if s := getSession(t, asJo); s.Kind != "pin" {
		t.Fatalf("the role was already kid, so his session should stay: %+v", s)
	}
}

// tokenNoPIN is how a service token is refused a write that a typed PIN
// must stand behind.
const tokenNoPIN = "This needs a parent's PIN at a screen, or a parent signed in."
