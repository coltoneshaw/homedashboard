package chores_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A job written with a rule reads back with that rule, the day it starts,
// the rule in words and the nearest old cadence, and that read sent back as
// it came is a valid write that changes nothing.
func TestAJobRepeatsByItsRule(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rule := &wire.Repeat{Every: "week", Interval: 2, Weekdays: 4}
	resp := apitest.Do(t, w.parent, http.MethodPost, jobsPath,
		wire.ChoreJobInput{Title: "Mop", Repeat: rule, PersonID: &w.fiID, Stars: 2, DayPart: "anytime"})
	apitest.WantStatus(t, resp, http.StatusCreated)
	got := apitest.Decode[wire.ChoreJob](t, resp)
	if got.Repeat == nil || *got.Repeat != *rule || got.StartsOn == nil || *got.StartsOn != apitest.Today ||
		got.RepeatLabel == "" || got.Cadence != "weekly" || got.DueWeekday == nil || *got.DueWeekday != 3 {
		t.Fatalf("read = %+v", got)
	}

	resp = apitest.Do(t, w.parent, http.MethodPut, jobsPath+"/"+strconv.FormatInt(got.ID, 10), got.ChoreJobInput)
	apitest.WantStatus(t, resp, http.StatusOK)
	again := apitest.Decode[wire.ChoreJob](t, resp)
	if *again.Repeat != *rule || *again.StartsOn != *got.StartsOn || again.RepeatLabel != got.RepeatLabel {
		t.Fatalf("sent back = %+v, want %+v", again, got)
	}
}

// A cadence or dueWeekday beside a rule is taken when it says what the rule
// answers and refused when it says something else.
func TestACadenceBesideARuleMustAgree(t *testing.T) {
	t.Parallel()
	wednesday, thursday := 3, 4
	week := wire.Repeat{Every: "week", Interval: 1, Weekdays: 4}
	month := wire.Repeat{Every: "month", Interval: 1, MonthDay: 5}
	const differ = "The cadence says something different from how often it repeats."
	tests := []struct {
		name     string
		rule     wire.Repeat
		cadence  string
		due      *int
		status   int
		sentence string
	}{
		{"a rule alone", week, "", nil, http.StatusCreated, ""},
		{"weekly beside a week rule", week, "weekly", nil, http.StatusCreated, ""},
		{"weekly and its day beside a week rule", week, "weekly", &wednesday, http.StatusCreated, ""},
		{"its day alone beside a week rule", week, "", &wednesday, http.StatusCreated, ""},
		{"monthly beside a month rule", month, "monthly", nil, http.StatusCreated, ""},
		{"daily beside a week rule", week, "daily", nil, http.StatusUnprocessableEntity, differ},
		{"once beside a week rule", week, "once", nil, http.StatusUnprocessableEntity, differ},
		{"weekly beside a month rule", month, "weekly", nil, http.StatusUnprocessableEntity, differ},
		{"another day beside a week rule", week, "weekly", &thursday, http.StatusUnprocessableEntity, differ},
		{"a day beside a month rule", month, "", &wednesday, http.StatusUnprocessableEntity, differ},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			rule := tt.rule
			in := wire.ChoreJobInput{
				Title: "Mop", Repeat: &rule, Cadence: tt.cadence, DueWeekday: tt.due,
				PersonID: &w.fiID, Stars: 1, DayPart: "anytime",
			}
			resp := apitest.Do(t, w.parent, http.MethodPost, jobsPath, in)
			if tt.status == http.StatusCreated {
				apitest.WantStatus(t, resp, tt.status)
				if got := apitest.Decode[wire.ChoreJob](t, resp); *got.Repeat != tt.rule {
					t.Fatalf("rule = %+v, want %+v", *got.Repeat, tt.rule)
				}
				return
			}
			if got := apitest.WantProblem(t, resp, tt.status); got != tt.sentence {
				t.Fatalf("sentence %q, want %q", got, tt.sentence)
			}
		})
	}
}

// A job sent with neither a rule nor a cadence is a one-off, held to the
// one-off rules as if it said "once".
func TestABareJobIsAOneOff(t *testing.T) {
	t.Parallel()
	due, starts := "2026-12-18", apitest.Today
	tests := []struct {
		name     string
		dueOn    *string
		startsOn *string
		person   bool
		status   int
		sentence string
	}{
		{"nothing said", nil, nil, false, http.StatusCreated, ""},
		{"a day it is due", &due, nil, false, http.StatusCreated, ""},
		{"someone to do it", nil, nil, true, http.StatusUnprocessableEntity, "A one-off job is up for grabs, so it has no one."},
		{"a day it starts", nil, &starts, false, http.StatusUnprocessableEntity, "Only a job that repeats has a day it starts."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			in := wire.ChoreJobInput{Title: "Shed", DueOn: tt.dueOn, StartsOn: tt.startsOn, Stars: 1, DayPart: "anytime"}
			if tt.person {
				in.PersonID = &w.fiID
			}
			resp := apitest.Do(t, w.parent, http.MethodPost, jobsPath, in)
			if tt.status != http.StatusCreated {
				if got := apitest.WantProblem(t, resp, tt.status); got != tt.sentence {
					t.Fatalf("sentence %q, want %q", got, tt.sentence)
				}
				return
			}
			apitest.WantStatus(t, resp, tt.status)
			got := apitest.Decode[wire.ChoreJob](t, resp)
			if got.Cadence != "once" || got.Repeat != nil || got.StartsOn != nil || (got.DueOn == nil) != (tt.dueOn == nil) {
				t.Fatalf("read = %+v", got)
			}
		})
	}
}

// A job whose start is still ahead is not up yet; one that started today
// reads its rule back over the days before, so this week is as it was.
func TestAJobIsUpFromItsStart(t *testing.T) {
	t.Parallel()
	ahead, past := "2027-01-04", "2026-12-07"
	tests := []struct {
		name     string
		startsOn *string
		date     string
		status   int
	}{
		{"a start still ahead holds it back", &ahead, "", http.StatusConflict},
		{"a start today reads back a week", nil, past, http.StatusOK},
		{"a start today is up today", nil, "", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			id := w.job(t, wire.ChoreJobInput{
				Title: "Water", Repeat: &wire.Repeat{Every: "day", Interval: 1}, StartsOn: tt.startsOn,
				PersonID: &w.fiID, Stars: 1,
			})
			tick(t, w.parent, id, tt.date, nil, tt.status)
		})
	}
}
