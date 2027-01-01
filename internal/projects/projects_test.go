package projects_test

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/projects"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// world is a server with the built-in templates and a client for each kind
// of reader.
type world struct {
	ts                *apitest.Env
	wall, kid, parent *apitest.Client
	kidID, parentID   int64
	templates         map[string]wire.ProjectTemplate
}

func newWorld(t *testing.T, opts ...apitest.Option) *world {
	t.Helper()
	ts := moduletest.New(t, opts...)
	if err := ts.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	w := &world{ts: ts, templates: map[string]wire.ProjectTemplate{}}
	w.kidID = ts.Person(t, "Fi").ID
	w.parentID = ts.Person(t, "Alex").ID
	w.wall = ts.AsDevice(t)
	w.kid = ts.AsPerson(t, w.kidID)
	w.parent = ts.AsPerson(t, w.parentID)
	got := get[wire.ProjectTemplates](t, w.parent, "/api/v1/projects/templates")
	for _, tp := range got.Templates {
		if tp.Key != nil {
			w.templates[*tp.Key] = tp
		}
	}
	return w
}

func (w *world) client(who string) *apitest.Client {
	switch who {
	case "wall":
		return w.wall
	case "kid":
		return w.kid
	default:
		return w.parent
	}
}

// make makes a project as a parent; an empty day makes one with no day.
func (w *world) make(t *testing.T, key, name, day string, everyone bool, people ...int64) wire.Project {
	t.Helper()
	in := wire.ProjectNew{TemplateID: w.templates[key].ID, Name: name, PersonIDs: people, IsForEveryone: everyone}
	if day != "" {
		in.Day = &day
	}
	resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", in)
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.Project](t, resp)
}

func get[T any](t *testing.T, c *apitest.Client, path string) T {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, path, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[T](t, resp)
}

func statePath(id int64) string { return fmt.Sprintf("/api/v1/projects/%d/state", id) }

func listPath(id int64) string { return fmt.Sprintf("/api/v1/lists/%d", id) }

func TestTheBuiltInTemplates(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	cases := []struct {
		key, name, dayLabel string
		hasDinner           bool
	}{
		{"hosting", "Hosting friends", "On", true},
		{"moving", "Moving a room", "Done by", false},
		{"trip", "A trip", "On", false},
	}
	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			t.Parallel()
			tp, ok := w.templates[c.key]
			if !ok {
				t.Fatalf("no template %q in %v", c.key, w.templates)
			}
			if tp.Name != c.name || tp.DayLabel != c.dayLabel || tp.HasDinner != c.hasDinner || tp.IsSaved || tp.Rows == 0 {
				t.Errorf("got %+v", tp)
			}
		})
	}
	// Starting again keeps one of each.
	if err := w.ts.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := get[wire.ProjectTemplates](t, w.parent, "/api/v1/projects/templates"); len(got.Templates) != len(cases) {
		t.Errorf("after a second start: %d templates", len(got.Templates))
	}
}

// Each route answers each kind of reader: anyone at the wall reads, only a
// parent writes.
func TestRoutesWhoMay(t *testing.T) {
	t.Parallel()
	cases := []struct {
		route, who string
		want       int
	}{
		{"templates", "wall", http.StatusOK},
		{"templates", "kid", http.StatusOK},
		{"templates", "parent", http.StatusOK},
		{"list", "wall", http.StatusOK},
		{"list", "kid", http.StatusOK},
		{"list", "parent", http.StatusOK},
		{"make", "wall", http.StatusForbidden},
		{"make", "kid", http.StatusForbidden},
		{"make", "parent", http.StatusCreated},
		{"over", "wall", http.StatusForbidden},
		{"over", "kid", http.StatusForbidden},
		{"over", "parent", http.StatusOK},
		{"change", "wall", http.StatusForbidden},
		{"change", "kid", http.StatusForbidden},
		{"change", "parent", http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.route+" "+c.who, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			p := w.make(t, "trip", "Away", "2027-03-10", true)
			var resp *http.Response
			switch c.route {
			case "templates":
				resp = apitest.Do(t, w.client(c.who), http.MethodGet, "/api/v1/projects/templates", nil)
			case "list":
				resp = apitest.Do(t, w.client(c.who), http.MethodGet, "/api/v1/projects", nil)
			case "make":
				resp = apitest.Do(t, w.client(c.who), http.MethodPost, "/api/v1/projects", wire.ProjectNew{
					TemplateID: w.templates["moving"].ID, Name: "Fi's room", Day: new("2027-04-01"), IsForEveryone: true,
				})
			case "over":
				resp = apitest.Do(t, w.client(c.who), http.MethodPut, statePath(p.ID), wire.ProjectState{State: "over"})
			case "change":
				resp = apitest.Do(t, w.client(c.who), http.MethodPatch, projectPath(p.ID), wire.ProjectChange{Day: new("2027-03-12")})
			}
			apitest.WantStatus(t, resp, c.want)
		})
	}
}

// A project the reader may not see is in no listing and every route answers
// it as one not there, and so are its board and its list.
func TestWhoSeesAProject(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	everyone := w.make(t, "hosting", "Game night", "2027-02-06", true, w.parentID, w.kidID)
	parents := w.make(t, "trip", "Surprise trip", "2027-05-01", false, w.parentID)
	cases := []struct {
		who   string
		sees  []int64
		hides []wire.Project
	}{
		{"wall", []int64{everyone.ID}, []wire.Project{parents}},
		{"kid", []int64{everyone.ID}, []wire.Project{parents}},
		{"parent", []int64{everyone.ID, parents.ID}, nil},
	}
	for _, c := range cases {
		t.Run(c.who, func(t *testing.T) {
			t.Parallel()
			r := w.client(c.who)
			var ids []int64
			for _, p := range get[wire.Projects](t, r, "/api/v1/projects").Projects {
				ids = append(ids, p.ID)
			}
			slices.Sort(ids)
			if !slices.Equal(ids, c.sees) {
				t.Errorf("projects %v, want %v", ids, c.sees)
			}
			var boards []string
			for _, b := range get[wire.MadeBoardList](t, r, "/api/v1/made-boards").Boards {
				boards = append(boards, b.Key)
			}
			var lists []int64
			for _, l := range get[wire.ListSummaries](t, r, "/api/v1/lists").Lists {
				lists = append(lists, l.ID)
			}
			if !slices.Contains(boards, everyone.BoardKey) || !slices.Contains(lists, everyone.Lists[0].ListID) {
				t.Errorf("the family's project's board or list is missing: %v %v", boards, lists)
			}
			for _, h := range c.hides {
				if slices.Contains(boards, h.BoardKey) || slices.Contains(lists, h.Lists[0].ListID) {
					t.Errorf("a hidden project's board or list is listed: %v %v", boards, lists)
				}
				apitest.WantStatus(t, apitest.Do(t, r, http.MethodGet, "/api/v1/boards/"+h.BoardKey, nil), http.StatusNotFound)
				apitest.WantStatus(t, apitest.Do(t, r, http.MethodGet, listPath(h.Lists[0].ListID), nil), http.StatusNotFound)
			}
		})
	}
}

// The list starts with the template's rows, each due its days before the
// project's day, with nobody on it yet; the board starts empty.
func TestMakingFillsTheListFromTheTemplate(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	cases := []struct {
		key, day string
		want     map[string]int // row name: days before
	}{
		{"hosting", "2027-02-06", map[string]int{"Pick a menu": 7, "Shop for food": 2, "Set the table": 0}},
		{"moving", "2027-03-01", map[string]int{"Clear out the old room": 14, "Unpack and set up": 0}},
		{"trip", "2027-01-31", map[string]int{"Book where to stay": 30, "Check the car": 7}},
	}
	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			t.Parallel()
			p := w.make(t, c.key, "The "+c.key, c.day, true)
			if p.Day == nil || *p.Day != c.day || p.State != "going" || p.TemplateKey == nil || *p.TemplateKey != c.key {
				t.Errorf("project %+v", p)
			}
			list := get[wire.ListDetail](t, w.parent, listPath(p.Lists[0].ListID))
			tasks := len(get[wire.ProjectTemplateDetail](t, w.parent, templatePath(w.templates[c.key].ID)).Lists[0].Rows)
			if len(list.Items) != tasks {
				t.Errorf("%d rows, the template has %d", len(list.Items), tasks)
			}
			day := dates.MustParse(c.day)
			for _, it := range list.Items {
				if it.PersonID != nil || it.IsDone {
					t.Errorf("row %q starts with %v %v", it.Name, it.PersonID, it.IsDone)
				}
				before, ok := c.want[it.Name]
				if !ok {
					continue
				}
				if it.Day == nil || *it.Day != day.AddDays(-before).String() {
					t.Errorf("row %q due %v, want %d days before %s", it.Name, it.Day, before, c.day)
				}
			}
			board := get[wire.Board](t, w.parent, "/api/v1/boards/"+p.BoardKey)
			if board.IsArranged || len(board.Items) != 0 || !board.CanArrange {
				t.Errorf("board %+v", board)
			}
		})
	}
}

// Two projects of one name each get their own board, named apart.
func TestTwoProjectsOfOneName(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	a := w.make(t, "trip", "Beach", "2027-06-01", true)
	b := w.make(t, "trip", "Beach", "2027-07-01", true)
	if a.BoardKey == b.BoardKey || a.Lists[0].ListID == b.Lists[0].ListID {
		t.Fatalf("one board or list for two projects: %+v %+v", a, b)
	}
	names := map[string]string{}
	for _, mb := range get[wire.MadeBoardList](t, w.parent, "/api/v1/made-boards").Boards {
		names[mb.Key] = mb.Name
	}
	if names[a.BoardKey] != "Beach" || names[b.BoardKey] != "Beach 2" {
		t.Errorf("board names %v", names)
	}
}

// A refused making leaves nothing behind: no project, board, list or rule.
func TestMakingIsWhole(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		body func(w *world) wire.ProjectNew
		want int
	}{
		{"a person not in the family", func(w *world) wire.ProjectNew {
			return wire.ProjectNew{TemplateID: w.templates["trip"].ID, Name: "Away", Day: new("2027-03-10"), PersonIDs: []int64{w.parentID, 999999}}
		}, http.StatusUnprocessableEntity},
		{"a template not there", func(*world) wire.ProjectNew {
			return wire.ProjectNew{TemplateID: 999999, Name: "Away", Day: new("2027-03-10")}
		}, http.StatusUnprocessableEntity},
		{"a name of only spaces", func(w *world) wire.ProjectNew {
			return wire.ProjectNew{TemplateID: w.templates["trip"].ID, Name: "   ", Day: new("2027-03-10")}
		}, http.StatusUnprocessableEntity},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			boards := len(get[wire.MadeBoardList](t, w.parent, "/api/v1/made-boards").Boards)
			lists := len(get[wire.ListSummaries](t, w.parent, "/api/v1/lists").Lists)
			apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", c.body(w)), c.want)
			if n := len(get[wire.Projects](t, w.parent, "/api/v1/projects").Projects); n != 0 {
				t.Errorf("%d projects left", n)
			}
			if n := len(get[wire.MadeBoardList](t, w.parent, "/api/v1/made-boards").Boards); n != boards {
				t.Errorf("%d boards, was %d", n, boards)
			}
			if n := len(get[wire.ListSummaries](t, w.parent, "/api/v1/lists").Lists); n != lists {
				t.Errorf("%d lists, was %d", n, lists)
			}
		})
	}
}

// Over puts the board and the list away and going brings both back, rows and
// ticks as they were. The board is still read while away, but nobody
// arranges it.
func TestOverAndGoingAgain(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "hosting", "Game night", "2027-02-06", true)
	before := get[wire.ListDetail](t, w.parent, listPath(p.Lists[0].ListID))
	tick := before.Items[0].ID
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodPut, fmt.Sprintf("/api/v1/lists/%d/items/%d/done", p.Lists[0].ListID, tick), nil), http.StatusNoContent)
	steps := []struct {
		state string
		shown bool
	}{
		{"over", false},
		{"over", false},
		{"going", true},
		{"going", true},
	}
	for _, s := range steps {
		resp := apitest.Do(t, w.parent, http.MethodPut, statePath(p.ID), wire.ProjectState{State: s.state})
		apitest.WantStatus(t, resp, http.StatusOK)
		if got := apitest.Decode[wire.Project](t, resp); got.State != s.state {
			t.Fatalf("%s: state %q", s.state, got.State)
		}
		made := get[wire.MadeBoardList](t, w.parent, "/api/v1/made-boards").Boards
		boards := make([]string, 0, len(made))
		for _, b := range made {
			boards = append(boards, b.Key)
		}
		summaries := get[wire.ListSummaries](t, w.parent, "/api/v1/lists").Lists
		lists := make([]int64, 0, len(summaries))
		for _, l := range summaries {
			lists = append(lists, l.ID)
		}
		if slices.Contains(boards, p.BoardKey) != s.shown || slices.Contains(lists, p.Lists[0].ListID) != s.shown {
			t.Errorf("%s: board listed %v, list listed %v", s.state, slices.Contains(boards, p.BoardKey), slices.Contains(lists, p.Lists[0].ListID))
		}
		board := get[wire.Board](t, w.parent, "/api/v1/boards/"+p.BoardKey)
		if board.CanArrange != s.shown {
			t.Errorf("%s: canArrange %v", s.state, board.CanArrange)
		}
		if !s.shown {
			apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/boards/"+p.BoardKey, wire.BoardInput{}), http.StatusConflict)
		}
		listed := get[wire.Projects](t, w.parent, "/api/v1/projects").Projects
		if len(listed) != 1 || listed[0].State != s.state {
			t.Errorf("%s: listed %+v", s.state, listed)
		}
	}
	after := get[wire.ListDetail](t, w.parent, listPath(p.Lists[0].ListID))
	if len(after.Items) != len(before.Items) {
		t.Errorf("%d rows after, %d before", len(after.Items), len(before.Items))
	}
	for _, it := range after.Items {
		if it.IsDone != (it.ID == tick) {
			t.Errorf("row %q done %v", it.Name, it.IsDone)
		}
	}
}

// A project's board is the project's: the made board routes neither rename
// nor remove it.
func TestAProjectsBoardIsHeld(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "trip", "Away", "2027-03-10", true)
	pin := w.ts.AsParentWithPIN(t)
	cases := []struct {
		name, method string
		body         any
	}{
		{"rename", http.MethodPut, wire.MadeBoardRename{Name: "Elsewhere"}},
		{"remove", http.MethodDelete, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			apitest.WantStatus(t, apitest.Do(t, pin, c.method, "/api/v1/made-boards/"+p.BoardKey, c.body), http.StatusConflict)
		})
	}
}

// Each write tells the module's topic, the lists' and the boards', and
// nothing that names the project, its board or its list.
func TestWhatTheWritesTell(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	heard := w.ts.Published(t)
	p := w.make(t, "trip", "Away", "2027-03-10", false)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, projectPath(p.ID), wire.ProjectChange{Day: new("2027-03-12")}), http.StatusOK)
	wish := w.addList(t, p.ID, "Wish list")
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, projectListPath(p.ID, wish.ListID), nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, backPath(p.ID, wish.ListID), nil), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, statePath(p.ID), wire.ProjectState{State: "over"}), http.StatusOK)
	want := []string{
		"projects.made: projects,lists,dashboard,visibility,modules,calendar,meals,today",
		"projects.changed: projects,lists,dashboard,visibility,modules,calendar,today",
		"projects.lists: projects,lists,dashboard,today",
		"projects.lists: projects,lists,dashboard,today",
		"projects.lists: projects,lists,dashboard,today",
		"projects.state: projects,lists,dashboard,modules,calendar",
	}
	if got := heard(); !slices.Equal(got, want) {
		t.Errorf("published %q, want %q", got, want)
	}
}

// The seed's project and both its lists are read by every route like any
// other.
func TestTheSeedReads(t *testing.T) {
	t.Parallel()
	ts := moduletest.New(t)
	ts.Seeded(t)
	parent := ts.AsPerson(t, ts.Person(t, "Alex").ID)
	ps := get[wire.Projects](t, parent, "/api/v1/projects").Projects
	if len(ps) != 1 || ps[0].State != "going" || len(ps[0].PersonIDs) != 2 {
		t.Fatalf("seeded projects %+v", ps)
	}
	get[wire.Board](t, parent, "/api/v1/boards/"+ps[0].BoardKey)
	if len(ps[0].Lists) != 2 || ps[0].Lists[1].Name != "Snacks" {
		t.Fatalf("seeded lists %+v", ps[0].Lists)
	}
	for _, l := range ps[0].Lists {
		if got := get[wire.ListDetail](t, parent, listPath(l.ListID)); len(got.Items) == 0 {
			t.Errorf("the seeded list %q is empty", l.Name)
		}
	}
}

// TestTheSeedRunsAgain holds that the seed never makes a project, or its
// list, twice: a project of the name already there leaves nothing to do.
func TestTheSeedRunsAgain(t *testing.T) {
	t.Parallel()
	ts := moduletest.New(t)
	ts.Seeded(t)
	m, ok := ts.Modules.Find(projects.ID)
	if !ok {
		t.Fatal("no projects module")
	}
	svc, ok := m.Services[0].(*projects.Service)
	if !ok {
		t.Fatal("not the projects service")
	}
	day := dates.In(ts.Clock.Now(), time.UTC).String()
	steps := []struct {
		name     string
		wantMake bool
	}{
		{name: "Game night", wantMake: false},
		{name: "Picnic", wantMake: true},
		{name: "Picnic", wantMake: false},
	}
	for _, s := range steps {
		made, err := projects.SeedProject(t.Context(), svc, ts.DB, s.name, day)
		if err != nil || made != s.wantMake {
			t.Fatalf("%s: made %v, %v", s.name, made, err)
		}
	}
	open, err := store.ListsOpen(t.Context(), ts.DB, projects.TasksKind)
	if err != nil {
		t.Fatal(err)
	}
	if len(open) != 3 {
		t.Errorf("open project lists %d, want the seeded two and one picnic", len(open))
	}
}

// A project's board and list have no rule of their own: who sees the
// project is who sees all three, whether the rule is on every project or on
// this one, and Visibility neither lists them nor takes a rule on them.
func TestTheBoardAndListFollowTheProject(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "hosting", "Game night", "2027-02-06", true, w.parentID, w.kidID)
	q := w.make(t, "trip", "Beach", "2027-05-01", true)
	admin := w.ts.AsParent(t)
	put := func(thing, audience string, want int) {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, admin, http.MethodPut, "/api/v1/visibility/"+thing,
			wire.VisibilityInput{Audience: audience}), want)
	}
	forget := func(thing string) {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, admin, http.MethodDelete, "/api/v1/visibility/"+thing, nil), http.StatusNoContent)
	}
	// seen says, for each project, whether the kid sees it, its board and its
	// list on every read, and fails when the three disagree.
	seen := func(t *testing.T) map[int64]bool {
		t.Helper()
		gotProjects := get[wire.Projects](t, w.kid, "/api/v1/projects").Projects
		gotBoards := get[wire.MadeBoardList](t, w.kid, "/api/v1/made-boards").Boards
		gotLists := get[wire.ListSummaries](t, w.kid, "/api/v1/lists").Lists
		projects := make([]int64, 0, len(gotProjects))
		for _, x := range gotProjects {
			projects = append(projects, x.ID)
		}
		boards := make([]string, 0, len(gotBoards))
		for _, b := range gotBoards {
			boards = append(boards, b.Key)
		}
		lists := make([]int64, 0, len(gotLists))
		for _, l := range gotLists {
			lists = append(lists, l.ID)
		}
		out := map[int64]bool{}
		for _, x := range []wire.Project{p, q} {
			board := apitest.Do(t, w.kid, http.MethodGet, "/api/v1/boards/"+x.BoardKey, nil).StatusCode == http.StatusOK
			list := apitest.Do(t, w.kid, http.MethodGet, listPath(x.Lists[0].ListID), nil).StatusCode == http.StatusOK
			all := []bool{
				slices.Contains(projects, x.ID), slices.Contains(boards, x.BoardKey), board,
				slices.Contains(lists, x.Lists[0].ListID), list,
			}
			if slices.Contains(all, !all[0]) {
				t.Errorf("project %d: project, made-boards, board, lists, list seen %v; want all the same", x.ID, all)
			}
			out[x.ID] = all[0]
		}
		return out
	}
	steps := []struct {
		name string
		do   func()
		want map[int64]bool
	}{
		{"for everyone", func() {}, map[int64]bool{p.ID: true, q.ID: true}},
		{"every project closed", func() { put("projects.everything", "parents", http.StatusOK) }, map[int64]bool{p.ID: false, q.ID: false}},
		{"every project opened", func() { forget("projects.everything") }, map[int64]bool{p.ID: true, q.ID: true}},
		{"one project closed", func() { put(fmt.Sprintf("projects.%d", p.ID), "parents", http.StatusOK) }, map[int64]bool{p.ID: false, q.ID: true}},
		{"one project opened", func() { put(fmt.Sprintf("projects.%d", p.ID), "everyone", http.StatusOK) }, map[int64]bool{p.ID: true, q.ID: true}},
	}
	for _, s := range steps {
		s.do()
		if got := seen(t); !maps.Equal(got, s.want) {
			t.Errorf("%s: kid sees %v, want %v", s.name, got, s.want)
		}
	}
	for _, thing := range []string{"board." + p.BoardKey, listThing(p.Lists[0].ListID)} {
		put(thing, "parents", http.StatusConflict)
	}
	for _, v := range get[wire.Visibility](t, admin, "/api/v1/visibility").Things {
		if v.ID == "board."+p.BoardKey || v.ID == listThing(p.Lists[0].ListID) {
			t.Errorf("Visibility offers %s, which follows its project", v.ID)
		}
	}
}

func listThing(id int64) string { return fmt.Sprintf("lists.%d", id) }
