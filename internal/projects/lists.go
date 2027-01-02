package projects

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// maxLists is how many lists a project has in use, its tasks list counted.
const maxLists = 6

// maxPutAway is how many put-away lists a project keeps. At the cap a
// parent may put no more away: none is dropped to make room.
const maxPutAway = 20

func (s *Service) listRoutes(api huma.API) {
	huma.Register(api, kit.Op("add-project-list", http.MethodPost, "/projects/{id}/lists",
		"Add a list to a project", "Projects", auth.CapParent, kit.Status(http.StatusCreated),
		kit.Describe("Parents only. A plain list under the project: whoever sees the project sees it, and anyone "+
			"adds to it and ticks it, as on the tasks list. 409 on a project that is over, with 6 lists already, or "+
			"with a list of that name."),
		kit.Tells(eventLists, ID, kit.ListsTopic, "dashboard", "today")), s.addList)
	huma.Register(api, kit.Op("rename-project-list", http.MethodPatch, "/projects/{id}/lists/{listId}",
		"Rename one of a project's lists", "Projects", auth.CapParent,
		kit.Describe("Parents only. 409 on a project that is over or when another of its lists has that name."),
		kit.Tells(eventLists, ID, kit.ListsTopic, "dashboard", "today")), s.renameList)
	huma.Register(api, kit.Op("put-away-project-list", http.MethodDelete, "/projects/{id}/lists/{listId}",
		"Put one of a project's lists away", "Projects", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Describe("Parents only. Puts the list away with its rows: it leaves every screen and the project's "+
			"lists, and is listed in putAwayLists until a parent brings it back. 409 for the tasks list, on a "+
			"project that is over, and when the project keeps 20 put-away lists already."),
		kit.Tells(eventLists, ID, kit.ListsTopic, "dashboard", "today")), s.putAwayList)
	huma.Register(api, kit.Op("bring-back-project-list", http.MethodPost, "/projects/{id}/lists/{listId}/back",
		"Bring back a list put away from a project", "Projects", auth.CapParent,
		kit.Describe("Parents only. The list and its rows come back, after the project's other lists. 409 on a "+
			"project that is over, with 6 lists in use already, or when another of its lists has that name."),
		kit.Tells(eventLists, ID, kit.ListsTopic, "dashboard", "today")), s.bringBackList)
}

type addListInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The project's id."`
	Body wire.ProjectListNew
}

type projectListInput struct {
	ID     int64 `path:"id" minimum:"1" doc:"The project's id."`
	ListID int64 `path:"listId" minimum:"1" doc:"The list's id."`
}

type renameListInput struct {
	ID     int64 `path:"id" minimum:"1" doc:"The project's id."`
	ListID int64 `path:"listId" minimum:"1" doc:"The list's id."`
	Body   wire.ProjectListChange
}

type projectListOutput struct {
	Body wire.ProjectList
}

func (s *Service) addList(ctx context.Context, in *addListInput) (*projectListOutput, error) {
	name, err := listName(in.Body.Name)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var out wire.ProjectList
	err = s.onProjectLists(ctx, in.ID, func(tx store.Tx, p *projectRow) error {
		if len(p.lists) >= maxLists {
			return kit.Refuse(fmt.Sprintf("A project has at most %d lists.", maxLists))
		}
		if p.listNamed(name, 0) != 0 {
			return kit.Refuse("This project has a list with that name.")
		}
		made, err := addProjectList(ctx, tx, s.lists.MakeTx, p, name, in.Body.UsesPrice, nil)
		out = wire.ProjectList{ListID: made.ID, Name: made.Name}
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("projects: add list to %d: %w", in.ID, err))
	}
	return &projectListOutput{Body: out}, nil
}

func (s *Service) renameList(ctx context.Context, in *renameListInput) (*projectListOutput, error) {
	name, err := listName(in.Body.Name)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var out wire.ProjectList
	err = s.onProjectLists(ctx, in.ID, func(tx store.Tx, p *projectRow) error {
		l, ok := p.list(in.ListID)
		if !ok {
			return store.ErrNotFound
		}
		if p.listNamed(name, l.id) != 0 {
			return kit.Refuse("This project has a list with that name.")
		}
		if _, err := s.lists.RenameTx(ctx, tx, l.id, l.name, name); err != nil {
			return err
		}
		out = wire.ProjectList{ListID: l.id, Name: name, IsTasks: l.isTasks}
		return nil
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("projects: rename list %d of %d: %w", in.ListID, in.ID, err))
	}
	return &projectListOutput{Body: out}, nil
}

func (s *Service) putAwayList(ctx context.Context, in *projectListInput) (*struct{}, error) {
	err := s.onProjectLists(ctx, in.ID, func(tx store.Tx, p *projectRow) error {
		l, ok := p.list(in.ListID)
		if !ok {
			return store.ErrNotFound
		}
		if l.isTasks {
			return kit.Refuse("The tasks list stays with its project.")
		}
		if len(p.putAway) >= maxPutAway {
			return kit.Refuse(fmt.Sprintf("A project keeps at most %d put-away lists.", maxPutAway))
		}
		if err := s.lists.ArchiveTx(ctx, tx, l.id); err != nil {
			return err
		}
		return putAwayProjectList(ctx, tx, p.id, l.id)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("projects: put away list %d of %d: %w", in.ListID, in.ID, err))
	}
	return nil, nil
}

func (s *Service) bringBackList(ctx context.Context, in *projectListInput) (*projectListOutput, error) {
	var out wire.ProjectList
	err := s.onProjectLists(ctx, in.ID, func(tx store.Tx, p *projectRow) error {
		var l projectList
		var ok bool
		for _, a := range p.putAway {
			if a.id == in.ListID {
				l, ok = a, true
			}
		}
		if !ok {
			return store.ErrNotFound
		}
		if len(p.lists) >= maxLists {
			return kit.Refuse(fmt.Sprintf("A project has at most %d lists.", maxLists))
		}
		if p.listNamed(l.name, 0) != 0 {
			return kit.Refuse("This project has a list with that name.")
		}
		if err := s.lists.BringBackTx(ctx, tx, l.id); err != nil {
			return err
		}
		out = wire.ProjectList{ListID: l.id, Name: l.name}
		return bringBackProjectList(ctx, tx, p.id, l.id)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("projects: bring back list %d of %d: %w", in.ListID, in.ID, err))
	}
	return &projectListOutput{Body: out}, nil
}

// named fills in the names of each project's lists, from the kit. Call it
// only for projects the reader may see.
func (s *Service) named(ctx context.Context, q store.Querier, rows ...*projectRow) error {
	var ids []int64
	for _, p := range rows {
		for _, l := range p.lists {
			ids = append(ids, l.id)
		}
		for _, l := range p.putAway {
			ids = append(ids, l.id)
		}
	}
	names, err := s.lists.NamesOf(ctx, q, ids)
	if err != nil {
		return err
	}
	for _, p := range rows {
		for i := range p.lists {
			p.lists[i].name = names[p.lists[i].id]
		}
		for i := range p.putAway {
			p.putAway[i].name = names[p.putAway[i].id]
		}
	}
	if err := s.seenGoals(ctx, rows...); err != nil {
		return err
	}
	if err := s.seenGuests(ctx, rows...); err != nil {
		return err
	}
	return s.seenMoney(ctx, rows...)
}

// onProjectLists runs a change to a going project's lists with the project
// held. A project the reader may not see answers as one not there.
func (s *Service) onProjectLists(ctx context.Context, id int64, change func(tx store.Tx, p *projectRow) error) error {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return err
	}
	if !sight.Can(true, projectChain(id)...) {
		return store.ErrNotFound
	}
	return s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		p, err := getProjectForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		if p.state == "over" {
			return kit.Refuse("The project is over. Bring it back first.")
		}
		if err := s.named(ctx, tx, &p); err != nil {
			return err
		}
		return change(tx, &p)
	})
}

// addProjectList makes one more list of p's and links it after the others.
// Every extra list is made the same way: anyone adds, it ticks, and a row
// has a note, a day and a person, and a price when usesPrice. It sits under
// the project, so who sees the project sees it.
func addProjectList(ctx context.Context, tx store.Tx, mk func(context.Context, store.Tx, *kit.MakeList) (store.List, error), p *projectRow, name string, usesPrice bool, rows []kit.ListRow) (store.List, error) {
	fields := []home.ListField{home.ListNote, home.ListDay, home.ListPerson}
	if usesPrice {
		fields = append(fields, home.ListPrice)
	}
	made, err := mk(ctx, tx, &kit.MakeList{
		Name: name, Kind: TasksKind, WhoAdds: store.ListAddAnyone,
		Fields: fields,
		Ticks:  true, Audience: audience(p.isForEveryone), Under: projectThing(p.id),
		Rows: rows,
	})
	if err != nil {
		return store.List{}, err
	}
	return made, linkProjectList(ctx, tx, p.id, made.ID)
}

// listName is a list's name as a project keeps it: trimmed, 1 to 60.
func listName(in string) (string, error) {
	name := kit.PlainTextMax(in, 60)
	if name == "" {
		return "", kit.Invalid("A list needs a name.")
	}
	return name, nil
}

// list is one of the project's lists by its id.
func (p *projectRow) list(id int64) (projectList, bool) {
	for _, l := range p.lists {
		if l.id == id {
			return l, true
		}
	}
	return projectList{}, false
}

// listNamed is the id of the project's list other than but whose name is
// name, case and outer space aside, or 0.
func (p *projectRow) listNamed(name string, but int64) int64 {
	for _, l := range p.lists {
		if l.id != but && strings.EqualFold(strings.TrimSpace(l.name), strings.TrimSpace(name)) {
			return l.id
		}
	}
	return 0
}

// listsFor is a project's lists on the wire.
func listsFor(lists []projectList) []wire.ProjectList {
	out := make([]wire.ProjectList, len(lists))
	for i, l := range lists {
		out[i] = wire.ProjectList{ListID: l.id, Name: l.name, IsTasks: l.isTasks}
	}
	return out
}
