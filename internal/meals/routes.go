package meals

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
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
		kit.Describe("With its ingredients, steps and prep steps. servings scales every quantity; left out, it is the recipe's own. An archived recipe is not found. The cook and the prep steps are the family's: every reader who may open the recipe is sent them, a kid and a bare wall too.")),
		s.get)
	s.registerOursRoute(api)
	s.registerImageRoute(api)
	s.registerPlanRoutes(api)
	s.registerPrepRoutes(api)
	s.registerFromRecipeRoute(api)
	s.registerStockRoutes(api)
}

func toSummary(r *recipe, edit editBase) wire.MealRecipeSummary {
	return wire.MealRecipeSummary{
		ID: r.ID, Title: r.Title, CookPersonID: r.CookPersonID, PrepMin: r.PrepMin, CookMin: r.CookMin,
		Servings: r.Servings, Note: r.Note, Description: r.Description, EditURL: editURL(edit.base, edit.group, r.SourceSlug),
		PhotoURL:  photoURL(&r.ID, r.ImageToken),
		PrepCount: r.PrepCount,
	}
}

// editBase is what a link to Mealie is built from: the address a parent's
// browser uses and the slug of the household's group there. Empty for a
// reader who is not a parent and when either is not known.
type editBase struct{ base, group string }

func (s *Service) editBase(ctx context.Context) (editBase, error) {
	if !auth.From(ctx).Parent() {
		return editBase{}, nil
	}
	in, ok := kit.IntegrationOf(s.deps, MealieKey)
	if !ok {
		return editBase{}, nil
	}
	kept, err := s.deps.DB.Integration(ctx, MealieKey)
	if err != nil {
		return editBase{}, fmt.Errorf("meals: public address: %w", err)
	}
	base := publicBase(kit.IntegrationSettings(&in, kept.Settings)["publicUrl"])
	if base == "" {
		return editBase{}, nil
	}
	group, err := s.groupSlug(ctx)
	if err != nil {
		return editBase{}, err
	}
	return editBase{base: base, group: group}, nil
}

// publicBase is a public address made safe to link to: http or https, a host,
// nothing after the path. "" for anything else.
func publicBase(raw string) string {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return ""
	}
	return raw
}

// editURL is the link to a recipe in Mealie: its page under the address and
// the household's group slug and the recipe's slug, with the slash Mealie's
// page wants at the end. "" when any is missing.
func editURL(base, group, slug string) string {
	if base == "" || group == "" || slug == "" {
		return ""
	}
	return base + "/g/" + url.PathEscape(group) + "/r/" + url.PathEscape(slug) + "/"
}

type listOutput struct{ Body wire.MealRecipeList }

func (s *Service) list(ctx context.Context, _ *struct{}) (*listOutput, error) {
	rows, err := listRecipes(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	base, err := s.editBase(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := &listOutput{Body: wire.MealRecipeList{Recipes: make([]wire.MealRecipeSummary, 0, len(rows))}}
	for i := range rows {
		out.Body.Recipes = append(out.Body.Recipes, toSummary(&rows[i], base))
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
	base, err := s.editBase(ctx)
	if err != nil {
		return wire.MealRecipe{}, err
	}
	// A recipe that does not say how many it serves has nothing to scale by.
	scale := r.Servings != nil && servings != 0 && servings != *r.Servings
	var asked *int
	if r.Servings != nil {
		asked = r.Servings
		if scale {
			asked = &servings
		}
	}
	out := wire.MealRecipe{
		MealRecipeSummary: toSummary(&r, base), SourceURL: r.SourceURL,
		Ingredients: make([]wire.MealIngredient, 0, len(ings)),
		Steps:       make([]wire.MealStep, 0, len(steps)),
		Prep:        make([]wire.MealPrepStep, 0, len(prep)),
	}
	for i := range ings {
		g := &ings[i]
		w := wire.MealIngredient{ID: g.ID, Name: g.Name, Text: g.Text, Unit: g.Unit, Note: g.Note}
		if g.Milli != nil {
			m := quantity.Quantity(*g.Milli)
			if scale {
				m = scaleAmount(m, servings, *r.Servings)
			}
			w.Quantity = kit.Ptr(amountText(m))
		}
		out.Ingredients = append(out.Ingredients, w)
	}
	for i := range steps {
		out.Steps = append(out.Steps, wire.MealStep{ID: steps[i].ID, Text: steps[i].Text, Uses: steps[i].Uses})
	}
	for i := range prep {
		out.Prep = append(out.Prep, wire.MealPrepStep{ID: prep[i].ID, Text: prep[i].Text, DaysBefore: prep[i].DaysBefore, AtTime: prep[i].AtTime})
	}
	out.PhotoFullURL = photoOf(&r.ID, r.ImageToken, "full")
	out.Servings = asked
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
