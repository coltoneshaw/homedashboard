package meals

import (
	"context"
	"errors"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// seedIng is a sample ingredient: milli is its quantity in thousandths, 0 for
// none.
type seedIng struct {
	name  string
	milli int64
	unit  string
}

type seedStep struct {
	text string
	uses []int
}

type seedRecipe struct {
	title                   string
	cook                    string
	servings, prep, cookMin int
	note                    string
	ings                    []seedIng
	steps                   []seedStep
	prepSteps               []prepStep
}

// seedRecipes are six generic dinners.
var seedRecipes = []seedRecipe{
	{
		title: "Sheet pan chicken and peppers", cook: "Alex", servings: 4, prep: 15, cookMin: 35,
		ings: []seedIng{
			{"Chicken thighs", 1500, "lb"},
			{"Bell peppers", 3000, ""},
			{"Red onion", 1000, ""},
			{"Olive oil", 2000, "tbsp"},
			{"Smoked paprika", 1000, "tsp"},
			{"Salt", 0, ""},
		},
		steps: []seedStep{
			{"Heat the oven to 425 degrees.", nil},
			{"Slice the peppers and onion and toss with the oil, paprika and salt.", []int{1, 2, 3, 4, 5}},
			{"Lay the chicken on top and roast for 35 minutes.", []int{0}},
		},
		prepSteps: []prepStep{{Text: "Thaw the chicken in the fridge", DaysBefore: 1}},
	},
	{
		title: "Spaghetti and meatballs", cook: "Jo", servings: 6, prep: 20, cookMin: 40,
		ings: []seedIng{
			{"Spaghetti", 1000, "lb"},
			{"Ground beef", 1000, "lb"},
			{"Bread crumbs", 500, "cup"},
			{"Egg", 1000, ""},
			{"Tomato sauce", 24000, "oz"},
			{"Parmesan", 500, "cup"},
		},
		steps: []seedStep{
			{"Mix the beef, bread crumbs and egg and roll into balls.", []int{1, 2, 3}},
			{"Brown the meatballs, then simmer them in the sauce for 20 minutes.", []int{4}},
			{"Boil the spaghetti and serve with the sauce and parmesan.", []int{0, 5}},
		},
		prepSteps: []prepStep{{Text: "Take the beef out of the freezer", DaysBefore: 1}},
	},
	{
		title: "Black bean tacos", cook: "Fi", servings: 4, prep: 10, cookMin: 15,
		ings: []seedIng{
			{"Black beans", 2000, "can"},
			{"Tortillas", 8000, ""},
			{"Cheddar", 1000, "cup"},
			{"Lettuce", 1000, "head"},
			{"Cumin", 1000, "tsp"},
			{"Salsa", 1000, "jar"},
		},
		steps: []seedStep{
			{"Warm the beans with the cumin.", []int{0, 4}},
			{"Warm the tortillas.", []int{1}},
			{"Fill with beans, cheese, lettuce and salsa.", []int{0, 2, 3, 5}},
		},
	},
	{
		title: "Vegetable fried rice", servings: 4, prep: 15, cookMin: 15,
		ings: []seedIng{
			{"Cooked rice", 4000, "cup"},
			{"Frozen peas and carrots", 2000, "cup"},
			{"Egg", 3000, ""},
			{"Soy sauce", 3000, "tbsp"},
			{"Green onions", 4000, ""},
			{"Sesame oil", 1000, "tbsp"},
		},
		steps: []seedStep{
			{"Scramble the eggs in a hot pan and set them aside.", []int{2}},
			{"Fry the vegetables in the oil, then add the rice and soy sauce.", []int{0, 1, 3, 5}},
			{"Stir in the eggs and green onions.", []int{2, 4}},
		},
		prepSteps: []prepStep{{Text: "Cook the rice and chill it", DaysBefore: 1}},
	},
	{
		title: "Slow cooker chili", cook: "Alex", servings: 8, prep: 20, cookMin: 360,
		ings: []seedIng{
			{"Ground turkey", 2000, "lb"},
			{"Kidney beans", 2000, "can"},
			{"Diced tomatoes", 2000, "can"},
			{"Onion", 1000, ""},
			{"Chili powder", 3000, "tbsp"},
			{"Salt", 0, ""},
		},
		steps: []seedStep{
			{"Brown the turkey with the onion.", []int{0, 3}},
			{"Put everything in the slow cooker.", []int{1, 2, 4, 5}},
			{"Cook on low for 6 hours.", nil},
		},
		prepSteps: []prepStep{{Text: "Start the slow cooker", DaysBefore: 0, AtTime: new("11:00")}},
	},
	{
		title: "Baked salmon with broccoli", cook: "Jo", servings: 4, prep: 10, cookMin: 20,
		ings: []seedIng{
			{"Salmon fillets", 4000, ""},
			{"Broccoli", 2000, "head"},
			{"Lemon", 1000, ""},
			{"Olive oil", 2000, "tbsp"},
			{"Garlic", 2000, "clove"},
		},
		steps: []seedStep{
			{"Heat the oven to 400 degrees.", nil},
			{"Toss the broccoli with the oil and garlic.", []int{1, 3, 4}},
			{"Lay the salmon beside it, squeeze the lemon over and bake for 15 minutes.", []int{0, 2}},
		},
	},
}

// Seed writes the sample recipes for make seed. A recipe whose title is
// already there is left alone, so a second seed adds nothing.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	people, err := env.DB.PeopleList(ctx, true)
	if err != nil {
		return fmt.Errorf("meals: seed: %w", err)
	}
	ids := make(map[string]int64, len(people))
	for i := range people {
		ids[people[i].Name] = people[i].ID
	}
	for i := range seedRecipes {
		sr := &seedRecipes[i]
		_, err := recipeByTitle(ctx, env.DB, sr.title)
		switch {
		case err == nil:
			continue
		case !errors.Is(err, store.ErrNotFound):
			return fmt.Errorf("meals: seed: %w", err)
		}
		p := seedParsed{recipe: recipe{Title: sr.title, Servings: sr.servings, PrepMin: sr.prep, CookMin: sr.cookMin, Note: sr.note}, prep: sr.prepSteps}
		if sr.cook != "" {
			id, ok := ids[sr.cook]
			if !ok {
				return fmt.Errorf("meals: seed: no person named %s", sr.cook)
			}
			p.recipe.CookPersonID = &id
		}
		for _, g := range sr.ings {
			ing := ingredient{Name: g.name, Unit: g.unit}
			if g.milli > 0 {
				ing.Milli = new(g.milli)
			}
			p.ings = append(p.ings, ing)
		}
		for _, st := range sr.steps {
			p.steps = append(p.steps, parsedStep(st))
		}
		err = env.DB.InTx(ctx, func(tx store.Tx) error {
			id, err := insertRecipe(ctx, tx, &p.recipe, env.Clock.Now())
			if err != nil {
				return err
			}
			if err := writeSeed(ctx, tx, id, &p); err != nil {
				return err
			}
			for j, pr := range p.prep {
				if err := insertPrep(ctx, tx, id, j, pr); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("meals: seed: %w", err)
		}
	}
	return nil
}

// seedParsed is a sample recipe as rows.
type seedParsed struct {
	recipe recipe
	ings   []ingredient
	steps  []parsedStep
	prep   []prepStep
}

type parsedStep struct {
	text string
	uses []int
}

// writeSeed saves a sample recipe's ingredients and steps straight through
// the queries.
func writeSeed(ctx context.Context, tx store.Tx, id int64, p *seedParsed) error {
	ids := make([]int64, len(p.ings))
	for i := range p.ings {
		made, err := insertIngredient(ctx, tx, id, i, p.ings[i])
		if err != nil {
			return err
		}
		ids[i] = made
	}
	for i := range p.steps {
		uses := make([]int64, 0, len(p.steps[i].uses))
		for _, u := range p.steps[i].uses {
			uses = append(uses, ids[u])
		}
		if err := insertStep(ctx, tx, id, i, p.steps[i].text, uses); err != nil {
			return err
		}
	}
	return nil
}
