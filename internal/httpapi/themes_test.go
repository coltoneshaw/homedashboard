package httpapi

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestThemes(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	wall := ts.AsDevice(t)
	kid := ts.AsPerson(t, ts.Person(t, "Philip").ID)
	// A parent's PIN session does not outlive the days this test moves the
	// clock by, so each use signs in again.
	parent := func() *apitest.Client { return ts.AsParent(t) }
	events := ts.Published(t)

	themes := func() wire.Themes {
		t.Helper()
		resp := apitest.Do(t, wall, http.MethodGet, "/api/v1/themes", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.Themes](t, resp)
	}
	run := func(fromMonth, fromDay, toMonth, toDay int) wire.ThemeRun {
		return wire.ThemeRun{
			From: wire.MonthDay{Month: fromMonth, Day: fromDay}, To: wire.MonthDay{Month: toMonth, Day: toDay},
		}
	}
	on := func(month time.Month, day int) string {
		t.Helper()
		ts.Clock.Set(time.Date(2027, month, day, 18, 0, 0, 0, time.UTC))
		return themes().Active
	}

	// With nothing set the wall is Everyday, and every theme is listed.
	first := themes()
	if first.Active != "everyday" || first.Shown != "" {
		t.Fatalf("nothing set: %+v", first)
	}
	if len(first.Themes) != 6 || first.Themes[0].Key != "everyday" || first.Themes[1].Run != nil {
		t.Fatalf("the themes: %+v", first.Themes)
	}

	// Only a parent changes the theme.
	for _, c := range []*apitest.Client{wall, kid} {
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, "/api/v1/themes/shown", wire.ThemeShownInput{Theme: "christmas"}),
			http.StatusForbidden)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, "/api/v1/themes/christmas/run", run(12, 1, 1, 1)), http.StatusForbidden)
	}

	// A run decides by the date, both ends included, across the new year.
	resp := apitest.Do(t, parent(), http.MethodPut, "/api/v1/themes/christmas/run", run(12, 1, 1, 1))
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.Themes](t, resp); got.Themes[1].Run == nil || *got.Themes[1].Run != run(12, 1, 1, 1) {
		t.Fatalf("the run as saved: %+v", got.Themes[1])
	}
	if got := events(); !slices.Equal(got, []string{"theme.changed: themes"}) {
		t.Fatalf("events after setting a run: %v", got)
	}
	for _, c := range []struct {
		month time.Month
		day   int
		want  string
	}{
		{time.November, 30, "everyday"},
		{time.December, 1, "christmas"},
		{time.December, 25, "christmas"},
		{time.January, 1, "christmas"},
		{time.January, 2, "everyday"},
		{time.July, 4, "everyday"},
	} {
		if got := on(c.month, c.day); got != c.want {
			t.Errorf("%s %d: %s, want %s", c.month, c.day, got, c.want)
		}
	}

	// A parent's pick beats the dates, either way, until it is handed back.
	on(time.July, 4)
	resp = apitest.Do(t, parent(), http.MethodPut, "/api/v1/themes/shown", wire.ThemeShownInput{Theme: "christmas"})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.Themes](t, resp); got.Active != "christmas" || got.Shown != "christmas" {
		t.Fatalf("Christmas in July: %+v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, parent(), http.MethodPut, "/api/v1/themes/shown", wire.ThemeShownInput{Theme: "everyday"}),
		http.StatusOK)
	if got := on(time.December, 25); got != "everyday" {
		t.Fatalf("Everyday picked, on Christmas day: %s", got)
	}
	events()
	apitest.WantStatus(t, apitest.Do(t, parent(), http.MethodDelete, "/api/v1/themes/shown", nil), http.StatusNoContent)
	if got := events(); !slices.Equal(got, []string{"theme.changed: themes"}) {
		t.Fatalf("events after handing back: %v", got)
	}
	if got := themes(); got.Active != "christmas" || got.Shown != "" {
		t.Fatalf("handed back to the dates on Christmas day: %+v", got)
	}

	// What is refused, and how.
	for _, c := range []struct {
		name   string
		method string
		path   string
		body   any
		want   int
	}{
		{"a theme that does not exist", http.MethodPut, "/api/v1/themes/shown", wire.ThemeShownInput{Theme: "retired"}, http.StatusUnprocessableEntity},
		{"a run for one that does not exist", http.MethodPut, "/api/v1/themes/retired/run", run(4, 1, 4, 20), http.StatusNotFound},
		{"a run for Everyday", http.MethodPut, "/api/v1/themes/everyday/run", run(1, 1, 12, 31), http.StatusConflict},
		{"February 30", http.MethodPut, "/api/v1/themes/christmas/run", run(2, 30, 3, 1), http.StatusUnprocessableEntity},
		{"month 13", http.MethodPut, "/api/v1/themes/christmas/run", run(13, 1, 1, 1), http.StatusUnprocessableEntity},
		{"stopping one that does not exist", http.MethodDelete, "/api/v1/themes/retired/run", nil, http.StatusNotFound},
	} {
		if resp := apitest.Do(t, parent(), c.method, c.path, c.body); resp.StatusCode != c.want {
			t.Errorf("%s: %d, want %d", c.name, resp.StatusCode, c.want)
		}
	}
	// February 29 is a day.
	apitest.WantStatus(t, apitest.Do(t, parent(), http.MethodPut, "/api/v1/themes/christmas/run", run(2, 29, 3, 1)), http.StatusOK)

	// Without a run it shows only when picked.
	apitest.WantStatus(t, apitest.Do(t, parent(), http.MethodDelete, "/api/v1/themes/christmas/run", nil), http.StatusNoContent)
	if got := themes(); got.Active != "everyday" || got.Themes[1].Run != nil {
		t.Fatalf("with no run: %+v", got)
	}
}
