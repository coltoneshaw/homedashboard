// Package projects is the Projects module: a named thing with a day, such as
// hosting friends, moving a room or a trip, that holds together a board made
// for it and a list of what to do before it. A project is made from a
// template, whose rows become the list's rows, each due the given number of
// days before the project's day. Making one writes the project, its board and
// its list in one transaction, each shown to the same people; putting one
// away (over) puts its board and its list away, and bringing it back brings
// both back. Nothing is deleted. docs/projects.md is the module's page.
package projects

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// ID is the module's id, its topic and the start of its things.
const ID = "projects"

const (
	// TasksKind is the list kind a project's list is: managed by this
	// module, so only its own writes make, put away or bring one back.
	TasksKind = ID + ".tasks"

	eventMade  = ID + ".made"
	eventState = ID + ".state"
	// eventChanged is a project renamed, moved to another day or given
	// other hours.
	eventChanged = ID + ".changed"
	// eventLists is told when a project's lists are added, renamed or put
	// away.
	eventLists = ID + ".lists"

	everythingThing = ID + ".everything"
)

// projectThing is the thing a project is under projects.everything.
func projectThing(id int64) string { return ID + "." + strconv.FormatInt(id, 10) }

func projectChain(id int64) []string { return []string{projectThing(id), everythingThing} }

// Service is the module's service.
type Service struct {
	deps   home.Deps
	boards kit.BoardsKit
	lists  kit.ListsKit
}

// New returns the module's service.
func New(deps home.Deps) *Service {
	return &Service{deps: deps, boards: kit.Boards(deps), lists: kit.Lists(deps)}
}

var (
	_ home.Visibles        = (*Service)(nil)
	_ home.Lister          = (*Service)(nil)
	_ home.DateContributor = (*Service)(nil)
)

// ListKinds is the one kind of list a project holds. Its tasks list never
// uses price; an extra list may.
func (s *Service) ListKinds() []home.ListKind {
	return []home.ListKind{{
		Key: TasksKind, Module: ID, Label: "Project tasks",
		Fields: []home.ListField{home.ListNote, home.ListDay, home.ListPerson, home.ListPrice},
		Cap:    200, Ticks: true, ModuleManaged: true,
	}}
}

// Things is every project, under projects.everything.
func (s *Service) Things(ctx context.Context) ([]home.Thing, error) {
	rows, err := listProjects(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("projects: things: %w", err)
	}
	things := make([]home.Thing, 0, 1+len(rows))
	things = append(things, home.Thing{ID: everythingThing, Name: "Projects", Open: true})
	for i := range rows {
		things = append(things, home.Thing{ID: projectThing(rows[i].id), Name: rows[i].name, Parent: everythingThing, Open: true})
	}
	return things, nil
}

// changeTells is what a change to a project tells, and what linking a goal
// or dropping one tells too: nothing on the bus says a link moved. A reader
// who may not see the goal is sent the project as if it had no link, and an
// event of its own would tell them one changed.
var changeTells = kit.Tells(eventChanged, ID, kit.ListsTopic, "dashboard", "visibility", "modules", "calendar", "today")

// Routes are the module's endpoints.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("list-project-templates", http.MethodGet, "/projects/templates",
		"The templates a project is made from", "Projects", auth.CapWall), s.templates)
	huma.Register(api, kit.Op("list-projects", http.MethodGet, "/projects",
		"The projects the reader may see, going first", "Projects", auth.CapWall), s.list)
	huma.Register(api, kit.Op("make-project", http.MethodPost, "/projects", "Make a project from a template",
		"Projects", auth.CapParent, kit.Status(http.StatusCreated),
		kit.Describe("Parents only. Makes the project, an empty board and a list filled from the template's rows "+
			"in one transaction, each shown to everyone or to the parents alone. With wantsDinner and a template that "+
			"has a dinner, plans a dinner titled with its name on its day in the same transaction, unless the night "+
			"already has one, which is kept. When Meals is off or cannot plan that day, the project is still made and "+
			"notMade says dinner. 422 for a start time without an end, or an end not after the start."),
		kit.Tells(eventMade, ID, kit.ListsTopic, "dashboard", "visibility", "modules", "calendar", "meals", "today")), s.make)
	huma.Register(api, kit.Op("set-project-state", http.MethodPut, "/projects/{id}/state",
		"Say a project is over or going again", "Projects", auth.CapParent,
		kit.Describe("Parents only. Over puts the project's board and list away and takes its day off the calendar; going "+
			"brings them back. Nothing is deleted, and its dinner stays on the meal plan either way."),
		kit.Tells(eventState, ID, kit.ListsTopic, "dashboard", "modules", "calendar")), s.setState)
	huma.Register(api, kit.Op("change-project", http.MethodPatch, "/projects/{id}",
		"Rename a project, move its day or change its hours", "Projects", auth.CapParent,
		kit.Describe("Parents only. A new name renames its board too, and its list when the list still had the "+
			"project's name. Moving the day from one date to another moves every open row of its list that has a day "+
			"by as many days, in the same transaction; done rows and rows with no day stay, and rowsMoved counts the "+
			"rest. Giving a day to a project with none, or clearing it, moves nothing. Clearing the day clears its "+
			"hours. Its dinner stays on the night it was planned for. 422 for clearDay beside day, clearTime beside "+
			"a time, hours without a day, or a start without an end."),
		changeTells), s.change)
	s.templateRoutes(api)
	s.listRoutes(api)
	s.goalRoutes(api)
	s.guestRoutes(api)
	s.moneyRoutes(api)
}

type templatesOutput struct {
	Body wire.ProjectTemplates
}

func (s *Service) templates(ctx context.Context, _ *struct{}) (*templatesOutput, error) {
	rows, err := listTemplates(ctx, s.deps.DB, auth.From(ctx).Parent())
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := make([]wire.ProjectTemplate, len(rows))
	for i := range rows {
		t := &rows[i]
		out[i] = wire.ProjectTemplate{
			ID: t.id, Name: t.name, Blurb: t.blurb, DayLabel: dayLabel(t.dayMeans),
			IsSaved: t.isSaved, Rows: t.rows, HasDinner: t.hasDinner, Key: t.key, Notes: t.notes,
		}
	}
	return &templatesOutput{Body: wire.ProjectTemplates{Templates: out}}, nil
}

type listOutput struct {
	Body wire.Projects
}

func (s *Service) list(ctx context.Context, _ *struct{}) (*listOutput, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	rows, err := listProjects(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	chains := make([][]string, len(rows))
	for i := range rows {
		chains[i] = projectChain(rows[i].id)
	}
	if err := sight.Prepare(chains...); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	rows = slices.DeleteFunc(rows, func(p projectRow) bool { return !sight.Can(true, projectChain(p.id)...) })
	held := make([]*projectRow, len(rows))
	for i := range rows {
		held[i] = &rows[i]
	}
	if err := s.named(ctx, s.deps.DB, held...); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := make([]wire.Project, len(rows))
	for i := range rows {
		out[i] = projectFor(&rows[i], auth.From(ctx).Parent())
	}
	return &listOutput{Body: wire.Projects{Projects: out}}, nil
}

type makeInput struct {
	Body wire.ProjectNew
}

type projectOutput struct {
	Body wire.Project
}

func (s *Service) make(ctx context.Context, in *makeInput) (*projectOutput, error) {
	p, err := s.makeProject(ctx, &in.Body)
	if err == nil {
		err = s.named(ctx, s.deps.DB, &p)
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &projectOutput{Body: projectFor(&p, auth.From(ctx).Parent())}, nil
}

// makeProject keeps the project, its people, its board, its list and who
// sees each in one transaction: all of them or none.
func (s *Service) makeProject(ctx context.Context, in *wire.ProjectNew) (projectRow, error) {
	return s.makeProjectWith(ctx, in, makers{
		board: s.boards.MakeTx,
		list:  s.lists.MakeTx,
		show: func(ctx context.Context, tx store.Tx, a kit.Audience, chain ...string) error {
			return kit.Show(ctx, tx, a, true, chain...)
		},
	})
}

// makers make a project's board, list and rule on who sees it: the kit's
// entries in a parent's request, the kit's start entries in the seed, which
// runs with nobody signed in and no request (seed.go).
type makers struct {
	board func(ctx context.Context, tx store.Tx, m *kit.MakeBoard) (store.MadeBoard, error)
	list  func(ctx context.Context, tx store.Tx, m *kit.MakeList) (store.List, error)
	show  func(ctx context.Context, tx store.Tx, a kit.Audience, chain ...string) error
}

// tasksList is the list a project of name starts with, its rows from the
// template's items counted back from day, or with no day when it is nil.
func tasksList(name string, day *dates.Date, who kit.Audience, items []templateItem, to []int64) *kit.MakeList {
	rows := rowsFrom(items, day, to)
	return &kit.MakeList{
		Name: name, Kind: TasksKind, WhoAdds: store.ListAddAnyone,
		Fields: []home.ListField{home.ListNote, home.ListDay, home.ListPerson},
		Ticks:  true, Audience: who, Rows: rows,
	}
}

// rowsFrom is list rows from a template's items counted back from day, or
// with no day when it is nil, each handed to the person in to at its place,
// or to nobody when to is nil.
func rowsFrom(items []templateItem, day *dates.Date, to []int64) []kit.ListRow {
	rows := make([]kit.ListRow, len(items))
	for i := range items {
		rows[i] = kit.ListRow{Name: items[i].title, Note: items[i].note}
		if to != nil {
			rows[i].PersonID = to[i]
		}
		if day != nil {
			due := day.AddDays(-items[i].daysBefore)
			rows[i].Day = &due
		}
	}
	return rows
}

// helper is someone picked for a project, as the hand-out reads them.
type helper struct {
	id     int64
	parent bool
}

// helpersOf is the people picked, in the order sent, once each. Someone not
// active in the family is left out: nothing is handed to them.
func helpersOf(people []store.Person, picked []int64) []helper {
	byID := make(map[int64]store.Person, len(people))
	for i := range people {
		byID[people[i].ID] = people[i]
	}
	out := make([]helper, 0, len(picked))
	seen := map[int64]bool{}
	for _, id := range picked {
		p, ok := byID[id]
		if !ok || !p.Active || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, helper{id: id, parent: p.Role == "parent"})
	}
	return out
}

// handOut is whom each of a template's rows goes to, 0 for nobody. Rows for
// anyone go round the helpers in the order they were picked; rows for a
// parent go round the parents among them, or to the parent making the
// project when none was picked. A row goes only to someone who sees the
// project: on one for the parents alone, a kid among the helpers is passed
// over. With nobody picked, no row has a person. The same picks always give
// the same hand-out.
func handOut(items []templateItem, picked int, helpers []helper, everyone bool, maker int64) []int64 {
	to := make([]int64, len(items))
	if picked == 0 {
		return to
	}
	var anyone, parents []int64
	for _, h := range helpers {
		if h.parent || everyone {
			anyone = append(anyone, h.id)
		}
		if h.parent {
			parents = append(parents, h.id)
		}
	}
	var nextAnyone, nextParent int
	for i := range items {
		switch {
		case items[i].who == whoParent && len(parents) > 0:
			to[i] = parents[nextParent%len(parents)]
			nextParent++
		case items[i].who == whoParent:
			to[i] = maker
		case len(anyone) > 0:
			to[i] = anyone[nextAnyone%len(anyone)]
			nextAnyone++
		}
	}
	return to
}

// audience is who a project, its board and its list are shown to.
func audience(forEveryone bool) kit.Audience {
	if forEveryone {
		return kit.Everyone()
	}
	return kit.ParentsOnly()
}

// dayAsked is the day a write sends, nil for none.
func dayAsked(in *string) (*dates.Date, error) {
	if in == nil {
		return nil, nil
	}
	day, err := dates.Parse(*in)
	if err != nil {
		return nil, kit.Invalid("That day is not a date.")
	}
	return &day, nil
}

func (s *Service) makeProjectWith(ctx context.Context, in *wire.ProjectNew, mk makers) (projectRow, error) {
	day, err := dayAsked(in.Day)
	if err != nil {
		return projectRow{}, err
	}
	name := kit.PlainTextMax(in.Name, 60)
	if name == "" {
		return projectRow{}, kit.Invalid("A project needs a name.")
	}
	start, end, err := hours(in.StartTime, in.EndTime)
	if err != nil {
		return projectRow{}, err
	}
	if day == nil && start != nil {
		return projectRow{}, kit.Invalid("Hours need a day.")
	}
	who := audience(in.IsForEveryone)
	madeBy, _ := kit.Actor(ctx)
	var made projectRow
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		t, err := getTemplate(ctx, tx, in.TemplateID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return kit.Invalid("That template is not there.")
			}
			return err
		}
		lists, err := listTemplateLists(ctx, tx, t.id)
		if err != nil {
			return err
		}
		if len(lists) == 0 || !lists[0].isTasks {
			return fmt.Errorf("template %d has no tasks list", t.id)
		}
		items := lists[0].items
		// The board and the list sit under the project, so its id comes
		// first: who sees the project is who sees all three.
		id, err := nextProjectID(ctx, tx)
		if err != nil {
			return err
		}
		under := projectThing(id)
		board, err := mk.board(ctx, tx, &kit.MakeBoard{Key: boardKey(name), Name: name, Under: under})
		if err != nil {
			return err
		}
		people, err := s.deps.DB.PeopleListTx(ctx, tx)
		if err != nil {
			return err
		}
		to := handOut(items, len(in.PersonIDs), helpersOf(people, in.PersonIDs), in.IsForEveryone, madeBy)
		tasks := tasksList(name, day, who, items, to)
		tasks.Under = under
		list, err := mk.list(ctx, tx, tasks)
		if err != nil {
			return err
		}
		var dinner *string
		var dinnerDay *dates.Date
		if in.WantsDinner && t.hasDinner {
			if dinner, err = s.planDinner(ctx, tx, day, madeBy); err != nil {
				return err
			}
			if *dinner != dinnerNotMade {
				dinnerDay = day
			}
		}
		err = createProject(ctx, tx, &newProject{
			id: id, name: name, day: day, templateID: t.id, boardKey: board.Key, listID: list.ID,
			isForEveryone: in.IsForEveryone, startTime: start, endTime: end, dinner: dinner, dinnerDay: dinnerDay,
			madeBy: madeBy, personIDs: in.PersonIDs,
		})
		if err != nil {
			if errors.Is(err, store.ErrReferenced) {
				return kit.Invalid("Someone on that project is not in the family.")
			}
			return err
		}
		// Each other list's rows are handed to nobody: see docs/projects.md.
		owner := &projectRow{id: id, isForEveryone: in.IsForEveryone}
		for i := range lists[1:] {
			l := &lists[1+i]
			if _, err := addProjectList(ctx, tx, mk.list, owner, l.name, l.usesPrice, rowsFrom(l.items, day, nil)); err != nil {
				return err
			}
		}
		if err := mk.show(ctx, tx, who, projectChain(id)...); err != nil {
			return err
		}
		made, err = getProject(ctx, tx, id)
		return err
	})
	if err != nil {
		return projectRow{}, fmt.Errorf("projects: make: %w", err)
	}
	return made, nil
}

// hours reads a project's start and end: both or neither, the end after
// the start.
func hours(start, end *string) (from, to *dates.TimeOfDay, err error) {
	if (start == nil) != (end == nil) {
		return nil, nil, kit.Invalid("Give a start and an end time, or neither.")
	}
	if start == nil {
		return nil, nil, nil
	}
	f, err := dates.ParseTimeOfDay(*start)
	if err != nil {
		return nil, nil, kit.Invalid("The start time must be HH:MM.")
	}
	e, err := dates.ParseTimeOfDay(*end)
	if err != nil {
		return nil, nil, kit.Invalid("The end time must be HH:MM.")
	}
	if e.Minutes() <= f.Minutes() {
		return nil, nil, kit.Invalid("The end time must be after the start.")
	}
	return &f, &e, nil
}

// Dinner is what came of asking for a project's dinner, as the projects
// table keeps it.
const (
	dinnerPlanned = "planned"
	dinnerKept    = "kept"
	dinnerNotMade = "not_made"
)

// planDinner asks the meal plan for a dinner on day inside tx, so a project
// that fails leaves no dinner behind. It gives the meal plan the day alone,
// never the project's name: the family reads the meal plan. Meals off, a day
// it does not plan, or no day at all is not a failure: the project is made
// and says the dinner was not.
func (s *Service) planDinner(ctx context.Context, tx store.Tx, day *dates.Date, by int64) (*string, error) {
	answer := home.NightOff
	if day != nil && s.deps.Src != nil && s.deps.Src.Planner != nil {
		var err error
		if answer, err = s.deps.Src.Planner.PlanNightTx(ctx, tx, *day, by); err != nil {
			return nil, err
		}
	}
	out := dinnerNotMade
	switch answer {
	case home.NightPlanned:
		out = dinnerPlanned
	case home.NightKept:
		out = dinnerKept
	case home.NightOff, home.NightOutOfReach:
	}
	return &out, nil
}

// Dates puts each going project the viewer may see on the calendar, on its
// day: the whole day, or its hours in the household's zone. A project that
// is over is not on it. A service token is told of none.
func (s *Service) Dates(ctx context.Context, from, to dates.Date, viewer auth.Principal) ([]home.Event, error) {
	if viewer.Kind == auth.KindService {
		return nil, nil
	}
	rows, err := listGoingBetween(ctx, s.deps.DB, from, to)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	sight, err := kit.SeesAs(ctx, s.deps.DB, viewer)
	if err != nil {
		return nil, fmt.Errorf("projects: dates: %w", err)
	}
	chains := make([][]string, len(rows))
	for i := range rows {
		chains[i] = projectChain(rows[i].id)
	}
	if err := sight.Prepare(chains...); err != nil {
		return nil, fmt.Errorf("projects: dates: %w", err)
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, fmt.Errorf("projects: dates: %w", err)
	}
	out := make([]home.Event, 0, len(rows))
	for i := range rows {
		p := &rows[i]
		if p.day == nil || !sight.Can(true, projectChain(p.id)...) {
			continue
		}
		day := *p.day
		e := home.Event{
			ID: "project-" + strconv.FormatInt(p.id, 10), Title: p.name,
			Start: day.Start(local.Loc), End: day.AddDays(1).Start(local.Loc), AllDay: true,
			Family: len(p.personIDs) == 0, ShowInWeek: true, Display: "normal", Kind: "project",
			PersonIDs: slices.Clone(p.personIDs), DayLabel: day.Long(), Page: s.boards.Page(p.boardKey),
		}
		if e.PersonIDs == nil {
			e.PersonIDs = []int64{}
		}
		if p.startTime != nil && p.endTime != nil {
			e.Start, e.End, e.AllDay = day.AtTime(local.Loc, *p.startTime), day.AtTime(local.Loc, *p.endTime), false
		}
		e.TimeLabel, e.StartLabel = dates.WhenWords(e.Start, e.End, e.AllDay)
		out = append(out, e)
	}
	return out, nil
}

type stateInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The project's id."`
	Body wire.ProjectState
}

func (s *Service) setState(ctx context.Context, in *stateInput) (*projectOutput, error) {
	p, err := s.putState(ctx, in.ID, in.Body.State == "over")
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &projectOutput{Body: projectFor(&p, auth.From(ctx).Parent())}, nil
}

// putState puts a project and its board and list away (over) or brings all
// three back. A project the reader may not see answers as one not there.
func (s *Service) putState(ctx context.Context, id int64, over bool) (projectRow, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return projectRow{}, fmt.Errorf("projects: state %d: %w", id, err)
	}
	if !sight.Can(true, projectChain(id)...) {
		return projectRow{}, fmt.Errorf("projects: state %d: %w", id, store.ErrNotFound)
	}
	var out projectRow
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		p, err := getProjectForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		if (p.state == "over") == over {
			out = p
			return nil
		}
		if over {
			at := tx.Now()
			err = s.putAway(ctx, tx, &p, &at)
		} else {
			err = s.putAway(ctx, tx, &p, nil)
		}
		if err != nil {
			return err
		}
		out, err = getProject(ctx, tx, id)
		return err
	})
	if err == nil {
		err = s.named(ctx, s.deps.DB, &out)
	}
	if err != nil {
		return projectRow{}, fmt.Errorf("projects: state %d: %w", id, err)
	}
	return out, nil
}

// putAway is the writes of a state change, the project's, its board's and
// each of its lists', at nil bringing back.
func (s *Service) putAway(ctx context.Context, tx store.Tx, p *projectRow, at *time.Time) error {
	if err := setProjectState(ctx, tx, p.id, at); err != nil {
		return err
	}
	if at == nil {
		if err := s.boards.BringBackTx(ctx, tx, p.boardKey); err != nil {
			return err
		}
		for _, l := range p.lists {
			if err := s.lists.BringBackTx(ctx, tx, l.id); err != nil {
				return err
			}
		}
		return nil
	}
	if err := s.boards.ArchiveTx(ctx, tx, p.boardKey); err != nil {
		return err
	}
	for _, l := range p.lists {
		if err := s.lists.ArchiveTx(ctx, tx, l.id); err != nil {
			return err
		}
	}
	return nil
}

// projectFor is p on the wire; a parent also hears of its put-away lists.
func projectFor(p *projectRow, parent bool) wire.Project {
	people := p.personIDs
	if people == nil {
		people = []int64{}
	}
	out := wire.Project{
		ID: p.id, Name: p.name, PersonIDs: people,
		TemplateID: p.templateID, TemplateKey: p.templateKey, BoardKey: p.boardKey, Lists: listsFor(p.lists),
		State: p.state, IsForEveryone: p.isForEveryone,
	}
	for _, id := range p.goals {
		out.Goals = append(out.Goals, wire.ProjectGoal{SeriesID: id})
	}
	for _, c := range p.guests {
		out.Guests = append(out.Guests, wire.ProjectGuest{ContactID: c.ID, Name: c.Name})
	}
	if parent {
		if p.money != nil {
			out.Money = &wire.ProjectMoney{Ref: p.money.ref, IsGone: p.money.gone}
		}
		for _, l := range p.putAway {
			out.PutAwayLists = append(out.PutAwayLists, wire.ProjectListAway{ListID: l.id, Name: l.name})
		}
	}
	if p.day != nil {
		day, label := p.day.String(), dayLabel(p.dayMeans)
		out.Day, out.DayLabel = &day, &label
		if p.startTime != nil && p.endTime != nil {
			start, end := p.startTime.String(), p.endTime.String()
			// The words are the calendar's; the day and zone do not change
			// them, only the clock does.
			span, _ := dates.WhenWords(p.day.AtTime(time.UTC, *p.startTime), p.day.AtTime(time.UTC, *p.endTime), false)
			out.StartTime, out.EndTime, out.TimeLabel = &start, &end, &span
		}
	}
	if p.dinner != nil {
		switch *p.dinner {
		case dinnerPlanned, dinnerKept:
			if p.dinnerDay != nil {
				out.Dinner = &wire.ProjectDinner{Date: p.dinnerDay.String(), WasAlreadyPlanned: *p.dinner == dinnerKept}
			}
		case dinnerNotMade:
			out.NotMade = []string{"dinner"}
		}
	}
	return out
}

// dayLabel is what a template's day means, as a screen says it.
func dayLabel(means string) string {
	if means == "by" {
		return "Done by"
	}
	return "On"
}

// boardKey is the board key a project's name asks for: project-<words>. The
// kit makes it free with -2, -3 and so on.
func boardKey(name string) string {
	var b strings.Builder
	b.WriteString("project")
	dash := true
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			if dash {
				b.WriteByte('-')
				dash = false
			}
			b.WriteRune(r)
		default:
			dash = true
		}
		if b.Len() >= 40 {
			break
		}
	}
	return b.String()
}
