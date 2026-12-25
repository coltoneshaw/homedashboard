package httpapi

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"

	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestNotices(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	wall := ts.AsDevice(t)
	// What raises is a source with a write token; the wall may only read and clear.
	source := ts.AsService(t, auth.ScopeWrite)
	events := ts.Published(t)
	fi := ts.Person(t, "Fi").ID

	list := func() []wire.Notice {
		t.Helper()
		return apitest.Decode[wire.NoticeList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/notices", nil)).Notices
	}
	if got := list(); len(got) != 0 {
		t.Fatalf("before anything is raised: %+v", got)
	}
	// Nobody who is not let in reads or raises.
	apitest.WantStatus(t, apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/notices", nil), http.StatusUnauthorized)

	bell := wire.NoticeInput{
		Type: "house.doorbell", Subject: "front", Kind: "event", Level: "attention",
		Title: "Someone is at the front door", ExpiresInSeconds: 120,
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/notices", bell), http.StatusForbidden)
	resp := apitest.Do(t, source, http.MethodPost, "/api/v1/notices", bell)
	apitest.WantStatus(t, resp, http.StatusOK)
	rung := apitest.Decode[wire.Notice](t, resp)
	if rung.Module != "house" || rung.Count != 1 || rung.ExpiresAt == nil || rung.PersonID != nil {
		t.Fatalf("raised: %+v", rung)
	}
	if got := events(); !slices.Equal(got, []string{"notice.raised: notices"}) {
		t.Fatalf("events for a new notice: %v", got)
	}

	// The same thing again changes it, and does not buzz a phone twice.
	bell.Level = "urgent"
	again := apitest.Decode[wire.Notice](t, apitest.Do(t, source, http.MethodPost, "/api/v1/notices", bell))
	if again.ID != rung.ID || again.Level != "urgent" {
		t.Fatalf("raised again: %+v", again)
	}
	if got := events(); !slices.Equal(got, []string{"notice.updated: notices"}) {
		t.Fatalf("events for a changed notice: %v", got)
	}

	jobs := wire.NoticeInput{
		Type: "chores.left", Kind: "standing", Level: "attention", PersonID: &fi, Title: "3 jobs left", Count: 3,
	}
	mine := apitest.Decode[wire.Notice](t, apitest.Do(t, source, http.MethodPost, "/api/v1/notices", jobs))
	if mine.PersonID == nil || *mine.PersonID != fi || mine.Count != 3 || mine.Module != "chores" {
		t.Fatalf("a person's notice: %+v", mine)
	}
	events()

	if got := list(); len(got) != 2 || got[0].ID != rung.ID {
		t.Fatalf("the list, urgent first: %+v", got)
	}

	nobody := int64(9999)
	bad := map[string]wire.NoticeInput{
		"no title":              {Type: "house.doorbell", Kind: "event", Level: "attention"},
		"a title of spaces":     {Type: "house.doorbell", Kind: "event", Level: "attention", Title: "   "},
		"a type with no module": {Type: "doorbell", Kind: "event", Level: "attention", Title: "x"},
		"a module nobody has":   {Type: "garden.gnome", Kind: "event", Level: "attention", Title: "x"},
		"a kind there is not":   {Type: "house.doorbell", Kind: "shout", Level: "attention", Title: "x"},
		"a level there is not":  {Type: "house.doorbell", Kind: "event", Level: "panic", Title: "x"},
		"someone who is not":    {Type: "chores.left", Kind: "standing", Level: "attention", Title: "x", PersonID: &nobody},
		"a year until it goes":  {Type: "house.doorbell", Kind: "event", Level: "attention", Title: "x", ExpiresInSeconds: 40000000},
	}
	for name, in := range bad {
		if resp := apitest.Do(t, source, http.MethodPost, "/api/v1/notices", in); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d, want 422", name, resp.StatusCode)
		}
	}
	if got := events(); len(got) != 0 {
		t.Fatalf("refused notices published %v", got)
	}

	// Down by id, and down by what it is about. A notice about a person also
	// goes in their log, which is told as it is when one is raised.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/notices/"+itoa(mine.ID), nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/notices/"+itoa(mine.ID), nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/notices?type=house.doorbell&subject=front", nil), http.StatusNoContent)
	if got := events(); !slices.Equal(got, []string{"notice.cleared: notices", "log.added: log", "notice.cleared: notices"}) {
		t.Fatalf("events for clearing: %v", got)
	}
	// Nothing up is not an error, and tells nobody.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/notices?type=house.doorbell&subject=front", nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/notices", nil), http.StatusUnprocessableEntity)
	if got := events(); len(got) != 0 {
		t.Fatalf("clearing nothing published %v", got)
	}
	if got := list(); len(got) != 0 {
		t.Fatalf("at the end: %+v", got)
	}
}
