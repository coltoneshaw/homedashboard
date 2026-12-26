package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The quiet hours are a parent's to read and set, and are sent whole.
func TestPhoneQuietHours(t *testing.T) {
	t.Parallel()
	night := wire.PhoneQuietHours{Enabled: true, Start: "22:00", End: "06:00"}
	early := wire.PhoneQuietHours{Enabled: true, Start: "20:30", End: "07:15"}
	for _, tc := range []struct {
		name, body string
		code       int
		want       wire.PhoneQuietHours
	}{
		{"another night", `{"phoneQuietHours":{"enabled":true,"start":"20:30","end":"07:15"}}`, http.StatusOK, early},
		{"off", `{"phoneQuietHours":{"enabled":false,"start":"20:30","end":"07:15"}}`, http.StatusOK, wire.PhoneQuietHours{Start: "22:00", End: "06:00"}},
		{"left out", `{"idleSeconds":120}`, http.StatusOK, night},
		{"no end", `{"phoneQuietHours":{"enabled":true,"start":"20:30"}}`, http.StatusUnprocessableEntity, night},
		{"not a time", `{"phoneQuietHours":{"enabled":true,"start":"24:00","end":"07:15"}}`, http.StatusUnprocessableEntity, night},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			parent := ts.AsParent(t)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", json.RawMessage(tc.body)), tc.code)
			got := apitest.Decode[wire.Settings](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/settings", nil)).PhoneQuietHours
			if got == nil || *got != tc.want {
				t.Fatalf("quiet hours %+v, want %+v", got, tc.want)
			}
			kid := ts.AsPerson(t, ts.Person(t, "Fi").ID)
			for name, c := range map[string]*apitest.Client{"a kid": kid, "the wall": ts.AsDevice(t)} {
				if q := apitest.Decode[wire.Settings](t, apitest.Do(t, c, http.MethodGet, "/api/v1/settings", nil)).PhoneQuietHours; q != nil {
					t.Errorf("%s is sent the quiet hours", name)
				}
				apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, "/api/v1/settings", json.RawMessage(tc.body)), http.StatusForbidden)
			}
		})
	}
}

// A notice of a module whose pages a reader may not open is not sent to them,
// and answers as one that never was.
func TestANoticeFollowsItsModulesPages(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		client func(*testing.T, *testServer) *apitest.Client
		want   int
		clears int
	}{
		{"a parent", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsParent(t) }, 1, http.StatusNoContent},
		{"a kid", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Fi").ID) }, 0, http.StatusNotFound},
		{"the wall", func(t *testing.T, ts *testServer) *apitest.Client { return ts.AsDevice(t) }, 0, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			c := tc.client(t, ts)
			list := func() int {
				return len(apitest.Decode[wire.NoticeList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil)).Notices)
			}
			n, _, err := ts.DB.NoticeRaise(t.Context(), store.NoticeParams{Type: "calendar.leave", Subject: "a", Kind: "event", Level: "attention", Count: 1, Title: "Leave for swimming"})
			if err != nil {
				t.Fatal(err)
			}
			if got := list(); got != 1 {
				t.Fatalf("%d notices while the page is everyone's, want one", got)
			}
			if err := ts.DB.VisibilityPut(t.Context(), store.VisibilityRule{Thing: "calendar.page", Audience: store.AudienceParents}); err != nil {
				t.Fatal(err)
			}
			if got := list(); got != tc.want {
				t.Fatalf("%d notices, want %d", got, tc.want)
			}
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, "/api/v1/notices/"+itoa(n.ID), nil), tc.clears)
		})
	}
}
