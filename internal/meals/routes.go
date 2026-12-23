package meals

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// maxQuantity is the largest amount an ingredient may have, in thousandths.
const maxQuantity = 1_000_000 * quantity.Scale

// Routes are the recipes' endpoints. Any enrolled screen reads. Nothing writes a
// recipe through the API: they come from the source (see Upsert).
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("list-meal-recipes", http.MethodGet, "/meals/recipes", "The recipes", "Meals", auth.CapWall,
		kit.Describe("The recipes that are not archived, by title.")), s.list)
	huma.Register(api, kit.Op("get-meal-recipe", http.MethodGet, "/meals/recipes/{id}", "One recipe", "Meals", auth.CapWall,
		kit.Describe("With its ingredients, steps and prep steps. servings scales every quantity; left out, it is the recipe's own. An archived recipe is not found.")),
		s.get)
}

func toSummary(r *recipe) wire.MealRecipeSummary {
	return wire.MealRecipeSummary{
		ID: r.ID, Title: r.Title, CookPersonID: r.CookPersonID, PrepMin: r.PrepMin, CookMin: r.CookMin,
		Servings: r.Servings, Note: r.Note, Description: r.Description,
	}
}

type listOutput struct{ Body wire.MealRecipeList }

func (s *Service) list(ctx context.Context, _ *struct{}) (*listOutput, error) {
	rows, err := listRecipes(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := &listOutput{Body: wire.MealRecipeList{Recipes: make([]wire.MealRecipeSummary, 0, len(rows))}}
	for i := range rows {
		out.Body.Recipes = append(out.Body.Recipes, toSummary(&rows[i]))
	}
	return out, nil
}

type recipeOutput struct{ Body wire.MealRecipe }

type getInput struct {
	ID       int64 `path:"id" minimum:"1"`
	Servings int   `query:"servings" minimum:"1" maximum:"200" doc:"Scale the quantities to this many servings."`
}

func (s *Service) get(ctx context.Context, in *getInput) (*recipeOutput, error) {
	out, err := s.read(ctx, s.deps.DB, in.ID, in.Servings)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &recipeOutput{Body: out}, nil
}

// read builds a recipe for the wire, scaled to servings (zero is its own).
func (s *Service) read(ctx context.Context, q store.Querier, id int64, servings int) (wire.MealRecipe, error) {
	r, err := getRecipe(ctx, q, id)
	if err != nil {
		return wire.MealRecipe{}, err
	}
	ings, err := recipeIngredients(ctx, q, id)
	if err != nil {
		return wire.MealRecipe{}, err
	}
	steps, err := recipeSteps(ctx, q, id)
	if err != nil {
		return wire.MealRecipe{}, err
	}
	prep, err := recipePrep(ctx, q, id)
	if err != nil {
		return wire.MealRecipe{}, err
	}
	if servings == 0 {
		servings = r.Servings
	}
	out := wire.MealRecipe{
		MealRecipeSummary: toSummary(&r), SourceURL: r.SourceURL,
		Ingredients: make([]wire.MealIngredient, 0, len(ings)),
		Steps:       make([]wire.MealStep, 0, len(steps)),
		Prep:        make([]wire.MealPrepStep, 0, len(prep)),
	}
	for i := range ings {
		g := &ings[i]
		w := wire.MealIngredient{ID: g.ID, Name: g.Name, Text: g.Text, Unit: g.Unit, Note: g.Note}
		if g.Milli != nil {
			scaled := quantity.MulDiv(quantity.Quantity(*g.Milli), int64(servings), int64(r.Servings))
			w.Quantity = kit.Ptr(amountText(scaled))
		}
		out.Ingredients = append(out.Ingredients, w)
	}
	for i := range steps {
		out.Steps = append(out.Steps, wire.MealStep{ID: steps[i].ID, Text: steps[i].Text, Uses: steps[i].Uses})
	}
	for i := range prep {
		out.Prep = append(out.Prep, wire.MealPrepStep{ID: prep[i].ID, Text: prep[i].Text, DaysBefore: prep[i].DaysBefore, AtTime: prep[i].AtTime})
	}
	out.Servings = servings
	out.BaseServings = r.Servings
	return out, nil
}

// amountText writes a quantity with no trailing zeros: 1.5, 2, 0.333.
func amountText(q quantity.Quantity) string {
	text := q.Text(3)
	if strings.Contains(text, ".") {
		text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
	}
	return text
}
