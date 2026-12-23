package goals_test

import (
	"fmt"
	"net/http"
	"net/netip"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A module's refusal for want of a parent says parent_needed only to a reader
// a parent could step in for: a kid on a wall (by PIN or by face), and the
// bare wall where the route lets it through. A kid on their own phone and a
// token get the same 403 without the type.
func TestGoalWritesSayParentNeededOnlyWhereAParentCouldStepIn(t *testing.T) {
	t.Parallel()
	const secret = "0123456789abcdef0123456789abcdef"
	w := newWorld(t, march10, apitest.WithAuth(func(cfg *auth.Config) {
		cfg.SSOEnabled = true
		cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
		cfg.SSOProxySecret = secret
		cfg.SSOSecretHeader = "X-HD-Proxy-Secret"
		cfg.SSOUserHeader = "X-authentik-username"
		cfg.SSOGroupsHeader = "X-authentik-groups"
		cfg.SSOParentGroup = "dashboard-parents"
	}))
	subject := "pip"
	pip, err := w.db.PersonCreate(t.Context(), store.PersonParams{
		Name: "Pip", Initial: "P", Color: "#0c8599", Role: "kid", SSOSubject: &subject, SortOrder: 5, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	box := goals.AContainer(t, w.db)

	// who is every caller; the first two are the ones a parent could step in for.
	type caller struct {
		name   string
		client func() *apitest.Client
		kid    store.Person
	}
	face := func(kid store.Person) func() *apitest.Client {
		return func() *apitest.Client {
			wall := w.wall(t)
			apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/session/face",
				wire.StartFaceSession{PersonID: kid.ID}), http.StatusOK)
			return wall
		}
	}
	callers := []caller{
		{"a kid by PIN", func() *apitest.Client { return w.env.AsPerson(t, w.finn.ID) }, w.finn},
		{"a kid by face on an enrolled wall", face(w.wren), w.wren},
		{"the bare wall", func() *apitest.Client { return w.wall(t) }, store.Person{}},
		{"a kid on their own phone", func() *apitest.Client {
			return w.env.Anonymous().With("X-HD-Proxy-Secret", secret).
				With("X-authentik-username", subject).With("X-authentik-groups", "family")
		}, pip},
		{"a write token", func() *apitest.Client { return w.env.AsService(t, auth.ScopeWrite) }, store.Person{}},
		{"a read token", func() *apitest.Client { return w.env.AsService(t, auth.ScopeRead) }, store.Person{}},
		{"a parent", func() *apitest.Client { return w.parent(t) }, store.Person{}},
	}

	// Each call site makes its own goal for the caller to act on, and says
	// what a parent gets and who the module answers with a marker.
	type site struct {
		name string
		// call makes what it needs for the kid and sends the write.
		call func(t *testing.T, c *apitest.Client, kid store.Person, hidden bool) *http.Response
		// reached is false for a caller the route turns away before the
		// module's own check, with the plain 403 whoever it is.
		reached func(c caller) bool
		ok      int
	}
	gate := func(g goals.MadeGoal) wire.GoalEntryLog {
		return wire.GoalEntryLog{TrackID: g.Tracks[0].ID, ValueMilli: 1000, StepID: &g.Steps[1].ID}
	}
	hide := func(t *testing.T, g goals.MadeGoal) {
		t.Helper()
		w.forParents(t, goals.GoalThing(g.Goal.ID))
	}
	anyone := func(caller) bool { return true }
	signedIn := func(c caller) bool { return c.name != "the bare wall" }
	sites := []site{
		{"change a goal", func(t *testing.T, c *apitest.Client, kid store.Person, hidden bool) *http.Response {
			g := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.finn, w.wren, pip))
			if hidden {
				hide(t, g)
			}
			title := "New name"
			return send(t, c, http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID), wire.GoalChange{Title: &title})
		}, anyone, http.StatusOK},
		{"delete a goal", func(t *testing.T, c *apitest.Client, kid store.Person, hidden bool) *http.Response {
			g := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.finn, w.wren, pip))
			if hidden {
				hide(t, g)
			}
			return send(t, c, http.MethodDelete, fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID), nil)
		}, anyone, http.StatusNoContent},
		{"log a gate step", func(t *testing.T, c *apitest.Client, kid store.Person, hidden bool) *http.Response {
			g := goals.AChecklist(t, w.db, goals.PlacedIn(box), goals.ForEach(w.finn, w.wren, pip))
			if hidden {
				hide(t, g)
			}
			body := gate(g)
			for _, tr := range g.Tracks {
				if tr.PersonID != nil && *tr.PersonID == kid.ID {
					body.TrackID = tr.ID
				}
			}
			return send(t, c, http.MethodPost, fmt.Sprintf("/api/v1/goals/%d/entries", g.Goal.ID), body)
		}, signedIn, http.StatusOK},
		{"void a gate step", func(t *testing.T, c *apitest.Client, kid store.Person, hidden bool) *http.Response {
			g := goals.AChecklist(t, w.db, goals.PlacedIn(box), goals.ForEach(w.finn, w.wren, pip))
			track := g.Tracks[0]
			for _, tr := range g.Tracks {
				if tr.PersonID != nil && *tr.PersonID == kid.ID {
					track = tr
				}
			}
			e := goals.Logged(t, w.db, track, march10, *goals.Whole(1), goals.Ticking(g.Steps[1]))
			if hidden {
				hide(t, g)
			}
			return send(t, c, http.MethodDelete, fmt.Sprintf("/api/v1/goal-entries/%d", e.ID), nil)
		}, signedIn, http.StatusOK},
	}

	for _, s := range sites {
		for _, c := range callers {
			t.Run(s.name+", "+c.name, func(t *testing.T) {
				resp := s.call(t, c.client(), c.kid, false)
				status, typ := problemOf(t, resp)
				if c.name == "a parent" {
					if status != s.ok {
						t.Errorf("status %d, want %d", status, s.ok)
					}
					return
				}
				if status != http.StatusForbidden {
					t.Fatalf("status %d, want 403", status)
				}
				// A parent could step in at a wall, and the module gets as far
				// as its own check for a caller the route lets through.
				want := ""
				if (c.name == "a kid by PIN" || c.name == "a kid by face on an enrolled wall" || c.name == "the bare wall") && s.reached(c) {
					want = kit.ParentNeeded
				}
				if typ != want {
					t.Errorf("type %q, want %q", typ, want)
				}
			})
		}
		t.Run(s.name+", a kid who cannot see the goal", func(t *testing.T) {
			status, typ := problemOf(t, s.call(t, w.env.AsPerson(t, w.finn.ID), w.finn, true))
			if status != http.StatusNotFound || typ != "" {
				t.Errorf("status %d type %q, want 404 with none", status, typ)
			}
		})
	}
}

// problemOf is the status of an answer and the type of its problem document.
func problemOf(t *testing.T, resp *http.Response) (status int, typ string) {
	t.Helper()
	status = resp.StatusCode
	if status < http.StatusBadRequest {
		_ = resp.Body.Close()
		return status, ""
	}
	p := apitest.Decode[struct {
		Type string `json:"type"`
	}](t, resp)
	return status, p.Type
}
