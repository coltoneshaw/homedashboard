package httpapi

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// newPIN is the PIN a change in these tests sets.
const newPIN = "5555"

// signInKinds are the log kinds a change to someone else's sign-in writes.
var signInKinds = []string{"pin_set", "pin_cleared", "role_changed", "sign_in_name_changed"}

// signInLog is every line written for a change to someone else's sign-in.
func signInLog(t *testing.T, ts *testServer) []store.LogEntry {
	t.Helper()
	all := make([]store.LogEntry, 0, len(signInKinds))
	for _, kind := range signInKinds {
		all = append(all, logOf(t, ts, kind)...)
	}
	return all
}

// joAs is Jo's details for PUT /people/{id}, a parent with the sign-in name
// "jo", changed by change.
func joAs(jo store.Person, change func(*wire.PersonInput)) wire.PersonInput {
	in := wire.PersonInput{
		Name: jo.Name, Initial: jo.Initial, Color: jo.Color, Role: "parent",
		SSOSubject: kit.Ptr("jo"), SortOrder: jo.SortOrder, Active: true,
	}
	if change != nil {
		change(&in)
	}
	return in
}

// The owner's rule (q254, q1037): a parent signed in as a person may set,
// change or remove the other parent's PIN and change their role or sign-in
// name, PIN or not. Each one ends her sessions and is written to Admin's
// log by name. A kid, the wall and an admin token are refused as before; the
// token still may not touch a parent who has a PIN.
func TestAParentResetsTheOther(t *testing.T) {
	t.Parallel()
	pinPath := func(id int64) string { return "/api/v1/people/" + itoa(id) + "/pin" }
	personPath := func(id int64) string { return "/api/v1/people/" + itoa(id) }
	type action struct {
		method string
		path   func(id int64) string
		body   func(jo store.Person) any
	}
	setPIN := action{http.MethodPut, pinPath, func(store.Person) any { return wire.SetPin{PIN: newPIN} }}
	clearPIN := action{http.MethodDelete, pinPath, func(store.Person) any { return nil }}
	makeKid := action{http.MethodPut, personPath, func(jo store.Person) any {
		return joAs(jo, func(in *wire.PersonInput) { in.Role = "kid" })
	}}
	rename := action{http.MethodPut, personPath, func(jo store.Person) any {
		return joAs(jo, func(in *wire.PersonInput) { in.SSOSubject = kit.Ptr("jo2") })
	}}

	const onlyJo = "Only Jo can change this."
	tests := []struct {
		name     string
		act      action
		joHasPIN bool
		by       string // parent, kid, wall or admin
		want     int
		// detail is the refusal's sentence, when one is checked.
		detail string
		// title is the log line an allowed change writes.
		title string
	}{
		{"a parent sets her first PIN", setPIN, false, "parent", http.StatusNoContent, "", "Alex set Jo's PIN"},
		{"a parent changes her PIN", setPIN, true, "parent", http.StatusNoContent, "", "Alex changed Jo's PIN"},
		{"a parent removes her PIN", clearPIN, true, "parent", http.StatusNoContent, "", "Alex removed Jo's PIN"},
		{"a parent makes her a kid", makeKid, false, "parent", http.StatusOK, "", "Alex made Jo a kid"},
		{"a parent makes her a kid, PIN and all", makeKid, true, "parent", http.StatusOK, "", "Alex made Jo a kid"},
		{"a parent changes her sign-in name", rename, false, "parent", http.StatusOK, "", "Alex changed Jo's sign-in name"},
		{"a parent changes her sign-in name, PIN and all", rename, true, "parent", http.StatusOK, "", "Alex changed Jo's sign-in name"},

		{"a kid sets her PIN", setPIN, false, "kid", http.StatusForbidden, "", ""},
		{"a kid changes her PIN", setPIN, true, "kid", http.StatusForbidden, "", ""},
		{"a kid removes her PIN", clearPIN, true, "kid", http.StatusForbidden, "", ""},
		{"a kid makes her a kid", makeKid, true, "kid", http.StatusForbidden, "", ""},
		{"a kid changes her sign-in name", rename, true, "kid", http.StatusForbidden, "", ""},

		{"the wall sets her PIN", setPIN, false, "wall", http.StatusForbidden, "", ""},
		{"the wall changes her PIN", setPIN, true, "wall", http.StatusForbidden, "", ""},
		{"the wall removes her PIN", clearPIN, true, "wall", http.StatusForbidden, "", ""},
		{"the wall makes her a kid", makeKid, true, "wall", http.StatusForbidden, "", ""},
		{"the wall changes her sign-in name", rename, true, "wall", http.StatusForbidden, "", ""},

		{"an admin token sets her PIN", setPIN, false, "admin", http.StatusForbidden, tokenNoPIN, ""},
		{"an admin token changes her PIN", setPIN, true, "admin", http.StatusForbidden, tokenNoPIN, ""},
		{"an admin token removes her PIN", clearPIN, true, "admin", http.StatusForbidden, tokenNoPIN, ""},
		{"an admin token makes her a kid, PIN and all", makeKid, true, "admin", http.StatusForbidden, onlyJo, ""},
		{"an admin token changes her sign-in name, PIN and all", rename, true, "admin", http.StatusForbidden, onlyJo, ""},
		{"an admin token makes her a kid with no PIN", makeKid, false, "admin", http.StatusOK, "", "An admin token made Jo a kid"},
		{"an admin token changes her sign-in name with no PIN", rename, false, "admin", http.StatusOK, "", "An admin token changed Jo's sign-in name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			ctx := t.Context()
			alex, jo, fi := ts.Person(t, "Alex"), ts.Person(t, "Jo"), ts.Person(t, "Fi")
			// Alex has a PIN, so a write that needs one can carry it and the
			// household keeps a parent who can sign in whatever Jo becomes.
			if err := ts.Auth.SetPIN(ctx, alex.ID, alexPIN); err != nil {
				t.Fatal(err)
			}
			if err := ts.DB.InTx(ctx, func(tx store.Tx) error {
				_, err := ts.DB.PersonUpdateTx(ctx, tx, jo.ID, store.PersonParams{
					Name: jo.Name, Initial: jo.Initial, Color: jo.Color, Role: "parent",
					SSOSubject: kit.Ptr("jo"), SortOrder: jo.SortOrder, Active: true,
				})
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if tt.joHasPIN {
				if err := ts.Auth.SetPIN(ctx, jo.ID, joPIN); err != nil {
					t.Fatal(err)
				}
			}
			jo, _ = ts.DB.PersonGet(ctx, jo.ID)
			asJo := ts.AsPerson(t, jo.ID)
			clients := map[string]*apitest.Client{
				"parent": withPIN(ts.AsPerson(t, alex.ID), alexPIN),
				"kid":    ts.AsPerson(t, fi.ID),
				"wall":   ts.AsDevice(t),
				"admin":  ts.AsService(t, auth.ScopeAdmin),
			}

			resp := apitest.Do(t, clients[tt.by], tt.act.method, tt.act.path(jo.ID), tt.act.body(jo))
			apitest.WantStatus(t, resp, tt.want)
			if tt.detail != "" {
				if got := apitest.Decode[apitest.Problem](t, resp).Detail; got != tt.detail {
					t.Errorf("detail %q, want %q", got, tt.detail)
				}
			}

			after, err := ts.DB.PersonGet(ctx, jo.ID)
			if err != nil {
				t.Fatal(err)
			}
			lines := signInLog(t, ts)
			if tt.title == "" {
				// Refused: nothing about her changed, her session stands, and
				// nothing was logged as done.
				if after.Role != "parent" || after.HasPin() != tt.joHasPIN || after.SSOSubject == nil || *after.SSOSubject != "jo" {
					t.Errorf("a refused change went through: %+v", after)
				}
				if s := getSession(t, asJo); s.Kind != "pin" {
					t.Errorf("a refused change signed her out: %+v", s)
				}
				if len(lines) != 0 {
					t.Errorf("a refused change was logged as done: %+v", lines)
				}
				return
			}
			// Allowed: her sessions end, and one line says who did what to
			// whom, with no PIN, hash or sign-in name in it.
			if s := getSession(t, asJo); s.Kind != "device" {
				t.Errorf("after the change she should be signed out: %+v", s)
			}
			if len(lines) != 1 || lines[0].Title != tt.title || lines[0].Subject != "Jo" {
				t.Fatalf("the change's log line: %+v", lines)
			}
			for _, secret := range []string{joPIN, newPIN, alexPIN, "jo2", "argon2"} {
				if strings.Contains(lines[0].Title+lines[0].Detail, secret) {
					t.Errorf("the log line names %q: %+v", secret, lines[0])
				}
			}
			if tt.by == "parent" && (lines[0].ActorPersonID == nil || *lines[0].ActorPersonID != alex.ID) {
				t.Errorf("the log line's actor: %+v", lines[0])
			}
		})
	}
}

// A change to one's own sign-in is left to the request's own line, as it
// was before: no named line is written for it.
func TestOnesOwnSignInChangeIsNotNamedInTheLog(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	ctx := t.Context()
	alex, jo := ts.Person(t, "Alex"), ts.Person(t, "Jo")
	if err := ts.Auth.SetPIN(ctx, jo.ID, joPIN); err != nil {
		t.Fatal(err)
	}
	if err := ts.Auth.SetPIN(ctx, alex.ID, alexPIN); err != nil {
		t.Fatal(err)
	}
	asAlex := withPIN(ts.AsPerson(t, alex.ID), alexPIN)
	apitest.WantStatus(t, apitest.Do(t, asAlex, http.MethodPut, "/api/v1/people/"+itoa(alex.ID)+"/pin", wire.SetPin{PIN: newPIN}), http.StatusNoContent)
	if lines := signInLog(t, ts); len(lines) != 0 {
		t.Fatalf("one's own PIN change got a named line: %+v", lines)
	}
	if lines := logOf(t, ts, "set-person-pin"); len(lines) != 1 {
		t.Fatalf("the request's own line: %+v", lines)
	}
}

// No change through these routes leaves the household with no active parent
// who can sign in (a PIN or a sign-in name), while one could before.
func TestTheLastParentWhoCanSignInStays(t *testing.T) {
	t.Parallel()
	const lastParent = "At least one parent has to be able to sign in."
	tests := []struct {
		name string
		// jo is how Jo, the other parent, can sign in: "", "pin" or "name".
		jo string
		// proxy turns proxy sign-in on: only then is a sign-in name a way in.
		proxy bool
		do    func(t *testing.T, ts *testServer, c *apitest.Client, alex store.Person) *http.Response
		want  int
	}{
		{"Alex makes himself a kid", "", false, demoteAlex, http.StatusConflict},
		{"Alex sets himself inactive", "", false, deactivateAlex, http.StatusConflict},
		{"Alex removes his own PIN", "", false, clearAlexPIN, http.StatusConflict},
		{"Alex is removed", "", false, deleteAlex, http.StatusConflict},
		{"Alex makes himself a kid while Jo has a PIN", "pin", false, demoteAlex, http.StatusOK},
		{"Alex sets himself inactive while Jo has a PIN", "pin", false, deactivateAlex, http.StatusOK},
		{"Alex removes his own PIN while Jo has a PIN", "pin", false, clearAlexPIN, http.StatusNoContent},
		{"Alex is removed while Jo has a PIN", "pin", false, deleteAlex, http.StatusNoContent},
		{"Alex makes himself a kid while Jo has a sign-in name, proxy on", "name", true, demoteAlex, http.StatusOK},
		{"Alex sets himself inactive while Jo has a sign-in name, proxy on", "name", true, deactivateAlex, http.StatusOK},
		{"Alex removes his own PIN while Jo has a sign-in name, proxy on", "name", true, clearAlexPIN, http.StatusNoContent},
		{"Alex is removed while Jo has a sign-in name, proxy on", "name", true, deleteAlex, http.StatusNoContent},
		{"Alex makes himself a kid while Jo has a sign-in name, proxy off", "name", false, demoteAlex, http.StatusConflict},
		{"Alex sets himself inactive while Jo has a sign-in name, proxy off", "name", false, deactivateAlex, http.StatusConflict},
		{"Alex removes his own PIN while Jo has a sign-in name, proxy off", "name", false, clearAlexPIN, http.StatusConflict},
		{"Alex is removed while Jo has a sign-in name, proxy off", "name", false, deleteAlex, http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t, func(cfg *auth.Config) { cfg.SSOEnabled = tt.proxy })
			ctx := t.Context()
			alex, jo := ts.Person(t, "Alex"), ts.Person(t, "Jo")
			if err := ts.Auth.SetPIN(ctx, alex.ID, alexPIN); err != nil {
				t.Fatal(err)
			}
			switch tt.jo {
			case "pin":
				if err := ts.Auth.SetPIN(ctx, jo.ID, joPIN); err != nil {
					t.Fatal(err)
				}
			case "name":
				apitest.WantStatus(t, apitest.Do(t, withPIN(ts.AsPerson(t, alex.ID), alexPIN), http.MethodPut,
					"/api/v1/people/"+itoa(jo.ID), joAs(jo, nil)), http.StatusOK)
			}
			c := withPIN(ts.AsPerson(t, alex.ID), alexPIN)
			resp := tt.do(t, ts, c, alex)
			apitest.WantStatus(t, resp, tt.want)
			if tt.want != http.StatusConflict {
				return
			}
			if got := apitest.Decode[apitest.Problem](t, resp).Detail; got != lastParent {
				t.Errorf("detail %q, want %q", got, lastParent)
			}
			stored, err := ts.DB.PersonGet(ctx, alex.ID)
			if err != nil || !stored.SignsInAsParent(tt.proxy) {
				t.Fatalf("the refused change went through: %+v, %v", stored, err)
			}
		})
	}
}

// A household with no parent who can sign in yet is being set up, and is
// not refused.
func TestAHouseholdBeingSetUpIsNotRefused(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	jo := ts.Person(t, "Jo")
	admin := ts.AsService(t, auth.ScopeAdmin)
	in := joAs(jo, func(in *wire.PersonInput) { in.Role = "kid"; in.SSOSubject = nil })
	apitest.WantStatus(t, apitest.Do(t, admin, http.MethodPut, "/api/v1/people/"+itoa(jo.ID), in), http.StatusOK)
}

func alexAs(alex store.Person, change func(*wire.PersonInput)) wire.PersonInput {
	in := wire.PersonInput{
		Name: alex.Name, Initial: alex.Initial, Color: alex.Color, Role: "parent", SortOrder: alex.SortOrder, Active: true,
	}
	change(&in)
	return in
}

func demoteAlex(t *testing.T, _ *testServer, c *apitest.Client, alex store.Person) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPut, "/api/v1/people/"+itoa(alex.ID), alexAs(alex, func(in *wire.PersonInput) { in.Role = "kid" }))
}

func deactivateAlex(t *testing.T, _ *testServer, c *apitest.Client, alex store.Person) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPut, "/api/v1/people/"+itoa(alex.ID), alexAs(alex, func(in *wire.PersonInput) { in.Active = false }))
}

func clearAlexPIN(t *testing.T, _ *testServer, c *apitest.Client, alex store.Person) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodDelete, "/api/v1/people/"+itoa(alex.ID)+"/pin", nil)
}

// deleteAlex removes Alex with an admin token.
func deleteAlex(t *testing.T, ts *testServer, _ *apitest.Client, alex store.Person) *http.Response {
	t.Helper()
	return apitest.Do(t, ts.AsService(t, auth.ScopeAdmin), http.MethodDelete, "/api/v1/people/"+itoa(alex.ID), nil)
}

// The guard reads locked rows: a change that waits on the other parent's
// row decides after that row's change commits, so two removals at once
// cannot each leave the other's parent the last one.
func TestTheLastParentGuardWaitsForTheOtherChange(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	ctx := t.Context()
	alex, jo := ts.Person(t, "Alex"), ts.Person(t, "Jo")
	for id, pin := range map[int64]string{alex.ID: alexPIN, jo.ID: joPIN} {
		if err := ts.Auth.SetPIN(ctx, id, pin); err != nil {
			t.Fatal(err)
		}
	}
	c := withPIN(ts.AsPerson(t, alex.ID), alexPIN)
	status := make(chan int, 1)
	err := ts.DB.InTx(ctx, func(tx store.Tx) error {
		if _, err := ts.DB.LockParentsTx(ctx, tx, 0); err != nil {
			return err
		}
		if err := ts.DB.PersonSetPinHashTx(ctx, tx, jo.ID, nil); err != nil {
			return err
		}
		go func() { status <- clearAlexPIN(t, ts, c, alex).StatusCode }()
		for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(5 * time.Millisecond) {
			select {
			case got := <-status:
				t.Errorf("the removal did not wait for the held rows: status %d", got)
				return nil
			default:
			}
			waiting, err := store.QueryOne(ctx, ts.DB, "count backends waiting on a lock", store.Value[int],
				`SELECT count(*)::int FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`)
			if err != nil {
				return err
			}
			if waiting > 0 {
				return nil
			}
			if time.Now().After(deadline) {
				t.Error("the removal never waited on the held rows")
				return nil
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := <-status; got != http.StatusConflict {
		t.Fatalf("removing the last PIN after the other was removed: status %d, want 409", got)
	}
}
