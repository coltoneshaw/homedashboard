package tasks

import (
	"context"
	"errors"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// seedTodo is one sample to-do. Whose it is and who made it are names, looked
// up among the sample family; an empty made-by means the person made it.
type seedTodo struct {
	title, note string
	who, by     string
	// dueIn is the day it is due, in days from the seed day; nil for no day.
	dueIn *int
	// doneBy, when set, ticked it on the seed day.
	doneBy string
}

func dueIn(days int) *int { return &days }

// seedTodos are the sample family's plain to-dos: a few each, some due soon,
// one late, one with a note, one a parent gave a kid, one a kid made, and one
// ticked today. They are generic household things.
var seedTodos = []seedTodo{
	{title: "Call the dentist", who: "Alex", dueIn: dueIn(2)},
	{title: "Return library books", note: "Two are from August.", who: "Alex", dueIn: dueIn(-1)},
	{title: "Pack the swim bag", note: "Towels, goggles and a spare hat.", who: "Jo", dueIn: dueIn(0)},
	{title: "Practice the spelling words", who: "Fi", by: "Alex", dueIn: dueIn(0)},
	{title: "Water the plants", who: "Fi", doneBy: "Fi"},
	{title: "Find the blue scarf", who: "Wren", by: "Wren", dueIn: dueIn(2)},
	{title: "Pick a book for bedtime", who: "Wren", by: "Jo"},
}

// Seed writes the sample to-dos for make seed. A to-do a person already has
// under the same title is left alone, so a second seed adds nothing.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	ids, err := familyIDs(ctx, env)
	if err != nil {
		return err
	}
	at := env.Clock.Now()
	for i := range seedTodos {
		row := &seedTodos[i]
		person, ok := ids[row.who]
		if !ok {
			return fmt.Errorf("tasks: seed: no person named %s", row.who)
		}
		_, err := taskByTitle(ctx, env.DB, person, row.title)
		switch {
		case err == nil:
			continue
		case !errors.Is(err, store.ErrNotFound):
			return fmt.Errorf("tasks: seed: %w", err)
		}
		t := task{Title: row.title, Note: row.note, PersonID: person}
		if row.by != "" {
			by, ok := ids[row.by]
			if !ok {
				return fmt.Errorf("tasks: seed: no person named %s", row.by)
			}
			t.CreatedBy = &by
		} else {
			t.CreatedBy = &person
		}
		if row.dueIn != nil {
			d := env.Today.AddDays(*row.dueIn)
			t.DueOn = &d
		}
		made, err := createTask(ctx, env.DB, t, at)
		if err != nil {
			return fmt.Errorf("tasks: seed: %w", err)
		}
		// Given over the last few days, in the evening.
		env.Log(kit.SeedEntry(ID, env.At(env.Today.AddDays(-1-i%3), 18, 5*i), *t.CreatedBy, givenLine(&made)))
		if row.doneBy != "" {
			by, ok := ids[row.doneBy]
			if !ok {
				return fmt.Errorf("tasks: seed: no person named %s", row.doneBy)
			}
			if _, err := tickTask(ctx, env.DB, made.ID, env.Today, by, at); err != nil {
				return fmt.Errorf("tasks: seed: %w", err)
			}
			env.Log(kit.SeedEntry(ID, env.At(env.Today, 7, 40), by, tickLine(&made, true)))
		}
	}
	return nil
}

// familyIDs maps the sample people's names to their ids.
func familyIDs(ctx context.Context, env *seed.Env) (map[string]int64, error) {
	people, err := env.DB.PeopleList(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("tasks: seed: %w", err)
	}
	ids := make(map[string]int64, len(people))
	for i := range people {
		ids[people[i].Name] = people[i].ID
	}
	return ids, nil
}
