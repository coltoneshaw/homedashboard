package today_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// recorded is the stand-in for Calendar: it answers what it was given, for
// any range, and notes who asked and for which days.
type recorded struct {
	events   []home.Event
	from, to []dates.Date
	viewers  []auth.Principal
}

func (r *recorded) Events(_ context.Context, from, to dates.Date, viewer auth.Principal) ([]home.Event, error) {
	r.from, r.to, r.viewers = append(r.from, from), append(r.to, to), append(r.viewers, viewer)
	return r.events, nil
}

// world is a server whose household lives in Chicago, whose calendar is the
// stand-in, and whose clock stands at noon on a known day.
type world struct {
	*apitest.Env
	cal    *recorded
	loc    *time.Location
	today  dates.Date
	people []store.Person
}

func newWorld(t *testing.T, zone string) *world {
	t.Helper()
	env := moduletest.New(t)
	st, err := env.DB.SettingsGet(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.DB.SettingsUpdate(t.Context(), store.SettingsParams{
		Timezone: zone, ResetWeekday: st.ResetWeekday, DinnerTime: st.DinnerTime, IdleSeconds: st.IdleSeconds,
	}); err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	cal := &recorded{}
	env.Src.Events = cal
	now := env.Clock.Now().In(loc)
	return &world{Env: env, cal: cal, loc: loc, today: dates.Of(now), people: env.People(t)}
}

func (w *world) at(offset, hour, minute int) time.Time {
	return w.today.AddDays(offset).At(w.loc, hour, minute)
}

func (w *world) id(i int) int64 { return w.people[i].ID }

func (w *world) event(title string, start time.Time, who ...int) home.Event {
	e := home.Event{ID: title, Title: title, Start: start, End: start.Add(time.Hour), Kind: "event", Display: "normal"}
	for _, i := range who {
		e.PersonIDs = append(e.PersonIDs, w.id(i))
	}
	e.Family = len(who) == 0
	return e
}

func (w *world) leave(t *testing.T) []wire.LeaveTime {
	t.Helper()
	resp := apitest.Do(t, w.AsDevice(t), http.MethodGet, "/api/v1/today/leave-times", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.LeaveTimes](t, resp).LeaveTimes
}

func (w *world) tomorrow(t *testing.T) wire.TomorrowPlan {
	t.Helper()
	resp := apitest.Do(t, w.AsDevice(t), http.MethodGet, "/api/v1/today/tomorrow", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.TomorrowPlan](t, resp)
}

func TestLeaveTimeIsTheFirstEventBeforeTen(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "America/Chicago")
	w.cal.events = []home.Event{
		w.event("Stand-up", w.at(0, 9, 0), 0),
		w.event("School run", w.at(0, 8, 15), 0, 1),
		w.event("Haley later", w.at(0, 7, 0), 1), // earlier than School run for Haley
		w.event("Lunch", w.at(0, 12, 0), 2),
	}
	got := w.leave(t)
	if len(got) != 2 {
		t.Fatalf("leave times: %+v", got)
	}
	// Sorted by start: Haley 07:00, then Colton 08:15.
	if got[0].PersonID != w.id(1) || got[0].Title != "Haley later" || !got[0].Start.Equal(w.at(0, 7, 0)) {
		t.Fatalf("first: %+v", got[0])
	}
	if got[1].PersonID != w.id(0) || got[1].Title != "School run" || !got[1].Start.Equal(w.at(0, 8, 15)) {
		t.Fatalf("second (the first event of Colton's, not the later stand-up): %+v", got[1])
	}
}

func TestTenOClockIsNotEarlyEnough(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "America/Chicago")
	w.cal.events = []home.Event{
		w.event("Exactly ten", w.at(0, 10, 0), 0),
		w.event("One minute early", w.at(0, 9, 59), 1),
	}
	got := w.leave(t)
	if len(got) != 1 || got[0].PersonID != w.id(1) || got[0].Title != "One minute early" {
		t.Fatalf("only 09:59 counts: %+v", got)
	}
}

func TestTheHouseholdsZoneDecidesBeforeTen(t *testing.T) {
	t.Parallel()
	// 15:30 UTC is 09:30 in Chicago in winter but 16:30 in Berlin.
	for _, tc := range []struct {
		zone string
		want int
	}{{"America/Chicago", 1}, {"Europe/Berlin", 0}} {
		w := newWorld(t, tc.zone)
		utc := w.at(0, 9, 30).UTC()
		if tc.zone == "Europe/Berlin" {
			utc = w.at(0, 10, 30).UTC()
		}
		e := w.event("Early", utc, 0)
		e.Start = utc // as the calendar might hand it: in UTC
		w.cal.events = []home.Event{e}
		if got := w.leave(t); len(got) != tc.want {
			t.Fatalf("%s: %+v", tc.zone, got)
		}
	}
}

func TestAllDayAndOtherDaysAndDatesAreNotLeaveTimes(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "America/Chicago")
	allDay := w.event("Conference", w.at(0, 0, 0), 0)
	allDay.AllDay = true
	trip := w.event("Trip", w.at(0, 6, 0), 0)
	trip.Kind = "travel"
	w.cal.events = []home.Event{
		allDay, trip,
		w.event("Last night", w.at(-1, 8, 0), 0),
		w.event("Tomorrow", w.at(1, 8, 0), 0),
	}
	if got := w.leave(t); len(got) != 0 {
		t.Fatalf("expected none: %+v", got)
	}
}

func TestAnEventOnEveryonesCalendarGivesEveryoneALeaveTime(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "America/Chicago")
	w.cal.events = []home.Event{w.event("Church", w.at(0, 8, 30))}
	if got := w.leave(t); len(got) != len(w.people) {
		t.Fatalf("expected one each for %d people: %+v", len(w.people), got)
	}
}

func TestACalendarEventHiddenOrMaskedStaysThatWay(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "America/Chicago")
	health := w.event("Appointment", w.at(0, 8, 0), 1)
	health.Health = true
	busy := w.event("Busy", w.at(0, 9, 0), 0)
	busy.Masked = true
	// What Calendar hides from the wall is not in its answer; Today has no
	// way to ask for it.
	w.cal.events = []home.Event{health, busy}
	got := w.leave(t)
	if len(got) != 2 || got[0].Title != "Appointment" || got[1].Title != "Busy" {
		t.Fatalf("titles: %+v", got)
	}
	plan := w.tomorrow(t)
	if len(plan.Items) != 0 {
		t.Fatalf("today's events are not tomorrow's plan: %+v", plan)
	}
	for _, v := range w.cal.viewers {
		if v.Parent() {
			t.Fatalf("Calendar was asked as a parent: %+v", v)
		}
	}
}

func TestTomorrowsPlanIsInOrderAndAtMostSix(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "America/Chicago")
	allDay := w.event("Conference", w.at(1, 0, 0), 0)
	allDay.AllDay = true
	w.cal.events = []home.Event{
		w.event("Dinner out", w.at(1, 18, 0)),
		w.event("Dentist", w.at(1, 9, 0), 0),
		w.event("Swim", w.at(1, 16, 0), 2, 3),
		w.event("Piano", w.at(1, 17, 0), 3),
		w.event("Lunch", w.at(1, 12, 0), 1),
		w.event("Call", w.at(1, 14, 0), 0),
		allDay,
		w.event("Today's", w.at(0, 9, 0), 0),
	}
	plan := w.tomorrow(t)
	if plan.Date != w.today.AddDays(1).String() {
		t.Fatalf("date %q", plan.Date)
	}
	want := []string{"Conference", "Dentist", "Lunch", "Call", "Swim", "Piano"}
	if len(plan.Items) != len(want) || plan.More != 1 {
		t.Fatalf("plan: %+v", plan)
	}
	for i, title := range want {
		if plan.Items[i].Title != title {
			t.Fatalf("item %d is %q, want %q (%+v)", i, plan.Items[i].Title, title, plan.Items)
		}
	}
	if !plan.Items[0].IsAllDay || plan.Items[1].IsAllDay {
		t.Fatalf("all day flags: %+v", plan.Items[:2])
	}
	if got := plan.Items[4].PersonIDs; len(got) != 2 || got[0] != w.id(2) || got[1] != w.id(3) {
		t.Fatalf("people on Swim: %v", got)
	}
	d := w.today.AddDays(1)
	if n := len(w.cal.from); n == 0 || w.cal.from[n-1] != d || w.cal.to[n-1] != d {
		t.Fatalf("asked Calendar for %v to %v", w.cal.from, w.cal.to)
	}
}

func TestTodayNeedsAWallAndCalendar(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "America/Chicago")
	for _, path := range []string{"/api/v1/today/leave-times", "/api/v1/today/tomorrow"} {
		resp := apitest.Do(t, w.Anonymous(), http.MethodGet, path, nil)
		apitest.WantStatus(t, resp, http.StatusUnauthorized)
	}
}
