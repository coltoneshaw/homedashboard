package httpapi

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// logRows writes entries into the log, oldest first, a minute apart.
func logRows(t *testing.T, ts *testServer, entries ...store.LogEntry) {
	t.Helper()
	start := testNow.Add(-time.Hour - time.Duration(len(entries))*time.Minute)
	for i := range entries {
		e := entries[i]
		e.StartedAt = start.Add(time.Duration(i) * time.Minute)
		if e.Level == "" {
			e.Level = store.LogInfo
		}
		if e.Source == "" {
			e.Source = "service"
		}
		if e.Module == "" {
			e.Module = "chores"
		}
		if e.Kind == "" {
			e.Kind = "done"
		}
		if e.Actor == "" {
			e.Actor = "system"
		}
		if err := ts.DB.LogAdd(t.Context(), &e); err != nil {
			t.Fatal(err)
		}
	}
}

func logTitles(entries []wire.LogEntry) []string {
	out := make([]string, 0, len(entries))
	for i := range entries {
		out = append(out, entries[i].Message)
	}
	return out
}

// The log is the parents' audit: every other reader is refused, on the list
// and on the file, with the platform's own sentence.
func TestLogsAreForParentsAlone(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	logRows(t, ts, store.LogEntry{Title: "Ticked a chore"})
	fi, wren := ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	// locked is a wall a parent has kid locked and then left.
	locked := func() *apitest.Client {
		wall := ts.AsDevice(t)
		token, _, err := ts.Auth.OpenPinSession(t.Context(), wall.DeviceID, ts.Person(t, "Alex").ID)
		if err != nil {
			t.Fatal(err)
		}
		parent := wall.With("X-Signed-In", "yes")
		parent.SetCookie(auth.PinCookieName, token)
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
		return wall
	}
	readers := []struct {
		name     string
		as       func() *apitest.Client
		status   int
		sentence string
	}{
		{"a parent", func() *apitest.Client { return ts.AsParent(t) }, http.StatusOK, ""},
		{"the other parent", func() *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Jo").ID) }, http.StatusOK, ""},
		{"an admin token", func() *apitest.Client { return ts.AsService(t, "admin") }, http.StatusOK, ""},
		{"Fi", func() *apitest.Client { return ts.AsPerson(t, fi) }, http.StatusForbidden, "This needs a parent."},
		{"Wren", func() *apitest.Client { return ts.AsPerson(t, wren) }, http.StatusForbidden, "This needs a parent."},
		{"the wall with nobody signed in", func() *apitest.Client { return ts.AsDevice(t) }, http.StatusForbidden, "This needs a parent."},
		{"a read token", func() *apitest.Client { return ts.AsService(t, "read") }, http.StatusForbidden, "This needs a parent."},
		{"no credentials", func() *apitest.Client { return ts.Anonymous() }, http.StatusUnauthorized, ""},
	}
	for _, r := range readers {
		for _, path := range []string{"/api/v1/logs", "/api/v1/logs/export"} {
			t.Run(r.name+" reads "+path, func(t *testing.T) {
				t.Parallel()
				resp := apitest.Do(t, r.as(), http.MethodGet, path, nil)
				if r.status == http.StatusOK {
					apitest.WantStatus(t, resp, http.StatusOK)
					return
				}
				if r.sentence == "" {
					apitest.WantStatus(t, resp, r.status)
					return
				}
				if got := apitest.WantProblem(t, resp, r.status); got != r.sentence {
					t.Errorf("sentence = %q, want %q", got, r.sentence)
				}
			})
		}
	}
	t.Run("a kid locked wall", func(t *testing.T) {
		t.Parallel()
		got := apitest.WantProblem(t, apitest.Do(t, locked(), http.MethodGet, "/api/v1/logs", nil), http.StatusForbidden)
		if got != "This needs a parent." {
			t.Errorf("sentence = %q", got)
		}
	})
}

// Each filter narrows the list, and the page says whether there is more.
func TestLogsNarrowByEachFilter(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	logRows(t, ts,
		store.LogEntry{Title: "quiet", Level: store.LogDebug},
		store.LogEntry{Title: "chore ticked"},
		store.LogEntry{Title: "photos failed", Level: store.LogError, Code: "unreachable", Source: "sync", Module: "idle", Kind: "sync", Subject: "immich"},
		store.LogEntry{Title: "refused", Level: store.LogWarn, Code: "refused", Source: "api", Module: "goals", Kind: "add-goal"},
		store.LogEntry{Title: "100% done_ok"},
	)
	c := ts.AsParent(t)
	rows := []struct {
		name  string
		query string
		want  []string
	}{
		{"routine is left out", "", []string{"100% done_ok", "refused", "photos failed", "chore ticked"}},
		{"debug asked for", "?level=debug", []string{"quiet"}},
		{"two levels", "?level=warn,error", []string{"refused", "photos failed"}},
		{"a code", "?code=unreachable", []string{"photos failed"}},
		{"a source", "?source=api", []string{"refused"}},
		{"a module", "?module=idle", []string{"photos failed"}},
		{"a caller", "?module=goals&kind=add-goal", []string{"refused"}},
		{"a subject", "?subject=immich", []string{"photos failed"}},
		{"words", "?q=ticked", []string{"chore ticked"}},
		{"a percent finds itself", "?q=%25", []string{"100% done_ok"}},
		{"an underscore finds itself", "?q=done_ok", []string{"100% done_ok"}},
		{"nothing matches", "?q=zzz", []string{}},
	}
	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			resp := apitest.Do(t, c, http.MethodGet, "/api/v1/logs"+r.query, nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			got := apitest.Decode[wire.LogList](t, resp)
			if titles := logTitles(got.Entries); !slices.Equal(titles, r.want) {
				t.Errorf("got %q, want %q", titles, r.want)
			}
			if got.HasMore {
				t.Error("hasMore on a short list")
			}
		})
	}
	t.Run("a limit says there is more", func(t *testing.T) {
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/logs?limit=2", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		got := apitest.Decode[wire.LogList](t, resp)
		if want := []string{"100% done_ok", "refused"}; !slices.Equal(logTitles(got.Entries), want) || !got.HasMore {
			t.Errorf("got %q, hasMore %v", logTitles(got.Entries), got.HasMore)
		}
	})
	refusals := []struct{ name, query string }{
		{"a limit of none", "?limit=0"},
		{"a limit too big", "?limit=501"},
		{"a level nobody knows", "?level=loud"},
		{"a source nobody knows", "?source=moon"},
		{"a module that is not a name", "?module=Not%20One"},
	}
	for _, r := range refusals {
		t.Run(r.name+" is refused", func(t *testing.T) {
			resp := apitest.Do(t, c, http.MethodGet, "/api/v1/logs"+r.query, nil)
			apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
		})
	}
}

// An entry names who did it, a person who has since left included: the log
// is the record of who did what and only parents read it, so it is not a
// place that offers a person as current.
func TestLogsNameWhoDidIt(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi := ts.Person(t, "Fi")
	screen := ts.AsDevice(t)
	logRows(t, ts,
		store.LogEntry{Title: "by a person", Actor: "person", ActorPersonID: &fi.ID},
		store.LogEntry{Title: "by a screen", Actor: "device", ActorDeviceID: &screen.DeviceID},
		store.LogEntry{Title: "by the house"},
	)
	c := ts.AsParent(t)
	read := func() map[string]wire.LogActor {
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/logs", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		out := map[string]wire.LogActor{}
		for _, e := range apitest.Decode[wire.LogList](t, resp).Entries {
			out[e.Message] = e.Actor
		}
		return out
	}
	got := read()
	if a := got["by a person"]; a.Kind != "person" || a.Name != fi.Name {
		t.Errorf("a person's act: %+v", a)
	}
	if a := got["by a screen"]; a.Kind != "device" || a.Name == "" {
		t.Errorf("a screen's act: %+v", a)
	}
	if a := got["by the house"]; a.Kind != "system" || a.Name != "" {
		t.Errorf("the house's own act: %+v", a)
	}
	resp := apitest.Do(t, c, http.MethodPut, fmt.Sprintf("/api/v1/people/%d", fi.ID),
		wire.PersonInput{Name: fi.Name, Initial: fi.Initial, Color: fi.Color, Role: fi.Role, Active: false})
	apitest.WantStatus(t, resp, http.StatusOK)
	if a := read()["by a person"]; a.Name != fi.Name {
		t.Errorf("after they left the name is %q, want %q", a.Name, fi.Name)
	}
}

// The file is the same entries oldest first, one JSON object a line, narrowed
// the same way.
func TestLogsExport(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	logRows(t, ts,
		store.LogEntry{Title: "first"},
		store.LogEntry{Title: "second", Level: store.LogWarn, Code: "refused"},
		store.LogEntry{Title: "third"},
	)
	c := ts.AsParent(t)
	rows := []struct {
		name, query string
		want        []string
	}{
		{"everything", "", []string{"first", "second", "third"}},
		{"narrowed", "?code=refused", []string{"second"}},
	}
	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			resp := apitest.Do(t, c, http.MethodGet, "/api/v1/logs/export"+r.query, nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := resp.Header.Get("Content-Type"); got != "application/x-ndjson" {
				t.Errorf("content type = %q", got)
			}
			if got := resp.Header.Get("Content-Disposition"); !strings.HasPrefix(got, `attachment; filename="homedashboard-logs-`) {
				t.Errorf("disposition = %q", got)
			}
			var got []string
			lines := bufio.NewScanner(resp.Body)
			for lines.Scan() {
				var e wire.LogEntry
				if err := json.Unmarshal(lines.Bytes(), &e); err != nil {
					t.Fatalf("a line is not an entry: %v", err)
				}
				got = append(got, e.Message)
			}
			if !slices.Equal(got, r.want) {
				t.Errorf("got %q, want %q", got, r.want)
			}
		})
	}
}
