package example

import (
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// plantsThing is the group every plant is in: a rule on it covers them all.
const plantsThing = ID + ".plants"

// plantThing is the id a plant's rule is kept under. It starts with the
// module's id and never changes while the plant is the same plant.
func plantThing(name string) string { return ID + ".plant." + name }

// Things are what a parent can show to some of the family: the plants, each
// after the group it is in. Admin's Visibility page is drawn from this
// list and the platform keeps the rules; the module reads none. Every read
// of a plant asks kit.Sees (list and seen), which is what applies them.
func (s *Service) Things(ctx context.Context) ([]home.Thing, error) {
	rows, err := listPlants(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("example: things: %w", err)
	}
	things := make([]home.Thing, 0, 1+len(rows))
	things = append(things, home.Thing{ID: plantsThing, Name: "Plants", Open: true})
	for _, r := range rows {
		things = append(things, home.Thing{ID: plantThing(r.name), Name: r.name, Parent: plantsThing, Open: true})
	}
	return things, nil
}

// Key is the source's name in the one to-do list.
func (s *Service) Key() string { return "plant" }

// Todos lists a thirsty plant as something for the person who looks after it
// to do, and a plant watered on the day as done. A plant that is the
// family's is nobody's to do and is left out, and so is one the viewer may
// not see.
func (s *Service) Todos(ctx context.Context, q home.TodoQuery) ([]home.Todo, error) {
	sight, err := kit.SeesAs(ctx, s.deps.DB, q.Viewer)
	if err != nil {
		return nil, fmt.Errorf("example: todos: %w", err)
	}
	plants, err := s.plants(ctx)
	if err != nil {
		return nil, err
	}
	var out []home.Todo
	for i, p := range plants {
		if p.OwnerID == 0 || !sight.Can(true, plantThing(p.Name), plantsThing) {
			continue
		}
		days, err := wateredDays(ctx, s.deps.DB, p.Name)
		if err != nil {
			return nil, fmt.Errorf("example: todos: %w", err)
		}
		done := slices.Contains(days, q.Date)
		if !p.IsDry && !done {
			continue
		}
		out = append(out, home.Todo{
			Source: s.Key(), ID: p.Name, Title: "Water " + p.Name, PersonID: p.OwnerID,
			Done: done, Due: home.DueToday, DayPart: home.DayPartAnytime, Order: i,
		})
	}
	return out, nil
}

// SetDone ticks a todo, which waters the plant. An unknown or hidden plant
// is store.ErrNotFound, a tick for a sibling's plant is home.ErrForbidden
// (kit.ActFor), and a rule that says no is a kit.Refuse.
func (s *Service) SetDone(ctx context.Context, id string, on dates.Date, done bool, by auth.Principal, _ int64) (home.TodoChange, error) {
	sight, err := kit.SeesAs(ctx, s.deps.DB, by)
	if err != nil {
		return home.TodoChange{}, fmt.Errorf("example: set done: %w", err)
	}
	plant, err := getPlant(ctx, s.deps.DB, id)
	if err != nil {
		return home.TodoChange{}, fmt.Errorf("example: set done %q: %w", id, err)
	}
	owner := plant.owner
	if !sight.Can(true, plantThing(id), plantsThing) {
		return home.TodoChange{}, fmt.Errorf("example: set done %q: %w", id, store.ErrNotFound)
	}
	if err := kit.ActFor(ctx, owner); err != nil {
		return home.TodoChange{}, fmt.Errorf("example: set done %q: %w", id, err)
	}
	if !done {
		return home.TodoChange{}, kit.Refuse("A watering cannot be taken back.")
	}
	if err := recordWatering(ctx, s.deps.DB, id, s.deps.Clock.Now(), on); err != nil {
		return home.TodoChange{}, err
	}
	if err := kit.Clear(ctx, s.deps, noticeThirsty, id); err != nil {
		return home.TodoChange{}, fmt.Errorf("example: set done: %w", err)
	}
	return home.TodoChange{Todo: home.Todo{Source: s.Key(), ID: id, Title: "Water " + id, PersonID: owner, Done: true}}, nil
}
