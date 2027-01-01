package projects_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func eventsOn(t *testing.T, w *world, who, from, to string) []wire.CalendarEvent {
	t.Helper()
	return get[wire.CalendarEventList](t, w.client(who), fmt.Sprintf("/api/v1/calendar/events?from=%s&to=%s", from, to)).Events
}

func projectEvents(events []wire.CalendarEvent) map[string]wire.CalendarEvent {
	out := map[string]wire.CalendarEvent{}
	for _, e := range events {
		if e.Kind == "project" {
			out[e.ID] = e
		}
	}
	return out
}

func eventID(p wire.Project) string { return fmt.Sprintf("project-%d", p.ID) }

func ptr(s string) *string { return &s }

// A going project is one event on its day, to each reader who may see the
// project and to nobody else.
func TestAProjectsDayIsOnTheCalendar(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	everyone := w.make(t, "hosting", "Game night", "2027-02-06", true, w.parentID, w.kidID)
	parents := w.make(t, "trip", "Surprise trip", "2027-02-08", false, w.parentID)
	cases := []struct {
		who  string
		sees []string
	}{
		{"wall", []string{eventID(everyone)}},
		{"kid", []string{eventID(everyone)}},
		{"parent", []string{eventID(everyone), eventID(parents)}},
	}
	for _, c := range cases {
		t.Run(c.who, func(t *testing.T) {
			t.Parallel()
			got := projectEvents(eventsOn(t, w, c.who, "2027-02-01", "2027-02-10"))
			var ids []string
			for id := range got {
				ids = append(ids, id)
			}
			slices.Sort(ids)
			if !slices.Equal(ids, c.sees) {
				t.Fatalf("project events %v, want %v", ids, c.sees)
			}
			e := got[eventID(everyone)]
			if e.Title != "Game night" || !e.IsAllDay || e.IsEditable {
				t.Errorf("event %+v", e)
			}
			if e.TimeLabel != "All day" || e.StartLabel != "All day" {
				t.Errorf("labels %q %q", e.TimeLabel, e.StartLabel)
			}
			// A tap opens the project's board, for each reader who sees it.
			for _, id := range c.sees {
				p := map[string]wire.Project{eventID(everyone): everyone, eventID(parents): parents}[id]
				if got[id].Page != "/boards/"+p.BoardKey {
					t.Errorf("%s: page %q, want its board %q", id, got[id].Page, p.BoardKey)
				}
			}
		})
	}
}

// An over project gives no event; going again brings it back.
func TestAnOverProjectLeavesTheCalendar(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "hosting", "Game night", "2027-02-06", true)
	for _, s := range []struct {
		state string
		shown bool
	}{{"over", false}, {"going", true}} {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, statePath(p.ID), wire.ProjectState{State: s.state}), http.StatusOK)
		for _, who := range []string{"wall", "parent"} {
			_, ok := projectEvents(eventsOn(t, w, who, "2027-02-06", "2027-02-06"))[eventID(p)]
			if ok != s.shown {
				t.Errorf("%s, %s: event shown %v", s.state, who, ok)
			}
		}
	}
}

// A project's hours go in and come back, on the project and on its event,
// and a bad pair is refused with nothing made.
func TestAProjectsHours(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		start, end *string
		status     int
		label      string
	}{
		{"both", ptr("18:30"), ptr("21:00"), http.StatusCreated, "6:30 to 9:00"},
		{"neither", nil, nil, http.StatusCreated, ""},
		{"only a start", ptr("18:30"), nil, http.StatusUnprocessableEntity, ""},
		{"only an end", nil, ptr("21:00"), http.StatusUnprocessableEntity, ""},
		{"end before start", ptr("21:00"), ptr("18:30"), http.StatusUnprocessableEntity, ""},
		{"end at start", ptr("18:30"), ptr("18:30"), http.StatusUnprocessableEntity, ""},
		{"not a time", ptr("6pm"), ptr("21:00"), http.StatusUnprocessableEntity, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", wire.ProjectNew{
				TemplateID: w.templates["hosting"].ID, Name: "Game night", Day: new("2027-02-06"), IsForEveryone: true,
				StartTime: c.start, EndTime: c.end,
			})
			apitest.WantStatus(t, resp, c.status)
			if c.status != http.StatusCreated {
				if n := len(get[wire.Projects](t, w.parent, "/api/v1/projects").Projects); n != 0 {
					t.Errorf("%d projects made", n)
				}
				return
			}
			p := apitest.Decode[wire.Project](t, resp)
			read := get[wire.Projects](t, w.parent, "/api/v1/projects").Projects[0]
			for _, got := range []wire.Project{p, read} {
				if !samePtr(got.StartTime, c.start) || !samePtr(got.EndTime, c.end) {
					t.Errorf("hours %v %v, want %v %v", got.StartTime, got.EndTime, c.start, c.end)
				}
				if (got.TimeLabel != nil) != (c.label != "") || (got.TimeLabel != nil && *got.TimeLabel != c.label) {
					t.Errorf("timeLabel %v, want %q", got.TimeLabel, c.label)
				}
			}
			e := projectEvents(eventsOn(t, w, "wall", "2027-02-06", "2027-02-06"))[eventID(p)]
			if c.start == nil {
				if !e.IsAllDay {
					t.Errorf("event not all day: %+v", e)
				}
				return
			}
			s, err := w.ts.DB.SettingsGet(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			loc := s.Location()
			wantStart := time.Date(2027, 2, 6, 18, 30, 0, 0, loc)
			wantEnd := time.Date(2027, 2, 6, 21, 0, 0, 0, loc)
			if e.IsAllDay || !e.Start.Equal(wantStart) || !e.End.Equal(wantEnd) {
				t.Errorf("event %v to %v (all day %v), want %v to %v", e.Start, e.End, e.IsAllDay, wantStart, wantEnd)
			}
			if e.TimeLabel != c.label || e.StartLabel != "6:30" {
				t.Errorf("event labels %q %q", e.TimeLabel, e.StartLabel)
			}
		})
	}
}

func samePtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func dinnerOn(t *testing.T, w *world, day string) wire.MealPlanDay {
	t.Helper()
	days := get[wire.MealPlan](t, w.parent, fmt.Sprintf("/api/v1/meals/plan?from=%s&to=%s", day, day)).Days
	if len(days) != 1 {
		t.Fatalf("%d plan days", len(days))
	}
	return days[0]
}

// A hosting project may plan its night's dinner, inside its own making: a
// dinner already planned is kept, Meals off or a night Meals cannot plan
// leaves it unmade, and a template with no dinner plans none.
func TestAProjectsDinner(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		template string
		day      string
		wants    bool
		before   string
		mealsOff bool
		dinner   *wire.ProjectDinner
		notMade  []string
		title    string
	}{
		{"planned", "hosting", "2027-02-06", true, "", false, &wire.ProjectDinner{Date: "2027-02-06"}, nil, "Dinner"},
		{"already planned", "hosting", "2027-02-06", true, "Tacos", false, &wire.ProjectDinner{Date: "2027-02-06", WasAlreadyPlanned: true}, nil, "Tacos"},
		{"not asked for", "hosting", "2027-02-06", false, "", false, nil, nil, ""},
		{"Meals off", "hosting", "2027-02-06", true, "", true, nil, []string{"dinner"}, ""},
		{"past what Meals plans", "hosting", "2028-02-06", true, "", false, nil, []string{"dinner"}, ""},
		{"no dinner in the template", "trip", "2027-02-06", true, "", false, nil, nil, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			if c.before != "" {
				apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/meals/plan/"+c.day,
					wire.SetMealPlanDay{Title: ptr(c.before)}), http.StatusOK)
			}
			if c.mealsOff {
				apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/modules/meals", map[string]bool{"isEnabled": false}), http.StatusOK)
			}
			resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", wire.ProjectNew{
				TemplateID: w.templates[c.template].ID, Name: "Game night", Day: new(c.day), IsForEveryone: true, WantsDinner: c.wants,
			})
			apitest.WantStatus(t, resp, http.StatusCreated)
			p := apitest.Decode[wire.Project](t, resp)
			read := get[wire.Projects](t, w.parent, "/api/v1/projects").Projects[0]
			for _, got := range []wire.Project{p, read} {
				if (got.Dinner == nil) != (c.dinner == nil) || (got.Dinner != nil && *got.Dinner != *c.dinner) {
					t.Errorf("dinner %+v, want %+v", got.Dinner, c.dinner)
				}
				if !slices.Equal(got.NotMade, c.notMade) {
					t.Errorf("notMade %v, want %v", got.NotMade, c.notMade)
				}
			}
			if c.mealsOff || c.day > "2027-12-31" {
				return
			}
			if night := dinnerOn(t, w, c.day); night.Title != c.title {
				t.Errorf("the night's dinner %q, want %q", night.Title, c.title)
			}
		})
	}
}

// Over leaves the dinner planned, and going again plans nothing twice.
func TestADinnerOutlivesOver(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", wire.ProjectNew{
		TemplateID: w.templates["hosting"].ID, Name: "Game night", Day: new("2027-02-06"), IsForEveryone: true, WantsDinner: true,
	})
	apitest.WantStatus(t, resp, http.StatusCreated)
	p := apitest.Decode[wire.Project](t, resp)
	for _, state := range []string{"over", "going"} {
		resp := apitest.Do(t, w.parent, http.MethodPut, statePath(p.ID), wire.ProjectState{State: state})
		apitest.WantStatus(t, resp, http.StatusOK)
		got := apitest.Decode[wire.Project](t, resp)
		if got.Dinner == nil || got.Dinner.WasAlreadyPlanned {
			t.Errorf("%s: dinner %+v", state, got.Dinner)
		}
		if night := dinnerOn(t, w, "2027-02-06"); night.Title != "Dinner" {
			t.Errorf("%s: the night's dinner %q", state, night.Title)
		}
	}
}

// A dinner note reaches only a reader who may see the project, and the meal
// plan, which the whole family reads, never carries the project's name: a kid
// reads the night as a plain dinner.
func TestAHiddenProjectsDinnerIsHidden(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", wire.ProjectNew{
		TemplateID: w.templates["hosting"].ID, Name: "Surprise party", Day: new("2027-02-06"), PersonIDs: []int64{w.parentID}, WantsDinner: true,
	}), http.StatusCreated)
	for _, who := range []string{"wall", "kid"} {
		if n := len(get[wire.Projects](t, w.client(who), "/api/v1/projects").Projects); n != 0 {
			t.Errorf("%s reads %d projects", who, n)
		}
		if n := len(projectEvents(eventsOn(t, w, who, "2027-02-06", "2027-02-06"))); n != 0 {
			t.Errorf("%s reads %d project events", who, n)
		}
	}
	resp := apitest.Do(t, w.kid, http.MethodGet, "/api/v1/meals/plan?from=2027-02-06&to=2027-02-06", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "Surprise") {
		t.Errorf("the kid's meal plan names the project: %s", body)
	}
	var plan wire.MealPlan
	if err := json.Unmarshal(body, &plan); err != nil {
		t.Fatal(err)
	}
	if len(plan.Days) != 1 || plan.Days[0].Title != "Dinner" {
		t.Errorf("the kid's meal plan %+v, want the night as Dinner", plan.Days)
	}
}
