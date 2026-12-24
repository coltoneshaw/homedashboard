package httpapi

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/kit"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerTodos wires what several features share: the one to-do list and
// the star bank. Each reads through internal/home, so none of them knows
// which feature answers.
func (s *Server) registerTodos(api huma.API) {
	huma.Register(api, kit.Op("list-todos", http.MethodGet, "/todos", "Everything there is to do on a day", "Todos",
		auth.CapWall, kit.Describe("Every source's todos for the date, in the order the wall shows them. With personId and the household's today, the response also has that person's list (what is left, overdue, today, coming up, notices): the same number as their face. For any other date the list is left out, because the face is always today's.")),
		s.listTodos)
	huma.Register(api, kit.Op("complete-todo", http.MethodPut, "/todos/{source}/{id}/done", "Tick a todo", "Todos",
		auth.CapWall, kit.Describe("For today, unless a parent asks for an earlier day (422 otherwise). A parent may send personId to tick for that person on their page: they get the stars or the goal entry and the parent is kept as who tapped. Anyone else may only name themselves."), kit.Touches(s.todoTopics()...)),
		s.completeTodo)
	huma.Register(api, kit.Op("reopen-todo", http.MethodDelete, "/todos/{source}/{id}/done", "Un-tick a todo", "Todos",
		auth.CapWall, kit.Describe("Answers 409 when the source refuses, such as stars that are already spent."), kit.Touches(s.todoTopics()...)),
		s.reopenTodo)

	huma.Register(api, kit.Op("get-star-bank", http.MethodGet, "/stars", "The family's star bank", "Stars",
		auth.CapWall), s.getStarBank)
}

// todoTopics are what a tick or an un-tick touches: the to-dos, the stars and
// the people, the chores and the goals, and the module that owns each source
// (home.Sources.TodoModule), so a screen that ticks one reads its own module
// again too: the dinner sheet after a meal prep step. A module's topic is its id.
func (s *Server) todoTopics() []string {
	topics := []string{"todos", "stars", "chores", "goals", "people"}
	for _, source := range s.mods.Deps().Src.Todos {
		module, ok := s.mods.Deps().Src.TodoModule[source.Key()]
		if ok && !slices.Contains(topics, module) {
			topics = append(topics, module)
		}
	}
	return topics
}

// toWireTodo converts a todo for the wire. Every area that sends todos uses
// it.
func toWireTodo(t *home.Todo) wire.Todo {
	out := wire.Todo{
		Source: t.Source, ID: t.ID, Title: t.Title, PersonID: t.PersonID, HelperIDs: t.HelperIDs,
		Done: t.Done, Due: t.Due, Stars: t.Stars, Note: t.Note,
	}
	if out.HelperIDs == nil {
		out.HelperIDs = []int64{}
	}
	if t.Cadence != "" {
		out.Cadence = kit.Ptr(t.Cadence)
	}
	if t.DueOn != nil {
		out.DueOn = kit.Ptr(t.DueOn.String())
	}
	if t.GivenBy != 0 {
		out.GivenBy = kit.Ptr(t.GivenBy)
	}
	out.DoneAt = t.DoneAt
	if t.DoneBy != 0 {
		out.DoneBy = kit.Ptr(t.DoneBy)
	}
	return out
}

// toWireStarBank converts the star bank for the wire. Every area that sends
// the bank uses it.
func toWireStarBank(b home.StarBank) wire.StarBank {
	out := wire.StarBank{
		Balance: b.Balance, SpinCost: b.SpinCost, StarsToSpin: b.StarsToSpin, AddedThisWeek: b.AddedThisWeek, SpentThisWeek: b.SpentThisWeek,
		Lights: make([]wire.StarLight, 0, len(b.Lights)),
	}
	for _, person := range b.Lights {
		light := wire.StarLight{}
		if person != 0 {
			light.PersonID = kit.Ptr(person)
		}
		out.Lights = append(out.Lights, light)
	}
	return out
}

type listTodosInput struct {
	Date     string `query:"date" format:"date" doc:"The local date, as YYYY-MM-DD. Today when left out."`
	PersonID int64  `query:"personId" minimum:"1" doc:"Only this person's todos."`
	Source   string `query:"source" enum:"chore,task,mealPrep,goal" doc:"Only this source's todos."`
}

type todosOutput struct {
	Body wire.TodoList
}

func (s *Server) listTodos(ctx context.Context, in *listTodosInput) (*todosOutput, error) {
	local, err := home.LocalNow(ctx, s.home)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	date := local.Today
	if in.Date != "" {
		if date, err = kit.ParseDate("date", in.Date); err != nil {
			return nil, err
		}
	}
	viewer := auth.From(ctx)
	// A day before today is a parent's, as on GET /chores: the sources answer
	// that day's jobs with owner, done and stars.
	if date.Before(local.Today) && !viewer.Parent() {
		return nil, kit.Fail(ctx, s.log, kit.Refuse("Only a parent can look at another week."))
	}
	// For a person on the household's today the list and the items come from
	// one reading of the sources; any other date has items only.
	wantList := in.PersonID != 0 && date == local.Today
	var todos []home.Todo
	if wantList {
		todos, err = home.ListTodos(ctx, s.home, home.TodoQuery{Date: date, Viewer: viewer}, "")
	} else {
		todos, err = home.ListTodos(ctx, s.home,
			home.TodoQuery{Date: date, PersonID: in.PersonID, Viewer: viewer}, in.Source)
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	// A list never tells a reader an id GET /people does not name: an inactive
	// person is left out as owner, helper, giver and whoever ticked, before
	// anything is grouped.
	people, err := s.db.PeopleList(ctx, true)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	known := make(map[int64]bool, len(people))
	for i := range people {
		known[people[i].ID] = true
	}
	todos = onlyKnown(todos, known)
	var lists map[int64]*home.TodoLists
	if wantList {
		if lists, err = home.TodoListsFrom(ctx, s.home, todos, date, auth.From(ctx)); err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
		todos = slices.DeleteFunc(todos, func(t home.Todo) bool {
			return t.PersonID != in.PersonID || (in.Source != "" && t.Source != in.Source)
		})
	}
	out := &todosOutput{Body: wire.TodoList{Date: kit.Date(date), Items: make([]wire.Todo, 0, len(todos))}}
	for i := range todos {
		out.Body.Items = append(out.Body.Items, toWireTodo(&todos[i]))
	}
	if wantList {
		l := lists[in.PersonID]
		out.Body.List = toWirePersonTodoList(l)
	}
	return out, nil
}

// onlyKnown leaves out the todos of anyone not in known (person 0 is the
// family's, a step nobody in particular has), takes such people
// out of HelperIDs, and clears GivenBy and DoneBy when they name one. It
// changes todos in place and answers what is left.
func onlyKnown(todos []home.Todo, known map[int64]bool) []home.Todo {
	todos = slices.DeleteFunc(todos, func(t home.Todo) bool { return t.PersonID != 0 && !known[t.PersonID] })
	for i := range todos {
		todos[i].HelperIDs = slices.DeleteFunc(slices.Clone(todos[i].HelperIDs), func(id int64) bool { return !known[id] })
		if todos[i].GivenBy != 0 && !known[todos[i].GivenBy] {
			todos[i].GivenBy = 0
		}
		if todos[i].DoneBy != 0 && !known[todos[i].DoneBy] {
			todos[i].DoneBy = 0
		}
	}
	return todos
}

// toWirePersonTodoList converts one person's list; a person with nothing has
// none, and gets empty groups.
func toWirePersonTodoList(l *home.TodoLists) *wire.PersonTodoList {
	if l == nil {
		l = &home.TodoLists{}
	}
	conv := func(in []home.Todo) []wire.Todo {
		out := make([]wire.Todo, 0, len(in))
		for i := range in {
			out = append(out, toWireTodo(&in[i]))
		}
		return out
	}
	out := &wire.PersonTodoList{
		Left: l.Left, Overdue: conv(l.Overdue), Today: conv(l.Today), ComingUp: conv(l.ComingUp),
		Notices: make([]wire.TodoNotice, 0, len(l.Notices)),
	}
	for i := range l.Notices {
		n := &l.Notices[i]
		module, _, _ := strings.Cut(n.Type, ".")
		out.Notices = append(out.Notices, wire.TodoNotice{
			ID: n.ID, Type: n.Type, Module: module, Title: n.Title, Detail: n.Detail, Level: n.Level, Count: n.Count,
		})
	}
	return out
}

type todoDoneInput struct {
	Source string `path:"source" enum:"chore,task,mealPrep,goal" doc:"Which feature the todo comes from."`
	ID     string `path:"id" pattern:"^[0-9]+(-[0-9]+)*$" doc:"The source's own id for the todo."`
	Date   string `query:"date" format:"date" doc:"The local date to tick for. Today unless a parent asks otherwise."`
}

type todoTickInput struct {
	Source string              `path:"source" enum:"chore,task,mealPrep,goal" doc:"Which feature the todo comes from."`
	ID     string              `path:"id" pattern:"^[0-9]+(-[0-9]+)*$" doc:"The source's own id for the todo."`
	Date   string              `query:"date" format:"date" doc:"The local date to tick for. Today unless a parent asks otherwise."`
	Body   *wire.TodoTickInput `required:"false"`
}

type todoResultOutput struct {
	Body wire.TodoResult
}

func (s *Server) setTodoDone(ctx context.Context, in *todoDoneInput, done bool, forID int64) (*todoResultOutput, error) {
	local, err := home.LocalNow(ctx, s.home)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	by := auth.From(ctx)
	date, err := kit.TickDate(in.Date, local.Today, by)
	if err != nil {
		return nil, err
	}
	change, err := home.SetTodoDone(ctx, s.home, in.Source, in.ID, date, done, by, forID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	balance, err := s.db.StarsBalance(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &todoResultOutput{Body: wire.TodoResult{
		Todo: toWireTodo(&change.Todo), StarsAdded: change.StarsAdded, StarBalance: balance,
	}}, nil
}

func (s *Server) completeTodo(ctx context.Context, in *todoTickInput) (*todoResultOutput, error) {
	var forID int64
	if in.Body != nil && in.Body.PersonID != nil {
		forID = *in.Body.PersonID
		// Only a parent names someone else; a signed-in person may name
		// themselves. The bare wall names no one.
		if _, signedIn := kit.Actor(ctx); !signedIn {
			return nil, kit.Fail(ctx, s.log, home.ErrForbidden)
		}
		if err := kit.ActFor(ctx, forID); err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
	}
	return s.setTodoDone(ctx, &todoDoneInput{Source: in.Source, ID: in.ID, Date: in.Date}, true, forID)
}

func (s *Server) reopenTodo(ctx context.Context, in *todoDoneInput) (*todoResultOutput, error) {
	return s.setTodoDone(ctx, in, false, 0)
}

type starBankOutput struct {
	Body wire.StarBank
}

func (s *Server) getStarBank(ctx context.Context, _ *struct{}) (*starBankOutput, error) {
	bank, err := home.Bank(ctx, s.home)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &starBankOutput{Body: toWireStarBank(bank)}, nil
}
