package meals

import (
	"context"
	"errors"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Seed writes the sample dinners for make seed, straight through Upsert and
// not through Mealie, so a seeded wall shows dinners with nothing else
// running. They are saved as the sync would save them (the stand-in Mealie
// holds the same ones, with the same ids and times), so a sync that does run
// finds them current and writes nothing. The cook and the prep steps are
// ours, and are written only for a dinner that is new: a second seed adds
// nothing.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	people, err := env.DB.PeopleList(ctx, true)
	if err != nil {
		return fmt.Errorf("meals: seed: %w", err)
	}
	ids := make(map[string]int64, len(people))
	for i := range people {
		ids[people[i].Name] = people[i].ID
	}
	for n := range dinners {
		d := &dinners[n]
		m := d.mealie(n)
		src := toSource(&m, mealieTime(m.UpdatedAt))
		_, err := recipeBySource(ctx, env.DB, src.SourceID)
		fresh := errors.Is(err, store.ErrNotFound)
		if err != nil && !fresh {
			return fmt.Errorf("meals: seed: %w", err)
		}
		id, err := Upsert(ctx, env.DB, &src)
		if err != nil {
			return fmt.Errorf("meals: seed: %w", err)
		}
		if !fresh {
			continue
		}
		if d.Cook != "" {
			person, ok := ids[d.Cook]
			if !ok {
				return fmt.Errorf("meals: seed: no person named %s", d.Cook)
			}
			if err := setCook(ctx, env.DB, id, person); err != nil {
				return fmt.Errorf("meals: seed: %w", err)
			}
		}
		for j, pr := range d.prep {
			if err := insertPrep(ctx, env.DB, id, j, pr); err != nil {
				return fmt.Errorf("meals: seed: %w", err)
			}
		}
	}
	return seedPlan(ctx, env, ids)
}

// seedPlan plans the coming seven days from the sample dinners: two days left
// open, one with a title and no recipe, cooks among Alex and Jo. A day that is
// planned already is left as it is, so a second seed changes nothing.
func seedPlan(ctx context.Context, env *seed.Env, people map[string]int64) error {
	type day struct {
		dinner int // index into dinners, -1 for none
		title  string
		cook   string
	}
	week := []day{
		{dinner: 0},
		{dinner: 1},
		{dinner: -1},
		{dinner: -1, title: "Pizza night", cook: "Alex"},
		{dinner: 3, cook: "Jo"},
		{dinner: -1},
		{dinner: 5},
	}
	for i, d := range week {
		if d.dinner < 0 && d.title == "" {
			continue
		}
		on := env.Today.AddDays(i)
		if _, err := plannedOn(ctx, env.DB, on); err == nil {
			continue
		} else if !errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("meals: seed plan: %w", err)
		}
		w := planWrite{On: on, Title: d.title}
		if d.dinner >= 0 {
			r, err := recipeBySource(ctx, env.DB, DinnerID(d.dinner))
			if err != nil {
				return fmt.Errorf("meals: seed plan: %w", err)
			}
			w.RecipeID, w.Title = &r.ID, r.Title
		}
		if d.cook != "" {
			id, ok := people[d.cook]
			if !ok {
				return fmt.Errorf("meals: seed plan: no person named %s", d.cook)
			}
			w.CookPersonID = &id
		}
		if err := savePlanned(ctx, env.DB, &w, env.Clock.Now()); err != nil {
			return fmt.Errorf("meals: seed plan: %w", err)
		}
	}
	return nil
}
