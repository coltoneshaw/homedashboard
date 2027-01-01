package projects_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func projectPath(id int64) string { return fmt.Sprintf("/api/v1/projects/%d", id) }

// change sends a change as a parent and wants it taken.
func (w *world) change(t *testing.T, id int64, in wire.ProjectChange) wire.ProjectChanged {
	t.Helper()
	resp := apitest.Do(t, w.parent, http.MethodPatch, projectPath(id), in)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.ProjectChanged](t, resp)
}

// rowDays is each row's day by name, "" for none.
func rowDays(t *testing.T, w *world, listID int64) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, it := range get[wire.ListDetail](t, w.parent, listPath(listID)).Items {
		out[it.Name] = ""
		if it.Day != nil {
			out[it.Name] = *it.Day
		}
	}
	return out
}

// Changing a project is a parent's write; a kid and the wall are refused.
func TestChangingAProjectWhoMay(t *testing.T) {
	t.Parallel()
	for who, want := range map[string]int{"wall": http.StatusForbidden, "kid": http.StatusForbidden, "parent": http.StatusOK} {
		t.Run(who, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			p := w.make(t, "trip", "Away", "2027-03-10", true)
			resp := apitest.Do(t, w.client(who), http.MethodPatch, projectPath(p.ID), wire.ProjectChange{Name: new("Beach")})
			apitest.WantStatus(t, resp, want)
			if got := get[wire.Projects](t, w.parent, "/api/v1/projects").Projects[0]; (got.Name == "Beach") != (want == http.StatusOK) {
				t.Errorf("name %q after a %d", got.Name, want)
			}
		})
	}
}

// Moving a project's day moves its list's open dated rows by as many days;
// done rows and rows with no day stay, and so does everything when a day is
// given to a project with none or taken away.
func TestMovingAProjectsDay(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		from    string
		change  wire.ProjectChange
		tick    bool // a row is done first
		undated bool // a row with no day is added first
		shift   int  // days each open dated row moves
		day     *string
	}{
		{name: "forward", from: "2027-03-10", change: wire.ProjectChange{Day: new("2027-03-13")}, shift: 3, day: new("2027-03-13")},
		{name: "back", from: "2027-03-10", change: wire.ProjectChange{Day: new("2027-03-06")}, shift: -4, day: new("2027-03-06")},
		{name: "done row", from: "2027-03-10", change: wire.ProjectChange{Day: new("2027-03-13")}, tick: true, shift: 3, day: new("2027-03-13")},
		{name: "no-day row", from: "2027-03-10", change: wire.ProjectChange{Day: new("2027-03-13")}, undated: true, shift: 3, day: new("2027-03-13")},
		{name: "no day to a day", from: "", change: wire.ProjectChange{Day: new("2027-03-13")}, undated: true, day: new("2027-03-13")},
		{name: "clear", from: "2027-03-10", change: wire.ProjectChange{ClearDay: true}, tick: true, undated: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			p := w.make(t, "moving", "Away", c.from, true)
			var done string
			if c.tick {
				first := get[wire.ListDetail](t, w.parent, listPath(p.Lists[0].ListID)).Items[0]
				done = first.Name
				apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut,
					fmt.Sprintf("%s/items/%d/done", listPath(p.Lists[0].ListID), first.ID), nil), http.StatusNoContent)
			}
			if c.undated {
				apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, listPath(p.Lists[0].ListID)+"/items",
					wire.AddListItem{Name: "Water the ferns"}), http.StatusCreated)
			}
			before := rowDays(t, w, p.Lists[0].ListID)
			got := w.change(t, p.ID, c.change)
			moved := 0
			for name, day := range rowDays(t, w, p.Lists[0].ListID) {
				want := before[name]
				if want != "" && name != done && c.shift != 0 {
					want = dates.MustParse(want).AddDays(c.shift).String()
					moved++
				}
				if day != want {
					t.Errorf("%s on %q, want %q", name, day, want)
				}
			}
			if got.RowsMoved != moved {
				t.Errorf("rowsMoved %d, want %d", got.RowsMoved, moved)
			}
			if (got.Project.Day == nil) != (c.day == nil) || (c.day != nil && *got.Project.Day != *c.day) {
				t.Errorf("day %v, want %v", got.Project.Day, c.day)
			}
		})
	}
}

// What a change may not ask for is refused whole.
func TestAChangeIsChecked(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	dated := w.make(t, "trip", "Away", "2027-03-10", true)
	undated := w.make(t, "trip", "Shed", "", true)
	cases := []struct {
		name string
		id   int64
		in   wire.ProjectChange
		want int
	}{
		{"clear the day beside a day", dated.ID, wire.ProjectChange{Day: new("2027-03-11"), ClearDay: true}, http.StatusUnprocessableEntity},
		{"clear the time beside a time", dated.ID, wire.ProjectChange{StartTime: new("10:00"), EndTime: new("11:00"), ClearTime: true}, http.StatusUnprocessableEntity},
		{"hours with the day cleared", dated.ID, wire.ProjectChange{StartTime: new("10:00"), EndTime: new("11:00"), ClearDay: true}, http.StatusUnprocessableEntity},
		{"hours on a project with no day", undated.ID, wire.ProjectChange{StartTime: new("10:00"), EndTime: new("11:00")}, http.StatusUnprocessableEntity},
		{"a start without an end", dated.ID, wire.ProjectChange{StartTime: new("10:00")}, http.StatusUnprocessableEntity},
		{"an end before the start", dated.ID, wire.ProjectChange{StartTime: new("11:00"), EndTime: new("10:00")}, http.StatusUnprocessableEntity},
		{"a blank name", dated.ID, wire.ProjectChange{Name: new("   ")}, http.StatusUnprocessableEntity},
		{"no such project", dated.ID + 1000, wire.ProjectChange{Name: new("Beach")}, http.StatusNotFound},
	}
	for _, c := range cases {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, projectPath(c.id), c.in), c.want)
	}
	for _, p := range []wire.Project{dated, undated} {
		if got := get[wire.Projects](t, w.parent, "/api/v1/projects"); len(got.Projects) != 2 {
			t.Fatalf("%d projects", len(got.Projects))
		}
		if days := rowDays(t, w, p.Lists[0].ListID); len(days) == 0 {
			t.Errorf("%s lost its rows", p.Name)
		}
	}
	read := get[wire.Projects](t, w.parent, "/api/v1/projects").Projects
	if read[0].Name != "Away" || read[0].Day == nil || *read[0].Day != "2027-03-10" || read[0].StartTime != nil {
		t.Errorf("a refused change changed %+v", read[0])
	}
}

// A project's hours and day change, and clearing the day clears its hours.
func TestChangingAProjectsHours(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "trip", "Away", "2027-03-10", true)
	steps := []struct {
		name       string
		in         wire.ProjectChange
		day, start *string
	}{
		{"hours", wire.ProjectChange{StartTime: new("10:00"), EndTime: new("12:00")}, new("2027-03-10"), new("10:00")},
		{"a new day keeps them", wire.ProjectChange{Day: new("2027-03-12")}, new("2027-03-12"), new("10:00")},
		{"cleared", wire.ProjectChange{ClearTime: true}, new("2027-03-12"), nil},
		{"hours again", wire.ProjectChange{StartTime: new("09:00"), EndTime: new("10:00")}, new("2027-03-12"), new("09:00")},
		{"no day, no hours", wire.ProjectChange{ClearDay: true}, nil, nil},
	}
	for _, s := range steps {
		got := w.change(t, p.ID, s.in).Project
		if !samePtr(got.Day, s.day) || !samePtr(got.StartTime, s.start) || (got.DayLabel == nil) != (s.day == nil) {
			t.Errorf("%s: day %v start %v label %v, want %v %v", s.name, got.Day, got.StartTime, got.DayLabel, s.day, s.start)
		}
	}
}

// A new name renames the board, and the list while it had the project's
// name.
func TestRenamingAProject(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "trip", "Away", "2027-03-10", true)
	got := w.change(t, p.ID, wire.ProjectChange{Name: new("  Beach week  ")})
	if got.Project.Name != "Beach week" || got.Project.BoardKey != p.BoardKey || got.RowsMoved != 0 {
		t.Errorf("project %+v", got)
	}
	if l := get[wire.ListDetail](t, w.parent, listPath(p.Lists[0].ListID)); l.Name != "Beach week" {
		t.Errorf("list %q, want the new name", l.Name)
	}
	var board string
	for _, b := range get[wire.MadeBoardList](t, w.parent, "/api/v1/made-boards").Boards {
		if b.Key == p.BoardKey {
			board = b.Name
		}
	}
	if board != "Beach week" {
		t.Errorf("board %q, want the new name", board)
	}
}

// A planned dinner is real: moving the day leaves it on its night, and the
// project keeps saying that night. Nothing is planned a second time.
func TestMovingKeepsTheDinner(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", wire.ProjectNew{
		TemplateID: w.templates["hosting"].ID, Name: "Game night", Day: new("2027-02-06"), IsForEveryone: true, WantsDinner: true,
	})
	apitest.WantStatus(t, resp, http.StatusCreated)
	p := apitest.Decode[wire.Project](t, resp)
	got := w.change(t, p.ID, wire.ProjectChange{Day: new("2027-02-09")}).Project
	read := get[wire.Projects](t, w.parent, "/api/v1/projects").Projects[0]
	for _, x := range []wire.Project{got, read} {
		if x.Dinner == nil || x.Dinner.Date != "2027-02-06" || *x.Day != "2027-02-09" {
			t.Errorf("dinner %+v on day %v, want the dinner kept on 2027-02-06", x.Dinner, x.Day)
		}
	}
	if night := dinnerOn(t, w, "2027-02-06"); night.Title != "Dinner" {
		t.Errorf("the old night's dinner %q, want it kept", night.Title)
	}
	if night := dinnerOn(t, w, "2027-02-09"); night.Title != "" {
		t.Errorf("the new night has %q, want nothing planned", night.Title)
	}
	cleared := w.change(t, p.ID, wire.ProjectChange{ClearDay: true}).Project
	if cleared.Dinner == nil || cleared.Dinner.Date != "2027-02-06" {
		t.Errorf("dinner %+v after clearing the day, want it kept", cleared.Dinner)
	}
}

// A project with no day has no day on the wire, rows with no day, nothing
// on the calendar, no dinner planned, and saves as a template whose rows
// are 0 days before.
func TestAProjectWithNoDay(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", wire.ProjectNew{
		TemplateID: w.templates["hosting"].ID, Name: "Shed", IsForEveryone: true, WantsDinner: true,
	})
	apitest.WantStatus(t, resp, http.StatusCreated)
	p := apitest.Decode[wire.Project](t, resp)
	if p.Day != nil || p.DayLabel != nil || p.StartTime != nil || p.Dinner != nil || len(p.NotMade) != 1 || p.NotMade[0] != "dinner" {
		t.Errorf("project %+v, want no day and dinner not made", p)
	}
	for name, day := range rowDays(t, w, p.Lists[0].ListID) {
		if day != "" {
			t.Errorf("%s on %s, want no day", name, day)
		}
	}
	if got := projectEvents(eventsOn(t, w, "parent", "2027-01-01", "2027-02-28")); len(got) != 0 {
		t.Errorf("calendar has %v", got)
	}
	saved := w.save(t, p, "Our shed")
	for _, r := range get[wire.ProjectTemplateDetail](t, w.parent, templatePath(saved.ID)).Lists[0].Rows {
		if r.DaysBefore != 0 {
			t.Errorf("%s %d days before, want 0", r.Name, r.DaysBefore)
		}
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", wire.ProjectNew{
		TemplateID: w.templates["trip"].ID, Name: "Shed", StartTime: new("10:00"), EndTime: new("11:00"),
	}), http.StatusUnprocessableEntity)
}
