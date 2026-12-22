package chores_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const planPath = "/api/v1/chores/plan"

func (w *world) plan(t *testing.T, query string) wire.ChorePlan {
	t.Helper()
	resp := apitest.Do(t, w.parent, http.MethodGet, planPath+query, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.ChorePlan](t, resp)
}

// dutyOn finds a job's duty on a date of the plan.
func dutyOn(t *testing.T, p wire.ChorePlan, date string, job int64) (wire.ChoreDuty, bool) {
	t.Helper()
	for _, d := range p.Days {
		if d.Date != date {
			continue
		}
		for _, duty := range d.Duties {
			if duty.JobID == job {
				return duty, true
			}
		}
		return wire.ChoreDuty{}, false
	}
	t.Fatalf("no day %s in the plan", date)
	return wire.ChoreDuty{}, false
}

func is(p *int64, want int64) bool { return p != nil && *p == want }

func TestThePlanSaysWhichDayEachJobFallsOn(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	daily := w.owned(t, w.fiID, "daily", 1)
	weekly := w.job(t, wire.ChoreJobInput{Title: "Vacuum", Cadence: "weekly", PersonID: &w.fiID, Stars: 3})
	thursday := 4
	dueThu := w.job(t, wire.ChoreJobInput{Title: "Bins", Cadence: "weekly", PersonID: &w.fiID, Stars: 2, DueWeekday: &thursday})
	monthly := w.owned(t, w.fiID, "monthly", 5)
	tenth := "2026-12-16"
	once := w.job(t, wire.ChoreJobInput{Title: "Garage", Cadence: "once", Stars: 4, DueOn: &tenth})
	p := w.plan(t, "?from=2026-12-14&to=2026-12-31")

	tests := []struct {
		name string
		job  int64
		date string
		want bool
	}{
		{"a daily job on a Monday", daily, "2026-12-14", true},
		{"a daily job on a Sunday", daily, "2026-12-20", true},
		{"a weekly job with no day, on a Sunday", weekly, "2026-12-20", true},
		{"a weekly job with no day, on a Monday", weekly, "2026-12-14", false},
		{"a weekly job due Thursday", dueThu, "2026-12-17", true},
		{"a weekly job due Thursday, on Friday", dueThu, "2026-12-18", false},
		{"a monthly job on the last day", monthly, "2026-12-31", true},
		{"a monthly job mid month", monthly, "2026-12-15", false},
		{"a one-off on its day", once, "2026-12-16", true},
		{"a one-off the day after", once, "2026-12-17", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			duty, got := dutyOn(t, p, tt.date, tt.job)
			if got != tt.want {
				t.Fatalf("falls on %s = %v, want %v", tt.date, got, tt.want)
			}
			if got && (duty.IsExcused || duty.IsDone) {
				t.Fatalf("duty = %+v", duty)
			}
		})
	}
	if len(p.Days) != 18 {
		t.Fatalf("%d days", len(p.Days))
	}
	if duty, _ := dutyOn(t, p, "2026-12-16", once); duty.OwnerID != nil || duty.PersonID != nil || duty.Title != "Garage" || duty.Stars != 4 {
		t.Fatalf("a grab = %+v", duty)
	}
}

func TestThePlanFollowsTrips(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		trip  func(w *world, jobs [2]int64) wire.ChoreTripInput
		check func(t *testing.T, w *world, p wire.ChorePlan, tripID int64, jobs [2]int64)
	}{
		{
			"a trip across a Monday excuses and hands over",
			func(w *world, j [2]int64) wire.ChoreTripInput {
				return away(w.fiID, "2026-12-13", "2026-12-15", excuse(j[0]), handTo(j[1], w.wrenID))
			},
			func(t *testing.T, w *world, p wire.ChorePlan, trip int64, j [2]int64) {
				for _, date := range []string{"2026-12-13", "2026-12-14", "2026-12-15"} {
					if d, _ := dutyOn(t, p, date, j[0]); !d.IsExcused || d.PersonID != nil || !is(d.TripID, trip) || !is(d.OwnerID, w.fiID) {
						t.Fatalf("%s excused: %+v", date, d)
					}
					if d, _ := dutyOn(t, p, date, j[1]); d.IsExcused || !is(d.PersonID, w.wrenID) || !is(d.HandedFrom, w.fiID) {
						t.Fatalf("%s handed: %+v", date, d)
					}
				}
				if d, _ := dutyOn(t, p, "2026-12-16", j[0]); d.IsExcused || !is(d.PersonID, w.fiID) || d.TripID != nil || d.HandedFrom != nil {
					t.Fatalf("back home: %+v", d)
				}
				if got := p.Days[1].Away; p.Days[1].Date != "2026-12-14" || len(got) != 1 || got[0].TripID != trip || !is(got[0].PersonID, w.fiID) {
					t.Fatalf("away on Monday: %+v", got)
				}
				if got := p.Days[3].Away; p.Days[3].Date != "2026-12-16" || len(got) != 0 {
					t.Fatalf("away on Wednesday: %+v", got)
				}
			},
		},
		{
			"a family trip excuses every job, grabs too",
			func(*world, [2]int64) wire.ChoreTripInput {
				return wire.ChoreTripInput{FirstDay: "2026-12-15", LastDay: "2026-12-16", Jobs: []wire.ChoreTripJob{}}
			},
			func(t *testing.T, w *world, p wire.ChorePlan, trip int64, j [2]int64) {
				if got := p.Days[2].Away; p.Days[2].Date != "2026-12-15" || len(got) != 1 || got[0].PersonID != nil || got[0].TripID != trip {
					t.Fatalf("away: %+v", got)
				}
				for _, id := range []int64{j[0], j[1]} {
					if d, _ := dutyOn(t, p, "2026-12-15", id); !d.IsExcused || d.PersonID != nil || !is(d.TripID, trip) {
						t.Fatalf("job %d: %+v", id, d)
					}
				}
				if d, _ := dutyOn(t, p, "2026-12-14", j[0]); d.IsExcused {
					t.Fatalf("before the trip: %+v", d)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			jobs := [2]int64{w.owned(t, w.fiID, "daily", 1), w.owned(t, w.fiID, "daily", 2)}
			trip := w.trip(t, tt.trip(w, jobs), http.StatusCreated)
			tt.check(t, w, w.plan(t, "?from=2026-12-13&to=2026-12-20"), trip.ID, jobs)
		})
	}
}

func TestThePlanSaysWhatIsDoneAndWhoGrabbed(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	mine := w.owned(t, w.fiID, "daily", 1)
	grab := w.grab(t, "daily", 2)
	weekly := w.owned(t, w.wrenID, "weekly", 3)
	tick(t, w.fi, mine, "", nil, http.StatusOK)
	tick(t, w.wren, grab, "", nil, http.StatusOK)
	tick(t, w.wren, weekly, "", nil, http.StatusOK)
	p := w.plan(t, "")

	if len(p.Days) != 7 || p.Days[0].Date != "2026-12-14" || p.Days[6].Date != "2026-12-20" {
		t.Fatalf("the default is this week: %+v", p.Days)
	}
	if d, _ := dutyOn(t, p, "2026-12-14", mine); !d.IsDone {
		t.Fatalf("done: %+v", d)
	}
	if d, _ := dutyOn(t, p, "2026-12-15", mine); d.IsDone {
		t.Fatalf("tomorrow is not: %+v", d)
	}
	if d, _ := dutyOn(t, p, "2026-12-14", grab); !d.IsDone || d.OwnerID != nil || !is(d.PersonID, w.wrenID) {
		t.Fatalf("a grab Wren did: %+v", d)
	}
	if d, _ := dutyOn(t, p, "2026-12-15", grab); d.IsDone || d.PersonID != nil {
		t.Fatalf("a grab nobody did: %+v", d)
	}
	if d, _ := dutyOn(t, p, "2026-12-20", weekly); !d.IsDone {
		t.Fatalf("the week's job is done on its day: %+v", d)
	}
}

func TestThePlanIsBounded(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tests := []struct {
		name  string
		query string
		days  int
		want  int
	}{
		{"62 days", "?from=2026-12-01&to=2027-01-31", 62, http.StatusOK},
		{"63 days", "?from=2026-12-01&to=2027-02-01", 0, http.StatusUnprocessableEntity},
		{"one day", "?from=2026-12-01&to=2026-12-01", 1, http.StatusOK},
		{"backwards", "?from=2026-12-02&to=2026-12-01", 0, http.StatusUnprocessableEntity},
		{"a week from a day", "?from=2026-12-02", 7, http.StatusOK},
		{"not a day", "?from=soon", 0, http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, w.parent, http.MethodGet, planPath+tt.query, nil)
			apitest.WantStatus(t, resp, tt.want)
			if tt.want == http.StatusOK {
				if got := len(apitest.Decode[wire.ChorePlan](t, resp).Days); got != tt.days {
					t.Fatalf("%d days, want %d", got, tt.days)
				}
			}
		})
	}
}

func TestOnlyAParentReadsThePlan(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tests := []struct {
		name   string
		client *apitest.Client
		want   int
	}{
		{"the bare wall", w.env.AsDevice(t), http.StatusForbidden},
		{"a kid", w.fi, http.StatusForbidden},
		{"a parent", w.parent, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, tt.client, http.MethodGet, planPath, nil), tt.want)
		})
	}
	if got := w.published(); len(got) != 0 {
		t.Fatalf("a read told %v", got)
	}
}
