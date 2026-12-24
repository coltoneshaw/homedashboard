package chores_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Every route that names a job, a trip or a day says no in the same way each
// time: this table holds the refusals no other test already drives. Each row
// builds its own world and says what it asks, the status it gets and, where
// the scheme gives one, the sentence.
func TestChoresRoutesRefuse(t *testing.T) {
	t.Parallel()
	gone := int64(99999)
	weekday := 3
	id := func(n int64) string { return strconv.FormatInt(n, 10) }
	type ask struct {
		client *apitest.Client
		method string
		path   string
		body   any
	}
	tests := []struct {
		name     string
		ask      func(t *testing.T, w *world) ask
		status   int
		sentence string
	}{
		{"tick a job that is not there", func(t *testing.T, w *world) ask {
			return ask{w.parent, http.MethodPut, donePath(gone, ""), nil}
		}, http.StatusNotFound, ""},
		{"untick a job that is not there", func(t *testing.T, w *world) ask {
			return ask{w.parent, http.MethodDelete, donePath(gone, ""), nil}
		}, http.StatusNotFound, ""},
		{"tick with a date that is not a date", func(t *testing.T, w *world) ask {
			return ask{w.parent, http.MethodPut, donePath(w.owned(t, w.fiID, "daily", 1), "soon"), nil}
		}, http.StatusUnprocessableEntity, ""},
		{"untick with a date that is not a date", func(t *testing.T, w *world) ask {
			return ask{w.parent, http.MethodDelete, donePath(w.owned(t, w.fiID, "daily", 1), "soon"), nil}
		}, http.StatusUnprocessableEntity, ""},
		{"untick a day ahead", func(t *testing.T, w *world) ask {
			return ask{w.parent, http.MethodDelete, donePath(w.owned(t, w.fiID, "daily", 1), "2026-12-20"), nil}
		}, http.StatusUnprocessableEntity, "date cannot be after today"},
		{"the board for a date that is not a date", func(t *testing.T, w *world) ask {
			return ask{w.parent, http.MethodGet, "/api/v1/chores?date=soon", nil}
		}, http.StatusUnprocessableEntity, ""},
		{"change a job with a day on a daily job", func(t *testing.T, w *world) ask {
			job := w.owned(t, w.fiID, "daily", 1)
			in := validJob(w)
			in.DueWeekday = &weekday
			return ask{w.parent, http.MethodPut, jobsPath + "/" + id(job), in}
		}, http.StatusUnprocessableEntity, "Only a weekly job has a day it is due."},
		{"change a job to someone who is not there", func(t *testing.T, w *world) ask {
			job := w.owned(t, w.fiID, "daily", 1)
			in := validJob(w)
			in.PersonID = &gone
			return ask{w.parent, http.MethodPut, jobsPath + "/" + id(job), in}
		}, http.StatusConflict, "That person is not in the family."},
		{"remove a job that is not there", func(t *testing.T, w *world) ask {
			return ask{w.parent, http.MethodDelete, jobsPath + "/" + id(gone), nil}
		}, http.StatusNotFound, ""},
		{"a kid ticks a sibling's job", func(t *testing.T, w *world) ask {
			return ask{w.fi, http.MethodPut, donePath(w.owned(t, w.wrenID, "daily", 1), ""), nil}
		}, http.StatusForbidden, ""},
		{"a kid adds a job", func(t *testing.T, w *world) ask {
			return ask{w.fi, http.MethodPost, jobsPath, validJob(w)}
		}, http.StatusForbidden, ""},
		{"a kid changes a job", func(t *testing.T, w *world) ask {
			return ask{w.fi, http.MethodPut, jobsPath + "/" + id(w.owned(t, w.fiID, "daily", 1)), validJob(w)}
		}, http.StatusForbidden, ""},
		{"a bare wall ticks a job", func(t *testing.T, w *world) ask {
			return ask{w.env.Anonymous(), http.MethodPut, donePath(w.owned(t, w.fiID, "daily", 1), ""), nil}
		}, http.StatusUnauthorized, ""},
		{"change a trip that is not there", func(t *testing.T, w *world) ask {
			return ask{w.parent, http.MethodPut, tripsPath + "/" + id(gone), validTrip(w, func(*wire.ChoreTripInput) {})}
		}, http.StatusNotFound, ""},
		{"remove a trip that is not there", func(t *testing.T, w *world) ask {
			return ask{w.parent, http.MethodDelete, tripsPath + "/" + id(gone), nil}
		}, http.StatusNotFound, ""},
		{"change a trip so the last day is first", func(t *testing.T, w *world) ask {
			trip := w.trip(t, away(w.fiID, "2027-03-01", "2027-03-02"), http.StatusCreated)
			return ask{w.parent, http.MethodPut, tripsPath + "/" + id(trip.ID), validTrip(w, func(in *wire.ChoreTripInput) { in.FirstDay, in.LastDay = "2027-03-05", "2027-03-01" })}
		}, http.StatusUnprocessableEntity, "The last day cannot be before the first."},
		{"change a trip to someone who is not there", func(t *testing.T, w *world) ask {
			trip := w.trip(t, away(w.fiID, "2027-03-01", "2027-03-02"), http.StatusCreated)
			return ask{w.parent, http.MethodPut, tripsPath + "/" + id(trip.ID), validTrip(w, func(in *wire.ChoreTripInput) { in.PersonID = &gone })}
		}, http.StatusConflict, "That person is not in the family."},
		{"add a trip over 61 days", func(t *testing.T, w *world) ask {
			return ask{w.parent, http.MethodPost, tripsPath, validTrip(w, func(in *wire.ChoreTripInput) { in.FirstDay, in.LastDay = "2027-03-01", "2027-05-15" })}
		}, http.StatusUnprocessableEntity, "A trip is at most 61 days."},
		{"add a trip that overlaps another", func(t *testing.T, w *world) ask {
			w.trip(t, away(w.fiID, "2027-03-01", "2027-03-05"), http.StatusCreated)
			return ask{w.parent, http.MethodPost, tripsPath, validTrip(w, func(in *wire.ChoreTripInput) { in.FirstDay, in.LastDay = "2027-03-04", "2027-03-08" })}
		}, http.StatusConflict, "They already have a trip in those days."},
		{"list trips from a date that is not a date", func(t *testing.T, w *world) ask {
			return ask{w.parent, http.MethodGet, tripsPath + "?from=soon", nil}
		}, http.StatusUnprocessableEntity, ""},
		{"a kid changes a trip", func(t *testing.T, w *world) ask {
			trip := w.trip(t, away(w.fiID, "2027-03-01", "2027-03-02"), http.StatusCreated)
			return ask{w.fi, http.MethodPut, tripsPath + "/" + id(trip.ID), validTrip(w, func(*wire.ChoreTripInput) {})}
		}, http.StatusForbidden, ""},
		{"a kid removes a trip", func(t *testing.T, w *world) ask {
			trip := w.trip(t, away(w.fiID, "2027-03-01", "2027-03-02"), http.StatusCreated)
			return ask{w.fi, http.MethodDelete, tripsPath + "/" + id(trip.ID), nil}
		}, http.StatusForbidden, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			a := tt.ask(t, w)
			before := w.balance(t)
			got := apitest.WantProblem(t, apitest.Do(t, a.client, a.method, a.path, a.body), tt.status)
			if tt.sentence != "" && got != tt.sentence {
				t.Fatalf("sentence %q, want %q", got, tt.sentence)
			}
			if w.balance(t) != before {
				t.Fatalf("a refusal earns nothing: %d, was %d", w.balance(t), before)
			}
		})
	}
}

func validJob(w *world) wire.ChoreJobInput {
	return wire.ChoreJobInput{Title: "Feed the dogs", Cadence: "daily", PersonID: &w.fiID, Stars: 1, DayPart: "morning"}
}

func validTrip(w *world, change func(*wire.ChoreTripInput)) wire.ChoreTripInput {
	in := away(w.fiID, "2027-03-01", "2027-03-02")
	in.Jobs = []wire.ChoreTripJob{}
	change(&in)
	return in
}
