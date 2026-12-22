package httpapi

import (
	"context"
	"net/http"

	"github.com/coltoneshaw/homedashboard/internal/kit"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerTodos wires what several features share: the one to-do list and
// the star bank. Each reads through internal/home, so none of them knows
// which feature answers.
func (s *Server) registerTodos(api huma.API) {
	huma.Register(api, kit.Op("list-todos", http.MethodGet, "/todos", "Everything there is to do on a day", "Todos",
		auth.CapWall, kit.Describe("Every source's todos for the date, in the order the wall shows them.")),
		s.listTodos)
	huma.Register(api, kit.Op("complete-todo", http.MethodPut, "/todos/{source}/{id}/done", "Tick a todo", "Todos",
		auth.CapWall, kit.Describe("For today, unless a parent asks for an earlier day (422 otherwise)."), kit.Touches("todos", "stars")),
		s.completeTodo)
	huma.Register(api, kit.Op("reopen-todo", http.MethodDelete, "/todos/{source}/{id}/done", "Un-tick a todo", "Todos",
		auth.CapWall, kit.Describe("Answers 409 when the source refuses, such as stars that are already spent."), kit.Touches("todos", "stars")),
		s.reopenTodo)

	huma.Register(api, kit.Op("get-star-bank", http.MethodGet, "/stars", "The family's star bank", "Stars",
		auth.CapWall), s.getStarBank)
}

// toWireTodo converts a todo for the wire. Every area that sends todos uses
// it.
func toWireTodo(t *home.Todo) wire.Todo {
	out := wire.Todo{
		Source: t.Source, ID: t.ID, Title: t.Title, PersonID: t.PersonID, HelperIDs: t.HelperIDs,
		Done: t.Done, Due: t.Due, Stars: t.Stars, Note: t.Note,
		IsPersonNeeded: t.NeedsPerson, OwnerIDs: t.OwnerIDs,
	}
	if out.OwnerIDs == nil {
		out.OwnerIDs = []int64{}
	}
	if out.HelperIDs == nil {
		out.HelperIDs = []int64{}
	}
	if t.Cadence != "" {
		out.Cadence = kit.Ptr(t.Cadence)
	}
	return out
}

// toWireStarBank converts the star bank for the wire. Every area that sends
// the bank uses it.
func toWireStarBank(b home.StarBank) wire.StarBank {
	out := wire.StarBank{
		Balance: b.Balance, SpinCost: b.SpinCost, StarsToSpin: b.StarsToSpin, AddedThisWeek: b.AddedThisWeek,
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
	todos, err := home.ListTodos(ctx, s.home,
		home.TodoQuery{Date: date, PersonID: in.PersonID, Viewer: auth.From(ctx)}, in.Source)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := &todosOutput{Body: wire.TodoList{Date: kit.Date(date), Items: make([]wire.Todo, 0, len(todos))}}
	for i := range todos {
		out.Body.Items = append(out.Body.Items, toWireTodo(&todos[i]))
	}
	return out, nil
}

type todoDoneInput struct {
	Source   string `path:"source" enum:"chore,task,mealPrep,goal" doc:"Which feature the todo comes from."`
	ID       string `path:"id" pattern:"^[0-9]+(-[0-9]+)*$" doc:"The source's own id for the todo."`
	Date     string `query:"date" format:"date" doc:"The local date to tick for. Today unless a parent asks otherwise."`
	PersonID int64  `query:"personId" minimum:"1" doc:"Who ticked it, for a to-do that needs a person. Left out when nobody was named."`
}

type todoResultOutput struct {
	Body wire.TodoResult
}

// todoDate applies the rule for which day a tick may be for. Anyone may tick
// for today. A parent may also tick for an earlier day. Nobody may tick for a
// day that has not come: completions are unique per period, so without this
// an enrolled browser could tick the same chore for other weeks and earn a
// star each time.
func todoDate(requested string, today dates.Date, by auth.Principal) (dates.Date, error) {
	if requested == "" {
		return today, nil
	}
	date, err := kit.ParseDate("date", requested)
	if err != nil {
		return dates.Date{}, err
	}
	switch {
	case date == today:
		return date, nil
	case date.After(today):
		return dates.Date{}, huma.Error422UnprocessableEntity("date cannot be after today")
	case !by.Parent():
		return dates.Date{}, huma.Error422UnprocessableEntity("Only a parent can tick for another day.")
	default:
		return date, nil
	}
}

func (s *Server) setTodoDone(ctx context.Context, in *todoDoneInput, done bool) (*todoResultOutput, error) {
	local, err := home.LocalNow(ctx, s.home)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	by := auth.From(ctx)
	date, err := todoDate(in.Date, local.Today, by)
	if err != nil {
		return nil, err
	}
	change, err := home.SetTodoDone(ctx, s.home, in.Source, in.ID, date, done, in.PersonID, by)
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

func (s *Server) completeTodo(ctx context.Context, in *todoDoneInput) (*todoResultOutput, error) {
	return s.setTodoDone(ctx, in, true)
}

func (s *Server) reopenTodo(ctx context.Context, in *todoDoneInput) (*todoResultOutput, error) {
	return s.setTodoDone(ctx, in, false)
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
