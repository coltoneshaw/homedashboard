package projects_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func templatePath(id int64) string { return fmt.Sprintf("/api/v1/projects/templates/%d", id) }

func savePath(id int64) string { return fmt.Sprintf("/api/v1/projects/%d/template", id) }

// save keeps a project as a template named name.
func (w *world) save(t *testing.T, p wire.Project, name string) wire.ProjectTemplate {
	t.Helper()
	resp := apitest.Do(t, w.parent, http.MethodPost, savePath(p.ID), wire.ProjectTemplateSave{Name: name})
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.ProjectTemplate](t, resp)
}

// arrange puts tiles on a project's board, as the screen does when it is
// made: its list, a countdown to its day, its people's day and a note.
func (w *world) arrange(t *testing.T, p wire.Project, people ...int64) {
	t.Helper()
	raw := func(v any) json.RawMessage {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	items := []wire.BoardItem{
		{ID: "lists.list", Widget: "lists.list", Size: "2x2", Settings: raw(map[string]any{"listId": p.Lists[0].ListID})},
		{
			ID: "basics.countdown", Widget: "basics.countdown", Size: "1x1",
			Settings: raw(map[string]any{"title": p.Name, "day": p.Day}),
		},
		{
			ID: "calendar.day", Widget: "calendar.day", Size: "2x1", IsRowStart: true,
			Settings: raw(map[string]any{"people": people, "day": p.Day, "boardKey": p.BoardKey}),
		},
		{
			ID: "basics.note", Widget: "basics.note", Size: "1x1",
			Settings: raw(map[string]any{"title": "Remember", "words": "Bring chairs", "listId": strconv.FormatInt(p.Lists[0].ListID+1, 10)}),
		},
	}
	resp := apitest.Do(t, w.parent, http.MethodPut, "/api/v1/boards/"+p.BoardKey, wire.BoardInput{Items: items})
	apitest.WantStatus(t, resp, http.StatusOK)
}

// Saved templates are the parents': a kid and the bare wall list only the
// ones that come with the app and read no template's rows, and only a parent
// saves, changes or removes one.
func TestSavedTemplatesAreTheParents(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "hosting", "Game night", "2027-02-06", true, w.kidID, w.parentID)
	saved := w.save(t, p, "Our game night")
	builtIn := w.templates["trip"].ID
	oneList := wire.ProjectTemplateLists{Lists: []wire.ProjectTemplateListNew{{Rows: []wire.ProjectTemplateRowNew{}}}}
	cases := []struct {
		name, who, method, path string
		body                    any
		want                    int
	}{
		{"read saved", "wall", http.MethodGet, templatePath(saved.ID), nil, http.StatusForbidden},
		{"read saved", "kid", http.MethodGet, templatePath(saved.ID), nil, http.StatusForbidden},
		{"read saved", "parent", http.MethodGet, templatePath(saved.ID), nil, http.StatusOK},
		{"read built-in", "kid", http.MethodGet, templatePath(builtIn), nil, http.StatusForbidden},
		{"read built-in", "parent", http.MethodGet, templatePath(builtIn), nil, http.StatusOK},
		{"read missing", "parent", http.MethodGet, templatePath(saved.ID + 1000), nil, http.StatusNotFound},
		{"save", "wall", http.MethodPost, savePath(p.ID), wire.ProjectTemplateSave{Name: "Again"}, http.StatusForbidden},
		{"save", "kid", http.MethodPost, savePath(p.ID), wire.ProjectTemplateSave{Name: "Again"}, http.StatusForbidden},
		{"save missing", "parent", http.MethodPost, savePath(p.ID + 1000), wire.ProjectTemplateSave{Name: "Again"}, http.StatusNotFound},
		{"save blank", "parent", http.MethodPost, savePath(p.ID), wire.ProjectTemplateSave{Name: "   "}, http.StatusUnprocessableEntity},
		{"change", "kid", http.MethodPatch, templatePath(saved.ID), wire.ProjectTemplateChange{Name: new("Mine")}, http.StatusForbidden},
		{"change built-in", "parent", http.MethodPatch, templatePath(builtIn), wire.ProjectTemplateChange{Name: new("Mine")}, http.StatusConflict},
		{"change missing", "parent", http.MethodPatch, templatePath(saved.ID + 1000), wire.ProjectTemplateChange{Name: new("Mine")}, http.StatusNotFound},
		{"rows", "wall", http.MethodPut, templatePath(saved.ID) + "/lists", oneList, http.StatusForbidden},
		{"rows built-in", "parent", http.MethodPut, templatePath(builtIn) + "/lists", oneList, http.StatusConflict},
		{"remove", "kid", http.MethodDelete, templatePath(saved.ID), nil, http.StatusForbidden},
		{"remove built-in", "parent", http.MethodDelete, templatePath(builtIn), nil, http.StatusConflict},
	}
	for _, c := range cases {
		t.Run(c.name+" "+c.who, func(t *testing.T) {
			t.Parallel()
			apitest.WantStatus(t, apitest.Do(t, w.client(c.who), c.method, c.path, c.body), c.want)
		})
	}
	listed := []struct {
		who  string
		want bool
	}{{"wall", false}, {"kid", false}, {"parent", true}}
	for _, c := range listed {
		t.Run("listed to "+c.who, func(t *testing.T) {
			t.Parallel()
			got := get[wire.ProjectTemplates](t, w.client(c.who), "/api/v1/projects/templates")
			has := slices.ContainsFunc(got.Templates, func(tp wire.ProjectTemplate) bool { return tp.ID == saved.ID })
			if has != c.want || len(got.Templates) < 3 {
				t.Errorf("saved listed %v in %d templates, want %v", has, len(got.Templates), c.want)
			}
		})
	}
}

// A project the parent may not see cannot be saved: it answers as one not
// there. One the parents alone see, and one that is over, can be.
func TestWhichProjectsSave(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	over := w.make(t, "trip", "Away", "2027-03-10", true)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, statePath(over.ID), wire.ProjectState{State: "over"}), http.StatusOK)
	secret := w.make(t, "hosting", "Surprise", "2027-02-06", false, w.kidID)
	for _, p := range []wire.Project{over, secret} {
		t.Run(p.Name, func(t *testing.T) {
			t.Parallel()
			if got := w.save(t, p, "From "+p.Name); !got.IsSaved || got.Rows == 0 || got.Key != nil {
				t.Errorf("saved %+v", got)
			}
		})
	}
}

// Saving keeps the project's rows, with their notes, their days before the
// project's day and who they are for, its template's head, and its board's
// tiles without the project's own list, board, day, people or name.
func TestSavingKeepsTheProject(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	day := "2027-02-06"
	p := w.make(t, "hosting", "Game night", day, true, w.kidID, w.parentID)
	w.arrange(t, p, w.kidID, w.parentID)
	note, early := "the big ones", "2027-02-01"
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, listPath(p.Lists[0].ListID)+"/items",
		wire.AddListItem{Name: "Borrow chairs", Note: &note, Day: &early, PersonID: &w.kidID}), http.StatusCreated)

	saved := w.save(t, p, "Our game night")
	d := get[wire.ProjectTemplateDetail](t, w.parent, templatePath(saved.ID))
	hosting := w.templates["hosting"]
	if !d.Template.IsSaved || d.Template.Name != "Our game night" || d.Template.DayLabel != hosting.DayLabel ||
		!d.Template.HasDinner || !slices.Equal(d.Template.Notes, hosting.Notes) || d.Template.Rows != len(d.Lists[0].Rows) {
		t.Errorf("template %+v, want the hosting head", d.Template)
	}
	byName := map[string]wire.ProjectTemplateRow{}
	for _, r := range d.Lists[0].Rows {
		byName[r.Name] = r
	}
	rows := []struct {
		name, note, who string
		daysBefore      int
	}{
		{"Borrow chairs", note, "anyone", 5},
		{"Pick a menu", "", "parent", byName["Pick a menu"].DaysBefore},
		{"Clean the living room", "", "anyone", byName["Clean the living room"].DaysBefore},
	}
	for _, r := range rows {
		got, ok := byName[r.name]
		if !ok || got.Note != r.note || got.Who != r.who || got.DaysBefore != r.daysBefore {
			t.Errorf("row %q: %+v, want %+v", r.name, got, r)
		}
	}

	tiles := []struct {
		widget, size string
		rowStart     bool
		settings     string
		from         []string
	}{
		{"lists.list", "2x2", false, "", []string{"listId"}},
		{"basics.countdown", "1x1", false, "", []string{"day", "title"}},
		{"calendar.day", "2x1", true, "", []string{"boardKey", "day", "people"}},
		{"basics.note", "1x1", false, `{"listId":"` + strconv.FormatInt(p.Lists[0].ListID+1, 10) + `","title":"Remember","words":"Bring chairs"}`, nil},
	}
	if len(d.Tiles) != len(tiles) {
		t.Fatalf("tiles %+v", d.Tiles)
	}
	for i, want := range tiles {
		got := d.Tiles[i]
		if got.Widget != want.widget || got.Size != want.size || got.IsRowStart != want.rowStart ||
			!sameJSON(got.Settings, want.settings) || !slices.Equal(got.FromProject, want.from) {
			t.Errorf("tile %d: %+v settings %s, want %+v", i, got, got.Settings, want)
		}
		holdsOld(t, p, got.Settings)
	}
}

// holdsOld fails when settings carry the project's list id under listId or
// its board key at the top level.
func holdsOld(t *testing.T, p wire.Project, settings json.RawMessage) {
	t.Helper()
	if len(settings) == 0 {
		return
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(settings, &fields); err != nil {
		return
	}
	list := strconv.FormatInt(p.Lists[0].ListID, 10)
	if v := string(fields["listId"]); v == list || v == strconv.Quote(list) {
		t.Errorf("settings %s keep the old list", settings)
	}
	for k, v := range fields {
		if string(v) == strconv.Quote(p.BoardKey) {
			t.Errorf("settings %s keep the old board under %s", settings, k)
		}
	}
}

// A saved template is changed and its rows replaced, a project is made from
// it with its rows handed out and its notes, and removing it leaves that
// project going with no template.
func TestASavedTemplatesLife(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	heard := w.ts.Published(t)
	src := w.make(t, "trip", "Away", "2027-03-10", true)
	saved := w.save(t, src, "Our trip")

	change := wire.ProjectTemplateChange{
		Name: new("Camping"), DayLabel: new("Done by"),
		Notes: &[]string{"Check the tent", "Bring water "}, HasDinner: new(true),
	}
	resp := apitest.Do(t, w.parent, http.MethodPatch, templatePath(saved.ID), change)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.ProjectTemplate](t, resp); got.Name != "Camping" || got.DayLabel != "Done by" ||
		!got.HasDinner || !slices.Equal(got.Notes, []string{"Check the tent", "Bring water"}) {
		t.Errorf("changed %+v", got)
	}
	bad := []struct {
		name  string
		notes []string
	}{
		{"blank line", []string{" "}},
		{"long line", []string{string(make([]byte, 81))}},
		{"seven lines", []string{"a", "b", "c", "d", "e", "f", "g"}},
	}
	for _, c := range bad {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, templatePath(saved.ID),
				wire.ProjectTemplateChange{Notes: &c.notes}), http.StatusUnprocessableEntity)
		})
	}

	rows := wire.ProjectTemplateLists{Lists: []wire.ProjectTemplateListNew{{Rows: []wire.ProjectTemplateRowNew{
		{Name: "Buy food", DaysBefore: 2, Who: "parent"},
		{Name: "Pack a bag", Note: "warm socks", DaysBefore: 1, Who: "anyone"},
	}}}}
	resp = apitest.Do(t, w.parent, http.MethodPut, templatePath(saved.ID)+"/lists", rows)
	apitest.WantStatus(t, resp, http.StatusOK)
	if d := apitest.Decode[wire.ProjectTemplateDetail](t, resp); len(d.Lists[0].Rows) != 2 || d.Template.Rows != 2 ||
		d.Lists[0].Rows[1].Note != "warm socks" {
		t.Errorf("rows %+v", d)
	}

	resp = apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", wire.ProjectNew{
		TemplateID: saved.ID, Name: "Lake", Day: new("2027-05-01"), PersonIDs: []int64{w.kidID}, IsForEveryone: true,
	})
	apitest.WantStatus(t, resp, http.StatusCreated)
	made := apitest.Decode[wire.Project](t, resp)
	if made.TemplateID == nil || *made.TemplateID != saved.ID || made.DayLabel == nil || *made.DayLabel != "Done by" {
		t.Errorf("made %+v", made)
	}
	want := map[string]int64{"Buy food": w.parentID, "Pack a bag": w.kidID}
	if got := handedTo(t, w, made); len(got) != 2 || got["Buy food"] != want["Buy food"] || got["Pack a bag"] != want["Pack a bag"] {
		t.Errorf("handed out %v, want %v", got, want)
	}

	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, templatePath(saved.ID), nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodGet, templatePath(saved.ID), nil), http.StatusNotFound)
	for _, p := range get[wire.Projects](t, w.parent, "/api/v1/projects").Projects {
		if p.ID == made.ID && (p.TemplateID != nil || p.State != "going") {
			t.Errorf("after removing its template %+v", p)
		}
	}
	for _, e := range heard() {
		if e != "projects.made: projects,lists,dashboard,visibility,modules,calendar,meals,today" &&
			e != "projects.templates: projects" {
			t.Errorf("published %q", e)
		}
	}
}

// A project of more than 40 rows saves its first 40.
func TestSavingKeepsFortyRows(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "hosting", "Away", "2027-03-10", true)
	for i := range 45 {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, listPath(p.Lists[0].ListID)+"/items",
			wire.AddListItem{Name: fmt.Sprintf("Extra %02d", i)}), http.StatusCreated)
	}
	saved := w.save(t, p, "Big trip")
	d := get[wire.ProjectTemplateDetail](t, w.parent, templatePath(saved.ID))
	if saved.Rows != 40 || len(d.Lists[0].Rows) != 40 || d.Lists[0].Rows[39].Name == "Extra 44" {
		t.Errorf("saved %d rows, detail %d, last %q", saved.Rows, len(d.Lists[0].Rows), d.Lists[0].Rows[len(d.Lists[0].Rows)-1].Name)
	}
}

// sameJSON says settings hold the same JSON as want, with no settings for
// an empty want.
func sameJSON(got json.RawMessage, want string) bool {
	if want == "" || len(got) == 0 {
		return want == "" && len(got) == 0
	}
	var a, b any
	if json.Unmarshal(got, &a) != nil || json.Unmarshal([]byte(want), &b) != nil {
		return false
	}
	return reflect.DeepEqual(a, b)
}
