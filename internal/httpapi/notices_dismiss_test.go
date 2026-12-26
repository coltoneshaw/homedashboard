package httpapi

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Who dismissed a notice decides whether it stays down when its source raises
// it again: a parent's dismissal holds, and so does a person's on a notice for
// them alone. A child or the bare wall on a notice for everyone only takes it
// down until the next raise. Another person cannot reach someone's own notice
// at all (404, as an unknown id), and a parents-only notice is held by
// TestParentsOnlyAdminNotices. Each row dismisses both ways, by id and by type
// and subject.
func TestDismissalHoldsByWho(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		client func(t *testing.T, ts *testServer) *apitest.Client
		forFi  bool // the notice is Fi's alone, not everyone's
		status int  // what the DELETE answers
		holds  bool
	}{
		{"parent on everyone", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsParent(t) }, false, http.StatusNoContent, true},
		{"child on everyone", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Fi").ID) }, false, http.StatusNoContent, false},
		{"bare wall on everyone", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsDevice(t) }, false, http.StatusNoContent, false},
		{"a person on their own", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Fi").ID) }, true, http.StatusNoContent, true},
		{"another person on someone's own", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Wren").ID) }, true, http.StatusNotFound, false},
		{"parent on a child's own", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsParent(t) }, true, http.StatusNoContent, true},
	} {
		for _, byID := range []bool{true, false} {
			name := tc.name + map[bool]string{true: " by id", false: " by subject"}[byID]
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				ts := audienceServer(t)
				var opts []kit.RaiseOption
				if tc.forFi {
					opts = append(opts, kit.For(ts.Person(t, "Fi").ID))
				}
				raise := func() store.Notice {
					n, err := kit.Raise(t.Context(), ts.Server.home, store.NoticeParams{
						Type: noticeType, Subject: noticeSubject, Kind: "standing", Title: "The garage is open",
					}, opts...)
					if err != nil {
						t.Fatal(err)
					}
					return n
				}
				n := raise()
				c := tc.client(t, ts)
				status := tc.status
				path := "/api/v1/notices/" + itoa(n.ID)
				if !byID {
					// Taking down by type and subject answers 204 even when the
					// reader sees nothing there, and takes nothing down.
					path, status = "/api/v1/notices?type="+noticeType+"&subject="+noticeSubject, http.StatusNoContent
				}
				apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, path, nil), status)

				again := raise()
				up, err := ts.DB.NoticeList(t.Context(), store.ParentReader)
				if err != nil {
					t.Fatal(err)
				}
				switch {
				case tc.holds && (again.ID != 0 || len(up) != 0):
					t.Fatalf("the dismissal did not hold: raised %+v, up %+v", again, up)
				case !tc.holds && len(up) != 1:
					t.Fatalf("the notice did not come back: up %+v", up)
				case tc.status == http.StatusNotFound && again.ID != n.ID:
					t.Fatalf("a reader who cannot see it took it down: %d, then %d", n.ID, again.ID)
				}
			})
		}
	}
}
