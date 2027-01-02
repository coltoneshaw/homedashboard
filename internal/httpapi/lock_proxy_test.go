package httpapi

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// proxiedOn is a proxy sign-in on the screen of c: the household sign-in's
// headers for user, with the screen's own cookies beside them, as a wall's
// browser sends both when it sits behind the proxy.
func proxiedOn(w *awayWorld, c *apitest.Client, user string, parent bool) *apitest.Client {
	groups := "family"
	if parent {
		groups += "|dashboard-parents"
	}
	p := w.ts.Anonymous().With("X-HD-Proxy-Secret", "0123456789abcdef0123456789abcdef").
		With("X-authentik-username", user).With("X-authentik-groups", groups)
	for name, value := range cookiesOf(c) {
		p.SetCookie(name, value)
	}
	return p
}

// proxyPeople are the three a proxy can name: a kid linked to a person, a
// user linked to nobody, and a parent linked to a person.
type proxyPerson struct {
	name     string
	user     string
	parent   bool
	personID func(*awayWorld) int64
}

var proxyPeople = []proxyPerson{
	{"a proxy kid", "fi", false, func(w *awayWorld) int64 { return w.fi.ID }},
	{"an unlinked proxy user", "stranger", false, func(*awayWorld) int64 { return 0 }},
	{"a proxy parent", "alex", true, func(w *awayWorld) int64 { return w.alex.ID }},
}

func linkProxyPeople(t *testing.T, w *awayWorld) {
	t.Helper()
	for user, id := range map[string]int64{"fi": w.fi.ID, "alex": w.alex.ID} {
		if err := store.ExecOne(t.Context(), w.ts.DB, "link "+user,
			`UPDATE people SET sso_subject = $1 WHERE id = $2`, user, id); err != nil {
			t.Fatal(err)
		}
	}
}

// TestALockedWallHoldsBehindTheProxy: the proxy says who, and the wall's kid
// lock still holds for a kid or a user linked to nobody. A parent is not
// stopped by kid lock, as on a wall with no proxy. Nobody changes who they
// are, and what works on a locked screen still works.
func TestALockedWallHoldsBehindTheProxy(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	linkProxyPeople(t, w)
	w.lock(t, w.wall)
	for _, p := range proxyPeople {
		t.Run(p.name, func(t *testing.T) {
			t.Parallel()
			c := proxiedOn(w, w.wall, p.user, p.parent)

			got := clearNotice(t, c).StatusCode
			if p.parent && got == http.StatusLocked {
				t.Errorf("a parent was stopped by kid lock")
			}
			if !p.parent && got != http.StatusLocked {
				t.Errorf("a change on the locked wall: %d, want 423", got)
			}
			if got := clearNotice(t, withPIN(c, alexPIN)).StatusCode; got == http.StatusLocked {
				t.Errorf("a parent's PIN did not cover the change: %d", got)
			}

			s := whoIs(t, c)
			var person int64
			if s.PersonID != nil {
				person = *s.PersonID
			}
			if s.Kind != string(auth.KindSSO) || person != p.personID(w) || !s.IsLocked {
				t.Errorf("session %s, person %d, locked %v; want sso, person %d, locked", s.Kind, person, s.IsLocked, p.personID(w))
			}

			// Signing out is one of the few things a locked screen allows.
			if got := apitest.Do(t, c, http.MethodDelete, "/api/v1/session/pin", nil).StatusCode; got == http.StatusLocked {
				t.Errorf("signing out on the locked wall: 423")
			}
			// A PIN sign-in is still refused: the proxy says who.
			if got := apitest.Do(t, c, http.MethodPost, "/api/v1/session/pin",
				map[string]any{"pin": fiPIN}).StatusCode; got != http.StatusForbidden {
				t.Errorf("a PIN sign-in under the proxy: %d, want 403", got)
			}
		})
	}

	// A browser that was never enrolled is as it was: the proxy alone.
	bare := proxiedOn(w, w.ts.Anonymous(), "fi", false)
	if got := clearNotice(t, bare).StatusCode; got == http.StatusLocked {
		t.Errorf("a proxy sign-in with no screen: 423")
	}
}

// TestAnAwayWallHoldsBehindTheProxy: on a wall while the household is away,
// the proxy's people are hidden from what the wall may not show, and keep
// who they are where the wall may still act: only the parent turns away off.
func TestAnAwayWallHoldsBehindTheProxy(t *testing.T) {
	t.Parallel()
	for _, p := range proxyPeople {
		t.Run(p.name, func(t *testing.T) {
			t.Parallel()
			w := newAwayWorld(t)
			linkProxyPeople(t, w)
			w.set(t, true, w.jo.ID)
			c := proxiedOn(w, w.wall, p.user, p.parent)

			if got := apitest.Do(t, c, http.MethodGet, "/api/v1/people", nil).StatusCode; got != http.StatusNotFound {
				t.Errorf("the people on an away wall: %d, want 404", got)
			}

			resp := putAway(t, c, false)
			if p.parent {
				apitest.WantStatus(t, resp, http.StatusOK)
				if w.state(t).Since != nil {
					t.Errorf("away is still on")
				}
				return
			}
			apitest.WantStatus(t, resp, http.StatusForbidden)
			if w.state(t).Since == nil {
				t.Errorf("away went off for someone who is not a parent")
			}
		})
	}
}

// TestTheStreamHearsTheProxyPerson: an open stream is who the proxy says,
// not the screen's PIN session. A proxy kid on a wall where a parent is
// signed in hears no parents-only event; a proxy parent on the bare wall
// does.
func TestTheStreamHearsTheProxyPerson(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name         string
		user         string
		parent       bool
		parentThere  bool
		hearsParents bool
	}{
		{"a proxy kid where a parent is signed in", "fi", false, true, false},
		{"an unlinked proxy user where a parent is signed in", "stranger", false, true, false},
		{"a proxy parent on the bare wall", "alex", true, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newAwayWorld(t)
			linkProxyPeople(t, w)
			if tc.parentThere {
				signedInOn(t, w.ts, w.wall, w.jo.ID)
			}
			messages := stream(t, proxiedOn(w, w.wall, tc.user, tc.parent), w.ts.URL)
			if hello := next(t, messages); hello.event != "hello" {
				t.Fatalf("first message %+v", hello)
			}
			w.ts.Bus.Publish(t.Context(), events.Event{Type: "notice.updated", Topics: []string{"notices"}, Parents: true})
			w.ts.Bus.Publish(t.Context(), events.Event{Type: "notice.raised", Topics: []string{"notices"}})
			first := next(t, messages)
			if heard := contains(first.data, "notice.updated"); heard != tc.hearsParents {
				t.Fatalf("heard the parents-only event: %v, want %v (%+v)", heard, tc.hearsParents, first)
			}
		})
	}
}
