package money_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const checkinPath = "/api/v1/money/checkin"

// day moves the world's clock to a day of January 2027 (the check-in then
// looks back on December 2026).
func atJanuary(env *apitest.Env, day int) {
	env.Clock.Set(time.Date(2027, time.January, day, 12, 0, 0, 0, time.UTC))
}

func tickCheckin(t *testing.T, env *apitest.Env) {
	t.Helper()
	for _, job := range env.Modules.Jobs() {
		if job.Name == "money.checkin" {
			if err := job.Run(t.Context()); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("the check-in job is not among the registry's")
}

func checkinNotices(t *testing.T, c *apitest.Client) int {
	t.Helper()
	n := 0
	for _, x := range apitest.Decode[wire.NoticeList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil)).Notices {
		if x.Type == "money.checkin" {
			n++
		}
	}
	return n
}

// The notice is up in the first days of a month until the month before is
// finished, for parents only.
func TestTheCheckinNoticeFollowsTheCalendar(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		day    int
		finish bool
		want   int
	}{
		{"the first day", 1, false, 1},
		{"the seventh day", 7, false, 1},
		{"the eighth day", 8, false, 0},
		{"finished on the third", 3, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			atJanuary(env, tc.day)
			parent := env.AsParent(t)
			if tc.finish {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, checkinPath+"/2026-12/finish", nil), http.StatusNoContent)
			}
			tickCheckin(t, env)
			if got := checkinNotices(t, parent); got != tc.want {
				t.Errorf("a parent sees %d check-in notices, want %d", got, tc.want)
			}
			if tc.want > 0 {
				for _, who := range []struct {
					name string
					c    *apitest.Client
				}{
					{"Fi", env.AsPerson(t, env.Person(t, "Fi").ID)},
					{"Wren", env.AsPerson(t, env.Person(t, "Wren").ID)},
					{"the bare wall", env.AsDevice(t)},
				} {
					if got := checkinNotices(t, who.c); got != 0 {
						t.Errorf("%s sees %d check-in notices, want 0", who.name, got)
					}
				}
			}
		})
	}
}

// A parent writes a note on a step, empties it, and finishes; then the month
// can only be read.
func TestAParentWalksTheCheckin(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	atJanuary(env, 3)
	parent := env.AsParent(t)
	signIn := func() { parent = env.AsParent(t) }
	get := func(month string) wire.MoneyCheckin {
		url := checkinPath
		if month != "" {
			url += "?month=" + month
		}
		return apitest.Decode[wire.MoneyCheckin](t, apitest.Do(t, parent, http.MethodGet, url, nil))
	}
	first := get("")
	if first.Month != "2026-12" || first.ReadOnly || !first.Due || len(first.Steps) != 4 || first.Steps[0] != "goals" || first.Steps[3] != "waiting" {
		t.Fatalf("a fresh check-in: %+v", first)
	}
	put := func(month, step, body string) *http.Response {
		return apitest.Do(t, parent, http.MethodPut, checkinPath+"/"+month+"/notes/"+step, wire.MoneyCheckinNoteInput{Body: body})
	}
	apitest.WantStatus(t, put("2026-12", "budget", "Groceries ran over"), http.StatusNoContent)
	apitest.WantStatus(t, put("2026-12", "goals", "On track"), http.StatusNoContent)
	// A NUL, and bidi marks, are stripped, not a 500; line breaks stay.
	apitest.WantStatus(t, put("2026-12", "savings", "Fine\x00 so far\u202e\nNext"), http.StatusNoContent)
	if n := get("").Notes; len(n) != 3 || n[1].Step != "budget" || n[2].Body != "Fine so far\nNext" {
		t.Fatalf("a cleaned note: %+v", n)
	}
	apitest.WantStatus(t, put("2026-12", "savings", ""), http.StatusNoContent)
	got := get("")
	if len(got.Notes) != 2 || got.Notes[0].Step != "goals" || got.Notes[1].Step != "budget" || got.Notes[1].Body != "Groceries ran over" {
		t.Fatalf("notes in step order: %+v", got.Notes)
	}
	apitest.WantStatus(t, put("2026-12", "budget", ""), http.StatusNoContent)
	if got = get(""); len(got.Notes) != 1 {
		t.Fatalf("an empty note takes it away: %+v", got.Notes)
	}
	apitest.WantStatus(t, put("2026-12", "goals", strings.Repeat("x", 2001)), http.StatusUnprocessableEntity)

	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, checkinPath+"/2026-12/finish", nil), http.StatusNoContent)
	if got = get(""); !got.Finished || !got.ReadOnly || got.Due {
		t.Fatalf("a finished check-in: %+v", got)
	}
	apitest.WantStatus(t, put("2026-12", "goals", "More"), http.StatusConflict)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, checkinPath+"/2026-12/finish", nil), http.StatusConflict)

	// Next month's check-in sees this month's notes as "last".
	atJanuary(env, 3)
	env.Clock.Set(time.Date(2027, time.February, 2, 12, 0, 0, 0, time.UTC))
	signIn()
	next := get("")
	if next.Month != "2027-01" || len(next.Last) != 1 || next.Last[0].Body != "On track" {
		t.Fatalf("the next month: %+v", next)
	}
	if old := get("2026-12"); !old.ReadOnly {
		t.Fatalf("an earlier month is read-only: %+v", old)
	}
	apitest.WantStatus(t, put("2026-12", "goals", "Late"), http.StatusConflict)
	apitest.WantStatus(t, put("2027-02", "goals", "Early"), http.StatusConflict)
}

// Only a parent reads or writes a check-in.
func TestOnlyAParentWalksTheCheckin(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		reader func(t *testing.T, env *apitest.Env) *apitest.Client
		want   int
		write  int
	}{
		{"a parent", func(t *testing.T, env *apitest.Env) *apitest.Client { return env.AsParent(t) }, http.StatusOK, http.StatusNoContent},
		{"Fi", func(t *testing.T, env *apitest.Env) *apitest.Client { return env.AsPerson(t, env.Person(t, "Fi").ID) }, http.StatusForbidden, http.StatusForbidden},
		{"the bare wall", func(t *testing.T, env *apitest.Env) *apitest.Client { return env.AsDevice(t) }, http.StatusForbidden, http.StatusForbidden},
		{"a locked wall", lockedWall, http.StatusForbidden, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			atJanuary(env, 3)
			c := tc.reader(t, env)
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, checkinPath, nil), tc.want)
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, checkinPath+"/2026-12/notes/goals", wire.MoneyCheckinNoteInput{Body: "x"}), tc.write)
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodPost, checkinPath+"/2026-12/finish", nil), tc.write)
		})
	}
}
