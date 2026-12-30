package meals

import (
	"context"
	"errors"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Seed writes the sample dinners for make seed, straight through Upsert and
// not through Mealie, so a seeded wall shows dinners with nothing else
// running. They are saved as the sync would save them (the stand-in Mealie
// holds the same ones, with the same ids and times), so a sync that does run
// finds them current and writes nothing. The cook and the prep steps are
// ours, and are written only for a dinner that is new: a second seed adds
// nothing. With Mealie connected the dinners carry stand-in ids that mean
// nothing there, so no recipe and no planned dinner is written; the title-only
// day, the groceries and the stock are, as none points at an outside id.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	people, err := env.DB.PeopleList(ctx, true)
	if err != nil {
		return fmt.Errorf("meals: seed: %w", err)
	}
	ids := make(map[string]int64, len(people))
	for i := range people {
		ids[people[i].Name] = people[i].ID
	}
	states, err := kit.IntegrationStates(ctx, s.deps)
	if err != nil {
		return fmt.Errorf("meals: seed: %w", err)
	}
	live := states[MealieKey] == kit.IntegrationConnected
	for n := range dinners {
		if live {
			break
		}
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
		if err := seedImage(ctx, env, id, n); err != nil {
			return err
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
	if err := seedPlan(ctx, env, ids, live); err != nil {
		return err
	}
	if err := s.seedGroceries(ctx, env, ids); err != nil {
		return err
	}
	if err := seedStock(ctx, env); err != nil {
		return fmt.Errorf("meals: seed stock: %w", err)
	}
	return nil
}

// seedPlan plans the household's week, Monday to Sunday around today, and the
// first three days of the next week, from the sample dinners: three days left
// open, one with a title and no recipe, cooks among Alex and Jo. A day that is
// planned already is left as it is, so a second seed changes nothing.
func seedPlan(ctx context.Context, env *seed.Env, people map[string]int64, live bool) error {
	type day struct {
		dinner int // index into dinners, -1 for none
		title  string
		cook   string
	}
	// Offsets from the Monday of this week: Monday to Sunday, then the next
	// Monday to Wednesday.
	week := []day{
		{dinner: 0},
		{dinner: 1},
		{dinner: -1},
		{dinner: -1, title: "Pizza night", cook: "Alex"},
		{dinner: 3, cook: "Jo"},
		{dinner: -1},
		{dinner: 5},
		{dinner: 2},
		{dinner: 4},
		{dinner: -1},
	}
	for i, d := range week {
		if d.dinner < 0 && d.title == "" {
			continue
		}
		if live && d.dinner >= 0 {
			// A live Mealie has its own recipes: none of ours has an id there.
			continue
		}
		on := env.W.AddDays(i)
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
		planID, err := savePlanned(ctx, env.DB, &w, env.Clock.Now())
		if err != nil {
			return fmt.Errorf("meals: seed plan: %w", err)
		}
		if w.RecipeID != nil {
			// The dinner's get-ahead steps go onto its day, as planning does.
			if err := copyPrep(ctx, env.DB, planID, *w.RecipeID, on, env.Today, env.Clock.Now()); err != nil {
				return fmt.Errorf("meals: seed plan: %w", err)
			}
		}
	}
	return nil
}

// seedGroceries puts a short list on the wall: five items, two with a store,
// one ticked, two for sample plan days so a card shows what to buy. Each is
// added through the list as the one who added it would, and one with nobody
// as a parent's service token would. Nothing is added when the list has
// items already, so a second seed changes nothing.
func (s *Service) seedGroceries(ctx context.Context, env *seed.Env, people map[string]int64) error {
	lists := kit.Lists(s.deps)
	nobody := auth.With(ctx, auth.Identity{Principal: auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin}})
	list, err := s.theList(nobody)
	if err != nil {
		return fmt.Errorf("meals: seed groceries: %w", err)
	}
	_, have, err := lists.Items(nobody, list)
	if err != nil {
		return fmt.Errorf("meals: seed groceries: %w", err)
	}
	if len(have) > 0 {
		return nil
	}
	day := func(offset int) *dates.Date { d := env.Today.AddDays(offset); return &d }
	items := []struct {
		row    kit.ListRow
		by     string
		ticked bool
	}{
		{row: kit.ListRow{Name: "Milk", Unit: "gallon", Label: "Costco", Amount: "1"}, by: "Jo"},
		{row: kit.ListRow{Name: "Carrots", Unit: "lb", Amount: "1.5", Day: day(0)}},
		{row: kit.ListRow{Name: "Beef", Unit: "lb", Label: "Butcher", Amount: "2", Day: day(1)}, by: "Alex"},
		{row: kit.ListRow{Name: "Paper towels"}},
		{row: kit.ListRow{Name: "Bananas", Amount: "6"}, by: "Jo", ticked: true},
	}
	for i := range items {
		it := &items[i]
		by := nobody
		if id, ok := people[it.by]; ok {
			by = auth.With(ctx, auth.Identity{Principal: auth.Principal{Kind: auth.KindPIN, PersonID: id, Role: auth.RoleParent}})
		}
		put, _, err := lists.Add(by, list, &it.row)
		if err != nil {
			return fmt.Errorf("meals: seed groceries: %w", err)
		}
		if it.ticked {
			if err := lists.Tick(by, list, put.ID); err != nil {
				return fmt.Errorf("meals: seed groceries: %w", err)
			}
		}
	}
	return nil
}

// seedImage keeps the drawn picture of a sample dinner as the sync would have
// kept it after the first ask, under the token the recipe carries, so the
// route serves it with Mealie not running. A second seed writes the same.
func seedImage(ctx context.Context, env *seed.Env, id int64, n int) error {
	token := SampleImageToken(n)
	if token == "" {
		return nil
	}
	for _, size := range []string{"card", "full"} {
		raw, err := SampleImage(n, size == "full")
		if err != nil {
			return fmt.Errorf("meals: seed: %w", err)
		}
		k := keptImage{Token: token, ContentType: imageKind(raw), Bytes: raw, FetchedAt: env.Clock.Now()}
		if err := putImage(ctx, env.DB, id, size, &k); err != nil {
			return fmt.Errorf("meals: seed: %w", err)
		}
	}
	return nil
}
