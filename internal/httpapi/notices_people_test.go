package httpapi

import (
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// raisePeople puts up a notice for Fi alone (and so the parents).
func raisePeople(t *testing.T, ts *testServer, who ...int64) store.Notice {
	t.Helper()
	n, err := kit.Raise(t.Context(), ts.Server.home, store.NoticeParams{
		Type: noticeType, Subject: noticeSubject, Kind: "event", Title: "Time to leave", Level: "urgent",
	}, kit.For(who...))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// A notice for named people is read by them and by a parent, and by no one
// else: not a sibling, not the wall with nobody signed in, not a token that
// is not an admin's. Every reader is a row, for the list, the stream and the
// two ways of taking it down.
func TestPeopleNoticeByReader(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		client func(t *testing.T, ts *testServer) *apitest.Client
		reads  bool
	}{
		{"wall device", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsDevice(t) }, false},
		{"the named kid by PIN", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Fi").ID) }, true},
		{"a sibling by PIN", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Wren").ID) }, false},
		{"read token", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsService(t, auth.ScopeRead) }, false},
		{"write token", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsService(t, auth.ScopeWrite) }, false},
		{"admin token", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsService(t, auth.ScopeAdmin) }, true},
		{"parent by PIN", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsParent(t) }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := audienceServer(t)
			fi := ts.Person(t, "Fi").ID
			n := raisePeople(t, ts, fi)
			c := tc.client(t, ts)

			t.Run("list", func(t *testing.T) {
				got := apitest.Decode[wire.NoticeList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil)).Notices
				if (len(got) == 1) != tc.reads || len(got) > 1 {
					t.Fatalf("%d notices, reads=%v: %+v", len(got), tc.reads, got)
				}
				if tc.reads && !slices.Equal(got[0].PersonIDs, []int64{fi}) {
					t.Errorf("personIds = %v, want [%d]", got[0].PersonIDs, fi)
				}
			})
			t.Run("stream", func(t *testing.T) {
				messages := stream(t, c, ts.URL)
				if hello := next(t, messages); hello.event != "hello" {
					t.Fatalf("first message %+v", hello)
				}
				ts.Bus.Publish(t.Context(), events.Event{Type: "notice.updated", Topics: []string{"notices"}, People: []int64{fi}})
				ts.Bus.Publish(t.Context(), events.Event{Type: "notice.fence", Topics: []string{"notices"}})
				first := next(t, messages)
				if told := contains(first.data, "notice.updated"); told != tc.reads {
					t.Fatalf("event for named people was sent: %v, want %v (%+v)", told, tc.reads, first)
				}
				if tc.reads {
					first = next(t, messages)
				}
				if !contains(first.data, "notice.fence") {
					t.Fatalf("what came next: %+v", first)
				}
			})
			t.Run("dismiss by id", func(t *testing.T) {
				resp := apitest.Do(t, c, http.MethodDelete, "/api/v1/notices/"+strconv.FormatInt(n.ID, 10), nil)
				if tc.name == "read token" {
					apitest.WantStatus(t, resp, http.StatusForbidden)
					return
				}
				if tc.reads {
					apitest.WantStatus(t, resp, http.StatusNoContent)
					return
				}
				// A reader who may not read it gets the answer an unknown id gets.
				apitest.WantStatus(t, resp, http.StatusNotFound)
				if len(upFor(t, ts)) != 1 {
					t.Fatal("a reader who may not read it took it down")
				}
			})
			t.Run("dismiss by subject", func(t *testing.T) {
				resp := apitest.Do(t, c, http.MethodDelete, "/api/v1/notices?type="+noticeType+"&subject="+noticeSubject, nil)
				if tc.name == "read token" {
					apitest.WantStatus(t, resp, http.StatusForbidden)
					return
				}
				apitest.WantStatus(t, resp, http.StatusNoContent)
				if left := len(upFor(t, ts)); tc.reads && left != 0 || !tc.reads && left != 1 {
					t.Fatalf("%d up after, reads=%v", left, tc.reads)
				}
			})
		})
	}
}

// The same set again is one notice; another set is another; a person who goes
// inactive is not named, and a notice naming only people who are gone is a
// parent's alone and never everyone's.
func TestPeopleNoticeNaming(t *testing.T) {
	t.Parallel()
	ts := audienceServer(t)
	fi, wren := ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	a := raisePeople(t, ts, fi, wren)
	b := raisePeople(t, ts, wren, fi, fi)
	if a.ID != b.ID {
		t.Fatalf("the same set twice made %d and %d", a.ID, b.ID)
	}
	if c := raisePeople(t, ts, fi); c.ID == a.ID {
		t.Fatal("another set changed the notice of the first set")
	}
	if got := len(upFor(t, ts)); got != 2 {
		t.Fatalf("%d up, want 2", got)
	}
	// Fi goes inactive: she is not named and no longer reads hers.
	if err := store.Exec(t.Context(), ts.DB, "inactive", `UPDATE people SET active = false WHERE id = $1`, fi); err != nil {
		t.Fatal(err)
	}
	for _, n := range upFor(t, ts) {
		if slices.Contains(n.People, fi) {
			t.Fatalf("an inactive person is named: %+v", n)
		}
	}
	wall := ts.AsDevice(t)
	if got := apitest.Decode[wire.NoticeList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/notices", nil)).Notices; len(got) != 0 {
		t.Fatalf("the wall read %+v", got)
	}
	// Wren goes too: a notice for nobody left is the parents', never everyone's.
	if err := store.Exec(t.Context(), ts.DB, "inactive", `UPDATE people SET active = false WHERE id = $1`, wren); err != nil {
		t.Fatal(err)
	}
	parent := apitest.Decode[wire.NoticeList](t, apitest.Do(t, ts.AsParent(t), http.MethodGet, "/api/v1/notices", nil)).Notices
	if len(parent) != 2 {
		t.Fatalf("a parent reads %d, want 2", len(parent))
	}
	for _, n := range parent {
		if len(n.PersonIDs) != 0 {
			t.Errorf("named an inactive person: %+v", n)
		}
	}
	if got := apitest.Decode[wire.NoticeList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/notices", nil)).Notices; len(got) != 0 {
		t.Fatalf("the wall read a notice for nobody: %+v", got)
	}
}

// A notice through the kit marks its events for the people it names: raised,
// changed and cleared. A sibling's open stream hears nothing, not even that
// something happened.
func TestPeopleNoticeEventsReachOnlyWhoIsNamed(t *testing.T) {
	t.Parallel()
	ts := audienceServer(t)
	fi, wren := ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	named, sibling := stream(t, ts.AsPerson(t, fi), ts.URL), stream(t, ts.AsPerson(t, wren), ts.URL)
	for _, m := range []<-chan liveMessage{named, sibling} {
		if hello := next(t, m); hello.event != "hello" {
			t.Fatalf("first message %+v", hello)
		}
	}
	n := raisePeople(t, ts, fi) // notice.raised
	raisePeople(t, ts, fi)      // notice.updated
	apitest.WantStatus(t, apitest.Do(t, ts.AsParent(t), http.MethodDelete, "/api/v1/notices/"+strconv.FormatInt(n.ID, 10), nil), http.StatusNoContent)
	ts.Bus.Publish(t.Context(), events.Event{Type: "notice.fence", Topics: []string{"notices"}})
	for _, want := range []string{"notice.raised", "notice.updated", "notice.cleared", "notice.fence"} {
		if m := next(t, named); !contains(m.data, want) {
			t.Fatalf("the named kid wanted %s, got %+v", want, m)
		}
	}
	if m := next(t, sibling); !contains(m.data, "notice.fence") {
		t.Fatalf("the sibling heard %+v before the fence", m)
	}
}

// A people notice about a person counts on that person's face for them and for
// a parent, and for no one else.
func TestPeopleNoticeCountsOnTheFace(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		client func(t *testing.T, ts *testServer) *apitest.Client
		want   int
	}{
		{"the named kid", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Fi").ID) }, 1},
		{"a parent", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsParent(t) }, 1},
		{"a sibling", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Wren").ID) }, 0},
		{"the wall", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsDevice(t) }, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := audienceServer(t)
			fi := ts.Person(t, "Fi").ID
			if _, err := kit.Raise(t.Context(), ts.Server.home, store.NoticeParams{
				Type: noticeType, Subject: noticeSubject, Title: "Time to leave", PersonID: &fi,
			}, kit.For(fi)); err != nil {
				t.Fatal(err)
			}
			people := apitest.Decode[wire.PersonList](t, apitest.Do(t, tc.client(t, ts), http.MethodGet, "/api/v1/people", nil))
			for _, p := range people.People {
				if p.ID == fi && p.LeftCount != tc.want {
					t.Fatalf("Fi's face says %d, want %d", p.LeftCount, tc.want)
				}
			}
		})
	}
}

// kit.For and kit.ForParents never mix, and For needs somebody.
func TestPeopleNoticeNeedsSomebody(t *testing.T) {
	t.Parallel()
	ts := audienceServer(t)
	fi := ts.Person(t, "Fi").ID
	wren := ts.Person(t, "Wren").ID
	p := store.NoticeParams{Type: noticeType, Subject: noticeSubject, Title: "x"}
	about := store.NoticeParams{Type: noticeType, Subject: noticeSubject, Title: "x", PersonID: &wren}
	if _, err := kit.Raise(t.Context(), ts.Server.home, about, kit.For(fi)); err == nil {
		t.Error("a notice about Wren for Fi alone was raised")
	}
	for name, opts := range map[string][]kit.RaiseOption{
		"nobody":        {kit.For()},
		"both":          {kit.For(fi), kit.ForParents()},
		"both reversed": {kit.ForParents(), kit.For(fi)},
		"no such one":   {kit.For(999999)},
	} {
		if _, err := kit.Raise(t.Context(), ts.Server.home, p, opts...); err == nil {
			t.Errorf("%s: raised", name)
		}
	}
	if len(upFor(t, ts)) != 0 {
		t.Fatal("a refused raise left a notice up")
	}
}
