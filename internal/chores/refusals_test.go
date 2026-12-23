package chores_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Every route that names a job, a trip or a day says no in the same way each
// time: this table holds the refusals no other test already drives.
func TestChoresRoutesRefuse(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	job := w.owned(t, w.fiID, "daily", 1)
	trip := w.trip(t, away(w.fiID, "2027-03-01", "2027-03-02"), http.StatusCreated)
	gone := int64(99999)
	weekday := 3
	validJob := wire.ChoreJobInput{Title: "Feed the dogs", Cadence: "daily", PersonID: &w.fiID, Stars: 1, DayPart: "morning"}
	withJob := func(change func(*wire.ChoreJobInput)) wire.ChoreJobInput {
		in := validJob
		change(&in)
		return in
	}
	validTrip := func(change func(*wire.ChoreTripInput)) wire.ChoreTripInput {
		in := away(w.fiID, "2027-03-01", "2027-03-02")
		in.Jobs = []wire.ChoreTripJob{}
		change(&in)
		return in
	}
	id := func(n int64) string { return strconv.FormatInt(n, 10) }
	tests := []struct {
		name   string
		client *apitest.Client
		method string
		path   string
		body   any
		status int
	}{
		{"tick a job that is not there", w.parent, http.MethodPut, donePath(gone, ""), nil, http.StatusNotFound},
		{"untick a job that is not there", w.parent, http.MethodDelete, donePath(gone, ""), nil, http.StatusNotFound},
		{"tick with a date that is not a date", w.parent, http.MethodPut, donePath(job, "soon"), nil, http.StatusUnprocessableEntity},
		{"untick with a date that is not a date", w.parent, http.MethodDelete, donePath(job, "soon"), nil, http.StatusUnprocessableEntity},
		{"untick a day ahead", w.parent, http.MethodDelete, donePath(job, "2026-12-20"), nil, http.StatusUnprocessableEntity},
		{"the board for a date that is not a date", w.parent, http.MethodGet, "/api/v1/chores?date=soon", nil, http.StatusUnprocessableEntity},
		{"change a job with a day on a daily job", w.parent, http.MethodPut, jobsPath + "/" + id(job), withJob(func(in *wire.ChoreJobInput) { in.DueWeekday = &weekday }), http.StatusUnprocessableEntity},
		{"change a job to someone who is not there", w.parent, http.MethodPut, jobsPath + "/" + id(job), withJob(func(in *wire.ChoreJobInput) { in.PersonID = &gone }), http.StatusConflict},
		{"remove a job that is not there", w.parent, http.MethodDelete, jobsPath + "/" + id(gone), nil, http.StatusNotFound},
		{"change a trip that is not there", w.parent, http.MethodPut, tripsPath + "/" + id(gone), validTrip(func(*wire.ChoreTripInput) {}), http.StatusNotFound},
		{"remove a trip that is not there", w.parent, http.MethodDelete, tripsPath + "/" + id(gone), nil, http.StatusNotFound},
		{"change a trip so the last day is first", w.parent, http.MethodPut, tripsPath + "/" + id(trip.ID), validTrip(func(in *wire.ChoreTripInput) { in.FirstDay, in.LastDay = "2027-03-05", "2027-03-01" }), http.StatusUnprocessableEntity},
		{"change a trip to someone who is not there", w.parent, http.MethodPut, tripsPath + "/" + id(trip.ID), validTrip(func(in *wire.ChoreTripInput) { in.PersonID = &gone }), http.StatusConflict},
		{"list trips from a date that is not a date", w.parent, http.MethodGet, tripsPath + "?from=soon", nil, http.StatusUnprocessableEntity},
		{"a kid changes a trip", w.fi, http.MethodPut, tripsPath + "/" + id(trip.ID), validTrip(func(*wire.ChoreTripInput) {}), http.StatusForbidden},
		{"a kid removes a trip", w.fi, http.MethodDelete, tripsPath + "/" + id(trip.ID), nil, http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, tt.client, tt.method, tt.path, tt.body), tt.status)
		})
	}
	if w.balance(t) != 0 {
		t.Fatalf("a refusal earns nothing: %d", w.balance(t))
	}
}
