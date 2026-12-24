package chores_test

import (
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const weekPath = "/api/v1/chores/trips/week"

func (w *world) tripWeek(t *testing.T, c *apitest.Client, query string) wire.ChoreTripWeek {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, weekPath+query, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.ChoreTripWeek](t, resp)
}

// weekJob finds one job on one day of a week.
func weekJob(t *testing.T, wk wire.ChoreTripWeek, day string, job int64) (wire.ChoreWeekJob, bool) {
	t.Helper()
	for _, d := range wk.Days {
		if d.Day != day {
			continue
		}
		for _, j := range d.Jobs {
			if j.JobID == job {
				return j, true
			}
		}
		return wire.ChoreWeekJob{}, false
	}
	t.Fatalf("no day %s in the week", day)
	return wire.ChoreWeekJob{}, false
}

func is64(p *int64, want int64) bool { return p != nil && *p == want }

// theWeek is the family's week of 14 to 20 December: Fi is away Tuesday and
// Wednesday, the dogs go to Wren and the vacuum is excused.
type theWeek struct {
	*world
	dogs, vacuum, bins, grab int64
}

func newTheWeek(t *testing.T) theWeek {
	t.Helper()
	w := newWorld(t)
	thursday, wednesday := 4, 3
	dueOn := "2026-12-17"
	k := theWeek{world: w}
	k.dogs = w.owned(t, w.fiID, "daily", 1)
	k.vacuum = w.job(t, wire.ChoreJobInput{Title: "Vacuum", Cadence: "weekly", PersonID: &w.fiID, Stars: 3, DayPart: "anytime", DueWeekday: &wednesday})
	k.bins = w.job(t, wire.ChoreJobInput{Title: "Bins", Cadence: "weekly", PersonID: &w.wrenID, Stars: 2, DayPart: "anytime", DueWeekday: &thursday})
	k.grab = w.job(t, wire.ChoreJobInput{Title: "Garage", Cadence: "once", Stars: 4, DayPart: "anytime", DueOn: &dueOn})
	w.trip(t, away(w.fiID, "2026-12-15", "2026-12-16", handTo(k.dogs, w.wrenID), excuse(k.vacuum)), http.StatusCreated)
	return k
}

func TestTheTravelWeekSaysWhoDoesWhatAfterTrips(t *testing.T) {
	t.Parallel()
	k := newTheWeek(t)
	wk := k.tripWeek(t, k.parent, "?from=2026-12-14")
	if wk.WeekStart != "2026-12-14" || len(wk.Days) != 7 || wk.Days[0].Day != "2026-12-14" || wk.Days[6].Day != "2026-12-20" {
		t.Fatalf("week = %s with %d days", wk.WeekStart, len(wk.Days))
	}
	tests := []struct {
		name     string
		day      string
		job      int64
		on       bool
		doer     int64 // 0: none
		excused  bool
		handed   bool
		ownerOf  int64
		hasOwner bool
	}{
		{"the dogs on a day Fi is home", "2026-12-14", k.dogs, true, k.fiID, false, false, k.fiID, true},
		{"the dogs handed to Wren on Tuesday", "2026-12-15", k.dogs, true, k.wrenID, false, true, k.fiID, true},
		{"the dogs handed to Wren on Wednesday", "2026-12-16", k.dogs, true, k.wrenID, false, true, k.fiID, true},
		{"the dogs back with Fi on Thursday", "2026-12-17", k.dogs, true, k.fiID, false, false, k.fiID, true},
		{"the vacuum excused on its day", "2026-12-16", k.vacuum, true, 0, true, false, k.fiID, true},
		{"the vacuum is not on Tuesday", "2026-12-15", k.vacuum, false, 0, false, false, 0, false},
		{"the bins on Thursday", "2026-12-17", k.bins, true, k.wrenID, false, false, k.wrenID, true},
		{"the garage, up for grabs, has no owner and no doer", "2026-12-17", k.grab, true, 0, false, false, 0, false},
		{"the garage is on no other day", "2026-12-18", k.grab, false, 0, false, false, 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, on := weekJob(t, wk, tc.day, tc.job)
			if on != tc.on {
				t.Fatalf("on the day = %v, want %v", on, tc.on)
			}
			if !on {
				return
			}
			if (tc.doer == 0) != (got.DoerID == nil) || tc.doer != 0 && !is64(got.DoerID, tc.doer) {
				t.Fatalf("doerId = %v, want %d", got.DoerID, tc.doer)
			}
			if got.IsExcused != tc.excused || got.IsHandedOver != tc.handed {
				t.Fatalf("excused %v, handed over %v", got.IsExcused, got.IsHandedOver)
			}
			if tc.hasOwner != (got.OwnerID != nil) || tc.hasOwner && !is64(got.OwnerID, tc.ownerOf) {
				t.Fatalf("ownerId = %v, want %d", got.OwnerID, tc.ownerOf)
			}
		})
	}
	if away := wk.Days[1].Away; !slices.Equal(away, []int64{k.fiID}) {
		t.Fatalf("away on Tuesday = %v, want Fi", away)
	}
	if away := wk.Days[0].Away; len(away) != 0 {
		t.Fatalf("away on Monday = %v", away)
	}
	if len(wk.Extra) != 1 || wk.Extra[0].PersonID != k.wrenID || wk.Extra[0].Jobs != 2 || wk.Extra[0].Stars != 2 {
		t.Fatalf("extra = %+v, want Wren with 2 jobs and 2 stars", wk.Extra)
	}
}

// theWeekAgrees holds the Travel week and the day's own chores to one answer, both
// ways. For every day: each job the week gives a doer is on that person's list,
// each excused job is on nobody's, and each to-do of a job that falls on the
// day is in the week with the same person.
func theWeekAgrees(t *testing.T, k *world, from string) {
	t.Helper()
	wk := k.tripWeek(t, k.parent, "?from="+from)
	for _, d := range wk.Days {
		onTheDay := map[int64]int64{}
		for _, td := range k.todos(t, k.parent, d.Day) {
			id, err := strconv.ParseInt(td.ID, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			onTheDay[id] = td.PersonID
		}
		falls := map[int64]wire.ChoreWeekJob{}
		for _, j := range d.Jobs {
			falls[j.JobID] = j
			who, listed := onTheDay[j.JobID]
			switch {
			case j.IsExcused && listed:
				t.Errorf("%s: job %d is excused in the week but on %d's list", d.Day, j.JobID, who)
			case !j.IsExcused && j.DoerID != nil && (!listed || who != *j.DoerID):
				t.Errorf("%s: job %d is %d's in the week, %d's on the day (listed %v)", d.Day, j.JobID, *j.DoerID, who, listed)
			}
		}
		for id, who := range onTheDay {
			j, falls := falls[id]
			if !falls {
				continue // a weekly job on a day that is not its due day
			}
			if j.IsExcused || j.DoerID == nil || *j.DoerID != who {
				t.Errorf("%s: job %d is on %d's list but the week says %+v", d.Day, id, who, j)
			}
		}
	}
}

// The week and the day's own chores are one answer, across a hand-over, an
// excuse, a family trip and a trip across a Monday.
func TestTheTravelWeekAgreesWithTheDaysChores(t *testing.T) {
	t.Parallel()
	k := newTheWeek(t)
	k.trip(t, away(k.wrenID, "2026-12-20", "2026-12-22", handTo(k.bins, k.fiID)), http.StatusCreated)
	k.trip(t, wire.ChoreTripInput{FirstDay: "2026-12-19", LastDay: "2026-12-19"}, http.StatusCreated)
	for _, from := range []string{"2026-12-14", "2026-12-21"} {
		theWeekAgrees(t, k.world, from)
	}
}

// A job handed to a stand-in who has left the family is excused: in the week,
// on the day's list and when ticked, for the same reason.
func TestAnInactiveStandInIsExcusedInTheWeekTheListAndTheTick(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	dogs := w.owned(t, w.fiID, "daily", 1)
	// The trip covers today, so the tick is for a day that has begun.
	w.trip(t, away(w.fiID, "2026-12-14", "2026-12-15", handTo(dogs, w.wrenID)), http.StatusCreated)
	before := w.tripWeek(t, w.parent, "?from=2026-12-14")
	if j, _ := weekJob(t, before, "2026-12-14", dogs); !is64(j.DoerID, w.wrenID) || !j.IsHandedOver {
		t.Fatalf("with Wren here the dogs are %+v, want handed to Wren", j)
	}
	w.deactivate(t, w.wrenID)
	theWeekAgrees(t, w, "2026-12-14")
	j, on := weekJob(t, w.tripWeek(t, w.parent, "?from=2026-12-14"), "2026-12-14", dogs)
	if !on || !j.IsExcused || j.DoerID != nil || j.IsHandedOver {
		t.Fatalf("the dogs today = %+v, want excused", j)
	}
	for _, td := range w.todos(t, w.parent, "2026-12-14") {
		if td.ID == strconv.FormatInt(dogs, 10) {
			t.Fatalf("an excused job is on %d's list", td.PersonID)
		}
	}
	resp := apitest.Do(t, w.parent, http.MethodPut, donePath(dogs, "2026-12-14"), nil)
	if msg := apitest.WantProblem(t, resp, http.StatusConflict); msg != "That job is excused that day." {
		t.Fatalf("sentence = %q", msg)
	}
	if n := len(w.allTicks(t)); n != 0 {
		t.Fatalf("%d ticks written for an excused job", n)
	}
}

func TestTheTravelWeekSnapsToItsMonday(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tests := []struct{ name, query, want string }{
		{"a Monday", "?from=2026-12-14", "2026-12-14"},
		{"a Wednesday", "?from=2026-12-16", "2026-12-14"},
		{"a Sunday", "?from=2026-12-20", "2026-12-14"},
		{"the next Monday", "?from=2026-12-21", "2026-12-21"},
		{"left out is this week", "", "2026-12-14"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := w.tripWeek(t, w.parent, tc.query).WeekStart; got != tc.want {
				t.Fatalf("weekStart = %s, want %s", got, tc.want)
			}
		})
	}
	resp := apitest.Do(t, w.parent, http.MethodGet, weekPath+"?from=soon", nil)
	apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
}

// Nobody who has left the family is named: a job of theirs is left out, a job
// handed to them is excused, and they are not among those away.
func TestTheTravelWeekNeverNamesAnInactivePerson(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		leave func(k theWeek) int64
		check func(t *testing.T, k theWeek, wk wire.ChoreTripWeek)
	}{
		{"a stand-in who left", func(k theWeek) int64 { return k.wrenID }, func(t *testing.T, k theWeek, wk wire.ChoreTripWeek) {
			j, on := weekJob(t, wk, "2026-12-15", k.dogs)
			if !on || !j.IsExcused || j.DoerID != nil || j.IsHandedOver {
				t.Fatalf("the dogs on Tuesday = %+v, want excused", j)
			}
			if len(wk.Extra) != 0 {
				t.Fatalf("extra = %+v", wk.Extra)
			}
		}},
		{"an owner who left", func(k theWeek) int64 { return k.fiID }, func(t *testing.T, k theWeek, wk wire.ChoreTripWeek) {
			if _, on := weekJob(t, wk, "2026-12-14", k.dogs); on {
				t.Fatal("a job of a person who left is in the week")
			}
			if len(wk.Days[1].Away) != 0 {
				t.Fatalf("away = %v", wk.Days[1].Away)
			}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			k := newTheWeek(t)
			k.deactivate(t, tc.leave(k))
			tc.check(t, k, k.tripWeek(t, k.parent, "?from=2026-12-14"))
		})
	}
}

// Only a parent reads the week.
func TestOnlyAParentReadsTheTravelWeek(t *testing.T) {
	t.Parallel()
	const needed = "parent_needed"
	tests := []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
		status int
		// kind is the refusal's problem type: a person or a screen is told a
		// parent is needed, a token is told no.
		kind string
	}{
		{"a parent", func(w *world, _ *testing.T) *apitest.Client { return w.parent }, http.StatusOK, ""},
		{"Fi", func(w *world, _ *testing.T) *apitest.Client { return w.fi }, http.StatusForbidden, needed},
		{"Wren", func(w *world, _ *testing.T) *apitest.Client { return w.wren }, http.StatusForbidden, needed},
		{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.env.AsDevice(t) }, http.StatusForbidden, needed},
		{"a kid-locked wall", func(w *world, t *testing.T) *apitest.Client { return w.lockedWith(t, 0) }, http.StatusForbidden, needed},
		{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }, http.StatusForbidden, ""},
		{"a write token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "write") }, http.StatusForbidden, ""},
		{"an admin token is a parent's", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "admin") }, http.StatusOK, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			w.owned(t, w.fiID, "daily", 1)
			resp := apitest.Do(t, tc.client(w, t), http.MethodGet, weekPath, nil)
			apitest.WantStatus(t, resp, tc.status)
			if tc.status == http.StatusOK {
				return
			}
			p := apitest.Decode[apitest.Problem](t, resp)
			if p.Type != tc.kind || p.Detail != "This needs a parent." {
				t.Fatalf("refused as %q %q, want %q %q", p.Type, p.Detail, tc.kind, "This needs a parent.")
			}
		})
	}
}

// What a new weekly job is worth is sent to every reader of the board, and is
// always the weekly star rule.
func TestTheBoardSendsTheDefaultStars(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	readers := map[string]*apitest.Client{
		"a parent": w.parent, "a kid": w.fi, "the bare wall": w.env.AsDevice(t), "a read token": w.env.AsService(t, "read"),
	}
	rules := func() int {
		resp := apitest.Do(t, w.parent, http.MethodGet, "/api/v1/stars/rules", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.StarRules](t, resp).StarsPerWeeklyJob
	}
	for _, want := range []int{1, 4, 10} {
		current := apitest.Decode[wire.StarRules](t, apitest.Do(t, w.parent, http.MethodGet, "/api/v1/stars/rules", nil))
		current.StarsPerWeeklyJob = want
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/stars/rules", current), http.StatusOK)
		if got := rules(); got != want {
			t.Fatalf("the rule is %d, want %d", got, want)
		}
		for name, c := range readers {
			if got := w.board(t, c, "").DefaultStars; got != want {
				t.Errorf("%s reads defaultStars %d, the rule says %d", name, got, want)
			}
		}
	}
}
