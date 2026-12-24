package meals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// eventOursSet is what a write of a recipe's cook and prep steps tells.
const eventOursSet = "meals.recipe.ours"

// registerOursRoute wires the one write on a recipe: the part that is the
// household's. Only a parent writes (CapParent, as the plan's writes).
func (s *Service) registerOursRoute(api huma.API) {
	huma.Register(api, kit.Op("set-meal-recipe-ours", http.MethodPut, "/meals/recipes/{id}/ours", "Set who cooks a recipe and its get-ahead steps", "Meals", auth.CapParent,
		kit.Describe("Replaces what the household keeps on a recipe: who usually cooks it and its get-ahead steps, in order. "+
			"What the body leaves out is cleared, and the steps get new ids. A sync of the recipe leaves both alone. Steps "+
			"already copied onto planned days are not changed. 404 for a recipe that is gone or put away; 422 for a cook who "+
			"is not an active person."),
		kit.Tells(eventOursSet, ID)), s.setOurs)
}

type oursInput struct {
	ID   int64 `path:"id" minimum:"1"`
	Body wire.SetMealRecipeOurs
}

// cleanText drops control and invisible format characters (bidi marks among
// them) and trims the ends.
func cleanText(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s))
}

func (s *Service) setOurs(ctx context.Context, in *oursInput) (*recipeOutput, error) {
	steps := make([]prepStep, 0, len(in.Body.Prep))
	for i := range in.Body.Prep {
		p := &in.Body.Prep[i]
		text := cleanText(p.Text)
		if text == "" {
			return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("A get-ahead step needs words."))
		}
		steps = append(steps, prepStep{Text: text, DaysBefore: p.DaysBefore, AtTime: p.AtTime})
	}
	if in.Body.CookPersonID != nil {
		p, err := s.deps.DB.PersonGet(ctx, *in.Body.CookPersonID)
		if err == nil && !p.Active {
			err = store.ErrNotFound
		}
		if errors.Is(err, store.ErrNotFound) {
			return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("That cook is not someone in the family."))
		}
		if err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("meals: cook: %w", err))
		}
	}
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if _, err := store.QueryOne(ctx, tx, "lock recipe", store.Value[int64],
			`SELECT id FROM meal_recipes WHERE id = $1 AND archived_at IS NULL FOR UPDATE`, in.ID); err != nil {
			return err
		}
		return saveOurs(ctx, tx, in.ID, in.Body.CookPersonID, steps)
	})
	if errors.Is(err, store.ErrReferenced) {
		err = kit.Invalid("That cook is not someone in the family.")
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("meals: ours %d: %w", in.ID, err))
	}
	out, err := s.read(ctx, s.deps.DB, in.ID, 0)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &recipeOutput{Body: out}, nil
}

// saveOurs replaces a recipe's cook and prep steps. The caller holds the
// recipe's row.
func saveOurs(ctx context.Context, tx store.Tx, id int64, cook *int64, steps []prepStep) error {
	if err := store.ExecOne(ctx, tx, "set cook", `UPDATE meal_recipes SET cook_person_id = $2 WHERE id = $1`, id, cook); err != nil {
		return err
	}
	if err := store.Exec(ctx, tx, "clear prep steps", `DELETE FROM meal_prep_templates WHERE recipe_id = $1`, id); err != nil {
		return err
	}
	for i, p := range steps {
		if err := insertPrep(ctx, tx, id, i, p); err != nil {
			return err
		}
	}
	return nil
}
