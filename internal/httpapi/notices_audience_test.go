package httpapi

import (
	"net/http"
	"net/netip"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	audienceSecret = "0123456789abcdef0123456789abcdef"
	noticeType     = "house.doorbell"
	noticeSubject  = "front"
)

// audienceServer is a server with the proxy sign-in on and a family whose
// parents and one kid have PINs, plus a kid with none (a face).
func audienceServer(t *testing.T) *testServer {
	t.Helper()
	ts := newTestServer(t, func(cfg *auth.Config) {
		cfg.SSOEnabled = true
		cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
		cfg.SSOProxySecret = audienceSecret
		cfg.SSOSecretHeader = "X-HD-Proxy-Secret"
		cfg.SSOUserHeader = "X-authentik-username"
		cfg.SSOGroupsHeader = "X-authentik-groups"
		cfg.SSOParentGroup = "dashboard-parents"
	})
	pinPeople(t, ts)
	return ts
}

// raiseBoth puts up one notice for everyone and one for parents with the same
// type, subject and person (nobody's), and returns them.
func raiseBoth(t *testing.T, ts *testServer) (everyone, parents store.Notice) {
	t.Helper()
	p := store.NoticeParams{Type: noticeType, Subject: noticeSubject, Kind: "event", Title: "Someone is at the door", Count: 2}
	everyone, err := kit.Raise(t.Context(), ts.Server.home, p)
	if err != nil {
		t.Fatal(err)
	}
	p.Title, p.Count = "Parents only", 5
	parents, err = kit.Raise(t.Context(), ts.Server.home, p, kit.ForParents())
	if err != nil {
		t.Fatal(err)
	}
	return everyone, parents
}

// upFor is what the database holds that is up, for a parent reader.
func upFor(t *testing.T, ts *testServer) []store.Notice {
	t.Helper()
	list, err := ts.DB.NoticeList(t.Context(), store.ParentReader)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// A notice has an audience, and no reader is sent one they may not see.
func TestNoticeAudienceByReader(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		client func(t *testing.T, ts *testServer) *apitest.Client
		// parent is whether the reader is told parents-only notices.
		parent bool
		// writeOnly marks a reader that only a write can be told apart for:
		// a parent's PIN in a header is taken on a write, never on a read.
		writeOnly bool
	}{
		{"wall device", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsDevice(t) }, false, false},
		{"kid by PIN", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Fi").ID) }, false, false},
		{"kid by face", func(t *testing.T, ts *testServer) *apitest.Client {
			wall := ts.AsDevice(t)
			var kid int64
			for _, p := range ts.People(t) {
				if p.Role == auth.RoleKid && p.PinHash == nil {
					kid = p.ID
				}
			}
			byFace := wall.With("X-Signed-In", "by face")
			apitest.WantStatus(t, apitest.Do(t, byFace, http.MethodPost, "/api/v1/session/face", wire.StartFaceSession{PersonID: kid}), http.StatusOK)
			return byFace
		}, false, false},
		{"read token", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsService(t, auth.ScopeRead) }, false, false},
		{"write token", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsService(t, auth.ScopeWrite) }, false, false},
		{"admin token", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsService(t, auth.ScopeAdmin) }, true, false},
		{"parent by PIN", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsParent(t) }, true, false},
		{"parent by proxy", func(t *testing.T, ts *testServer) *apitest.Client {
			return ts.Anonymous().With("X-HD-Proxy-Secret", audienceSecret).
				With("X-authentik-username", "alex").With("X-authentik-groups", "dashboard-parents")
		}, true, false},
		{"a right parent PIN on a write", func(t *testing.T, ts *testServer) *apitest.Client {
			return withPIN(ts.AsDevice(t), alexPIN)
		}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := audienceServer(t)
			if tc.name == "parent by proxy" {
				subject := "alex"
				if _, err := ts.DB.PersonCreate(t.Context(), store.PersonParams{
					Name: "Sam", Initial: "S", Color: "#0c8599", Role: "parent", SSOSubject: &subject, SortOrder: 9, Active: true,
				}); err != nil {
					t.Fatal(err)
				}
			}
			c := tc.client(t, ts)
			everyone, parents := raiseBoth(t, ts)
			// A read token's writes all answer 403, and nothing may change.
			readOnly := tc.name == "read token"
			refused := func(t *testing.T, resp *http.Response) bool {
				t.Helper()
				if !readOnly {
					return false
				}
				apitest.WantStatus(t, resp, http.StatusForbidden)
				if len(upFor(t, ts)) != 2 {
					t.Fatal("a refused write changed the notices")
				}
				return true
			}

			if !tc.writeOnly {
				t.Run("list", func(t *testing.T) {
					got := apitest.Decode[wire.NoticeList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil)).Notices
					want := 1
					if tc.parent {
						want = 2
					}
					if len(got) != want {
						t.Fatalf("%d notices, want %d: %+v", len(got), want, got)
					}
					for _, n := range got {
						if n.ID == parents.ID && !tc.parent {
							t.Fatalf("a parents-only notice reached a reader who is not a parent: %+v", n)
						}
						// Counts are what the source raised, whoever reads.
						if n.ID == everyone.ID && n.Count != 2 || n.ID == parents.ID && n.Count != 5 {
							t.Errorf("count changed on the wire: %+v", n)
						}
					}
				})
				t.Run("stream", func(t *testing.T) {
					messages := stream(t, c, ts.URL)
					if hello := next(t, messages); hello.event != "hello" {
						t.Fatalf("first message %+v", hello)
					}
					// One parents-only event, then one for everyone. The bus
					// keeps their order, so what arrives first says whether
					// the first was dropped, and nothing has to wait.
					ts.Bus.Publish(t.Context(), events.Event{Type: "notice.updated", Topics: []string{"notices"}, Parents: true})
					ts.Bus.Publish(t.Context(), events.Event{Type: "notice.raised", Topics: []string{"notices"}})
					first := next(t, messages)
					if tc.parent {
						if first.event != "change" || !contains(first.data, "notice.updated") {
							t.Fatalf("a parent was not told: %+v", first)
						}
						first = next(t, messages)
					}
					if first.event != "change" || !contains(first.data, "notice.raised") {
						t.Fatalf("the event for everyone: %+v", first)
					}
				})
			}

			t.Run("raise with the same name", func(t *testing.T) {
				resp := apitest.Do(t, c, http.MethodPost, "/api/v1/notices", wire.NoticeInput{
					Type: noticeType, Subject: noticeSubject, Kind: "event", Level: "attention", Title: "Rung again", Count: 1,
				})
				if refused(t, resp) {
					return
				}
				// Only a parent and a write token raise; a kid and a bare wall
				// are told they need a parent, and nothing is written.
				if !tc.parent && tc.name != "write token" {
					apitest.WantStatus(t, resp, http.StatusForbidden)
					for _, n := range upFor(t, ts) {
						if n.ID == everyone.ID && n.Title != "Someone is at the door" {
							t.Fatalf("a refused raise changed the notice: %+v", n)
						}
					}
					if len(upFor(t, ts)) != 2 {
						t.Fatal("a refused raise changed the notices")
					}
					return
				}
				apitest.WantStatus(t, resp, http.StatusOK)
				got := apitest.Decode[wire.Notice](t, resp)
				if got.ID != everyone.ID || got.Title != "Rung again" {
					t.Fatalf("it changed the notice for everyone: %+v", got)
				}
				if got.ID == parents.ID || got.Count == 5 || got.Title == "Parents only" || got.CreatedAt.Equal(parents.CreatedAt) && got.ID == parents.ID {
					t.Fatalf("the answer carries the parents-only notice: %+v", got)
				}
				for _, n := range upFor(t, ts) {
					if n.ID == parents.ID && (n.Title != "Parents only" || n.Count != 5 || n.Audience != store.AudienceParents) {
						t.Fatalf("a raise changed the parents-only notice: %+v", n)
					}
				}
			})

			t.Run("clear by id", func(t *testing.T) {
				resp := apitest.Do(t, c, http.MethodDelete, "/api/v1/notices/"+itoa(parents.ID), nil)
				if refused(t, resp) {
					return
				}
				if tc.parent {
					apitest.WantStatus(t, resp, http.StatusNoContent)
					return
				}
				apitest.WantStatus(t, resp, http.StatusNotFound)
				// The same answer an id that is not there gets.
				missing := apitest.Do(t, c, http.MethodDelete, "/api/v1/notices/999999", nil)
				apitest.WantStatus(t, missing, http.StatusNotFound)
				for _, n := range upFor(t, ts) {
					if n.ID == parents.ID {
						return
					}
				}
				t.Fatal("a reader who is not a parent took a parents-only notice down")
			})

			t.Run("clear by type and subject", func(t *testing.T) {
				// Back to both up: the earlier steps may have taken one down.
				if _, err := ts.DB.NoticeClearSubject(t.Context(), noticeType, noticeSubject, store.ParentReader); err != nil {
					t.Fatal(err)
				}
				_, parents := raiseBoth(t, ts)
				resp := apitest.Do(t, c, http.MethodDelete, "/api/v1/notices?type="+noticeType+"&subject="+noticeSubject, nil)
				if refused(t, resp) {
					return
				}
				apitest.WantStatus(t, resp, http.StatusNoContent)
				left := upFor(t, ts)
				switch {
				case tc.parent && len(left) != 0:
					t.Fatalf("a parent's clear left %+v", left)
				case !tc.parent && (len(left) != 1 || left[0].ID != parents.ID):
					t.Fatalf("a clear by a reader who is not a parent left %+v, want only the parents-only notice", left)
				}
			})
		})
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// A parents-only event is sent by who is signed in on the screen when it
// happens, not by who was when the stream opened.
func TestParentsOnlyEventFollowsTheSessionNow(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// open signs people in on the wall before the stream opens, and
		// returns the client that opens it.
		open func(t *testing.T, ts *testServer, wall *apitest.Client) *apitest.Client
		// change is what happens to the wall after the stream is open.
		change func(t *testing.T, ts *testServer, wall, opened *apitest.Client)
		// before and after say whether a parents-only event is sent
		// before the change and after it.
		before, after bool
	}{
		{
			"a parent signs in on an open stream",
			func(t *testing.T, ts *testServer, wall *apitest.Client) *apitest.Client { return wall },
			func(t *testing.T, ts *testServer, wall, _ *apitest.Client) { signIn(t, ts, wall, "Alex") },
			false, true,
		},
		{
			"a parent signs out",
			func(t *testing.T, ts *testServer, wall *apitest.Client) *apitest.Client {
				return signIn(t, ts, wall, "Alex")
			},
			func(t *testing.T, _ *testServer, _, opened *apitest.Client) {
				apitest.WantStatus(t, apitest.Do(t, opened, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusNoContent)
			},
			true, false,
		},
		{
			"a parent's PIN session idles out",
			func(t *testing.T, ts *testServer, wall *apitest.Client) *apitest.Client {
				return signIn(t, ts, wall, "Alex")
			},
			func(t *testing.T, ts *testServer, _, _ *apitest.Client) {
				ts.Clock.Advance(ts.Auth.PinIdleTimeout() + time.Second)
			},
			true, false,
		},
		{
			"a kid signs in over a parent",
			func(t *testing.T, ts *testServer, wall *apitest.Client) *apitest.Client {
				return signIn(t, ts, wall, "Alex")
			},
			func(t *testing.T, ts *testServer, wall, _ *apitest.Client) { signIn(t, ts, wall, "Fi") },
			true, false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := audienceServer(t)
			wall := ts.AsDevice(t)
			opened := tc.open(t, ts, wall)
			messages := stream(t, opened, ts.URL)
			if hello := next(t, messages); hello.event != "hello" {
				t.Fatalf("first message %+v", hello)
			}
			// told publishes a parents-only event and one for everyone and
			// says whether the first arrived.
			told := func(label string) bool {
				ts.Bus.Publish(t.Context(), events.Event{Type: "notice.updated", Topics: []string{"notices"}, Parents: true})
				ts.Bus.Publish(t.Context(), events.Event{Type: "notice.raised", Topics: []string{"notices"}})
				first := next(t, messages)
				if contains(first.data, "notice.updated") {
					next(t, messages)
					return true
				}
				if !contains(first.data, "notice.raised") {
					t.Fatalf("%s: %+v", label, first)
				}
				return false
			}
			if got := told("before"); got != tc.before {
				t.Fatalf("before the change a parents-only event was sent: %v, want %v", got, tc.before)
			}
			tc.change(t, ts, wall, opened)
			if got := told("after"); got != tc.after {
				t.Fatalf("after the change a parents-only event was sent: %v, want %v", got, tc.after)
			}
		})
	}
}

// signIn opens a PIN session for a person on the wall's device and returns the
// wall as that person has it.
func signIn(t *testing.T, ts *testServer, wall *apitest.Client, name string) *apitest.Client {
	t.Helper()
	return signedInOn(t, ts, wall, ts.Person(t, name).ID)
}

// What kit publishes for a parents-only notice is marked for parents, so a
// kid's wall gets no signal that one was raised, changed or cleared. These go
// through kit and the routes, not the bus, so a dropped mark fails here.
func TestKitMarksParentsNoticeEventsForParents(t *testing.T) {
	t.Parallel()
	parentsRow := store.NoticeParams{Type: noticeType, Subject: noticeSubject, Kind: "event", Title: "Parents only", Count: 5}
	everyoneRow := store.NoticeParams{Type: noticeType, Subject: noticeSubject, Kind: "event", Title: "Someone is at the door", Count: 2}
	raise := func(t *testing.T, ts *testServer, p store.NoticeParams, opts ...kit.RaiseOption) store.Notice {
		t.Helper()
		n, err := kit.Raise(t.Context(), ts.Server.home, p, opts...)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, tc := range []struct {
		name string
		// setup puts notices up before the streams open, and returns the
		// id of the parents row if there is one.
		setup func(t *testing.T, ts *testServer) int64
		// act is the one thing that is done once both streams are open.
		act func(t *testing.T, ts *testServer, parent *apitest.Client, id int64)
		// event is the type the parent is sent.
		event string
		// kidSees is whether the kid is sent it too: true only when a
		// notice for everyone changed.
		kidSees bool
	}{
		{
			"a parents notice is raised",
			func(*testing.T, *testServer) int64 { return 0 },
			func(t *testing.T, ts *testServer, _ *apitest.Client, _ int64) {
				raise(t, ts, parentsRow, kit.ForParents())
			},
			"notice.raised", false,
		},
		{
			"the same parents notice is raised again",
			func(t *testing.T, ts *testServer) int64 { return raise(t, ts, parentsRow, kit.ForParents()).ID },
			func(t *testing.T, ts *testServer, _ *apitest.Client, _ int64) {
				raise(t, ts, parentsRow, kit.ForParents())
			},
			"notice.updated", false,
		},
		{
			"a parent clears it by id",
			func(t *testing.T, ts *testServer) int64 { return raise(t, ts, parentsRow, kit.ForParents()).ID },
			func(t *testing.T, ts *testServer, parent *apitest.Client, id int64) {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/notices/"+itoa(id), nil), http.StatusNoContent)
			},
			"notice.cleared", false,
		},
		{
			"a parent clears it by type and subject",
			func(t *testing.T, ts *testServer) int64 { return raise(t, ts, parentsRow, kit.ForParents()).ID },
			func(t *testing.T, ts *testServer, parent *apitest.Client, _ int64) {
				resp := apitest.Do(t, parent, http.MethodDelete, "/api/v1/notices?type="+noticeType+"&subject="+noticeSubject, nil)
				apitest.WantStatus(t, resp, http.StatusNoContent)
			},
			"notice.cleared", false,
		},
		{
			"a source clears it",
			func(t *testing.T, ts *testServer) int64 { return raise(t, ts, parentsRow, kit.ForParents()).ID },
			func(t *testing.T, ts *testServer, _ *apitest.Client, _ int64) {
				if err := kit.Clear(t.Context(), ts.Server.home, noticeType, noticeSubject); err != nil {
					t.Fatal(err)
				}
			},
			"notice.cleared", false,
		},
		{
			"a parent clears both by type and subject",
			func(t *testing.T, ts *testServer) int64 {
				raise(t, ts, everyoneRow)
				return raise(t, ts, parentsRow, kit.ForParents()).ID
			},
			func(t *testing.T, ts *testServer, parent *apitest.Client, _ int64) {
				resp := apitest.Do(t, parent, http.MethodDelete, "/api/v1/notices?type="+noticeType+"&subject="+noticeSubject, nil)
				apitest.WantStatus(t, resp, http.StatusNoContent)
			},
			"notice.cleared", true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := audienceServer(t)
			id := tc.setup(t, ts)
			parent, kid := ts.AsParent(t), ts.AsDevice(t)
			parentMessages, kidMessages := stream(t, parent, ts.URL), stream(t, kid, ts.URL)
			for _, m := range []<-chan liveMessage{parentMessages, kidMessages} {
				if hello := next(t, m); hello.event != "hello" {
					t.Fatalf("first message %+v", hello)
				}
			}
			tc.act(t, ts, parent, id)
			// The fence is for everyone and comes after, in the bus's order.
			ts.Bus.Publish(t.Context(), events.Event{Type: "notice.fence", Topics: []string{"notices"}})

			first := next(t, parentMessages)
			if first.event != "change" || !contains(first.data, tc.event) {
				t.Fatalf("the parent was not told %s: %+v", tc.event, first)
			}
			if fence := next(t, parentMessages); !contains(fence.data, "notice.fence") {
				t.Fatalf("the parent's second message: %+v", fence)
			}
			first = next(t, kidMessages)
			if tc.kidSees {
				if first.event != "change" || !contains(first.data, tc.event) {
					t.Fatalf("the kid was not told %s: %+v", tc.event, first)
				}
				first = next(t, kidMessages)
			}
			if !contains(first.data, "notice.fence") {
				t.Fatalf("the kid was sent a parents-only event: %+v", first)
			}
		})
	}
}

// A proxy sign-in with nobody linked to it and not in the parents group is a
// kid's view: notices for everyone, none for parents.
func TestUnlinkedProxyReadsNoParentsNotices(t *testing.T) {
	t.Parallel()
	ts := audienceServer(t)
	c := ts.Anonymous().With("X-HD-Proxy-Secret", audienceSecret).
		With("X-authentik-username", "nobody-linked").With("X-authentik-groups", "family")
	everyone, parents := raiseBoth(t, ts)
	got := apitest.Decode[wire.NoticeList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil)).Notices
	if len(got) != 1 || got[0].ID != everyone.ID {
		t.Fatalf("an unlinked proxy was sent %+v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, "/api/v1/notices/"+itoa(parents.ID), nil), http.StatusNotFound)
	if len(upFor(t, ts)) != 2 {
		t.Fatal("an unlinked proxy changed the notices")
	}
}

// A removed device is sent nothing: no list, no stream.
func TestRemovedDeviceReadsNoNotices(t *testing.T) {
	t.Parallel()
	ts := audienceServer(t)
	c := ts.AsParent(t)
	raiseBoth(t, ts)
	apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil), http.StatusOK)
	if _, err := ts.DB.DeviceRevoke(t.Context(), c.DeviceID); err != nil {
		t.Fatal(err)
	}
	apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil), http.StatusUnauthorized)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL+"/api/v1/events", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	c.Sign(req)
	hc := &http.Client{Transport: &http.Transport{}}
	t.Cleanup(hc.CloseIdleConnections)
	resp, err := hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	apitest.WantStatus(t, resp, http.StatusUnauthorized)
}

// Nobody raises a notice of the platform's own module over the API, whoever
// they are: a parent and an admin token included.
func TestRaiseRefusesAdminTypes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		client func(t *testing.T, ts *testServer) *apitest.Client
	}{
		{"wall device", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsDevice(t) }},
		{"kid by PIN", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Fi").ID) }},
		{"write token", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsService(t, auth.ScopeWrite) }},
		{"admin token", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsService(t, auth.ScopeAdmin) }},
		{"parent by PIN", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsParent(t) }},
		{"a right parent PIN on a write", func(t *testing.T, ts *testServer) *apitest.Client { return withPIN(ts.AsDevice(t), alexPIN) }},
	} {
		for _, typ := range []string{"admin.pinDayFull", "admin.integration", "admin.test"} {
			t.Run(tc.name+" "+typ, func(t *testing.T) {
				t.Parallel()
				ts := audienceServer(t)
				c := tc.client(t, ts)
				resp := apitest.Do(t, c, http.MethodPost, "/api/v1/notices", wire.NoticeInput{
					Type: typ, Subject: "x", Kind: "event", Level: "urgent", Title: "Kitchen: 20 wrong PINs today", Count: 1,
				})
				// A reader who cannot raise at all is told so first; the rest are told the type is not theirs.
				if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusUnprocessableEntity {
					t.Fatalf("status %d, want 403 or 422", resp.StatusCode)
				}
				if got := upFor(t, ts); len(got) != 0 {
					t.Fatalf("a refused raise wrote %+v", got)
				}
			})
		}
	}
}
