package today_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// seen is a feature's dates, each with who may see it: its own rule, which
// Today must neither add to nor take from. A reader id of 0 is the bare wall.
type seen struct {
	dates []home.Event
	who   map[string][]int64
}

func (s *seen) Dates(_ context.Context, from, to dates.Date, viewer auth.Principal) ([]home.Event, error) {
	out := []home.Event{}
	for _, e := range s.dates {
		if slices.Contains(s.who[e.ID], viewer.PersonID) && !dates.Of(e.Start).After(to) && dates.Of(e.End.Add(-time.Nanosecond)).Compare(from) >= 0 {
			out = append(out, e)
		}
	}
	return out, nil
}

// Today draws a project's day, a trip and a goal's planned night as the
// calendar gives each to the reader, and nothing the calendar would not
// give them: the parent, the kid it is for, the other kid and the bare wall.
// A trip is on every day it covers, all day, and so is a contact's birthday.
func TestTodayDrawsTheDatesTheCalendarGivesTheReader(t *testing.T) {
	t.Parallel()
	w := newDayWorld(t, "America/Chicago", 2026, time.June, 10, 7)
	var parent, fi, wren int64
	for _, p := range w.people {
		switch {
		case p.Role == "parent" && parent == 0:
			parent = p.ID
		case p.Role == "kid" && fi == 0:
			fi = p.ID
		case p.Role == "kid" && wren == 0:
			wren = p.ID
		}
	}
	day := func(offset int) time.Time { return w.today.AddDays(offset).Start(w.loc) }
	at := func(offset, hour int) time.Time { return w.today.AddDays(offset).At(w.loc, hour, 0) }
	date := func(id, kind, title string, start, end time.Time, allDay bool) home.Event {
		e := home.Event{ID: id, Kind: kind, Title: title, Start: start, End: end, AllDay: allDay, Family: true, PersonIDs: []int64{}}
		e.TimeLabel, e.StartLabel = dates.WhenWords(start, end, allDay)
		return e
	}
	src := &seen{
		dates: []home.Event{
			date("trip-1", "travel", "Lake trip", day(-1), day(3), true),
			date("goal-1", "goal", "Read together", at(0, 19), at(0, 20), false),
			date("project-1", "project", "Fi's party", at(1, 15), at(1, 17), false),
			date("project-2", "project", "Surprise", day(0), day(2), true),
			date("special-1", "special_date", "Rose's birthday", day(0), day(2), true),
		},
		who: map[string][]int64{
			"trip-1":    {parent, fi, wren, 0},
			"goal-1":    {parent, fi},
			"project-1": {parent, fi},
			"project-2": {parent},
			"special-1": {parent, fi, wren, 0},
		},
	}
	w.env.Src.Contributors = append(w.env.Src.Contributors, src)

	readers := []struct {
		name            string
		client          *apitest.Client
		today, tomorrow []string
	}{
		{"parent", w.env.AsPerson(t, parent), []string{"Lake trip", "Surprise", "Rose's birthday", "Read together"}, []string{"Lake trip", "Surprise", "Rose's birthday", "Fi's party"}},
		{"the kid", w.env.AsPerson(t, fi), []string{"Lake trip", "Rose's birthday", "Read together"}, []string{"Lake trip", "Rose's birthday", "Fi's party"}},
		{"the other kid", w.env.AsPerson(t, wren), []string{"Lake trip", "Rose's birthday"}, []string{"Lake trip", "Rose's birthday"}},
		{"bare wall", w.env.AsDevice(t), []string{"Lake trip", "Rose's birthday"}, []string{"Lake trip", "Rose's birthday"}},
	}
	for _, rd := range readers {
		got := w.get(t, rd.client, fi)
		if !same(titles(got.Items), rd.today) {
			t.Errorf("%s: today %v, want %v", rd.name, titles(got.Items), rd.today)
		}
		for _, it := range got.Items {
			if it.Title == "Lake trip" && (it.Kind != "travel" || it.TimeLabel != "All day" || !it.IsAllDay) {
				t.Errorf("%s: a middle day of the trip %+v", rd.name, it)
			}
			if it.Title == "Read together" && (it.Kind != "goal" || it.TimeLabel != "7:00 to 8:00") {
				t.Errorf("%s: the goal's night %+v", rd.name, it)
			}
		}
		resp := apitest.Do(t, rd.client, http.MethodGet, "/api/v1/today/tomorrow", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		plan := apitest.Decode[wire.TomorrowPlan](t, resp)
		names := make([]string, 0, len(plan.Items))
		for _, it := range plan.Items {
			names = append(names, it.Title)
			if it.Title == "Fi's party" && (it.Kind != "project" || it.TimeLabel != "3:00 to 5:00") {
				t.Errorf("%s: the project tomorrow %+v", rd.name, it)
			}
		}
		if !same(names, rd.tomorrow) || plan.More != 0 {
			t.Errorf("%s: tomorrow %v (+%d), want %v", rd.name, names, plan.More, rd.tomorrow)
		}
	}
	// No leave time comes of a date: they stay the day's ordinary events.
	resp := apitest.Do(t, w.env.AsPerson(t, parent), http.MethodGet, "/api/v1/today/leave-times", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.LeaveTimes](t, resp).LeaveTimes; len(got) != 0 {
		t.Errorf("leave times from dates: %+v", got)
	}
}

// Through the real Projects: a parents-only project and one for the family, on
// Today and tomorrow's plan as the calendar gives each reader.
func TestARealProjectIsOnTodayAsTheCalendarShowsIt(t *testing.T) {
	t.Parallel()
	w := newDayWorld(t, "America/Chicago", 2026, time.June, 10, 7)
	if err := w.env.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	var parent, fi, wren int64
	for _, p := range w.people {
		switch {
		case p.Role == "parent" && parent == 0:
			parent = p.ID
		case p.Role == "kid" && fi == 0:
			fi = p.ID
		case p.Role == "kid" && wren == 0:
			wren = p.ID
		}
	}
	asParent := w.env.AsPerson(t, parent)
	resp := apitest.Do(t, asParent, http.MethodGet, "/api/v1/projects/templates", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var template int64
	for _, tp := range apitest.Decode[wire.ProjectTemplates](t, resp).Templates {
		if tp.Key != nil && *tp.Key == "hosting" {
			template = tp.ID
		}
	}
	boards := map[string]string{}
	for _, p := range []wire.ProjectNew{
		{TemplateID: template, Name: "Surprise", Day: new(w.today.String()), PersonIDs: []int64{parent}},
		{TemplateID: template, Name: "Fi's party", Day: new(w.today.AddDays(1).String()), PersonIDs: []int64{fi}, IsForEveryone: true},
	} {
		resp := apitest.Do(t, asParent, http.MethodPost, "/api/v1/projects", p)
		apitest.WantStatus(t, resp, http.StatusCreated)
		boards[p.Name] = "/boards/" + apitest.Decode[wire.Project](t, resp).BoardKey
	}
	readers := []struct {
		name            string
		client          *apitest.Client
		today, tomorrow []string
	}{
		{"parent", asParent, []string{"Surprise"}, []string{"Fi's party"}},
		{"the kid", w.env.AsPerson(t, fi), []string{}, []string{"Fi's party"}},
		{"the other kid", w.env.AsPerson(t, wren), []string{}, []string{"Fi's party"}},
		{"bare wall", w.env.AsDevice(t), []string{}, []string{"Fi's party"}},
	}
	for _, rd := range readers {
		got := w.get(t, rd.client, parent)
		if !same(titles(got.Items), rd.today) {
			t.Errorf("%s: the parent's day %v, want %v", rd.name, titles(got.Items), rd.today)
		}
		// A tap on a project opens its board, as on the calendar.
		for _, it := range got.Items {
			if it.Page != boards[it.Title] {
				t.Errorf("%s: %s opens %q, want %q", rd.name, it.Title, it.Page, boards[it.Title])
			}
		}
		resp := apitest.Do(t, rd.client, http.MethodGet, "/api/v1/today/tomorrow", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		plan := apitest.Decode[wire.TomorrowPlan](t, resp)
		names := []string{}
		for _, it := range plan.Items {
			names = append(names, it.Title)
			if it.Page != boards[it.Title] {
				t.Errorf("%s: tomorrow's %s opens %q, want %q", rd.name, it.Title, it.Page, boards[it.Title])
			}
		}
		if !same(names, rd.tomorrow) || plan.More != 0 {
			t.Errorf("%s: tomorrow %v (+%d), want %v", rd.name, names, plan.More, rd.tomorrow)
		}
	}
}
